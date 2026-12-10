package childmode

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"mmwx-oss/internal/agentws"
	"mmwx-oss/internal/config"
	"mmwx-oss/internal/storage"
)

func openWSTestDB(t *testing.T) *sql.DB {
	t.Helper()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "ws_test.db")
	store, err := storage.Open(ctx, config.DatabaseConfig{
		Driver: "sqlite",
		Path:   dbPath,
	})
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if _, err := store.Migrate(ctx); err != nil {
		t.Fatalf("store.Migrate: %v", err)
	}
	return store.DB
}

func seedWSServerRow(t *testing.T, db *sql.DB, id int64, name, agentToken string) {
	t.Helper()
	_, err := db.Exec(`
		INSERT INTO remote_servers (id, name, token, agent_token, status)
		VALUES (?, ?, ?, ?, 'pending')`,
		id, name, "srv-tok-"+name, agentToken,
	)
	if err != nil {
		t.Fatalf("insert remote_servers: %v", err)
	}
}

func waitForCondition(t *testing.T, timeout time.Duration, desc string, fn func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if fn() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", desc)
}

func TestResolveConfigAgentToken(t *testing.T) {
	t.Setenv("MMWX_MASTER_URL", "http://127.0.0.1:8080")
	t.Setenv("MMWX_MASTER_TOKEN", "master-tok")
	t.Setenv("MMWX_AGENT_TOKEN", "")

	cfg := ResolveConfig(nil)
	if cfg.AgentToken != "master-tok" {
		t.Fatalf("expected fallback AgentToken=master-tok, got %q", cfg.AgentToken)
	}

	t.Setenv("MMWX_AGENT_TOKEN", "agent-tok")
	cfg = ResolveConfig(nil)
	if cfg.AgentToken != "agent-tok" {
		t.Fatalf("expected AgentToken=agent-tok, got %q", cfg.AgentToken)
	}
}

func TestWSClientHandshakeAndAuth(t *testing.T) {
	db := openWSTestDB(t)
	const serverID int64 = 101
	const token = "agent-secret-token-101"
	seedWSServerRow(t, db, serverID, "child-101", token)

	wsSrv := agentws.NewServer(db)
	defer wsSrv.Close()

	var (
		mu         sync.Mutex
		gotPath    string
		gotUA      string
		gotAuthHdr string
	)
	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotPath = r.URL.Path
		gotUA = r.Header.Get("User-Agent")
		gotAuthHdr = r.Header.Get("Authorization")
		mu.Unlock()
		wsSrv.ServeHTTP(w, r)
	}))
	defer httpSrv.Close()

	cfg := Config{
		ListenAddr:     "127.0.0.1:23889",
		MasterURL:      httpSrv.URL,
		AgentToken:     token,
		ConnectionMode: "websocket",
	}
	childSrv := NewServer(cfg)

	connected := make(chan struct{}, 1)
	client := NewWSClient(cfg, childSrv, WithWSBackoff(20*time.Millisecond, 100*time.Millisecond))
	client.onConnected = func() {
		select {
		case connected <- struct{}{}:
		default:
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- client.Run(ctx)
	}()

	select {
	case <-connected:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for WSClient to connect and authenticate")
	}

	mu.Lock()
	if gotPath != agentws.AgentWSPath {
		t.Errorf("expected path %q, got %q", agentws.AgentWSPath, gotPath)
	}
	if gotUA != agentws.RequiredUserAgent {
		t.Errorf("expected User-Agent %q, got %q", agentws.RequiredUserAgent, gotUA)
	}
	if gotAuthHdr != "Bearer "+token {
		t.Errorf("expected Authorization %q, got %q", "Bearer "+token, gotAuthHdr)
	}
	mu.Unlock()

	waitForCondition(t, 2*time.Second, "master IsConnected(serverID)", func() bool {
		return wsSrv.IsConnected(serverID)
	})

	cancel()
	select {
	case err := <-done:
		if err != nil && err != context.Canceled {
			t.Fatalf("unexpected Run error on cancel: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for WSClient.Run to stop")
	}
}

func TestWSClientHeartbeatRoundTrip(t *testing.T) {
	db := openWSTestDB(t)
	const serverID int64 = 102
	const token = "agent-secret-token-102"
	seedWSServerRow(t, db, serverID, "child-102", token)

	wsSrv := agentws.NewServer(db)
	defer wsSrv.Close()

	httpSrv := httptest.NewServer(wsSrv)
	defer httpSrv.Close()

	cfg := Config{
		ListenAddr:     "127.0.0.1:23890",
		MasterURL:      httpSrv.URL,
		AgentToken:     token,
		ConnectionMode: "websocket",
	}
	childSrv := NewServer(cfg)
	client := NewWSClient(
		cfg,
		childSrv,
		WithWSHeartbeatInterval(30*time.Millisecond),
		WithWSBackoff(20*time.Millisecond, 100*time.Millisecond),
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() { _ = client.Run(ctx) }()

	waitForCondition(t, 3*time.Second, "heartbeat_ack received by child", func() bool {
		return client.lastHeartbeatAck.Load() > 0
	})

	var listenPort int
	if err := db.QueryRow(`SELECT listen_port FROM remote_servers WHERE id = ?`, serverID).Scan(&listenPort); err != nil {
		t.Fatalf("query listen_port: %v", err)
	}
	if listenPort != 23890 {
		t.Fatalf("expected listen_port=23890 updated by heartbeat, got %d", listenPort)
	}
}

type hijackCaptureWriter struct {
	http.ResponseWriter
	onHijack func(net.Conn)
}

func (w *hijackCaptureWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hj, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, http.ErrNotSupported
	}
	nc, rw, err := hj.Hijack()
	if err == nil && w.onHijack != nil {
		w.onHijack(nc)
	}
	return nc, rw, err
}

func TestWSClientReconnectBackoff(t *testing.T) {
	db := openWSTestDB(t)
	const serverID int64 = 103
	const token = "agent-secret-token-103"
	seedWSServerRow(t, db, serverID, "child-103", token)

	wsSrv := agentws.NewServer(db)
	defer wsSrv.Close()

	var (
		connAttempts atomic.Int32
		firstConnMu  sync.Mutex
		firstConn    net.Conn
	)
	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempt := connAttempts.Add(1)
		if attempt == 1 {
			w = &hijackCaptureWriter{
				ResponseWriter: w,
				onHijack: func(nc net.Conn) {
					firstConnMu.Lock()
					firstConn = nc
					firstConnMu.Unlock()
				},
			}
		}
		wsSrv.ServeHTTP(w, r)
	}))
	defer httpSrv.Close()

	cfg := Config{
		ListenAddr:     "127.0.0.1:23891",
		MasterURL:      httpSrv.URL,
		AgentToken:     token,
		ConnectionMode: "websocket",
	}
	childSrv := NewServer(cfg)

	var connectedCount atomic.Int32
	client := NewWSClient(
		cfg,
		childSrv,
		WithWSBackoff(25*time.Millisecond, 100*time.Millisecond),
	)
	client.onConnected = func() {
		connectedCount.Add(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- client.Run(ctx)
	}()

	waitForCondition(t, 3*time.Second, "initial connection", func() bool {
		return connectedCount.Load() >= 1 && wsSrv.IsConnected(serverID)
	})

	// Drop the first underlying TCP connection to simulate a network disconnect.
	firstConnMu.Lock()
	if firstConn != nil {
		_ = firstConn.Close()
	}
	firstConnMu.Unlock()

	waitForCondition(t, 3*time.Second, "client reconnect after drop", func() bool {
		return connectedCount.Load() >= 2 && wsSrv.IsConnected(serverID)
	})

	if connAttempts.Load() < 2 {
		t.Fatalf("expected >= 2 connection attempts, got %d", connAttempts.Load())
	}
	if client.reconnectCount.Load() < 1 {
		t.Fatalf("expected reconnectCount >= 1, got %d", client.reconnectCount.Load())
	}

	cancel()
	<-done
}

func TestWSClientRPCCallSystemInfo(t *testing.T) {
	db := openWSTestDB(t)
	const serverID int64 = 104
	const token = "agent-secret-token-104"
	seedWSServerRow(t, db, serverID, "child-104", token)

	wsSrv := agentws.NewServer(db)
	defer wsSrv.Close()

	httpSrv := httptest.NewServer(wsSrv)
	defer httpSrv.Close()

	cfg := Config{
		ListenAddr:     "127.0.0.1:23892",
		MasterURL:      httpSrv.URL,
		AgentToken:     token,
		ConnectionMode: "websocket",
	}
	childSrv := NewServer(cfg)
	client := NewWSClient(
		cfg,
		childSrv,
		WithWSBackoff(20*time.Millisecond, 100*time.Millisecond),
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() { _ = client.Run(ctx) }()

	waitForCondition(t, 3*time.Second, "child WS connected to master", func() bool {
		return wsSrv.IsConnected(serverID)
	})

	reply, err := wsSrv.CallAgent(ctx, serverID, http.MethodGet, "/api/child/system/info", "", nil, 2*time.Second)
	if err != nil {
		t.Fatalf("CallAgent(/api/child/system/info) failed: %v", err)
	}
	if reply.Status != http.StatusOK {
		t.Fatalf("expected status 200, got %d (err=%q)", reply.Status, reply.Error)
	}

	var env struct {
		Code    int            `json:"code"`
		Message string         `json:"message"`
		Data    map[string]any `json:"data"`
	}
	if err := json.Unmarshal(reply.Body, &env); err != nil {
		t.Fatalf("unmarshal rpc_reply body: %v (body=%s)", err, string(reply.Body))
	}
	if env.Code != http.StatusOK || env.Message != "ok" {
		t.Fatalf("unexpected envelope: %+v", env)
	}
	if _, ok := env.Data["hostname"]; !ok {
		t.Fatalf("expected hostname in system_info data, got %v", env.Data)
	}
	if _, ok := env.Data["os"]; !ok {
		t.Fatalf("expected os in system_info data, got %v", env.Data)
	}
	if _, ok := env.Data["boot_time"]; !ok {
		t.Fatalf("expected boot_time in system_info data, got %v", env.Data)
	}

	// Verify wired forward/apply -> forward/rules roundtrip over rpc_call.
	applyBody, _ := json.Marshal(map[string]any{
		"rules": []map[string]any{
			{"id": "r1", "listen": ":10080", "upstream": "127.0.0.1:20080", "protocol": "tcp"},
		},
	})
	fwdReply, fwdErr := wsSrv.CallAgent(ctx, serverID, http.MethodPost, "/api/child/forward/apply", "", applyBody, 2*time.Second)
	if fwdErr != nil || fwdReply.Status != http.StatusOK {
		t.Fatalf("expected 200 for /api/child/forward/apply, got status=%d err=%v body=%s", fwdReply.Status, fwdErr, string(fwdReply.Body))
	}

	rulesReply, rulesErr := wsSrv.CallAgent(ctx, serverID, http.MethodGet, "/api/child/forward/rules", "", nil, 2*time.Second)
	if rulesErr != nil || rulesReply.Status != http.StatusOK {
		t.Fatalf("expected 200 for /api/child/forward/rules, got status=%d err=%v", rulesReply.Status, rulesErr)
	}
	var rulesEnv struct {
		Code int `json:"code"`
		Data struct {
			Rules []ForwardRule `json:"rules"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rulesReply.Body, &rulesEnv); err != nil {
		t.Fatalf("unmarshal forward/rules: %v", err)
	}
	if len(rulesEnv.Data.Rules) != 1 || rulesEnv.Data.Rules[0].ID != "r1" {
		t.Fatalf("unexpected forward rules: %+v", rulesEnv.Data.Rules)
	}

	// Verify wired system/nics, services/status, traffic, speed routes.
	for _, getPath := range []string{
		"/api/child/system/nics",
		"/api/child/services/status",
		"/api/child/traffic",
		"/api/child/speed",
	} {
		r, err := wsSrv.CallAgent(ctx, serverID, http.MethodGet, getPath, "", nil, 2*time.Second)
		if err != nil || r.Status != http.StatusOK {
			t.Fatalf("CallAgent(%s) failed: status=%d err=%v", getPath, r.Status, err)
		}
	}

	// Verify TODO skeleton route returns 501 Not Implemented with error message.
	todoReply, todoErr := wsSrv.CallAgent(ctx, serverID, http.MethodPost, "/api/child/cert/deploy", "", nil, 2*time.Second)
	if todoErr == nil || todoReply.Status != http.StatusNotImplemented {
		t.Fatalf("expected 501 + error for unimplemented /api/child/cert/deploy, got status=%d err=%v", todoReply.Status, todoErr)
	}
}
