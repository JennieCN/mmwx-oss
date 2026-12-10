package agentws

import (
	"bufio"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"mmwx-oss/internal/config"
	"mmwx-oss/internal/securechan"
	"mmwx-oss/internal/storage"
)

// --- Minimal clean-room WS test client ---

type testWSClient struct {
	conn   net.Conn
	br     *bufio.Reader
	c2s    cipher.AEAD
	s2c    cipher.AEAD
	c2sIV  [12]byte
	s2cIV  [12]byte
	txSeq  atomic.Uint64
	enc    bool
}

func dialTestWS(t *testing.T, baseURL, userAgent, xff string) (*testWSClient, *http.Response, error) {
	t.Helper()
	addr := strings.TrimPrefix(baseURL, "http://")
	nc, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, nil, err
	}

	var keyBytes [16]byte
	_, _ = rand.Read(keyBytes[:])
	wsKey := base64.StdEncoding.EncodeToString(keyBytes[:])

	var req strings.Builder
	req.WriteString("GET " + AgentWSPath + " HTTP/1.1\r\n")
	req.WriteString("Host: " + addr + "\r\n")
	req.WriteString("Upgrade: websocket\r\n")
	req.WriteString("Connection: Upgrade\r\n")
	req.WriteString("Sec-WebSocket-Version: 13\r\n")
	req.WriteString("Sec-WebSocket-Key: " + wsKey + "\r\n")
	if userAgent != "" {
		req.WriteString("User-Agent: " + userAgent + "\r\n")
	}
	if xff != "" {
		req.WriteString("X-Forwarded-For: " + xff + "\r\n")
	}
	req.WriteString("\r\n")

	if _, err := io.WriteString(nc, req.String()); err != nil {
		_ = nc.Close()
		return nil, nil, err
	}

	br := bufio.NewReader(nc)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodGet})
	if err != nil {
		_ = nc.Close()
		return nil, nil, err
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		_ = nc.Close()
		return nil, resp, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	return &testWSClient{conn: nc, br: br}, resp, nil
}

func (c *testWSClient) Close() {
	_ = c.conn.Close()
}

func (c *testWSClient) sendFrame(frameType string, payload any) error {
	raw, err := EncodeFrame(frameType, payload)
	if err != nil {
		return err
	}
	if c.enc {
		seq := c.txSeq.Add(1)
		nonce := securechan.BuildNonce(c.c2sIV, seq)
		env := make([]byte, 9, 9+len(raw)+c.c2s.Overhead())
		env[0] = securechan.ProtocolVersion
		binary.BigEndian.PutUint64(env[1:9], seq)
		env = c.c2s.Seal(env, nonce[:], raw, env[:9])
		return c.writeMasked(opBinary, env)
	}
	return c.writeMasked(opText, raw)
}

func (c *testWSClient) writeMasked(opcode byte, payload []byte) error {
	var hdr [10]byte
	hdr[0] = 0x80 | opcode
	n := len(payload)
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
	var mask [4]byte
	_, _ = rand.Read(mask[:])
	masked := make([]byte, n)
	for i := range payload {
		masked[i] = payload[i] ^ mask[i&3]
	}
	if _, err := c.conn.Write(hdr[:hdrLen]); err != nil {
		return err
	}
	if _, err := c.conn.Write(mask[:]); err != nil {
		return err
	}
	if n > 0 {
		if _, err := c.conn.Write(masked); err != nil {
			return err
		}
	}
	return nil
}

func (c *testWSClient) readFrame() (WSFrame, error) {
	_ = c.conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		var hdr [2]byte
		if _, err := io.ReadFull(c.br, hdr[:]); err != nil {
			return WSFrame{}, err
		}
		opcode := hdr[0] & 0x0F
		length := uint64(hdr[1] & 0x7F)
		switch length {
		case 126:
			var ext [2]byte
			if _, err := io.ReadFull(c.br, ext[:]); err != nil {
				return WSFrame{}, err
			}
			length = uint64(binary.BigEndian.Uint16(ext[:]))
		case 127:
			var ext [8]byte
			if _, err := io.ReadFull(c.br, ext[:]); err != nil {
				return WSFrame{}, err
			}
			length = binary.BigEndian.Uint64(ext[:])
		}
		payload := make([]byte, length)
		if _, err := io.ReadFull(c.br, payload); err != nil {
			return WSFrame{}, err
		}
		if opcode == opPing {
			_ = c.writeMasked(opPong, payload)
			continue
		}
		if opcode == opPong || opcode == opClose {
			if opcode == opClose {
				return WSFrame{}, io.EOF
			}
			continue
		}
		if opcode == opBinary && c.enc {
			if len(payload) < securechan.MinEnvelopeBytes {
				return WSFrame{}, fmt.Errorf("short encrypted frame")
			}
			seq := binary.BigEndian.Uint64(payload[1:9])
			nonce := securechan.BuildNonce(c.s2cIV, seq)
			plain, err := c.s2c.Open(nil, nonce[:], payload[9:], payload[:9])
			if err != nil {
				return WSFrame{}, err
			}
			payload = plain
		}
		return DecodeFrame(payload)
	}
}

func (c *testWSClient) enableCipher(agentPriv *ecdh.PrivateKey, masterPubBytes []byte) error {
	peer, err := ecdh.X25519().NewPublicKey(masterPubBytes)
	if err != nil {
		return err
	}
	shared, err := agentPriv.ECDH(peer)
	if err != nil {
		return err
	}
	salt := make([]byte, 64)
	copy(salt[0:32], agentPriv.PublicKey().Bytes())
	copy(salt[32:64], masterPubBytes)
	okm, err := hkdf.Key(sha256.New, shared, salt, "mmx-secure-ws-v1\n", 88)
	if err != nil {
		return err
	}
	b1, _ := aes.NewCipher(okm[0:32])
	c.c2s, _ = cipher.NewGCM(b1)
	b2, _ := aes.NewCipher(okm[32:64])
	c.s2c, _ = cipher.NewGCM(b2)
	copy(c.c2sIV[:], okm[64:76])
	copy(c.s2cIV[:], okm[76:88])
	c.enc = true
	return nil
}

func openMigratedTestDB(t *testing.T) *sql.DB {
	t.Helper()
	ctx := context.Background()
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")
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

func seedTestServer(t *testing.T, db *sql.DB, id int64, name, token, agentToken string) {
	t.Helper()
	_, err := db.Exec(`
		INSERT INTO remote_servers (id, name, token, agent_token, status)
		VALUES (?, ?, ?, ?, 'pending')`,
		id, name, token, agentToken,
	)
	if err != nil {
		t.Fatalf("insert remote_servers: %v", err)
	}
}

// --- Tests ---

func TestFrameRoundtripAll27Types(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	sameHost := true
	up := int64(1234)
	down := int64(5678)
	boot := int64(1700000000)

	cases := []struct {
		frameType string
		payload   any
		target    func() any
	}{
		// 13 Inbound
		{FrameKeyExchange, KeyExchangePayload{AgentEphemeralPub: "abc="}, func() any { return &KeyExchangePayload{} }},
		{FrameAuth, AuthPayload{Token: "tok", Probe: true, PublicIPv4: "1.2.3.4", SameHostAsMaster: &sameHost, Capabilities: AgentCapabilities{RPC: true, Stream: true, LeaseAck: true}}, func() any { return &AuthPayload{} }},
		{FrameTraffic, TrafficPayload{Stats: &TrafficStats{Inbounds: map[string]TrafficCounter{"in1": {Uplink: 10, Downlink: 20}}}, UploadSpeed: &up, DownloadSpeed: &down, AutoLimitEvents: []AutoLimitEvent{{Event: "limit", Email: "a@b.c"}}}, func() any { return &TrafficPayload{} }},
		{FrameHeartbeat, HeartbeatPayload{BootTime: &boot, ListenPort: 443, LocalTime: 1700000100}, func() any { return &HeartbeatPayload{} }},
		{FramePing, nil, nil},
		{FrameSpeed, SpeedPayload{UploadSpeed: 100, DownloadSpeed: 200}, func() any { return &SpeedPayload{} }},
		{FrameCertUpdate, CertUpdatePayload{CertID: 7, Domain: "example.com", Success: true, IssueDate: now}, func() any { return &CertUpdatePayload{} }},
		{FrameRPCReply, RPCReplyPayload{RequestID: "1-2-3", Status: 200, Body: json.RawMessage(`{"ok":true}`)}, func() any { return &RPCReplyPayload{} }},
		{FrameRPCStreamData, RPCStreamDataPayload{RequestID: "1-2-4", Data: "chunk"}, func() any { return &RPCStreamDataPayload{} }},
		{FrameScanResult, ScanResultPayload{XrayRunning: true, XrayVersion: "1.8.24", Inbounds: []map[string]any{{"tag": "vless"}}}, func() any { return &ScanResultPayload{} }},
		{FrameDomainLatencyResult, DomainLatencyResultPayload{RequestID: "1-2-5", Success: true, Results: []DomainLatencyItem{{Domain: "example.com", Success: true, LatencyMs: 12}}}, func() any { return &DomainLatencyResultPayload{} }},
		{FrameAgentLeaseAck, AgentLeaseAckPayload{Success: true, ServerHash: "hash1", LicenseIdentity: "id1", RequestID: "req1"}, func() any { return &AgentLeaseAckPayload{} }},
		{FrameLimiterConfigAck, LimiterConfigAckPayload{Generation: "g1", Checksum: checksumField(), InboundTag: "in1", Applied: true}, func() any { return &LimiterConfigAckPayload{} }},

		// 14 Outbound
		{FrameKeyExchangeResp, KeyExchangeRespPayload{MasterEphemeralPub: "pub=", Signature: "sig="}, func() any { return &KeyExchangeRespPayload{} }},
		{FrameAuthResult, AuthResultPayload{Success: true, Message: "Authenticated"}, func() any { return &AuthResultPayload{} }},
		{FrameHeartbeatAck, HeartbeatAckPayload{ServerTime: 1700000200, LeaseFeaturesRev: "v2"}, func() any { return &HeartbeatAckPayload{} }},
		{FramePong, nil, nil},
		{FrameConfig, map[string]any{"mode": "auto"}, func() any { return &map[string]any{} }},
		{FrameConfigUpdate, map[string]any{"traffic_report_interval_ms": float64(5000)}, func() any { return &map[string]any{} }},
		{FrameLimiterConfig, LimiterConfigPayload{InboundTag: "in1", NodeLimit: 1000, Generation: "g1", Checksum: "c1", ConfigCount: 1}, func() any { return &LimiterConfigPayload{} }},
		{FrameLicenseStatus, LicenseStatusPayload{Valid: true, PlanName: "pro", MaxServers: 10}, func() any { return &LicenseStatusPayload{} }},
		{FrameAgentLease, AgentLeasePayload{Reservation: "res", LicenseServerURL: "https://license.miaomiaowux.com", ReservationExpiresAt: 1733760000, RequestID: "r1"}, func() any { return &AgentLeasePayload{} }},
		{FrameCertRequest, CertRequestPayload{CertID: 9, Domain: "example.com", Email: "a@b.c", Provider: "letsencrypt", ChallengeMode: "standalone"}, func() any { return &CertRequestPayload{} }},
		{FrameCertDeploy, CertDeployPayload{Domain: "example.com", CertPEM: "CERT", KeyPEM: "KEY", CertPath: "/etc/ssl/a.crt", KeyPath: "/etc/ssl/a.key"}, func() any { return &CertDeployPayload{} }},
		{FrameTokenUpdate, TokenUpdatePayload{ServerToken: "new-tok", ExpiresAt: now}, func() any { return &TokenUpdatePayload{} }},
		{FrameDomainLatencyProbe, DomainLatencyProbePayload{RequestID: "p1", Domains: []string{"example.com"}, TimeoutMs: 3000, RealityCheck: true}, func() any { return &DomainLatencyProbePayload{} }},
		{FrameRPCCall, RPCCallPayload{RequestID: "1-2-6", Method: "GET", Path: "/api/child/status", TimeoutMs: 2000}, func() any { return &RPCCallPayload{} }},
	}

	if len(cases) != 27 {
		t.Fatalf("expected 27 frame types, got %d", len(cases))
	}

	for _, tc := range cases {
		t.Run(tc.frameType, func(t *testing.T) {
			raw, err := EncodeFrame(tc.frameType, tc.payload)
			if err != nil {
				t.Fatalf("EncodeFrame(%s): %v", tc.frameType, err)
			}
			frame, err := DecodeFrame(raw)
			if err != nil {
				t.Fatalf("DecodeFrame(%s): %v", tc.frameType, err)
			}
			if frame.Type != tc.frameType {
				t.Fatalf("type mismatch: got %q, want %q", frame.Type, tc.frameType)
			}
			if tc.target != nil {
				dst := tc.target()
				if err := json.Unmarshal(frame.Payload, dst); err != nil {
					t.Fatalf("unmarshal payload for %s: %v", tc.frameType, err)
				}
			}
		})
	}
}

func checksumField() string { return "chk1" }

func TestUserAgentRejectionAndUpgrade(t *testing.T) {
	srv := NewServer(nil)
	defer srv.Close()

	mux := http.NewServeMux()
	mux.Handle(AgentWSPath, srv)
	ts := httptest.NewServer(mux)
	defer ts.Close()

	// Missing UA -> 403
	_, resp, err := dialTestWS(t, ts.URL, "", "")
	if err == nil || resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for missing UA, got resp=%v err=%v", resp, err)
	}

	// Wrong UA -> 403
	_, resp, err = dialTestWS(t, ts.URL, "curl/8.0", "")
	if err == nil || resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for wrong UA, got resp=%v err=%v", resp, err)
	}

	// Valid UA -> 101 Switching Protocols
	c, resp, err := dialTestWS(t, ts.URL, RequiredUserAgent, "")
	if err != nil {
		t.Fatalf("expected successful upgrade with %s, got resp=%v err=%v", RequiredUserAgent, resp, err)
	}
	c.Close()
}

func TestAuthTokenPassFailAndRedacted(t *testing.T) {
	db := openMigratedTestDB(t)
	seedTestServer(t, db, 1, "hk-node", "tok-1", "real-agent-token-1")
	seedTestServer(t, db, 2, "us-node", "tok-2", "__redacted_agent_token_2__")

	srv := NewServer(db)
	srv.SetAuthRateLimit(60*time.Second, 100) // don't trigger 429 during subtests
	defer srv.Close()

	ts := httptest.NewServer(srv)
	defer ts.Close()

	// 1. Empty token -> fail
	c1, _, err := dialTestWS(t, ts.URL, RequiredUserAgent, "10.0.0.1")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	if err := c1.sendFrame(FrameAuth, AuthPayload{Token: ""}); err != nil {
		t.Fatalf("sendFrame: %v", err)
	}
	res, err := c1.readFrame()
	if err != nil {
		t.Fatalf("readFrame: %v", err)
	}
	var authRes AuthResultPayload
	_ = json.Unmarshal(res.Payload, &authRes)
	if authRes.Success || authRes.Message != ErrInvalidToken.Error() {
		t.Fatalf("expected Invalid token, got %+v", authRes)
	}
	c1.Close()

	// 2. Redacted placeholder token -> explicit error
	c2, _, err := dialTestWS(t, ts.URL, RequiredUserAgent, "10.0.0.2")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	_ = c2.sendFrame(FrameAuth, AuthPayload{Token: "__redacted_agent_token_2__"})
	res, err = c2.readFrame()
	if err != nil {
		t.Fatalf("readFrame: %v", err)
	}
	_ = json.Unmarshal(res.Payload, &authRes)
	if authRes.Success || authRes.Message != ErrRedactedToken.Error() {
		t.Fatalf("expected redacted token error, got %+v", authRes)
	}
	c2.Close()

	// 3. Valid token -> success
	c3, _, err := dialTestWS(t, ts.URL, RequiredUserAgent, "10.0.0.3")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer c3.Close()
	_ = c3.sendFrame(FrameAuth, AuthPayload{
		Token:        "real-agent-token-1",
		PublicIPv4:   "203.0.113.10",
		Capabilities: AgentCapabilities{RPC: true, Stream: true, LeaseAck: true},
	})
	res, err = c3.readFrame()
	if err != nil {
		t.Fatalf("readFrame: %v", err)
	}
	_ = json.Unmarshal(res.Payload, &authRes)
	if !authRes.Success || authRes.Message != "Authenticated" {
		t.Fatalf("expected Authenticated, got %+v", authRes)
	}
	if !srv.IsConnected(1) {
		t.Fatalf("expected server 1 to be connected")
	}

	var status, observedIP string
	if err := db.QueryRow(`SELECT status, observed_ip FROM remote_servers WHERE id = 1`).Scan(&status, &observedIP); err != nil {
		t.Fatalf("query remote_servers: %v", err)
	}
	if status != "connected" || observedIP != "203.0.113.10" {
		t.Fatalf("unexpected db state: status=%q observed_ip=%q", status, observedIP)
	}

	// 4. Token conflict from a different IP -> rejected
	c4, _, err := dialTestWS(t, ts.URL, RequiredUserAgent, "10.0.0.4")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer c4.Close()
	_ = c4.sendFrame(FrameAuth, AuthPayload{Token: "real-agent-token-1"})
	res, err = c4.readFrame()
	if err != nil {
		t.Fatalf("readFrame: %v", err)
	}
	_ = json.Unmarshal(res.Payload, &authRes)
	if authRes.Success || authRes.Message != ErrTokenConflict.Error() {
		t.Fatalf("expected token conflict, got %+v", authRes)
	}
}

func TestAuthRateLimit60sSuppression(t *testing.T) {
	srv := NewServer(nil)
	var nowMu sync.Mutex
	now := time.Date(2026, 12, 9, 23, 0, 0, 0, time.UTC)
	srv.SetClock(func() time.Time {
		nowMu.Lock()
		defer nowMu.Unlock()
		return now
	})
	srv.SetAuthRateLimit(60*time.Second, 3)

	ts := httptest.NewServer(srv)
	defer srv.Close()
	defer ts.Close()

	// 3 bad UA attempts from 198.51.100.7 -> 403 each
	for i := 0; i < 3; i++ {
		_, resp, _ := dialTestWS(t, ts.URL, "bad-ua", "198.51.100.7")
		if resp == nil || resp.StatusCode != http.StatusForbidden {
			t.Fatalf("attempt %d: expected 403, got %v", i+1, resp)
		}
	}

	// 4th attempt within 60s -> 429 Too Many Requests (even with valid UA!)
	_, resp, _ := dialTestWS(t, ts.URL, RequiredUserAgent, "198.51.100.7")
	if resp == nil || resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 suppressed, got %v", resp)
	}

	// Advance clock past 60s -> suppression expires
	nowMu.Lock()
	now = now.Add(61 * time.Second)
	nowMu.Unlock()
	c, resp, err := dialTestWS(t, ts.URL, RequiredUserAgent, "198.51.100.7")
	if err != nil {
		t.Fatalf("expected upgrade after 60s window expiry, got resp=%v err=%v", resp, err)
	}
	_ = c.sendFrame(FramePing, nil)
	if f, err := c.readFrame(); err != nil || f.Type != FramePong {
		t.Fatalf("expected pong, got %+v err=%v", f, err)
	}
	c.Close()
}

func TestAgentLeaseAck3RetryStateMachine(t *testing.T) {
	db := openMigratedTestDB(t)
	seedTestServer(t, db, 1, "hk-node", "tok-1", "lease-tok-1")

	srv := NewServer(db)
	defer srv.Close()
	ts := httptest.NewServer(srv)
	defer ts.Close()

	c, _, err := dialTestWS(t, ts.URL, RequiredUserAgent, "10.1.0.1")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer c.Close()

	_ = c.sendFrame(FrameAuth, AuthPayload{Token: "lease-tok-1", Capabilities: AgentCapabilities{LeaseAck: true}})
	if _, err := c.readFrame(); err != nil {
		t.Fatalf("read auth_result: %v", err)
	}

	// Subtest A: stale ACK ignored, then valid ACK succeeds
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.SendAgentLease(context.Background(), 1, AgentLeasePayload{
			Reservation:          "res-1",
			LicenseServerURL:     "https://license.miaomiaowux.com",
			ReservationExpiresAt: 1733760000,
			LicenseIdentity:      "ident-1",
		}, LeaseOptions{ExpectedServerHash: "hash-1", RequireIdentity: true})
	}()

	f, err := c.readFrame()
	if err != nil || f.Type != FrameAgentLease {
		t.Fatalf("expected agent_lease frame, got %+v err=%v", f, err)
	}
	var lease AgentLeasePayload
	_ = json.Unmarshal(f.Payload, &lease)

	// Send stale request_id -> should be ignored
	_ = c.sendFrame(FrameAgentLeaseAck, AgentLeaseAckPayload{
		Success:         true,
		RequestID:       "wrong-req-id",
		LicenseIdentity: "ident-1",
		ServerHash:      "hash-1",
	})
	// Send matching ACK -> should succeed
	_ = c.sendFrame(FrameAgentLeaseAck, AgentLeaseAckPayload{
		Success:         true,
		RequestID:       lease.RequestID,
		LicenseIdentity: "ident-1",
		ServerHash:      "hash-1",
	})
	if err := <-errCh; err != nil {
		t.Fatalf("expected SendAgentLease to succeed, got %v", err)
	}
	snap, _ := srv.GetLeaseSnapshot(1)
	if !snap.Activated || snap.Pending {
		t.Fatalf("expected activated=true pending=false, got %+v", snap)
	}

	// Subtest B: 3-attempt retryable failure
	go func() {
		errCh <- srv.SendAgentLease(context.Background(), 1, AgentLeasePayload{
			Reservation:          "res-2",
			LicenseServerURL:     "https://license.miaomiaowux.com",
			ReservationExpiresAt: 1733760000,
		})
	}()

	for attempt := 1; attempt <= 3; attempt++ {
		f, err = c.readFrame()
		if err != nil || f.Type != FrameAgentLease {
			t.Fatalf("attempt %d: expected agent_lease, got %+v err=%v", attempt, f, err)
		}
		_ = json.Unmarshal(f.Payload, &lease)
		_ = c.sendFrame(FrameAgentLeaseAck, AgentLeaseAckPayload{
			Success:   false,
			Code:      "stale_lease",
			RequestID: lease.RequestID,
		})
	}
	err = <-errCh
	if err == nil || !strings.Contains(err.Error(), "lease ACK failed after 3 attempts") {
		t.Fatalf("expected 3-attempt failure error, got %v", err)
	}

	// Subtest C: non-retryable permanent rejection (no retry)
	go func() {
		errCh <- srv.SendAgentLease(context.Background(), 1, AgentLeasePayload{
			Reservation:          "res-3",
			LicenseServerURL:     "https://license.miaomiaowux.com",
			ReservationExpiresAt: 1733760000,
		})
	}()
	f, err = c.readFrame()
	if err != nil || f.Type != FrameAgentLease {
		t.Fatalf("expected agent_lease, got %+v err=%v", f, err)
	}
	_ = json.Unmarshal(f.Payload, &lease)
	_ = c.sendFrame(FrameAgentLeaseAck, AgentLeaseAckPayload{
		Success:        false,
		Code:           "permanently_rejected",
		Error:          "license revoked",
		UpstreamStatus: 403,
		RequestID:      lease.RequestID,
	})
	err = <-errCh
	if err == nil || !strings.Contains(err.Error(), "permanently rejected") {
		t.Fatalf("expected permanent rejection error, got %v", err)
	}
	snap, _ = srv.GetLeaseSnapshot(1)
	if !snap.PermanentlyRejected {
		t.Fatalf("expected PermanentlyRejected=true, got %+v", snap)
	}
}

func TestTrafficFrameUpsertNodeTrafficBatch(t *testing.T) {
	db := openMigratedTestDB(t)
	seedTestServer(t, db, 1, "hk-node", "tok-1", "traffic-tok-1")

	srv := NewServer(db)
	defer srv.Close()
	ts := httptest.NewServer(srv)
	defer ts.Close()

	c, _, err := dialTestWS(t, ts.URL, RequiredUserAgent, "10.2.0.1")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer c.Close()

	_ = c.sendFrame(FrameAuth, AuthPayload{Token: "traffic-tok-1"})
	if _, err := c.readFrame(); err != nil {
		t.Fatalf("read auth_result: %v", err)
	}

	// 1st traffic sample: inbound 1000/2000, outbound 500/800
	_ = c.sendFrame(FrameTraffic, TrafficPayload{
		Stats: &TrafficStats{
			Inbounds:  map[string]TrafficCounter{"vless-443": {Uplink: 1000, Downlink: 2000}},
			Outbounds: map[string]TrafficCounter{"direct": {Uplink: 500, Downlink: 800}},
		},
	})
	// Sync via ping/pong so we know traffic frame was processed sequentially in readLoop
	_ = c.sendFrame(FramePing, nil)
	if f, err := c.readFrame(); err != nil || f.Type != FramePong {
		t.Fatalf("expected pong, got %+v err=%v", f, err)
	}

	var up, down, lastUp, lastDown int64
	if err := db.QueryRow(`SELECT uplink, downlink, last_uplink, last_downlink FROM node_traffic WHERE server_id = 1 AND tag = 'vless-443' AND type = 'inbound'`).Scan(&up, &down, &lastUp, &lastDown); err != nil {
		t.Fatalf("query node_traffic: %v", err)
	}
	if up != 1000 || down != 2000 || lastUp != 1000 || lastDown != 2000 {
		t.Fatalf("unexpected 1st traffic row: up=%d down=%d lastUp=%d lastDown=%d", up, down, lastUp, lastDown)
	}

	// 2nd traffic sample: counter reset (new < last -> 300 < 1000, 400 < 2000) -> delta clamped to 0
	_ = c.sendFrame(FrameTraffic, TrafficPayload{
		Stats: &TrafficStats{
			Inbounds: map[string]TrafficCounter{"vless-443": {Uplink: 300, Downlink: 400}},
		},
	})
	_ = c.sendFrame(FramePing, nil)
	if f, err := c.readFrame(); err != nil || f.Type != FramePong {
		t.Fatalf("expected pong, got %+v err=%v", f, err)
	}

	if err := db.QueryRow(`SELECT uplink, downlink, last_uplink, last_downlink FROM node_traffic WHERE server_id = 1 AND tag = 'vless-443' AND type = 'inbound'`).Scan(&up, &down, &lastUp, &lastDown); err != nil {
		t.Fatalf("query node_traffic after reset: %v", err)
	}
	if up != 1000 || down != 2000 || lastUp != 300 || lastDown != 400 {
		t.Fatalf("expected clamped delta (1000/2000) with updated last (300/400), got up=%d down=%d lastUp=%d lastDown=%d", up, down, lastUp, lastDown)
	}
}

func TestKeyExchangeAndCoreFramesAndRPC(t *testing.T) {
	db := openMigratedTestDB(t)
	seedTestServer(t, db, 1, "hk-node", "tok-1", "enc-tok-1")

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("ed25519: %v", err)
	}

	srv := NewServer(db)
	srv.SigningPrivKey = priv
	srv.RequireEncryption = true
	srv.LeaseFeaturesRev = "rev-20261209"
	defer srv.Close()

	ts := httptest.NewServer(srv)
	defer ts.Close()

	c, _, err := dialTestWS(t, ts.URL, RequiredUserAgent, "10.3.0.1")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer c.Close()

	// 1. Key exchange
	agentPriv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("x25519: %v", err)
	}
	_ = c.sendFrame(FrameKeyExchange, KeyExchangePayload{
		AgentEphemeralPub: base64.StdEncoding.EncodeToString(agentPriv.PublicKey().Bytes()),
	})
	f, err := c.readFrame()
	if err != nil || f.Type != FrameKeyExchangeResp {
		t.Fatalf("expected key_exchange_resp, got %+v err=%v", f, err)
	}
	var kxResp KeyExchangeRespPayload
	_ = json.Unmarshal(f.Payload, &kxResp)
	masterPubBytes, err := base64.StdEncoding.DecodeString(kxResp.MasterEphemeralPub)
	if err != nil || len(masterPubBytes) != 32 {
		t.Fatalf("invalid master_ephemeral_pub")
	}
	sigBytes, _ := base64.StdEncoding.DecodeString(kxResp.Signature)
	if !ed25519.Verify(pub, masterPubBytes, sigBytes) {
		t.Fatalf("invalid key_exchange_resp signature")
	}
	if err := c.enableCipher(agentPriv, masterPubBytes); err != nil {
		t.Fatalf("enableCipher: %v", err)
	}

	// 2. Encrypted auth
	_ = c.sendFrame(FrameAuth, AuthPayload{
		Token:        "enc-tok-1",
		Capabilities: AgentCapabilities{RPC: true, Stream: true},
	})
	f, err = c.readFrame()
	if err != nil || f.Type != FrameAuthResult {
		t.Fatalf("expected encrypted auth_result, got %+v err=%v", f, err)
	}

	// 3. Encrypted heartbeat -> heartbeat_ack
	_ = c.sendFrame(FrameHeartbeat, HeartbeatPayload{ListenPort: 8443})
	f, err = c.readFrame()
	if err != nil || f.Type != FrameHeartbeatAck {
		t.Fatalf("expected heartbeat_ack, got %+v err=%v", f, err)
	}
	var hbAck HeartbeatAckPayload
	_ = json.Unmarshal(f.Payload, &hbAck)
	if hbAck.LeaseFeaturesRev != "rev-20261209" || hbAck.ServerTime == 0 {
		t.Fatalf("unexpected heartbeat_ack: %+v", hbAck)
	}

	// 4. Synchronous CallAgent (rpc_call -> rpc_reply)
	rpcErrCh := make(chan error, 1)
	go func() {
		reply, err := srv.CallAgent(context.Background(), 1, "GET", "/api/child/status", "", nil, 100*time.Millisecond)
		if err != nil {
			rpcErrCh <- err
			return
		}
		if reply.Status != 200 || string(reply.Body) != `{"ok":true}` {
			rpcErrCh <- fmt.Errorf("unexpected reply: %+v", reply)
			return
		}
		rpcErrCh <- nil
	}()

	f, err = c.readFrame()
	if err != nil || f.Type != FrameRPCCall {
		t.Fatalf("expected rpc_call, got %+v err=%v", f, err)
	}
	var rpcCall RPCCallPayload
	_ = json.Unmarshal(f.Payload, &rpcCall)
	if rpcCall.TimeoutMs != MinRPCTimeoutMs {
		t.Fatalf("expected timeout_ms floored to %d, got %d", MinRPCTimeoutMs, rpcCall.TimeoutMs)
	}
	_ = c.sendFrame(FrameRPCReply, RPCReplyPayload{
		RequestID: rpcCall.RequestID,
		Status:    200,
		Body:      json.RawMessage(`{"ok":true}`),
	})
	if err := <-rpcErrCh; err != nil {
		t.Fatalf("CallAgent: %v", err)
	}
}

// TestDisconnectPersistsOfflineAndReconnect 验证已认证断线落库 offline、未认证断线不写库以及同 token 重连恢复 connected。
func TestDisconnectPersistsOfflineAndReconnect(t *testing.T) {
	db := openMigratedTestDB(t)
	seedTestServer(t, db, 1, "hk-disconnect-node", "tok-disc-1", "agt-disc-token-1")
	seedTestServer(t, db, 2, "jp-idle-node", "tok-disc-2", "agt-disc-token-2")

	srv := NewServer(db)
	defer srv.Close()
	ts := httptest.NewServer(srv)
	defer ts.Close()

	// 场景 1：未认证连接关闭，数据库不得写入 offline（保持 pending 且 offline_since 为空）
	anonConn, _, err := dialTestWS(t, ts.URL, RequiredUserAgent, "10.9.0.1")
	if err != nil {
		t.Fatalf("匿名连接握手失败: %v", err)
	}
	anonConn.Close()
	// 短暂等待异步读循环退出
	time.Sleep(100 * time.Millisecond)

	var s2Status string
	var s2OfflineSince sql.NullString
	if err := db.QueryRow(`SELECT status, offline_since FROM remote_servers WHERE id = 2`).Scan(&s2Status, &s2OfflineSince); err != nil {
		t.Fatalf("查询未认证场景服务器行失败: %v", err)
	}
	if s2Status != "pending" || s2OfflineSince.Valid {
		t.Fatalf("未认证连接关闭不应改写数据库，got status=%q offline_since=%+v", s2Status, s2OfflineSince)
	}

	// 场景 2：已认证连接建立 -> DB status='connected' -> 关闭连接 -> 轮询断言 DB status='offline' 且 offline_since 非空
	c1, _, err := dialTestWS(t, ts.URL, RequiredUserAgent, "10.9.0.2")
	if err != nil {
		t.Fatalf("首次连接握手失败: %v", err)
	}
	if err := c1.sendFrame(FrameAuth, AuthPayload{Token: "agt-disc-token-1"}); err != nil {
		t.Fatalf("发送 auth 帧失败: %v", err)
	}
	authFrame, err := c1.readFrame()
	if err != nil || authFrame.Type != FrameAuthResult {
		t.Fatalf("读取 auth_result 失败: frame=%+v err=%v", authFrame, err)
	}
	var authRes AuthResultPayload
	if err := json.Unmarshal(authFrame.Payload, &authRes); err != nil || !authRes.Success {
		t.Fatalf("期望鉴权成功，got=%+v err=%v", authRes, err)
	}

	var status string
	var offlineSince sql.NullString
	if err := db.QueryRow(`SELECT status, offline_since FROM remote_servers WHERE id = 1`).Scan(&status, &offlineSince); err != nil {
		t.Fatalf("查询上线状态失败: %v", err)
	}
	if status != "connected" {
		t.Fatalf("鉴权成功后期望 status='connected'，实际 %q", status)
	}

	// 关闭已认证连接，异步读循环触发 unregisterConn 落库 offline
	c1.Close()

	deadline := time.Now().Add(2 * time.Second)
	for {
		if err := db.QueryRow(`SELECT status, offline_since FROM remote_servers WHERE id = 1`).Scan(&status, &offlineSince); err != nil {
			t.Fatalf("轮询查询断线状态失败: %v", err)
		}
		if status == "offline" && offlineSince.Valid && strings.TrimSpace(offlineSince.String) != "" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("等待 2s 后仍未落库 offline: status=%q offline_since=%+v", status, offlineSince)
		}
		time.Sleep(25 * time.Millisecond)
	}
	if srv.IsConnected(1) {
		t.Fatalf("断线后内存中不应再认为 server 1 在线")
	}

	// 场景 3：断线落 offline 后同 token 重连，status 恢复为 'connected'
	c2, _, err := dialTestWS(t, ts.URL, RequiredUserAgent, "10.9.0.2")
	if err != nil {
		t.Fatalf("重连握手失败: %v", err)
	}
	defer c2.Close()
	if err := c2.sendFrame(FrameAuth, AuthPayload{Token: "agt-disc-token-1"}); err != nil {
		t.Fatalf("重连发送 auth 帧失败: %v", err)
	}
	authFrame, err = c2.readFrame()
	if err != nil || authFrame.Type != FrameAuthResult {
		t.Fatalf("重连读取 auth_result 失败: frame=%+v err=%v", authFrame, err)
	}
	authRes = AuthResultPayload{}
	if err := json.Unmarshal(authFrame.Payload, &authRes); err != nil || !authRes.Success {
		t.Fatalf("重连期望鉴权成功，got=%+v err=%v", authRes, err)
	}

	if err := db.QueryRow(`SELECT status FROM remote_servers WHERE id = 1`).Scan(&status); err != nil {
		t.Fatalf("查询重连状态失败: %v", err)
	}
	if status != "connected" {
		t.Fatalf("重连后期望 status='connected'，实际 %q", status)
	}
	if !srv.IsConnected(1) {
		t.Fatalf("重连后期望 server 1 在线")
	}
}
