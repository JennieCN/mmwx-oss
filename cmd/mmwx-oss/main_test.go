package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mmwx-oss/internal/agentws"
	"mmwx-oss/internal/config"
	"mmwx-oss/internal/storage"
)

// TestNewAgentWSServerInjectsSigningKey 验证主入口装配函数会持久化并注入 SigningPrivKey，
// 且客户端通过 WebSocket 发起 key_exchange 能获得非空且可验签的 Ed25519 签名。
func TestNewAgentWSServerInjectsSigningKey(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "main_test.db")
	store, err := storage.Open(ctx, config.DatabaseConfig{
		Driver: "sqlite",
		Path:   dbPath,
	})
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}
	defer func() { _ = store.Close() }()
	if _, err := store.Migrate(ctx); err != nil {
		t.Fatalf("执行数据库迁移失败: %v", err)
	}

	// 首次装配：自动生成并持久化签名密钥并注入 Server.SigningPrivKey
	wsSrv1, err := newAgentWSServer(ctx, store.DB)
	if err != nil {
		t.Fatalf("首次 newAgentWSServer 失败: %v", err)
	}
	defer wsSrv1.Close()

	if len(wsSrv1.SigningPrivKey) != ed25519.PrivateKeySize {
		t.Fatalf("期望 wsSrv1.SigningPrivKey 长度为 %d，实际 %d", ed25519.PrivateKeySize, len(wsSrv1.SigningPrivKey))
	}

	// 模拟重启再次装配：应加载到同一把签名私钥
	wsSrv2, err := newAgentWSServer(ctx, store.DB)
	if err != nil {
		t.Fatalf("重启后 newAgentWSServer 失败: %v", err)
	}
	defer wsSrv2.Close()

	if !bytes.Equal(wsSrv1.SigningPrivKey, wsSrv2.SigningPrivKey) {
		t.Fatalf("重启后 newAgentWSServer 注入的签名私钥发生变化")
	}

	// 从 system_settings 读出对外公布的 master_public_key，并通过真实 WS key_exchange 验签
	var pubB64 string
	if err := store.DB.QueryRowContext(ctx, `SELECT value FROM system_settings WHERE key = ?`, agentws.SettingMasterPublicKey).Scan(&pubB64); err != nil {
		t.Fatalf("查询 system_settings.master_public_key 失败: %v", err)
	}
	pubBytes, err := base64.StdEncoding.DecodeString(pubB64)
	if err != nil || len(pubBytes) != ed25519.PublicKeySize {
		t.Fatalf("master_public_key 无效: len=%d err=%v", len(pubBytes), err)
	}

	ts := httptest.NewServer(wsSrv2)
	defer ts.Close()

	kxResp := performWSKeyExchange(t, ts.URL)
	if kxResp.Signature == "" {
		t.Fatalf("期望 key_exchange_resp.signature 非空")
	}
	masterEphPub, err := base64.StdEncoding.DecodeString(kxResp.MasterEphemeralPub)
	if err != nil || len(masterEphPub) != 32 {
		t.Fatalf("master_ephemeral_pub 无效: len=%d err=%v", len(masterEphPub), err)
	}
	sigBytes, err := base64.StdEncoding.DecodeString(kxResp.Signature)
	if err != nil || len(sigBytes) != ed25519.SignatureSize {
		t.Fatalf("signature 无效: len=%d err=%v", len(sigBytes), err)
	}
	if !ed25519.Verify(ed25519.PublicKey(pubBytes), masterEphPub, sigBytes) {
		t.Fatalf("key_exchange_resp 签名未能通过 master_public_key 验证")
	}
}

// performWSKeyExchange 发起最小化 RFC 6455 WebSocket 握手并完成一次 key_exchange 交互。
func performWSKeyExchange(t *testing.T, baseURL string) agentws.KeyExchangeRespPayload {
	t.Helper()
	addr := strings.TrimPrefix(baseURL, "http://")
	nc, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		t.Fatalf("TCP 连接测试服务失败: %v", err)
	}
	defer func() { _ = nc.Close() }()
	_ = nc.SetDeadline(time.Now().Add(5 * time.Second))

	var wsKeyBytes [16]byte
	_, _ = rand.Read(wsKeyBytes[:])
	reqText := "GET " + agentws.AgentWSPath + " HTTP/1.1\r\n" +
		"Host: " + addr + "\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Version: 13\r\n" +
		"Sec-WebSocket-Key: " + base64.StdEncoding.EncodeToString(wsKeyBytes[:]) + "\r\n" +
		"User-Agent: " + agentws.RequiredUserAgent + "\r\n\r\n"
	if _, err := io.WriteString(nc, reqText); err != nil {
		t.Fatalf("发送 WS 升级请求失败: %v", err)
	}
	br := bufio.NewReader(nc)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodGet})
	if err != nil || resp.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("WS 升级失败: resp=%+v err=%v", resp, err)
	}

	agentPriv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("生成临时 X25519 密钥失败: %v", err)
	}
	rawFrame, err := agentws.EncodeFrame(agentws.FrameKeyExchange, agentws.KeyExchangePayload{
		AgentEphemeralPub: base64.StdEncoding.EncodeToString(agentPriv.PublicKey().Bytes()),
	})
	if err != nil {
		t.Fatalf("编码 key_exchange 帧失败: %v", err)
	}

	// 客户端发往服务端的 WS 文本帧（opcode 0x1）必须带掩码
	var mask [4]byte
	_, _ = rand.Read(mask[:])
	var hdr [10]byte
	hdr[0] = 0x81
	n := len(rawFrame)
	hdrLen := 2
	if n <= 125 {
		hdr[1] = 0x80 | byte(n)
	} else {
		hdr[1] = 0x80 | 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(n))
		hdrLen = 4
	}
	masked := make([]byte, n)
	for i := range rawFrame {
		masked[i] = rawFrame[i] ^ mask[i&3]
	}
	if _, err := nc.Write(hdr[:hdrLen]); err != nil {
		t.Fatalf("写入 WS 帧头失败: %v", err)
	}
	if _, err := nc.Write(mask[:]); err != nil {
		t.Fatalf("写入 WS 掩码失败: %v", err)
	}
	if _, err := nc.Write(masked); err != nil {
		t.Fatalf("写入 WS 载荷失败: %v", err)
	}

	// 读取服务端明文返回的 key_exchange_resp 文本帧
	var inHdr [2]byte
	if _, err := io.ReadFull(br, inHdr[:]); err != nil {
		t.Fatalf("读取响应帧头失败: %v", err)
	}
	length := uint64(inHdr[1] & 0x7F)
	switch length {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(br, ext[:]); err != nil {
			t.Fatalf("读取扩展长度失败: %v", err)
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(br, ext[:]); err != nil {
			t.Fatalf("读取 64 位扩展长度失败: %v", err)
		}
		length = binary.BigEndian.Uint64(ext[:])
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(br, payload); err != nil {
		t.Fatalf("读取响应载荷失败: %v", err)
	}
	frame, err := agentws.DecodeFrame(payload)
	if err != nil || frame.Type != agentws.FrameKeyExchangeResp {
		t.Fatalf("期望 key_exchange_resp，实际 frame=%+v err=%v", frame, err)
	}
	var out agentws.KeyExchangeRespPayload
	if err := json.Unmarshal(frame.Payload, &out); err != nil {
		t.Fatalf("解析 key_exchange_resp 载荷失败: %v", err)
	}
	return out
}
