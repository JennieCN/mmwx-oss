package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"mmwx-oss/internal/agentws"
	"mmwx-oss/internal/config"
	"mmwx-oss/internal/storage"
)

func openAgentTestDB(t *testing.T) *sql.DB {
	t.Helper()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "agent-test.db")
	store, err := storage.Open(ctx, config.DatabaseConfig{
		Driver: "sqlite",
		Path:   dbPath,
	})
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if _, err := store.Migrate(ctx); err != nil {
		t.Fatalf("迁移测试数据库失败: %v", err)
	}
	return store.DB
}

func seedRemoteServer(t *testing.T, db *sql.DB, id int64, name, agentToken string) {
	t.Helper()
	_, err := db.Exec(`
		INSERT INTO remote_servers (id, name, token, agent_token, status)
		VALUES (?, ?, ?, ?, 'pending')`,
		id, name, "mmwx_srv_"+name, agentToken,
	)
	if err != nil {
		t.Fatalf("写入测试 remote_servers 失败: %v", err)
	}
}

func TestLoadConfigDefaultsAndValidation(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("生成 Ed25519 密钥对失败: %v", err)
	}
	pubB64 := base64.StdEncoding.EncodeToString(pub)

	t.Run("缺省字段自动填充默认值", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "agent.json")
		raw := `{
			"master_url": "wss://127.0.0.1:12980/api/remote/ws",
			"agent_token": "agt_test_123",
			"master_public_key": "` + pubB64 + `"
		}`
		if err := os.WriteFile(p, []byte(raw), 0o600); err != nil {
			t.Fatalf("写入配置失败: %v", err)
		}
		cfg, err := LoadConfig(p)
		if err != nil {
			t.Fatalf("LoadConfig 失败: %v", err)
		}
		if !cfg.TLSInsecureEnabled() {
			t.Fatalf("期望 tls_insecure 默认为 true")
		}
		if cfg.HeartbeatInterval() != 30*time.Second {
			t.Fatalf("期望默认心跳间隔 30s，实际 %v", cfg.HeartbeatInterval())
		}
		if len(cfg.MasterPubKey) != ed25519.PublicKeySize {
			t.Fatalf("期望解析出 32 字节公钥，实际 %d", len(cfg.MasterPubKey))
		}
	})

	t.Run("显式关闭 tls_insecure 与自定义心跳间隔", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "agent-strict.json")
		raw := `{
			"master_url": "wss://panel.example.com:12980/api/remote/ws",
			"agent_token": "agt_test_456",
			"master_public_key": "` + pubB64 + `",
			"tls_insecure": false,
			"heartbeat_interval_seconds": 15,
			"public_ipv4": "203.0.113.8"
		}`
		if err := os.WriteFile(p, []byte(raw), 0o600); err != nil {
			t.Fatalf("写入配置失败: %v", err)
		}
		cfg, err := LoadConfig(p)
		if err != nil {
			t.Fatalf("LoadConfig 失败: %v", err)
		}
		if cfg.TLSInsecureEnabled() {
			t.Fatalf("期望 tls_insecure 为 false")
		}
		if cfg.HeartbeatInterval() != 15*time.Second {
			t.Fatalf("期望心跳间隔 15s，实际 %v", cfg.HeartbeatInterval())
		}
		if cfg.PublicIPv4 != "203.0.113.8" {
			t.Fatalf("期望 public_ipv4=203.0.113.8，实际 %q", cfg.PublicIPv4)
		}
	})

	t.Run("非法配置校验拒绝", func(t *testing.T) {
		badCases := []struct {
			name string
			body string
		}{
			{"缺少 master_url", `{"agent_token":"agt_1","master_public_key":"` + pubB64 + `"}`},
			{"非法 scheme", `{"master_url":"https://127.0.0.1/api/remote/ws","agent_token":"agt_1","master_public_key":"` + pubB64 + `"}`},
			{"缺少 agent_token", `{"master_url":"wss://127.0.0.1/api/remote/ws","master_public_key":"` + pubB64 + `"}`},
			{"缺少 master_public_key", `{"master_url":"wss://127.0.0.1/api/remote/ws","agent_token":"agt_1"}`},
			{"公钥长度错误", `{"master_url":"wss://127.0.0.1/api/remote/ws","agent_token":"agt_1","master_public_key":"YWJj"}`},
		}
		for _, bc := range badCases {
			t.Run(bc.name, func(t *testing.T) {
				p := filepath.Join(t.TempDir(), "bad.json")
				_ = os.WriteFile(p, []byte(bc.body), 0o600)
				if _, err := LoadConfig(p); err == nil {
					t.Fatalf("期望配置校验失败 (%s)，但返回 nil", bc.name)
				}
			})
		}
	})
}

func TestAgentIntegrationHandshakeAuthHeartbeatAndDisconnect(t *testing.T) {
	db := openAgentTestDB(t)
	seedRemoteServer(t, db, 1, "hk-probe-01", "agt_integration_token_1")

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("生成签名密钥对失败: %v", err)
	}

	wsSrv := agentws.NewServer(db)
	wsSrv.SigningPrivKey = priv
	wsSrv.RequireEncryption = true
	wsSrv.LeaseFeaturesRev = "rev-test"
	defer wsSrv.Close()

	mux := http.NewServeMux()
	mux.Handle(agentws.AgentWSPath, wsSrv)
	ts := httptest.NewTLSServer(mux)
	defer ts.Close()

	wsURL := "wss://" + strings.TrimPrefix(ts.URL, "https://") + agentws.AgentWSPath
	tlsInsecure := true
	cfg := Config{
		MasterURL:                wsURL,
		AgentToken:               "agt_integration_token_1",
		MasterPublicKey:          base64.StdEncoding.EncodeToString(pub),
		MasterPubKey:             pub,
		TLSInsecure:              &tlsInsecure,
		HeartbeatIntervalSeconds: 1,
		PublicIPv4:               "198.51.100.42",
	}

	var hbAckCount atomic.Int32
	var unknownCount atomic.Int32
	ag := NewAgent(cfg)
	ag.heartbeatInterval = 120 * time.Millisecond
	ag.onHeartbeatAck = func(ack agentws.HeartbeatAckPayload) {
		if ack.ServerTime > 0 {
			hbAckCount.Add(1)
		}
	}
	ag.onUnknownFrame = func(frameType string) {
		if frameType == agentws.FrameConfig {
			unknownCount.Add(1)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- ag.Run(ctx)
	}()

	// 等待探针完成握手、验签、鉴权并至少收到两次 heartbeat_ack（首次立即 + 定时一次）
	deadline := time.Now().Add(5 * time.Second)
	for {
		if wsSrv.IsConnected(1) && hbAckCount.Load() >= 2 {
			break
		}
		if time.Now().After(deadline) {
			cancel()
			t.Fatalf("等待探针上线与心跳超时: connected=%v hbAckCount=%d", wsSrv.IsConnected(1), hbAckCount.Load())
		}
		time.Sleep(25 * time.Millisecond)
	}

	// 验证主控侧数据库已记录 connected 与 observed_ip
	var status, observedIP string
	var lastHeartbeat sql.NullString
	if err := db.QueryRow(`SELECT status, COALESCE(observed_ip, ''), last_heartbeat FROM remote_servers WHERE id = 1`).
		Scan(&status, &observedIP, &lastHeartbeat); err != nil {
		cancel()
		t.Fatalf("查询在线状态失败: %v", err)
	}
	if status != "connected" || observedIP != "198.51.100.42" || !lastHeartbeat.Valid {
		cancel()
		t.Fatalf("上线落库字段不符: status=%q observed_ip=%q last_heartbeat=%+v", status, observedIP, lastHeartbeat)
	}

	// 主控主动下发未知业务帧（config），探针应记日志忽略且保持在线
	if err := wsSrv.SendConfig(1, map[string]any{"probe": "ok"}); err != nil {
		cancel()
		t.Fatalf("主控发送 config 帧失败: %v", err)
	}
	deadline = time.Now().Add(2 * time.Second)
	for unknownCount.Load() < 1 {
		if time.Now().After(deadline) {
			cancel()
			t.Fatalf("等待探针处理未知帧超时")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !wsSrv.IsConnected(1) {
		cancel()
		t.Fatalf("收到未知帧后探针不应断开")
	}

	// 模拟 SIGTERM/SIGINT 取消上下文，验证优雅关闭及主控断线落库 offline
	cancel()
	select {
	case runErr := <-done:
		if runErr != nil && !errors.Is(runErr, context.Canceled) {
			t.Fatalf("探针退出返回非预期错误: %v", runErr)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("等待探针优雅关闭超时")
	}

	deadline = time.Now().Add(3 * time.Second)
	var offlineSince sql.NullString
	for {
		if err := db.QueryRow(`SELECT status, offline_since FROM remote_servers WHERE id = 1`).
			Scan(&status, &offlineSince); err != nil {
			t.Fatalf("查询断线落库状态失败: %v", err)
		}
		if status == "offline" && offlineSince.Valid && strings.TrimSpace(offlineSince.String) != "" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("探针优雅关闭后主控未落库 offline: status=%q offline_since=%+v", status, offlineSince)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func TestAgentKeyExchangeSignatureFailClosed(t *testing.T) {
	cases := []struct {
		name           string
		serverPrivKey  ed25519.PrivateKey
		expectErrSubstr string
	}{
		{
			name:           "主控未签名时拒绝连接",
			serverPrivKey:  nil,
			expectErrSubstr: "签名",
		},
		{
			name: "主控使用不匹配私钥签名时拒绝连接",
			serverPrivKey: func() ed25519.PrivateKey {
				_, wrongPriv, _ := ed25519.GenerateKey(rand.Reader)
				return wrongPriv
			}(),
			expectErrSubstr: "验签",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := openAgentTestDB(t)
			seedRemoteServer(t, db, 1, "hk-bad-sig", "agt_bad_sig_tok")

			expectedPub, _, err := ed25519.GenerateKey(rand.Reader)
			if err != nil {
				t.Fatalf("生成预期公钥失败: %v", err)
			}

			wsSrv := agentws.NewServer(db)
			wsSrv.SigningPrivKey = tc.serverPrivKey
			wsSrv.RequireEncryption = true
			defer wsSrv.Close()

			mux := http.NewServeMux()
			mux.Handle(agentws.AgentWSPath, wsSrv)
			ts := httptest.NewServer(mux)
			defer ts.Close()

			wsURL := "ws://" + strings.TrimPrefix(ts.URL, "http://") + agentws.AgentWSPath
			ag := NewAgent(Config{
				MasterURL:       wsURL,
				AgentToken:      "agt_bad_sig_tok",
				MasterPublicKey: base64.StdEncoding.EncodeToString(expectedPub),
				MasterPubKey:    expectedPub,
			})

			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()

			err = ag.RunSession(ctx)
			if err == nil {
				t.Fatalf("期望验签失败返回错误，但 RunSession 成功返回 nil")
			}
			if !strings.Contains(err.Error(), tc.expectErrSubstr) {
				t.Fatalf("错误信息期望包含 %q，实际: %v", tc.expectErrSubstr, err)
			}

			// 确认 fail closed：服务端绝未完成 auth，数据库仍为 pending
			if wsSrv.IsConnected(1) {
				t.Fatalf("验签失败后不应建立已认证会话")
			}
			var status string
			if err := db.QueryRow(`SELECT status FROM remote_servers WHERE id = 1`).Scan(&status); err != nil {
				t.Fatalf("查询数据库状态失败: %v", err)
			}
			if status != "pending" {
				t.Fatalf("验签失败后数据库状态应保持 pending，实际 %q", status)
			}
		})
	}
}

func TestBackoffDurationAndReconnect(t *testing.T) {
	// 验证指数退避上限（1s -> 2s -> 4s -> 8s -> 16s -> 32s -> 60s -> 60s）
	got := []time.Duration{}
	cur := initialBackoff
	for i := 0; i < 8; i++ {
		got = append(got, cur)
		cur = nextBackoff(cur)
	}
	want := []time.Duration{
		1 * time.Second,
		2 * time.Second,
		4 * time.Second,
		8 * time.Second,
		16 * time.Second,
		32 * time.Second,
		60 * time.Second,
		60 * time.Second,
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("退避序列第 %d 项不符: got=%v want=%v", i, got[i], want[i])
		}
	}

	// 验证服务端强制踢断后探针能够自动重连并恢复在线
	db := openAgentTestDB(t)
	seedRemoteServer(t, db, 1, "hk-reconnect", "agt_reconnect_tok")
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)

	var clockOffsetSec atomic.Int64
	wsSrv := agentws.NewServer(db)
	wsSrv.SigningPrivKey = priv
	wsSrv.RequireEncryption = true
	wsSrv.SetClock(func() time.Time {
		return time.Now().Add(time.Duration(clockOffsetSec.Load()) * time.Second)
	})
	defer wsSrv.Close()

	mux := http.NewServeMux()
	mux.Handle(agentws.AgentWSPath, wsSrv)
	ts := httptest.NewServer(mux)
	defer ts.Close()

	var authCount atomic.Int32
	ag := NewAgent(Config{
		MasterURL:       "ws://" + strings.TrimPrefix(ts.URL, "http://") + agentws.AgentWSPath,
		AgentToken:      "agt_reconnect_tok",
		MasterPublicKey: base64.StdEncoding.EncodeToString(pub),
		MasterPubKey:    pub,
	})
	ag.heartbeatInterval = 100 * time.Millisecond
	ag.initialBackoff = 50 * time.Millisecond
	ag.maxBackoff = 200 * time.Millisecond
	ag.onAuthenticated = func() {
		authCount.Add(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- ag.Run(ctx)
	}()

	// 等首次上线
	deadline := time.Now().Add(3 * time.Second)
	for authCount.Load() < 1 {
		if time.Now().After(deadline) {
			t.Fatalf("等待首次上线超时")
		}
		time.Sleep(20 * time.Millisecond)
	}

	// 推进主控时钟触发僵死连接清理，模拟主控侧断连
	clockOffsetSec.Store(360)
	if cleaned := wsSrv.CleanupStaleConnections(); cleaned != 1 {
		t.Fatalf("期望清理 1 条连接，实际 %d", cleaned)
	}

	// 等待探针自动重连成功（authCount >= 2）
	deadline = time.Now().Add(3 * time.Second)
	for authCount.Load() < 2 || !wsSrv.IsConnected(1) {
		if time.Now().After(deadline) {
			t.Fatalf("等待自动重连超时: authCount=%d connected=%v", authCount.Load(), wsSrv.IsConnected(1))
		}
		time.Sleep(25 * time.Millisecond)
	}

	// 校验 auth 载荷版本与能力字段格式符合契约
	sampleAuth := buildAuthPayload(ag.cfg, "198.51.100.1")
	raw, err := json.Marshal(sampleAuth)
	if err != nil {
		t.Fatalf("序列化 AuthPayload 失败: %v", err)
	}
	if !strings.Contains(string(raw), `"agent_version":"mmwx-oss-agent/0.1.0"`) {
		t.Fatalf("AuthPayload 缺少预期版本号: %s", string(raw))
	}

	cancel()
	<-done
}
