package childmode

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"mmwx-oss/internal/config"
)

type recordedCmd struct {
	name string
	args []string
}

type mockRunner struct {
	mu    sync.Mutex
	calls []recordedCmd
	fn    func(name string, args ...string) ([]byte, error)
}

func (m *mockRunner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	m.mu.Lock()
	m.calls = append(m.calls, recordedCmd{name: name, args: append([]string(nil), args...)})
	m.mu.Unlock()
	if m.fn != nil {
		return m.fn(name, args...)
	}
	return []byte("ok"), nil
}

func newTestServer(t *testing.T, token string, runner CommandRunner) (*Server, *bytes.Buffer, string) {
	t.Helper()
	tmpDir := t.TempDir()
	xrayDir := filepath.Join(tmpDir, "xray")
	nginxDir := filepath.Join(tmpDir, "nginx")
	certDir := filepath.Join(tmpDir, "certs")
	for _, d := range []string{xrayDir, nginxDir, certDir} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatalf("mkdir %s: %v", d, err)
		}
	}

	cfg := Config{
		ListenAddr:       "127.0.0.1:0",
		ChildAPIToken:    token,
		XrayConfigPath:   filepath.Join(xrayDir, "config.json"),
		XrayAllowedDirs:  []string{xrayDir},
		NginxConfigPath:  filepath.Join(nginxDir, "nginx.conf"),
		NginxAllowedDirs: []string{nginxDir},
		CertAllowedDirs:  []string{certDir},
	}

	var logBuf bytes.Buffer
	logger := log.New(&logBuf, "[test] ", 0)
	srv := NewServer(cfg, WithRunner(runner), WithLogger(logger))
	return srv, &logBuf, tmpDir
}

func doReq(t *testing.T, h http.Handler, method, path string, body any, headers map[string]string) (*httptest.ResponseRecorder, APIResponse) {
	t.Helper()
	var bodyReader io.Reader
	if body != nil {
		switch v := body.(type) {
		case string:
			bodyReader = strings.NewReader(v)
		default:
			raw, err := json.Marshal(v)
			if err != nil {
				t.Fatalf("marshal body: %v", err)
			}
			bodyReader = bytes.NewReader(raw)
		}
	}
	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	var env APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal response for %s %s (status=%d body=%q): %v", method, path, rec.Code, rec.Body.String(), err)
	}
	return rec, env
}

func TestResolveConfigDefaults(t *testing.T) {
	t.Setenv("MMWX_CHILD_LISTEN_ADDR", "")
	t.Setenv("LISTEN_PORT", "")
	t.Setenv("MMWX_CHILD_API_TOKEN", "tok-123")

	appCfg := &config.Config{
		DataDir:    "./data",
		ListenAddr: config.DefaultListenAddr,
	}
	got := ResolveConfig(appCfg)
	if got.ListenAddr != DefaultChildListenAddr {
		t.Fatalf("expected default child listen addr %q, got %q", DefaultChildListenAddr, got.ListenAddr)
	}
	if got.ChildAPIToken != "tok-123" {
		t.Fatalf("expected token tok-123, got %q", got.ChildAPIToken)
	}

	t.Setenv("LISTEN_PORT", "24999")
	got2 := ResolveConfig(appCfg)
	if got2.ListenAddr != "127.0.0.1:24999" {
		t.Fatalf("expected 127.0.0.1:24999, got %q", got2.ListenAddr)
	}
}

func TestTokenAuth(t *testing.T) {
	srv, logBuf, _ := newTestServer(t, "secret-child-token", &mockRunner{})
	h := srv.Handler()

	// Missing token -> 401
	rec, env := doReq(t, h, http.MethodGet, "/api/child/system/info", nil, nil)
	if rec.Code != http.StatusUnauthorized || env.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got http=%d env=%+v", rec.Code, env)
	}
	if !strings.Contains(logBuf.String(), "status=401") {
		t.Fatalf("expected error log for 401, got %q", logBuf.String())
	}

	// Wrong token -> 401
	rec, _ = doReq(t, h, http.MethodGet, "/api/child/system/info", nil, map[string]string{
		"Authorization": "Bearer wrong-token",
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong token, got %d", rec.Code)
	}

	// Valid Bearer token -> 200
	rec, env = doReq(t, h, http.MethodGet, "/api/child/system/info", nil, map[string]string{
		"Authorization": "Bearer secret-child-token",
	})
	if rec.Code != http.StatusOK || env.Code != http.StatusOK {
		t.Fatalf("expected 200 with Bearer token, got http=%d env=%+v", rec.Code, env)
	}

	// Valid MM-Remote-Token -> 200
	rec, _ = doReq(t, h, http.MethodGet, "/api/child/system/info", nil, map[string]string{
		"MM-Remote-Token": "secret-child-token",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with MM-Remote-Token, got %d", rec.Code)
	}
}

func TestServiceControlMock(t *testing.T) {
	runner := &mockRunner{
		fn: func(name string, args ...string) ([]byte, error) {
			if name == "systemctl" && len(args) == 2 && args[0] == "restart" && args[1] == "nginx" {
				return []byte("Unit nginx.service could not be found."), errors.New("exit status 4")
			}
			return []byte(""), nil
		},
	}
	srv, logBuf, _ := newTestServer(t, "", runner)
	h := srv.Handler()

	// Valid restart xray
	rec, env := doReq(t, h, http.MethodPost, "/api/child/services/control", map[string]string{
		"service": "xray",
		"action":  "restart",
	}, nil)
	if rec.Code != http.StatusOK || env.Code != http.StatusOK {
		t.Fatalf("expected 200, got http=%d env=%+v", rec.Code, env)
	}
	if len(runner.calls) != 1 || runner.calls[0].name != "systemctl" || strings.Join(runner.calls[0].args, " ") != "restart xray" {
		t.Fatalf("unexpected runner calls: %+v", runner.calls)
	}

	// Unit not found -> 404 with clear message
	rec, env = doReq(t, h, http.MethodPost, "/api/child/services/control", map[string]string{
		"service": "nginx",
		"action":  "restart",
	}, nil)
	if rec.Code != http.StatusNotFound || !strings.Contains(env.Message, "systemd unit not found") {
		t.Fatalf("expected 404 unit not found, got http=%d env=%+v", rec.Code, env)
	}
	if !strings.Contains(logBuf.String(), "status=404") {
		t.Fatalf("expected 404 logged, got %q", logBuf.String())
	}

	// Unsupported service -> 400
	rec, _ = doReq(t, h, http.MethodPost, "/api/child/services/control", map[string]string{
		"service": "sshd",
		"action":  "restart",
	}, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unsupported service, got %d", rec.Code)
	}

	// Unsupported action -> 400
	rec, _ = doReq(t, h, http.MethodPost, "/api/child/services/control", map[string]string{
		"service": "xray",
		"action":  "reload",
	}, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unsupported action, got %d", rec.Code)
	}
}

func TestPathValidationAndAtomicWrite(t *testing.T) {
	srv, _, tmpDir := newTestServer(t, "", &mockRunner{})
	h := srv.Handler()

	// Reject /etc/passwd via xray/config/files (path and file fields)
	for _, payload := range []map[string]string{
		{"path": "/etc/passwd", "content": `{"ok":true}`},
		{"file": "/etc/passwd", "content": `{"ok":true}`},
		{"file": "../../etc/passwd", "content": `{"ok":true}`},
		{"path": filepath.Join(tmpDir, "xray", "..", "outside.json"), "content": `{"ok":true}`},
	} {
		rec, env := doReq(t, h, http.MethodPost, "/api/child/xray/config/files", payload, nil)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for %+v, got %d (%+v)", payload, rec.Code, env)
		}
	}

	// Reject /etc/passwd via cert/deploy
	rec, _ := doReq(t, h, http.MethodPost, "/api/child/cert/deploy", map[string]string{
		"domain":    "example.com",
		"cert_pem":  "CERT",
		"key_pem":   "KEY",
		"cert_path": "/etc/passwd",
		"key_path":  filepath.Join(tmpDir, "certs", "priv.key"),
	}, nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cert_path=/etc/passwd, got %d", rec.Code)
	}

	// Reject invalid JSON content
	rec, _ = doReq(t, h, http.MethodPost, "/api/child/xray/config/files", map[string]string{
		"file":    "extra.json",
		"content": `{bad json`,
	}, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid json content, got %d", rec.Code)
	}

	// Valid atomic write
	rec, _ = doReq(t, h, http.MethodPost, "/api/child/xray/config/files", map[string]string{
		"file":    "extra.json",
		"content": `{"log":{"loglevel":"warning"}}`,
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid xray config file, got %d", rec.Code)
	}
	written, err := os.ReadFile(filepath.Join(tmpDir, "xray", "extra.json"))
	if err != nil || string(written) != `{"log":{"loglevel":"warning"}}` {
		t.Fatalf("unexpected written file: err=%v content=%q", err, string(written))
	}
}

func TestNginxRollbackOnInvalidConfig(t *testing.T) {
	failTest := true
	runner := &mockRunner{
		fn: func(name string, args ...string) ([]byte, error) {
			if name == "nginx" && len(args) == 1 && args[0] == "-t" && failTest {
				return []byte("nginx: configuration file test failed"), errors.New("exit status 1")
			}
			return []byte("syntax is ok"), nil
		},
	}
	srv, _, tmpDir := newTestServer(t, "", runner)
	h := srv.Handler()

	confPath := filepath.Join(tmpDir, "nginx", "site.conf")
	if err := os.WriteFile(confPath, []byte("original-valid-config"), 0644); err != nil {
		t.Fatal(err)
	}

	rec, env := doReq(t, h, http.MethodPost, "/api/child/nginx/config/files", map[string]string{
		"path":    confPath,
		"content": "broken-config",
	}, nil)
	if rec.Code != http.StatusBadRequest || !strings.Contains(env.Message, "Invalid nginx config") {
		t.Fatalf("expected 400 Invalid nginx config, got http=%d env=%+v", rec.Code, env)
	}

	// Verify rollback restored original content
	after, err := os.ReadFile(confPath)
	if err != nil || string(after) != "original-valid-config" {
		t.Fatalf("expected rollback to restore original content, got %q (err=%v)", string(after), err)
	}
}

func TestForwardApplyIdempotent(t *testing.T) {
	srv, _, _ := newTestServer(t, "", &mockRunner{})
	h := srv.Handler()

	rules1 := []ForwardRule{
		{ID: "r2", Listen: ":20002", Upstream: "10.0.0.2:443", Protocol: "tcp"},
		{ID: "r1", Listen: ":20001", Upstream: "10.0.0.1:443", Protocol: "tcp"},
	}
	rec, env := doReq(t, h, http.MethodPost, "/api/child/forward/apply", map[string]any{"rules": rules1}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	data := env.Data.(map[string]any)
	if data["applied"] != true || data["unchanged"] != false || data["revision"] != float64(1) {
		t.Fatalf("unexpected first apply result: %+v", data)
	}

	// Re-apply identical rules in reversed order -> idempotent no-op
	rulesReordered := []ForwardRule{rules1[1], rules1[0]}
	rec, env = doReq(t, h, http.MethodPost, "/api/child/forward/apply", map[string]any{"rules": rulesReordered}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on re-apply, got %d", rec.Code)
	}
	data = env.Data.(map[string]any)
	if data["applied"] != false || data["unchanged"] != true || data["revision"] != float64(1) {
		t.Fatalf("expected idempotent unchanged on re-apply, got %+v", data)
	}

	// Apply changed rules -> revision increments
	rulesUpdated := []ForwardRule{
		{ID: "r1", Listen: ":20001", Upstream: "10.0.0.3:443", Protocol: "tcp"},
	}
	rec, env = doReq(t, h, http.MethodPost, "/api/child/forward/apply", map[string]any{"rules": rulesUpdated}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on update, got %d", rec.Code)
	}
	data = env.Data.(map[string]any)
	if data["applied"] != true || data["revision"] != float64(2) {
		t.Fatalf("expected revision 2 on update, got %+v", data)
	}
}

func TestGuardSessionVerifierSkeleton(t *testing.T) {
	pub1, priv1, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pub2, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	payload := []byte(`{"session_id":"sess-1","role":"child"}`)
	msg := append([]byte(GuardIPCSessionDomainPrefix), payload...)
	sig := ed25519.Sign(priv1, msg)

	v := NewGuardVerifier(nil)
	ctx := context.Background()

	if err := v.VerifySessionSignature(ctx, payload, sig, base64.StdEncoding.EncodeToString(pub1)); err != nil {
		t.Fatalf("expected valid signature, got %v", err)
	}
	if err := v.VerifySessionSignature(ctx, []byte(`tampered`), sig, base64.StdEncoding.EncodeToString(pub1)); !errors.Is(err, ErrGuardInvalidSig) {
		t.Fatalf("expected ErrGuardInvalidSig, got %v", err)
	}
	if err := v.VerifySessionSignature(ctx, payload, sig, base64.StdEncoding.EncodeToString(pub2)); !errors.Is(err, ErrGuardIdentityChanged) {
		t.Fatalf("expected ErrGuardIdentityChanged on TOFU mismatch, got %v", err)
	}

	if err := v.VerifyGuardProof(ctx, &GuardProof{}); !errors.Is(err, ErrGuardProofIncomplete) {
		t.Fatalf("expected ErrGuardProofIncomplete, got %v", err)
	}
	if err := v.VerifyGuardProof(ctx, &GuardProof{
		Action:            "child.xray.config",
		ChallengeID:       "ch-1",
		FrontendPublicKey: "pk",
		FrontendSignature: "sig",
	}); err != nil {
		t.Fatalf("expected complete skeleton guard_proof to pass, got %v", err)
	}
}

func TestAllRoutesRegistered(t *testing.T) {
	srv, _, tmpDir := newTestServer(t, "", &mockRunner{})
	h := srv.Handler()

	// Seed config files so GET endpoints return 200
	_ = os.WriteFile(filepath.Join(tmpDir, "xray", "config.json"), []byte(`{"inbounds":[],"outbounds":[],"routing":{}}`), 0644)
	_ = os.WriteFile(filepath.Join(tmpDir, "nginx", "nginx.conf"), []byte(`events {}`), 0644)

	cases := []struct {
		method     string
		path       string
		body       any
		wantStatus int
	}{
		{http.MethodGet, "/api/child/system/info", nil, http.StatusOK},
		{http.MethodGet, "/api/child/system/nics", nil, http.StatusOK},
		{http.MethodGet, "/api/child/services/status", nil, http.StatusOK},
		{http.MethodPost, "/api/child/services/control", map[string]string{"service": "xray", "action": "start"}, http.StatusOK},
		{http.MethodPost, "/api/child/scan", map[string]any{}, http.StatusOK},
		{http.MethodPost, "/api/child/domains/latency", map[string]any{"domains": []string{}}, http.StatusOK},
		{http.MethodGet, "/api/child/traffic", nil, http.StatusOK},
		{http.MethodGet, "/api/child/speed", nil, http.StatusOK},
		{http.MethodPost, "/api/child/traffic-audit", map[string]any{}, http.StatusNotImplemented},
		{http.MethodGet, "/api/child/traffic-audit/active", nil, http.StatusNotImplemented},
		{http.MethodDelete, "/api/child/traffic-audit/123", nil, http.StatusNotImplemented},
		{http.MethodPost, "/api/child/xray/install", map[string]any{}, http.StatusOK},
		{http.MethodPost, "/api/child/xray/remove", map[string]any{}, http.StatusOK},
		{http.MethodGet, "/api/child/xray/config", nil, http.StatusOK},
		{http.MethodPost, "/api/child/xray/config", map[string]string{"config": `{"inbounds":[]}`}, http.StatusOK},
		{http.MethodGet, "/api/child/xray/config/files", nil, http.StatusOK},
		{http.MethodPost, "/api/child/xray/config/files", map[string]string{"file": "a.json", "content": `{}`}, http.StatusOK},
		{http.MethodGet, "/api/child/xray/system-config", nil, http.StatusOK},
		{http.MethodPost, "/api/child/xray/system-config", map[string]any{"stats": map[string]any{}}, http.StatusOK},
		{http.MethodGet, "/api/child/inbounds", nil, http.StatusOK},
		{http.MethodPost, "/api/child/inbounds", map[string]any{"inbounds": []any{}}, http.StatusOK},
		{http.MethodGet, "/api/child/outbounds", nil, http.StatusOK},
		{http.MethodPost, "/api/child/outbounds", map[string]any{"outbounds": []any{}}, http.StatusOK},
		{http.MethodGet, "/api/child/routing", nil, http.StatusOK},
		{http.MethodPost, "/api/child/routing", map[string]any{"routing": map[string]any{}}, http.StatusOK},
		{http.MethodPost, "/api/child/nginx/install", map[string]any{}, http.StatusOK},
		{http.MethodPost, "/api/child/nginx/remove", map[string]any{}, http.StatusOK},
		{http.MethodGet, "/api/child/nginx/config", nil, http.StatusOK},
		{http.MethodPost, "/api/child/nginx/config", map[string]string{"content": "events {}"}, http.StatusOK},
		{http.MethodGet, "/api/child/nginx/config/files", nil, http.StatusOK},
		{http.MethodPost, "/api/child/nginx/config/files", map[string]string{"path": filepath.Join(tmpDir, "nginx", "v.conf"), "content": "server {}"}, http.StatusOK},
		{http.MethodPost, "/api/child/forward/apply", map[string]any{"rules": []ForwardRule{}}, http.StatusOK},
		{http.MethodGet, "/api/child/forward/rules", nil, http.StatusOK},
		{http.MethodPost, "/api/child/cert/deploy", map[string]string{
			"domain":    "example.com",
			"cert_pem":  "CERT",
			"key_pem":   "KEY",
			"cert_path": filepath.Join(tmpDir, "certs", "fullchain.pem"),
			"key_path":  filepath.Join(tmpDir, "certs", "privkey.pem"),
			"reload":    "nginx",
		}, http.StatusOK},
	}

	for _, tc := range cases {
		rec, env := doReq(t, h, tc.method, tc.path, tc.body, nil)
		if rec.Code != tc.wantStatus || env.Code != tc.wantStatus {
			t.Errorf("%s %s: expected status %d, got http=%d env=%+v", tc.method, tc.path, tc.wantStatus, rec.Code, env)
		}
	}
}
