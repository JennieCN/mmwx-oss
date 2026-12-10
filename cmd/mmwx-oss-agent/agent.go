package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"mmwx-oss/internal/agentws"
)

const (
	agentVersion     = "mmwx-oss-agent/0.1.0"
	initialBackoff   = 1 * time.Second
	maxBackoff       = 60 * time.Second
	handshakeTimeout = 15 * time.Second
)

// Agent 负责维护探针到主控的长连接、加密鉴权、周期心跳与指数退避重连。
type Agent struct {
	cfg               Config
	heartbeatInterval time.Duration
	initialBackoff    time.Duration
	maxBackoff        time.Duration
	readTimeout       time.Duration
	bootTime          int64
	detectIP          func(masterURL string) string

	// 可选回调，主要用于集成测试观测状态流转。
	onAuthenticated func()
	onHeartbeatAck  func(agentws.HeartbeatAckPayload)
	onPong          func()
	onUnknownFrame  func(frameType string)
}

// NewAgent 根据配置构造探针实例。
func NewAgent(cfg Config) *Agent {
	return &Agent{
		cfg:               cfg,
		heartbeatInterval: cfg.HeartbeatInterval(),
		initialBackoff:    initialBackoff,
		maxBackoff:        maxBackoff,
		readTimeout:       agentws.DefaultReadTimeout,
		bootTime:          detectBootTime(),
		detectIP:          detectOutboundIPv4,
	}
}

// Run 持续维持与主控的连接；断线后按指数退避（1s 起，上限 60s）重连，直到 ctx 取消。
func (a *Agent) Run(ctx context.Context) error {
	backoff := a.initialBackoff
	if backoff <= 0 {
		backoff = initialBackoff
	}
	limit := a.maxBackoff
	if limit <= 0 {
		limit = maxBackoff
	}

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		authenticated := false
		err := a.runSession(ctx, func() {
			authenticated = true
			backoff = a.initialBackoff
			if backoff <= 0 {
				backoff = initialBackoff
			}
			if a.onAuthenticated != nil {
				a.onAuthenticated()
			}
		})

		if ctx.Err() != nil {
			log.Printf("[mmwx-oss-agent] 收到退出信号，连接已优雅关闭")
			return ctx.Err()
		}

		if err != nil {
			log.Printf("[mmwx-oss-agent] 会话中断（已鉴权=%v）: %v；将在 %v 后重连", authenticated, err, backoff)
		} else {
			log.Printf("[mmwx-oss-agent] 会话结束；将在 %v 后重连", backoff)
		}

		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}

		backoff = nextBackoffWithLimit(backoff, limit)
	}
}

// RunSession 执行单次完整会话（握手 -> 验签 -> 加密 -> 鉴权 -> 心跳循环），遇到错误或 ctx 取消即返回。
func (a *Agent) RunSession(ctx context.Context) error {
	return a.runSession(ctx, a.onAuthenticated)
}

func (a *Agent) runSession(ctx context.Context, onAuth func()) error {
	if err := a.cfg.ValidateAndNormalize(); err != nil {
		return err
	}

	ws, err := dialAgentWS(ctx, a.cfg.MasterURL, a.cfg.TLSInsecureEnabled())
	if err != nil {
		return err
	}
	defer func() { _ = ws.Close() }()

	// 监听 ctx 取消，立即关闭底层连接以中断阻塞中的读取，确保主控及时感知断线并落库 offline。
	stopWatch := make(chan struct{})
	defer close(stopWatch)
	go func() {
		select {
		case <-ctx.Done():
			_ = ws.Close()
		case <-stopWatch:
		}
	}()

	// 1. 密钥交换与 Ed25519 强制验签（fail closed）。
	if err := ws.PerformKeyExchange(a.cfg.MasterPubKey, handshakeTimeout); err != nil {
		return err
	}
	log.Printf("[mmwx-oss-agent] key_exchange 验签通过，加密会话已建立")

	// 2. 探测公网 IPv4（若配置显式覆盖则直接使用配置值）。
	publicIPv4 := a.resolvePublicIPv4()

	// 3. 发送加密 auth 帧。
	authPayload := buildAuthPayload(a.cfg, publicIPv4)
	if err := ws.SendFrame(agentws.FrameAuth, authPayload); err != nil {
		return fmt.Errorf("发送 auth 帧失败: %w", err)
	}

	// 4. 等待 auth_result 确认。
	frame, err := ws.ReadFrame(handshakeTimeout)
	if err != nil {
		return fmt.Errorf("等待 auth_result 失败: %w", err)
	}
	if frame.Type != agentws.FrameAuthResult {
		return fmt.Errorf("期望 auth_result 帧，实际收到 %q", frame.Type)
	}
	var authRes agentws.AuthResultPayload
	if err := decodeJSON(frame.Payload, &authRes); err != nil {
		return fmt.Errorf("解析 auth_result 失败: %w", err)
	}
	if !authRes.Success {
		return fmt.Errorf("主控拒绝鉴权: %s", strings.TrimSpace(authRes.Message))
	}

	log.Printf("[mmwx-oss-agent] 鉴权成功（version=%s ipv4=%q）", agentVersion, publicIPv4)
	if onAuth != nil {
		onAuth()
	}

	// 5. 鉴权成功后立即发送首次心跳。
	if err := a.sendHeartbeat(ws, publicIPv4); err != nil {
		return fmt.Errorf("发送首次心跳失败: %w", err)
	}

	// 6. 启动周期心跳发送协程，主协程负责读取并处理下行帧。
	hbErrCh := make(chan error, 1)
	hbDone := make(chan struct{})
	defer close(hbDone)

	go func() {
		interval := a.heartbeatInterval
		if interval <= 0 {
			interval = a.cfg.HeartbeatInterval()
		}
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-hbDone:
				return
			case <-ticker.C:
				if err := a.sendHeartbeat(ws, publicIPv4); err != nil {
					select {
					case hbErrCh <- err:
					default:
					}
					_ = ws.Close()
					return
				}
			}
		}
	}()

	readTimeout := a.readTimeout
	if readTimeout <= 0 {
		readTimeout = agentws.DefaultReadTimeout
	}

	for {
		f, err := ws.ReadFrame(readTimeout)
		if err != nil {
			select {
			case hbErr := <-hbErrCh:
				return fmt.Errorf("发送心跳失败: %w", hbErr)
			default:
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if errors.Is(err, io.EOF) {
				return errors.New("主控关闭了 WebSocket 连接")
			}
			return fmt.Errorf("读取主控帧失败: %w", err)
		}

		switch f.Type {
		case agentws.FrameHeartbeatAck:
			var ack agentws.HeartbeatAckPayload
			if err := decodeJSON(f.Payload, &ack); err != nil {
				log.Printf("[mmwx-oss-agent] 解析 heartbeat_ack 失败: %v", err)
				continue
			}
			log.Printf("[mmwx-oss-agent] 收到 heartbeat_ack (server_time=%d)", ack.ServerTime)
			if a.onHeartbeatAck != nil {
				a.onHeartbeatAck(ack)
			}

		case agentws.FramePong:
			log.Printf("[mmwx-oss-agent] 收到 pong")
			if a.onPong != nil {
				a.onPong()
			}

		default:
			log.Printf("[mmwx-oss-agent] 收到未处理的帧类型 %q，已忽略", f.Type)
			if a.onUnknownFrame != nil {
				a.onUnknownFrame(f.Type)
			}
		}
	}
}

func (a *Agent) resolvePublicIPv4() string {
	if ip := strings.TrimSpace(a.cfg.PublicIPv4); ip != "" {
		return ip
	}
	if a.detectIP != nil {
		return strings.TrimSpace(a.detectIP(a.cfg.MasterURL))
	}
	return ""
}

func (a *Agent) sendHeartbeat(ws *wsClientSession, publicIPv4 string) error {
	boot := a.bootTime
	hb := agentws.HeartbeatPayload{
		BootTime:   &boot,
		LocalTime:  time.Now().Unix(),
		PublicIPv4: publicIPv4,
	}
	return ws.SendFrame(agentws.FrameHeartbeat, hb)
}

// buildAuthPayload 构造与 internal/agentws handleAuth 对齐的最小鉴权载荷。
func buildAuthPayload(cfg Config, publicIPv4 string) agentws.AuthPayload {
	return agentws.AuthPayload{
		Token:        cfg.AgentToken,
		PublicIPv4:   publicIPv4,
		AgentVersion: agentVersion,
		Capabilities: agentws.AgentCapabilities{
			MonitorOnly: true,
		},
	}
}

func nextBackoff(current time.Duration) time.Duration {
	return nextBackoffWithLimit(current, maxBackoff)
}

func nextBackoffWithLimit(current, limit time.Duration) time.Duration {
	if current <= 0 {
		return initialBackoff
	}
	next := current * 2
	if next > limit {
		return limit
	}
	return next
}

func decodeJSON(raw json.RawMessage, dst any) error {
	if len(raw) == 0 {
		return nil
	}
	return json.Unmarshal(raw, dst)
}

// detectBootTime 优先读取 Linux /proc/stat 的系统启动时间戳，其他平台回退为进程启动时间。
func detectBootTime() int64 {
	f, err := os.Open("/proc/stat")
	if err == nil {
		defer func() { _ = f.Close() }()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "btime ") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					if v, parseErr := strconv.ParseInt(fields[1], 10, 64); parseErr == nil && v > 0 {
						return v
					}
				}
				break
			}
		}
	}
	return time.Now().Unix()
}

// detectOutboundIPv4 通过本地路由表查询与网卡遍历获取本机 IPv4（不发外网包、不阻塞）。
func detectOutboundIPv4(masterURL string) string {
	target := "1.1.1.1:80"
	if u, err := url.Parse(masterURL); err == nil && u.Hostname() != "" {
		port := u.Port()
		if port == "" {
			port = "443"
		}
		target = net.JoinHostPort(u.Hostname(), port)
	}
	if conn, err := net.DialTimeout("udp4", target, 500*time.Millisecond); err == nil {
		localAddr, ok := conn.LocalAddr().(*net.UDPAddr)
		_ = conn.Close()
		if ok && localAddr.IP != nil {
			ip4 := localAddr.IP.To4()
			if ip4 != nil && !ip4.IsLoopback() && !ip4.IsUnspecified() {
				return ip4.String()
			}
		}
	}

	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ""
	}
	var fallback string
	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok || ipNet.IP == nil {
			continue
		}
		ip4 := ipNet.IP.To4()
		if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() || ip4.IsUnspecified() {
			continue
		}
		if !ip4.IsPrivate() {
			return ip4.String()
		}
		if fallback == "" {
			fallback = ip4.String()
		}
	}
	return fallback
}
