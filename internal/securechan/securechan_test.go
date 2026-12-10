package securechan

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"testing"
	"time"
)

func TestHandshakeDeriveAndRoundTrip(t *testing.T) {
	mgr, err := NewManager(nil, nil)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	clientPriv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("client GenerateKey: %v", err)
	}
	clientPubBytes := clientPriv.PublicKey().Bytes()
	clientPubB64 := base64.StdEncoding.EncodeToString(clientPubBytes)

	resp, err := mgr.Handshake(HandshakeRequest{
		ClientPubB64: clientPubB64,
		Audience:     "http://127.0.0.1:12889",
		Proto:        "v2",
	})
	if err != nil {
		t.Fatalf("Handshake: %v", err)
	}
	if resp.Proto != "v2" || len(resp.SessionID) != 32 || resp.BackendProof != nil {
		t.Fatalf("unexpected handshake response: %+v", resp)
	}

	// Verify runtime_proof signature
	proofSig, err := base64.StdEncoding.DecodeString(resp.RuntimeProof)
	if err != nil || len(proofSig) != 64 {
		t.Fatalf("invalid runtime_proof: %v", err)
	}
	proofMsg := "mmwx-runtime-proof-v1\n" + resp.SessionID + "\n" + clientPubB64 + "\n" + resp.ServerPubB64 + "\nhttp://127.0.0.1:12889"
	if !ed25519.Verify(mgr.RuntimePublicKey(), []byte(proofMsg), proofSig) {
		t.Fatal("runtime_proof signature verification failed")
	}

	// Client-side key derivation
	serverEphPubBytes, err := base64.StdEncoding.DecodeString(resp.ServerPubB64)
	if err != nil {
		t.Fatalf("decode server_pub_b64: %v", err)
	}
	serverEphPub, err := ecdh.X25519().NewPublicKey(serverEphPubBytes)
	if err != nil {
		t.Fatalf("NewPublicKey serverEph: %v", err)
	}
	ssEph, err := clientPriv.ECDH(serverEphPub)
	if err != nil {
		t.Fatalf("client ECDH eph: %v", err)
	}
	ssStatic, err := clientPriv.ECDH(mgr.StaticPublicKey())
	if err != nil {
		t.Fatalf("client ECDH static: %v", err)
	}

	clientKeys, err := DeriveSessionKeys(ssEph, ssStatic, clientPubBytes, serverEphPubBytes, resp.SessionID)
	if err != nil {
		t.Fatalf("client DeriveSessionKeys: %v", err)
	}

	sess, ok := mgr.GetSession(resp.SessionID)
	if !ok {
		t.Fatal("expected session in manager")
	}
	if clientKeys.C2SKey != sess.keys.C2SKey || clientKeys.S2CKey != sess.keys.S2CKey ||
		clientKeys.C2SIV != sess.keys.C2SIV || clientKeys.S2CIV != sess.keys.S2CIV {
		t.Fatal("client and server derived keys mismatch")
	}

	// C2S encrypt -> server decrypt
	c2sBlk, _ := aes.NewCipher(clientKeys.C2SKey[:])
	c2sAEAD, _ := cipher.NewGCM(c2sBlk)
	msg := []byte(`{"op":"6aef8420eb880008","payload":null}`)
	env := SealEnvelope(c2sAEAD, clientKeys.C2SIV, 1, msg)

	got, err := sess.Decrypt([]byte(env))
	if err != nil {
		t.Fatalf("server Decrypt: %v", err)
	}
	if !bytes.Equal(got, msg) {
		t.Fatalf("plaintext mismatch: got %s, want %s", got, msg)
	}

	// Replay seq=1 must fail
	if _, err := sess.Decrypt([]byte(env)); !errors.Is(err, ErrReplay) {
		t.Fatalf("expected ErrReplay on duplicate seq=1, got %v", err)
	}

	// S2C server encrypt -> client decrypt
	s2cEnv := sess.Encrypt([]byte(`{"needs_setup":true}`))
	s2cBlk, _ := aes.NewCipher(clientKeys.S2CKey[:])
	s2cAEAD, _ := cipher.NewGCM(s2cBlk)
	var clientWin Window1024
	s2cPlain, seq, err := OpenEnvelopeBase64(s2cAEAD, clientKeys.S2CIV, &clientWin, []byte(s2cEnv))
	if err != nil {
		t.Fatalf("client OpenEnvelopeBase64: %v", err)
	}
	if seq != 1 || string(s2cPlain) != `{"needs_setup":true}` {
		t.Fatalf("unexpected S2C result: seq=%d plain=%s", seq, s2cPlain)
	}
}

func TestWindow1024Boundaries(t *testing.T) {
	var w Window1024

	// seq=0 must be rejected
	if w.Check(0) {
		t.Fatal("seq=0 must be rejected")
	}

	// Advance maxSeq to 10000
	if !w.Check(10000) {
		t.Fatal("seq=10000 should be accepted")
	}

	// lag = 1023 -> seq = 8977 -> accepted
	if !w.Check(8977) {
		t.Fatal("seq=8977 (lag=1023) should be accepted")
	}
	// Duplicate 8977 -> rejected
	if w.Check(8977) {
		t.Fatal("duplicate seq=8977 should be rejected")
	}

	// lag = 1024 -> seq = 8976 -> rejected
	if w.Check(8976) {
		t.Fatal("seq=8976 (lag=1024) must be rejected")
	}
	// lag = 1025 -> seq = 8975 -> rejected
	if w.Check(8975) {
		t.Fatal("seq=8975 (lag=1025) must be rejected")
	}

	// Duplicate maxSeq=10000 -> rejected
	if w.Check(10000) {
		t.Fatal("duplicate seq=10000 must be rejected")
	}

	// Shift by 500 -> maxSeq=10500, 10000 is at lag=500 and must still be marked seen
	if !w.Check(10500) {
		t.Fatal("seq=10500 should be accepted")
	}
	if w.Check(10000) {
		t.Fatal("seq=10000 after shift by 500 must remain rejected")
	}
	if !w.Check(10001) {
		t.Fatal("seq=10001 (unseen, lag=499) should be accepted")
	}

	// Shift >= 1024 clears window
	if !w.Check(12000) {
		t.Fatal("seq=12000 should be accepted")
	}
	if !w.Check(10977) {
		t.Fatal("seq=10977 (lag=1023) should be accepted after full shift")
	}
}

func TestSessionIdleTimeout(t *testing.T) {
	mgr, err := NewManager(nil, nil)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	mgr.nowFunc = func() time.Time { return now }

	clientPriv, _ := ecdh.X25519().GenerateKey(rand.Reader)
	resp, err := mgr.Handshake(HandshakeRequest{
		ClientPubB64: base64.StdEncoding.EncodeToString(clientPriv.PublicKey().Bytes()),
		Proto:        "v2",
	})
	if err != nil {
		t.Fatalf("Handshake: %v", err)
	}

	now = now.Add(29 * time.Minute)
	if _, ok := mgr.GetSession(resp.SessionID); !ok {
		t.Fatal("session should still be active at 29m")
	}

	now = now.Add(30 * time.Minute)
	if _, ok := mgr.GetSession(resp.SessionID); ok {
		t.Fatal("session should expire after 30m idle")
	}
}
