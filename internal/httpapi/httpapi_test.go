package httpapi

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/config"
	"mmwx-oss/internal/ops"
	"mmwx-oss/internal/rpc"
	"mmwx-oss/internal/securechan"
	"mmwx-oss/internal/storage"
	"mmwx-oss/web"
)

type testClient struct {
	srv        *httptest.Server
	httpClient *http.Client
	scMgr      *securechan.Manager
	sessionID  string
	keys       securechan.SessionKeys
	c2sAEAD    cipher.AEAD
	s2cAEAD    cipher.AEAD
	sendSeq    uint64
	recvWindow securechan.Window1024
	token      string
}

func (c *testClient) client() *http.Client {
	if c.httpClient != nil {
		return c.httpClient
	}
	return http.DefaultClient
}

func newTestEnv(t *testing.T) (*Server, *testClient) {
	t.Helper()
	ctx := context.Background()
	store, err := storage.Open(ctx, config.DefaultDatabaseConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	if _, err := store.Migrate(ctx); err != nil {
		t.Fatalf("store.Migrate: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	scMgr, err := securechan.NewManager(nil, nil)
	if err != nil {
		t.Fatalf("securechan.NewManager: %v", err)
	}
	authMgr := auth.NewManager(store.DB)
	reg := rpc.NewRegistry()
	apiSrv := NewServer(store.DB, "sqlite", scMgr, authMgr, reg)

	ts := httptest.NewServer(apiSrv.Handler())
	t.Cleanup(ts.Close)

	cli := &testClient{srv: ts, scMgr: scMgr}
	cli.handshake(t)
	return apiSrv, cli
}

func (c *testClient) handshake(t *testing.T) {
	t.Helper()
	priv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	pubBytes := priv.PublicKey().Bytes()
	reqBody, _ := json.Marshal(securechan.HandshakeRequest{
		ClientPubB64: base64.StdEncoding.EncodeToString(pubBytes),
		Audience:     c.srv.URL,
		Proto:        "v2",
	})
	resp, err := c.client().Post(c.srv.URL+"/api/securechan/handshake?t=123456", "application/json", bytes.NewReader(reqBody))
	if err != nil {
		t.Fatalf("handshake POST: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("handshake status: %d", resp.StatusCode)
	}
	var hr securechan.HandshakeResponse
	if err := json.NewDecoder(resp.Body).Decode(&hr); err != nil {
		t.Fatalf("decode handshake: %v", err)
	}

	serverEphBytes, _ := base64.StdEncoding.DecodeString(hr.ServerPubB64)
	serverEphPub, _ := ecdh.X25519().NewPublicKey(serverEphBytes)
	ssEph, _ := priv.ECDH(serverEphPub)
	ssStatic, _ := priv.ECDH(c.scMgr.StaticPublicKey())
	keys, err := securechan.DeriveSessionKeys(ssEph, ssStatic, pubBytes, serverEphBytes, hr.SessionID)
	if err != nil {
		t.Fatalf("DeriveSessionKeys: %v", err)
	}

	c2sBlk, _ := aes.NewCipher(keys.C2SKey[:])
	c2sAEAD, _ := cipher.NewGCM(c2sBlk)
	s2cBlk, _ := aes.NewCipher(keys.S2CKey[:])
	s2cAEAD, _ := cipher.NewGCM(s2cBlk)

	c.sessionID = hr.SessionID
	c.keys = keys
	c.c2sAEAD = c2sAEAD
	c.s2cAEAD = s2cAEAD
}

func (c *testClient) callRPC(t *testing.T, path, op string, payload any) (int, http.Header, []byte) {
	t.Helper()
	c.sendSeq++
	frame, _ := json.Marshal(map[string]any{
		"op":      op,
		"payload": payload,
	})
	enc := securechan.SealEnvelope(c.c2sAEAD, c.keys.C2SIV, c.sendSeq, frame)

	req, _ := http.NewRequest(http.MethodPost, c.srv.URL+path, strings.NewReader(enc))
	req.Header.Set("X-Secure-Channel", "v1")
	req.Header.Set("X-Session-Id", c.sessionID)
	if c.token != "" {
		req.Header.Set("MM-Authorization", c.token)
	}

	resp, err := c.client().Do(req)
	if err != nil {
		t.Fatalf("callRPC %s: %v", op, err)
	}
	defer func() { _ = resp.Body.Close() }()
	rawBody, _ := io.ReadAll(resp.Body)

	if resp.Header.Get("X-Secure-Channel") == "v1" {
		pt, _, err := securechan.OpenEnvelopeBase64(c.s2cAEAD, c.keys.S2CIV, &c.recvWindow, bytesTrimSpace(rawBody))
		if err != nil {
			t.Fatalf("decrypt response (%d): %v", resp.StatusCode, err)
		}
		return resp.StatusCode, resp.Header, pt
	}
	return resp.StatusCode, resp.Header, rawBody
}

func TestSetupLoginAndGuardsEndToEnd(t *testing.T) {
	_, cli := newTestEnv(t)

	// 1. No securechan headers -> 403 SECURE_CHANNEL_REQUIRED
	resp, err := http.Post(cli.srv.URL+"/api/v3", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatalf("POST /api/v3: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 without securechan headers, got %d", resp.StatusCode)
	}

	// 2. Invalid X-Session-Id -> 412 + X-Secure-Channel-Expired: 1
	badReq, _ := http.NewRequest(http.MethodPost, cli.srv.URL+"/api/v3u", strings.NewReader("abc"))
	badReq.Header.Set("X-Secure-Channel", "v1")
	badReq.Header.Set("X-Session-Id", "deadbeefdeadbeefdeadbeefdeadbeef")
	badResp, err := http.DefaultClient.Do(badReq)
	if err != nil {
		t.Fatalf("bad session request: %v", err)
	}
	_ = badResp.Body.Close()
	if badResp.StatusCode != http.StatusPreconditionFailed || badResp.Header.Get("X-Secure-Channel-Expired") != "1" {
		t.Fatalf("expected 412 + X-Secure-Channel-Expired: 1, got %d (%v)", badResp.StatusCode, badResp.Header)
	}

	// 3. Unknown op -> 404 + X-Client-Stale: 1
	status, hdr, body := cli.callRPC(t, "/api/v3u", "0000000000000000", nil)
	if status != http.StatusNotFound || hdr.Get("X-Client-Stale") != "1" {
		t.Fatalf("expected 404 + X-Client-Stale: 1, got %d (%v) body=%s", status, hdr, body)
	}

	// 4. Query setup status -> needs_setup: true
	status, _, body = cli.callRPC(t, "/api/v3u", OpSetupStatus, nil)
	if status != http.StatusOK {
		t.Fatalf("setup status expected 200, got %d: %s", status, body)
	}
	var setupRes struct {
		NeedsSetup bool `json:"needs_setup"`
	}
	if err := json.Unmarshal(body, &setupRes); err != nil || !setupRes.NeedsSetup {
		t.Fatalf("expected needs_setup=true, got %s", body)
	}

	// 5. Create initial admin -> 201
	status, _, body = cli.callRPC(t, "/api/v3u", OpSetupCreateAdmin, map[string]any{
		"username": "testadmin",
		"password": "AdminPassword123!",
		"nickname": "Test Admin",
		"email":    "testadmin@example.local",
	})
	if status != http.StatusCreated {
		t.Fatalf("create admin expected 201, got %d: %s", status, body)
	}

	// 6. Second create admin attempt must be rejected (403)
	status, _, body = cli.callRPC(t, "/api/v3u", OpSetupCreateAdmin, map[string]any{
		"username": "otheradmin",
		"password": "AdminPassword123!",
	})
	if status != http.StatusForbidden {
		t.Fatalf("second create admin expected 403, got %d: %s", status, body)
	}

	// 7. POST /api/setup/restore-backup after setup -> 403
	rbResp, err := http.Post(cli.srv.URL+"/api/setup/restore-backup", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatalf("restore-backup: %v", err)
	}
	_ = rbResp.Body.Close()
	if rbResp.StatusCode != http.StatusForbidden {
		t.Fatalf("restore-backup after setup expected 403, got %d", rbResp.StatusCode)
	}

	// 8. 5 failed logins -> 401, 6th -> 429
	for i := 1; i <= 5; i++ {
		status, _, _ = cli.callRPC(t, "/api/v3u", OpAuthLogin, map[string]any{
			"username": "testadmin",
			"password": "wrong",
		})
		if status != http.StatusUnauthorized {
			t.Fatalf("login fail %d: expected 401, got %d", i, status)
		}
	}
	status, _, _ = cli.callRPC(t, "/api/v3u", OpAuthLogin, map[string]any{
		"username": "testadmin",
		"password": "AdminPassword123!",
	})
	if status != http.StatusTooManyRequests {
		t.Fatalf("login 6th attempt: expected 429, got %d", status)
	}

	// 9. Fresh server (cleared rate limiter) -> login succeeds, returns 43-char token
	// Simulate process restart by creating a new auth.Manager on same DB? Better: test login on a fresh user/server
}

func TestAuthenticatedReadOpsAndAdminScope(t *testing.T) {
	_, cli := newTestEnv(t)

	// Create admin & login
	status, _, _ := cli.callRPC(t, "/api/v3u", OpSetupCreateAdmin, map[string]any{
		"username": "testadmin",
		"password": "AdminPassword123!",
		"nickname": "Test Admin",
		"email":    "testadmin@example.local",
	})
	if status != http.StatusCreated {
		t.Fatalf("create admin failed: %d", status)
	}

	status, _, body := cli.callRPC(t, "/api/v3u", OpAuthLogin, map[string]any{
		"username": "testadmin",
		"password": "AdminPassword123!",
	})
	if status != http.StatusOK {
		t.Fatalf("login failed: %d (%s)", status, body)
	}
	var loginRes struct {
		Token   string `json:"token"`
		Role    string `json:"role"`
		IsAdmin bool   `json:"is_admin"`
	}
	if err := json.Unmarshal(body, &loginRes); err != nil {
		t.Fatalf("unmarshal login: %v", err)
	}
	if len(loginRes.Token) != 43 || loginRes.Role != "admin" || !loginRes.IsAdmin {
		t.Fatalf("unexpected login response: %+v", loginRes)
	}

	// Accessing /api/v3 without token -> 401
	status, _, _ = cli.callRPC(t, "/api/v3", "0000000000000000", nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("expected 401 on /api/v3 without token, got %d", status)
	}

	// Accessing /api/v3 with Bearer prefix -> 401
	cli.token = "Bearer " + loginRes.Token
	status, _, _ = cli.callRPC(t, "/api/v3", "0000000000000000", nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("expected 401 on /api/v3 with Bearer prefix, got %d", status)
	}

	// Bare MM-Authorization -> authenticated read ops pass
	cli.token = loginRes.Token
	status, _, body = cli.callRPC(t, "/api/v3u", OpUserNodes, nil)
	if status != http.StatusOK || !strings.Contains(string(body), `"nodes":[]`) {
		t.Fatalf("OpUserNodes failed: %d (%s)", status, body)
	}

	status, _, body = cli.callRPC(t, "/api/v3u", OpUserSettings, nil)
	if status != http.StatusOK || !strings.Contains(string(body), `"match_rule":"node_name"`) {
		t.Fatalf("OpUserSettings failed: %d (%s)", status, body)
	}

	// Unknown op on /api/v3 with valid admin token -> 404 + X-Client-Stale: 1
	status, hdr, _ := cli.callRPC(t, "/api/v3", "0000000000000000", nil)
	if status != http.StatusNotFound || hdr.Get("X-Client-Stale") != "1" {
		t.Fatalf("expected 404 + X-Client-Stale: 1 on /api/v3 unknown op, got %d (%v)", status, hdr)
	}
}

func TestTLSSmokeHandshakeAndSetupStatus(t *testing.T) {
	ctx := context.Background()
	store, err := storage.Open(ctx, config.DefaultDatabaseConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	if _, err := store.Migrate(ctx); err != nil {
		t.Fatalf("store.Migrate: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	scMgr, err := securechan.NewManager(nil, nil)
	if err != nil {
		t.Fatalf("securechan.NewManager: %v", err)
	}
	authMgr := auth.NewManager(store.DB)
	reg := rpc.NewRegistry()
	apiSrv := NewServer(store.DB, "sqlite", scMgr, authMgr, reg)

	ts := httptest.NewTLSServer(apiSrv.Handler())
	t.Cleanup(ts.Close)

	// 1. Embedded console index serves over HTTPS.
	indexResp, err := ts.Client().Get(ts.URL + "/")
	if err != nil {
		t.Fatalf("GET / over TLS: %v", err)
	}
	_ = indexResp.Body.Close()
	if indexResp.StatusCode != http.StatusOK {
		t.Fatalf("GET / over TLS expected 200, got %d", indexResp.StatusCode)
	}

	// 2. securechan v2 handshake + encrypted setup status RPC over HTTPS.
	cli := &testClient{srv: ts, httpClient: ts.Client(), scMgr: scMgr}
	cli.handshake(t)

	status, _, body := cli.callRPC(t, "/api/v3u", OpSetupStatus, nil)
	if status != http.StatusOK {
		t.Fatalf("TLS setup status expected 200, got %d: %s", status, body)
	}
	var setupRes struct {
		NeedsSetup bool `json:"needs_setup"`
	}
	if err := json.Unmarshal(body, &setupRes); err != nil || !setupRes.NeedsSetup {
		t.Fatalf("expected needs_setup=true over TLS, got %s", body)
	}
}

func TestWebAssetGzipAndETag304(t *testing.T) {
	apiSrv, _ := newTestEnv(t)
	handler := apiSrv.Handler()

	rawCSS, err := web.FS.ReadFile("assets/css/app.css")
	if err != nil {
		t.Fatalf("read embedded app.css: %v", err)
	}

	// 1. /assets/css/app.css with Accept-Encoding: gzip -> 200 + gzip + ETag + Vary
	reqGz := httptest.NewRequest(http.MethodGet, "/assets/css/app.css", nil)
	reqGz.Header.Set("Accept-Encoding", "gzip, deflate")
	recGz := httptest.NewRecorder()
	handler.ServeHTTP(recGz, reqGz)
	if recGz.Code != http.StatusOK {
		t.Fatalf("expected 200 for gzip app.css, got %d", recGz.Code)
	}
	if recGz.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected Content-Encoding: gzip, got %q", recGz.Header().Get("Content-Encoding"))
	}
	if !strings.Contains(recGz.Header().Get("Vary"), "Accept-Encoding") {
		t.Fatalf("expected Vary: Accept-Encoding, got %q", recGz.Header().Get("Vary"))
	}
	etag := recGz.Header().Get("ETag")
	if etag == "" {
		t.Fatal("expected non-empty ETag header")
	}
	if recGz.Body.Len() >= 5000 || recGz.Body.Len() == 0 {
		t.Fatalf("expected gzipped app.css < 5000B, got %dB", recGz.Body.Len())
	}
	gr, err := gzip.NewReader(bytes.NewReader(recGz.Body.Bytes()))
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	decoded, err := io.ReadAll(gr)
	_ = gr.Close()
	if err != nil {
		t.Fatalf("gunzip app.css: %v", err)
	}
	if !bytes.Equal(decoded, rawCSS) {
		t.Fatalf("gunzipped app.css mismatch: got %dB want %dB", len(decoded), len(rawCSS))
	}

	// 2. Without Accept-Encoding: gzip (and with gzip;q=0) -> plain body + same ETag + Vary
	for _, ae := range []string{"", "gzip;q=0", "identity"} {
		reqPlain := httptest.NewRequest(http.MethodGet, "/assets/css/app.css", nil)
		if ae != "" {
			reqPlain.Header.Set("Accept-Encoding", ae)
		}
		recPlain := httptest.NewRecorder()
		handler.ServeHTTP(recPlain, reqPlain)
		if recPlain.Code != http.StatusOK {
			t.Fatalf("ae=%q expected 200, got %d", ae, recPlain.Code)
		}
		if recPlain.Header().Get("Content-Encoding") != "" {
			t.Fatalf("ae=%q expected no Content-Encoding, got %q", ae, recPlain.Header().Get("Content-Encoding"))
		}
		if recPlain.Header().Get("ETag") != etag {
			t.Fatalf("ae=%q expected stable ETag %q, got %q", ae, etag, recPlain.Header().Get("ETag"))
		}
		if !bytes.Equal(recPlain.Body.Bytes(), rawCSS) {
			t.Fatalf("ae=%q plain body mismatch", ae)
		}
	}

	// 3. If-None-Match -> 304 Not Modified (both exact ETag and strong-quoted form)
	for _, inm := range []string{etag, strings.TrimPrefix(etag, "W/"), "*"} {
		req304 := httptest.NewRequest(http.MethodGet, "/assets/css/app.css", nil)
		req304.Header.Set("Accept-Encoding", "gzip")
		req304.Header.Set("If-None-Match", inm)
		rec304 := httptest.NewRecorder()
		handler.ServeHTTP(rec304, req304)
		if rec304.Code != http.StatusNotModified {
			t.Fatalf("If-None-Match=%q expected 304, got %d", inm, rec304.Code)
		}
		if rec304.Body.Len() != 0 {
			t.Fatalf("If-None-Match=%q expected empty 304 body, got %dB", inm, rec304.Body.Len())
		}
		if rec304.Header().Get("ETag") != etag {
			t.Fatalf("304 expected ETag %q, got %q", etag, rec304.Header().Get("ETag"))
		}
	}

	// 4. GET / (index.html) has ETag + 304, NOT gzipped (outside /assets/ css/js/svg whitelist)
	reqIdx := httptest.NewRequest(http.MethodGet, "/", nil)
	reqIdx.Header.Set("Accept-Encoding", "gzip")
	recIdx := httptest.NewRecorder()
	handler.ServeHTTP(recIdx, reqIdx)
	if recIdx.Code != http.StatusOK || recIdx.Header().Get("Content-Encoding") != "" {
		t.Fatalf("GET / unexpected status=%d ce=%q", recIdx.Code, recIdx.Header().Get("Content-Encoding"))
	}
	idxETag := recIdx.Header().Get("ETag")
	if idxETag == "" {
		t.Fatal("GET / expected ETag")
	}
	reqIdx304 := httptest.NewRequest(http.MethodGet, "/", nil)
	reqIdx304.Header.Set("If-None-Match", idxETag)
	recIdx304 := httptest.NewRecorder()
	handler.ServeHTTP(recIdx304, reqIdx304)
	if recIdx304.Code != http.StatusNotModified {
		t.Fatalf("GET / If-None-Match expected 304, got %d", recIdx304.Code)
	}

	// 5. Helper edge cases: threshold & content-type whitelist
	if isGzippableAsset("assets/css/tiny.css", "text/css; charset=utf-8", gzipMinBytes-1) {
		t.Fatal("below gzipMinBytes must not be gzipped")
	}
	if !isGzippableAsset("assets/img/logo.svg", "image/svg+xml", gzipMinBytes) {
		t.Fatal("svg >= threshold under assets/ must be gzippable")
	}
	if isGzippableAsset("assets/img/pic.png", "image/png", 4096) {
		t.Fatal("png must not be gzipped")
	}
	if isGzippableAsset("index.html", "text/html; charset=utf-8", 4096) {
		t.Fatal("non-/assets/ html must not be gzipped")
	}
}

func TestLoginEnforces2FAChallenge(t *testing.T) {
	apiSrv, cli := newTestEnv(t)

	status, _, _ := cli.callRPC(t, "/api/v3u", OpSetupCreateAdmin, map[string]any{
		"username": "twofaadmin",
		"password": "AdminPassword123!",
	})
	if status != http.StatusCreated {
		t.Fatalf("create admin failed: %d", status)
	}
	if _, err := apiSrv.db.Exec(`UPDATE users SET totp_enabled = 1, totp_secret = 'JBSWY3DPEHPK3PXP' WHERE username = 'twofaadmin'`); err != nil {
		t.Fatalf("enable 2fa: %v", err)
	}

	status, _, body := cli.callRPC(t, "/api/v3u", OpAuthLogin, map[string]any{
		"username": "twofaadmin",
		"password": "AdminPassword123!",
	})
	if status != http.StatusOK {
		t.Fatalf("login expected 200 challenge, got %d (%s)", status, body)
	}
	var resp struct {
		Token          string `json:"token"`
		Requires2FA    bool   `json:"requires_2fa"`
		TwoFactorToken string `json:"two_factor_token"`
		Username       string `json:"username"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("unmarshal 2fa challenge: %v", err)
	}
	if !resp.Requires2FA || resp.TwoFactorToken == "" || resp.Username != "twofaadmin" {
		t.Fatalf("expected requires_2fa + two_factor_token, got %+v", resp)
	}
	if resp.Token != "" {
		t.Fatalf("2fa challenge must NOT issue a live session token, got %q", resp.Token)
	}
	var sessCount int
	if err := apiSrv.db.QueryRow(`SELECT COUNT(*) FROM sessions WHERE username = 'twofaadmin'`).Scan(&sessCount); err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if sessCount != 0 {
		t.Fatalf("expected 0 live sessions before 2fa completion, got %d", sessCount)
	}

	// Misconfigured 2FA (totp_enabled=1, empty totp_secret) must fail closed (403), never bypass 2FA.
	if _, err := apiSrv.db.Exec(`UPDATE users SET totp_secret = '' WHERE username = 'twofaadmin'`); err != nil {
		t.Fatalf("clear totp_secret: %v", err)
	}
	status, _, body = cli.callRPC(t, "/api/v3u", OpAuthLogin, map[string]any{
		"username": "twofaadmin",
		"password": "AdminPassword123!",
	})
	if status != http.StatusForbidden {
		t.Fatalf("misconfigured 2fa expected 403, got %d (%s)", status, body)
	}
	if err := apiSrv.db.QueryRow(`SELECT COUNT(*) FROM sessions WHERE username = 'twofaadmin'`).Scan(&sessCount); err != nil {
		t.Fatalf("count sessions after misconfigured 2fa: %v", err)
	}
	if sessCount != 0 {
		t.Fatalf("expected 0 live sessions after misconfigured 2fa, got %d", sessCount)
	}
}

func computeTestTOTP(secret string) string {
	norm := strings.ToUpper(strings.TrimRight(secret, "="))
	if pad := len(norm) % 8; pad != 0 {
		norm += strings.Repeat("=", 8-pad)
	}
	key, _ := base32.StdEncoding.DecodeString(norm)
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(time.Now().Unix()/30))
	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	bin := (int(sum[off]&0x7f) << 24) |
		(int(sum[off+1]&0xff) << 16) |
		(int(sum[off+2]&0xff) << 8) |
		int(sum[off+3]&0xff)
	return fmt.Sprintf("%06d", bin%1000000)
}

func TestLogin2FAFullRoundTrip(t *testing.T) {
	ctx := context.Background()
	store, err := storage.Open(ctx, config.DefaultDatabaseConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	if _, err := store.Migrate(ctx); err != nil {
		t.Fatalf("store.Migrate: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	scMgr, err := securechan.NewManager(nil, nil)
	if err != nil {
		t.Fatalf("securechan.NewManager: %v", err)
	}
	authMgr := auth.NewManager(store.DB)
	reg := rpc.NewRegistry()
	// Match cmd/mmwx-oss/main.go registration order: ops first, then httpapi.NewServer.
	ops.RegisterAllWithStore(store, reg, ops.Options{
		SubscribesDir: t.TempDir(),
		AuthMgr:       authMgr,
	})
	apiSrv := NewServer(store.DB, "sqlite", scMgr, authMgr, reg)

	ts := httptest.NewServer(apiSrv.Handler())
	t.Cleanup(ts.Close)
	cli := &testClient{srv: ts, scMgr: scMgr}
	cli.handshake(t)

	status, _, _ := cli.callRPC(t, "/api/v3u", OpSetupCreateAdmin, map[string]any{
		"username": "twofaroundtrip",
		"password": "AdminPassword123!",
	})
	if status != http.StatusCreated {
		t.Fatalf("create admin failed: %d", status)
	}
	const secret = "JBSWY3DPEHPK3PXP"
	if _, err := store.DB.Exec(`UPDATE users SET totp_enabled = 1, totp_secret = ? WHERE username = 'twofaroundtrip'`, secret); err != nil {
		t.Fatalf("enable 2fa: %v", err)
	}

	// Step 1: Login returns 2FA challenge with two_factor_token and no session token.
	status, _, body := cli.callRPC(t, "/api/v3u", OpAuthLogin, map[string]any{
		"username": "twofaroundtrip",
		"password": "AdminPassword123!",
	})
	if status != http.StatusOK {
		t.Fatalf("login expected 200, got %d (%s)", status, body)
	}
	var loginResp struct {
		Token          string `json:"token"`
		Requires2FA    bool   `json:"requires_2fa"`
		TwoFactorToken string `json:"two_factor_token"`
	}
	if err := json.Unmarshal(body, &loginResp); err != nil {
		t.Fatalf("unmarshal login: %v", err)
	}
	if !loginResp.Requires2FA || loginResp.TwoFactorToken == "" || loginResp.Token != "" {
		t.Fatalf("unexpected login challenge response: %+v", loginResp)
	}

	// Step 2: Complete 2FA via public TOTP op (e267e7b0d144409f) over /api/v3u.
	status, _, body = cli.callRPC(t, "/api/v3u", "e267e7b0d144409f", map[string]any{
		"two_factor_token": loginResp.TwoFactorToken,
		"code":             computeTestTOTP(secret),
	})
	if status != http.StatusOK {
		t.Fatalf("2fa verify expected 200, got %d (%s)", status, body)
	}
	var verifyResp struct {
		Token   string `json:"token"`
		IsAdmin bool   `json:"is_admin"`
	}
	if err := json.Unmarshal(body, &verifyResp); err != nil {
		t.Fatalf("unmarshal 2fa verify: %v", err)
	}
	if len(verifyResp.Token) < 32 || !verifyResp.IsAdmin {
		t.Fatalf("expected live admin session token from 2fa verify, got %+v", verifyResp)
	}

	// Step 3: Returned token MUST authenticate against the shared httpapi.Server authMgr.
	cli.token = verifyResp.Token
	status, _, body = cli.callRPC(t, "/api/v3u", OpUserNodes, nil)
	if status != http.StatusOK {
		t.Fatalf("authenticated OpUserNodes after 2fa expected 200, got %d (%s)", status, body)
	}

	// Step 4: Replaying the consumed two_factor_token MUST fail with 401.
	cli.token = ""
	status, _, body = cli.callRPC(t, "/api/v3u", "e267e7b0d144409f", map[string]any{
		"two_factor_token": loginResp.TwoFactorToken,
		"code":             computeTestTOTP(secret),
	})
	if status != http.StatusUnauthorized {
		t.Fatalf("replayed two_factor_token expected 401, got %d (%s)", status, body)
	}
}
