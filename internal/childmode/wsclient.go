package childmode

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"mmwx-oss/internal/agentws"
)

const (
	wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

	wsOpContinuation byte = 0x0
	wsOpText         byte = 0x1
	wsOpBinary       byte = 0x2
	wsOpClose        byte = 0x8
	wsOpPing         byte = 0x9
	wsOpPong         byte = 0xA

	defaultWSHeartbeatInterval = 30 * time.Second
	defaultWSInitialBackoff    = 1 * time.Second
	defaultWSMaxBackoff        = 30 * time.Second
	defaultWSHandshakeTimeout  = 10 * time.Second
	defaultWSReadTimeout       = 300 * time.Second
	defaultWSMaxFrameBytes     = int64(16 << 20)
)

// WSClientOption customizes a childmode WSClient.
type WSClientOption func(*WSClient)

// WithWSHeartbeatInterval overrides the heartbeat send interval (default 30s).
func WithWSHeartbeatInterval(d time.Duration) WSClientOption {
	return func(c *WSClient) {
		if d > 0 {
			c.heartbeatInterval = d
		}
	}
}

// WithWSBackoff overrides the initial and maximum reconnect backoff durations.
func WithWSBackoff(initial, max time.Duration) WSClientOption {
	return func(c *WSClient) {
		if initial > 0 {
			c.initialBackoff = initial
		}
		if max > 0 {
			c.maxBackoff = max
		}
		if c.maxBackoff < c.initialBackoff {
			c.maxBackoff = c.initialBackoff
		}
	}
}

// WithWSLogger overrides the logger used by WSClient.
func WithWSLogger(l *log.Logger) WSClientOption {
	return func(c *WSClient) {
		if l != nil {
			c.logger = l
		}
	}
}

// WithWSReadTimeout overrides the WebSocket read deadline (default 300s).
func WithWSReadTimeout(d time.Duration) WSClientOption {
	return func(c *WSClient) {
		if d > 0 {
			c.readTimeout = d
		}
	}
}

// WSClient maintains an outbound RFC 6455 WebSocket connection from child to
// master (/api/remote/ws) with auth handshake, heartbeat, exponential-backoff
// reconnect, and downstream rpc_call dispatch.
type WSClient struct {
	cfg    Config
	srv    *Server
	logger *log.Logger

	heartbeatInterval time.Duration
	initialBackoff    time.Duration
	maxBackoff        time.Duration
	handshakeTimeout  time.Duration
	readTimeout       time.Duration
	maxFrameBytes     int64

	bootTime   int64
	listenPort int

	onConnected      func()
	lastHeartbeatAck atomic.Int64
	lastPong         atomic.Int64
	reconnectCount   atomic.Int64
}

// NewWSClient constructs a WSClient for the given childmode Config and Server.
func NewWSClient(cfg Config, srv *Server, opts ...WSClientOption) *WSClient {
	logger := log.New(os.Stderr, "[Child WS] ", log.LstdFlags)
	if srv != nil && srv.logger != nil {
		logger = srv.logger
	}
	bootTime := time.Now().Unix()
	if srv != nil && srv.bootTime > 0 {
		bootTime = srv.bootTime
	}

	var listenPort int
	if _, portStr, err := net.SplitHostPort(strings.TrimSpace(cfg.ListenAddr)); err == nil {
		if p, err := strconv.Atoi(portStr); err == nil && p > 0 {
			listenPort = p
		}
	}

	c := &WSClient{
		cfg:               cfg,
		srv:               srv,
		logger:            logger,
		heartbeatInterval: defaultWSHeartbeatInterval,
		initialBackoff:    defaultWSInitialBackoff,
		maxBackoff:        defaultWSMaxBackoff,
		handshakeTimeout:  defaultWSHandshakeTimeout,
		readTimeout:       defaultWSReadTimeout,
		maxFrameBytes:     defaultWSMaxFrameBytes,
		bootTime:          bootTime,
		listenPort:        listenPort,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (c *WSClient) resolvedToken() string {
	if tok := strings.TrimSpace(c.cfg.AgentToken); tok != "" {
		return tok
	}
	return strings.TrimSpace(c.cfg.MasterToken)
}

// Run connects to master and keeps the WebSocket session alive with exponential
// backoff reconnects until ctx is canceled.
func (c *WSClient) Run(ctx context.Context) error {
	if strings.TrimSpace(c.cfg.MasterURL) == "" {
		return nil
	}

	backoff := c.initialBackoff
	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		err := c.runSession(ctx, &backoff)
		if ctx.Err() != nil {
			return ctx.Err()
		}

		c.reconnectCount.Add(1)
		sleepFor := jitterDuration(backoff)
		c.logger.Printf("ws session ended (%v); reconnecting in %s", err, sleepFor)

		timer := time.NewTimer(sleepFor)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}

		backoff *= 2
		if backoff > c.maxBackoff {
			backoff = c.maxBackoff
		}
	}
}

// jitterDuration applies ±25% random jitter to prevent reconnect thundering herds.
func jitterDuration(base time.Duration) time.Duration {
	if base <= 0 {
		return base
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return base
	}
	// Map to [0.75, 1.25] of base
	frac := float64(binary.LittleEndian.Uint64(b[:])%10000) / 10000.0
	factor := 0.75 + frac*0.5
	return time.Duration(float64(base) * factor)
}

func (c *WSClient) runSession(ctx context.Context, backoff *time.Duration) error {
	wc, err := c.dialAndHandshake(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = wc.Close() }()

	sessionCtx, cancelSession := context.WithCancel(ctx)
	defer cancelSession()

	// Ensure context cancellation unblocks any pending readMessage call.
	sessionDone := make(chan struct{})
	defer close(sessionDone)
	go func() {
		select {
		case <-sessionCtx.Done():
			_ = wc.Close()
		case <-sessionDone:
		}
	}()

	if err := c.authenticate(sessionCtx, wc); err != nil {
		return err
	}

	// Reset backoff after a successful handshake + auth.
	*backoff = c.initialBackoff
	if c.onConnected != nil {
		c.onConnected()
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		c.heartbeatLoop(sessionCtx, cancelSession, wc)
	}()

	defer func() {
		cancelSession()
		_ = wc.Close()
		wg.Wait()
	}()

	for {
		if err := wc.SetReadDeadline(time.Now().Add(c.readTimeout)); err != nil {
			return err
		}
		_, data, err := wc.readMessage(c.maxFrameBytes)
		if err != nil {
			return err
		}

		frame, err := agentws.DecodeFrame(data)
		if err != nil {
			c.logger.Printf("decode master frame failed: %v", err)
			continue
		}

		c.dispatchFrame(sessionCtx, wc, &wg, frame)
	}
}

func (c *WSClient) dialAndHandshake(ctx context.Context) (*wsClientConn, error) {
	useTLS, dialAddr, hostHeader, reqPath, err := parseMasterWSURL(c.cfg.MasterURL)
	if err != nil {
		return nil, err
	}

	dialer := &net.Dialer{Timeout: c.handshakeTimeout}
	nc, err := dialer.DialContext(ctx, "tcp", dialAddr)
	if err != nil {
		return nil, fmt.Errorf("dial master %s: %w", dialAddr, err)
	}

	if useTLS {
		hostname, _, splitErr := net.SplitHostPort(dialAddr)
		if splitErr != nil {
			hostname = dialAddr
		}
		tlsConn := tls.Client(nc, &tls.Config{
			ServerName: hostname,
			MinVersion: tls.VersionTLS12,
		})
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			_ = nc.Close()
			return nil, fmt.Errorf("tls handshake %s: %w", dialAddr, err)
		}
		nc = tlsConn
	}

	var keyBytes [16]byte
	if _, err := rand.Read(keyBytes[:]); err != nil {
		_ = nc.Close()
		return nil, fmt.Errorf("generate ws key: %w", err)
	}
	wsKey := base64.StdEncoding.EncodeToString(keyBytes[:])

	var req strings.Builder
	req.WriteString("GET " + reqPath + " HTTP/1.1\r\n")
	req.WriteString("Host: " + hostHeader + "\r\n")
	req.WriteString("Upgrade: websocket\r\n")
	req.WriteString("Connection: Upgrade\r\n")
	req.WriteString("Sec-WebSocket-Version: 13\r\n")
	req.WriteString("Sec-WebSocket-Key: " + wsKey + "\r\n")
	req.WriteString("User-Agent: " + agentws.RequiredUserAgent + "\r\n")
	if tok := c.resolvedToken(); tok != "" {
		req.WriteString("Authorization: Bearer " + tok + "\r\n")
	}
	req.WriteString("\r\n")

	_ = nc.SetDeadline(time.Now().Add(c.handshakeTimeout))
	if _, err := io.WriteString(nc, req.String()); err != nil {
		_ = nc.Close()
		return nil, fmt.Errorf("write ws handshake: %w", err)
	}

	br := bufio.NewReader(nc)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodGet})
	if err != nil {
		_ = nc.Close()
		return nil, fmt.Errorf("read ws handshake response: %w", err)
	}
	_ = resp.Body.Close()
	_ = nc.SetDeadline(time.Time{})

	if resp.StatusCode != http.StatusSwitchingProtocols {
		_ = nc.Close()
		return nil, fmt.Errorf("unexpected ws handshake status %d", resp.StatusCode)
	}
	if !strings.EqualFold(strings.TrimSpace(resp.Header.Get("Upgrade")), "websocket") ||
		!headerContainsToken(resp.Header, "Connection", "upgrade") {
		_ = nc.Close()
		return nil, errors.New("invalid ws upgrade response headers")
	}
	if got := strings.TrimSpace(resp.Header.Get("Sec-WebSocket-Accept")); got != computeWebSocketAccept(wsKey) {
		_ = nc.Close()
		return nil, errors.New("invalid Sec-WebSocket-Accept")
	}

	return &wsClientConn{
		conn: nc,
		br:   br,
	}, nil
}

func (c *WSClient) authenticate(ctx context.Context, wc *wsClientConn) error {
	payload := agentws.AuthPayload{
		Token: c.resolvedToken(),
		Capabilities: agentws.AgentCapabilities{
			RPC: true,
		},
		AgentVersion:    "0.1.0",
		ControlProtocol: 1,
	}
	if err := wc.sendFrame(agentws.FrameAuth, payload); err != nil {
		return fmt.Errorf("send auth frame: %w", err)
	}

	_ = wc.SetReadDeadline(time.Now().Add(c.handshakeTimeout))
	defer func() { _ = wc.SetReadDeadline(time.Time{}) }()

	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		_, data, err := wc.readMessage(c.maxFrameBytes)
		if err != nil {
			return fmt.Errorf("read auth_result: %w", err)
		}
		frame, err := agentws.DecodeFrame(data)
		if err != nil {
			return fmt.Errorf("decode auth_result frame: %w", err)
		}
		switch frame.Type {
		case agentws.FrameAuthResult:
			var res agentws.AuthResultPayload
			if err := json.Unmarshal(frame.Payload, &res); err != nil {
				return fmt.Errorf("unmarshal auth_result: %w", err)
			}
			if !res.Success {
				return fmt.Errorf("master rejected auth: %s", res.Message)
			}
			return nil
		case agentws.FramePing:
			_ = wc.sendFrame(agentws.FramePong, nil)
		case agentws.FramePong:
			c.lastPong.Store(time.Now().UnixNano())
		default:
			c.logger.Printf("ignoring pre-auth frame %q", frame.Type)
		}
	}
}

func (c *WSClient) heartbeatLoop(ctx context.Context, cancel context.CancelFunc, wc *wsClientConn) {
	ticker := time.NewTicker(c.heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			boot := c.bootTime
			hb := agentws.HeartbeatPayload{
				BootTime:   &boot,
				ListenPort: c.listenPort,
				LocalTime:  time.Now().Unix(),
			}
			if err := wc.sendFrame(agentws.FrameHeartbeat, hb); err != nil {
				c.logger.Printf("send heartbeat failed: %v", err)
				cancel()
				return
			}
		}
	}
}

func (c *WSClient) dispatchFrame(ctx context.Context, wc *wsClientConn, wg *sync.WaitGroup, frame agentws.WSFrame) {
	switch frame.Type {
	case agentws.FramePing:
		if err := wc.sendFrame(agentws.FramePong, nil); err != nil {
			c.logger.Printf("send pong failed: %v", err)
		}
	case agentws.FramePong:
		c.lastPong.Store(time.Now().UnixNano())
	case agentws.FrameHeartbeatAck:
		var ack agentws.HeartbeatAckPayload
		if err := json.Unmarshal(frame.Payload, &ack); err != nil {
			c.logger.Printf("invalid heartbeat_ack: %v", err)
			return
		}
		c.lastHeartbeatAck.Store(time.Now().UnixNano())
	case agentws.FrameConfig:
		// TODO: apply broadcast config from master.
		c.logger.Printf("received config frame (%d bytes)", len(frame.Payload))
	case agentws.FrameConfigUpdate:
		// TODO: apply incremental config_update from master.
		c.logger.Printf("received config_update frame (%d bytes)", len(frame.Payload))
	case agentws.FrameLimiterConfig:
		// TODO: apply limiter_config and reply with limiter_config_ack.
		c.logger.Printf("received limiter_config frame (%d bytes)", len(frame.Payload))
	case agentws.FrameRPCCall:
		var call agentws.RPCCallPayload
		if err := json.Unmarshal(frame.Payload, &call); err != nil {
			c.logger.Printf("invalid rpc_call: %v", err)
			return
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			reply := c.dispatchRPCCall(ctx, call)
			if err := wc.sendFrame(agentws.FrameRPCReply, reply); err != nil {
				c.logger.Printf("send rpc_reply (request_id=%s) failed: %v", call.RequestID, err)
			}
		}()
	default:
		c.logger.Printf("ignoring unknown master frame %q", frame.Type)
	}
}

func (c *WSClient) dispatchRPCCall(ctx context.Context, call agentws.RPCCallPayload) agentws.RPCReplyPayload {
	if call.TimeoutMs > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(call.TimeoutMs)*time.Millisecond)
		defer cancel()
	}

	method := strings.ToUpper(strings.TrimSpace(call.Method))
	if method == "" {
		method = http.MethodGet
	}
	path := strings.TrimSpace(call.Path)
	if path == "system_info" {
		path = "/api/child/system/info"
		method = http.MethodGet
	}

	switch path {
	case "/api/child/system/info",
		"/api/child/system/nics",
		"/api/child/services/status",
		"/api/child/services/control",
		"/api/child/traffic",
		"/api/child/speed",
		"/api/child/xray/config",
		"/api/child/xray/config/files",
		"/api/child/nginx/config",
		"/api/child/nginx/config/files",
		"/api/child/forward/apply",
		"/api/child/forward/rules":
		return c.dispatchServerMux(ctx, call.RequestID, method, path, call.Query, call.Body)

	case "/api/child/cert/deploy",
		"/api/child/scan",
		"/api/child/domains/latency",
		"/api/child/xray/install",
		"/api/child/xray/remove",
		"/api/child/xray/system-config",
		"/api/child/inbounds",
		"/api/child/outbounds",
		"/api/child/routing",
		"/api/child/nginx/install",
		"/api/child/nginx/remove":
		// TODO: wire remaining /api/child/* RPC routes to Server.mux.
		return agentws.RPCReplyPayload{
			RequestID: call.RequestID,
			Status:    http.StatusNotImplemented,
			Error:     fmt.Sprintf("rpc route %s not yet wired", path),
		}

	default:
		return agentws.RPCReplyPayload{
			RequestID: call.RequestID,
			Status:    http.StatusNotFound,
			Error:     fmt.Sprintf("unsupported rpc route: %s %s", method, path),
		}
	}
}

func (c *WSClient) dispatchServerMux(ctx context.Context, requestID, method, path, query string, body []byte) agentws.RPCReplyPayload {
	if c.srv == nil {
		return agentws.RPCReplyPayload{
			RequestID: requestID,
			Status:    http.StatusInternalServerError,
			Error:     "child server not initialized",
		}
	}
	target := path
	if query != "" {
		target += "?" + strings.TrimPrefix(query, "?")
	}
	var bodyReader io.Reader
	if len(body) > 0 {
		bodyReader = bytes.NewReader(body)
	}
	req := httptest.NewRequest(method, target, bodyReader).WithContext(ctx)
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	c.srv.mux.ServeHTTP(rec, req)
	return agentws.RPCReplyPayload{
		RequestID: requestID,
		Status:    rec.Code,
		Body:      bytes.TrimSpace(rec.Body.Bytes()),
	}
}

func parseMasterWSURL(raw string) (useTLS bool, dialAddr, hostHeader, reqPath string, err error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false, "", "", "", errors.New("empty master url")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return false, "", "", "", fmt.Errorf("parse master url: %w", err)
	}

	switch strings.ToLower(u.Scheme) {
	case "http", "ws":
		useTLS = false
	case "https", "wss":
		useTLS = true
	default:
		return false, "", "", "", fmt.Errorf("unsupported master url scheme %q", u.Scheme)
	}
	if u.Host == "" {
		return false, "", "", "", errors.New("master url missing host")
	}

	hostHeader = u.Host
	dialAddr = u.Host
	if u.Port() == "" {
		if useTLS {
			dialAddr = net.JoinHostPort(u.Hostname(), "443")
		} else {
			dialAddr = net.JoinHostPort(u.Hostname(), "80")
		}
	}

	basePath := strings.TrimRight(u.Path, "/")
	if strings.HasSuffix(basePath, agentws.AgentWSPath) {
		reqPath = basePath
	} else {
		reqPath = basePath + agentws.AgentWSPath
	}
	if u.RawQuery != "" {
		reqPath += "?" + u.RawQuery
	}
	return useTLS, dialAddr, hostHeader, reqPath, nil
}

func computeWebSocketAccept(key string) string {
	h := sha1.New()
	_, _ = io.WriteString(h, key)
	_, _ = io.WriteString(h, wsGUID)
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func headerContainsToken(h http.Header, name, target string) bool {
	for _, v := range h.Values(name) {
		for _, part := range strings.Split(v, ",") {
			if strings.EqualFold(strings.TrimSpace(part), target) {
				return true
			}
		}
	}
	return false
}

// wsClientConn is a minimal clean-room RFC 6455 client connection that masks
// all outbound client->server frames with a 4-byte random mask.
type wsClientConn struct {
	conn    net.Conn
	br      *bufio.Reader
	writeMu sync.Mutex
	closed  atomic.Bool
}

func (c *wsClientConn) SetReadDeadline(t time.Time) error {
	return c.conn.SetReadDeadline(t)
}

func (c *wsClientConn) Close() error {
	if c.closed.CompareAndSwap(false, true) {
		_ = c.writeControl(wsOpClose, nil)
		return c.conn.Close()
	}
	return nil
}

func (c *wsClientConn) sendFrame(frameType string, payload any) error {
	raw, err := agentws.EncodeFrame(frameType, payload)
	if err != nil {
		return err
	}
	return c.writeFrame(wsOpText, raw)
}

func (c *wsClientConn) writeControl(opcode byte, payload []byte) error {
	if len(payload) > 125 {
		payload = payload[:125]
	}
	return c.writeFrame(opcode, payload)
}

func (c *wsClientConn) writeFrame(opcode byte, payload []byte) error {
	if c.closed.Load() && opcode != wsOpClose {
		return net.ErrClosed
	}

	var maskKey [4]byte
	if _, err := rand.Read(maskKey[:]); err != nil {
		return fmt.Errorf("generate ws mask key: %w", err)
	}

	n := len(payload)
	var hdr [14]byte
	hdr[0] = 0x80 | (opcode & 0x0F)
	hdrLen := 2
	switch {
	case n <= 125:
		hdr[1] = 0x80 | byte(n)
	case n <= 65535:
		hdr[1] = 0x80 | 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(n))
		hdrLen = 4
	default:
		hdr[1] = 0x80 | 127
		binary.BigEndian.PutUint64(hdr[2:10], uint64(n))
		hdrLen = 10
	}
	copy(hdr[hdrLen:hdrLen+4], maskKey[:])
	hdrLen += 4

	frame := make([]byte, hdrLen+n)
	copy(frame[:hdrLen], hdr[:hdrLen])
	for i := 0; i < n; i++ {
		frame[hdrLen+i] = payload[i] ^ maskKey[i&3]
	}

	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	_, err := c.conn.Write(frame)
	return err
}

func (c *wsClientConn) readMessage(maxBytes int64) (byte, []byte, error) {
	var msgOp byte
	var buf []byte

	for {
		fin, opcode, payload, err := c.readFrame(maxBytes)
		if err != nil {
			return 0, nil, err
		}

		switch opcode {
		case wsOpPing:
			_ = c.writeControl(wsOpPong, payload)
			continue
		case wsOpPong:
			continue
		case wsOpClose:
			_ = c.Close()
			return 0, nil, io.EOF
		case wsOpText, wsOpBinary:
			if msgOp != 0 {
				return 0, nil, errors.New("unexpected new data frame before previous message finished")
			}
			msgOp = opcode
			buf = append(buf, payload...)
		case wsOpContinuation:
			if msgOp == 0 {
				return 0, nil, errors.New("unexpected continuation frame")
			}
			buf = append(buf, payload...)
		default:
			return 0, nil, fmt.Errorf("unsupported websocket opcode 0x%x", opcode)
		}

		if maxBytes > 0 && int64(len(buf)) > maxBytes {
			return 0, nil, fmt.Errorf("websocket message exceeds %d bytes", maxBytes)
		}
		if fin {
			break
		}
	}

	return msgOp, buf, nil
}

func (c *wsClientConn) readFrame(maxBytes int64) (fin bool, opcode byte, payload []byte, err error) {
	var hdr [2]byte
	if _, err := io.ReadFull(c.br, hdr[:]); err != nil {
		return false, 0, nil, err
	}

	fin = (hdr[0] & 0x80) != 0
	opcode = hdr[0] & 0x0F
	masked := (hdr[1] & 0x80) != 0
	length := uint64(hdr[1] & 0x7F)

	switch length {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(c.br, ext[:]); err != nil {
			return false, 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(c.br, ext[:]); err != nil {
			return false, 0, nil, err
		}
		length = binary.BigEndian.Uint64(ext[:])
	}

	if maxBytes > 0 && length > uint64(maxBytes) {
		return false, 0, nil, fmt.Errorf("websocket frame too large: %d", length)
	}

	var maskKey [4]byte
	if masked {
		if _, err := io.ReadFull(c.br, maskKey[:]); err != nil {
			return false, 0, nil, err
		}
	}

	payload = make([]byte, length)
	if _, err := io.ReadFull(c.br, payload); err != nil {
		return false, 0, nil, err
	}
	if masked {
		for i := range payload {
			payload[i] ^= maskKey[i&3]
		}
	}
	return fin, opcode, payload, nil
}
