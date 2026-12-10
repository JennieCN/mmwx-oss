package securechan

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	// ProtocolVersion is the wire envelope version byte.
	ProtocolVersion byte = 0x01

	// SessionIdleTTL is the 30-minute idle timeout for securechan sessions.
	SessionIdleTTL = 30 * time.Minute

	// MaxRequestBodyBytes is the 8 MiB request body limit.
	MaxRequestBodyBytes = 8 << 20

	// MinEnvelopeBytes is 1B version + 8B seq + 16B GCM tag.
	MinEnvelopeBytes = 25

	// ReplayWindowSize is the 1024-bit sliding anti-replay window size.
	ReplayWindowSize = 1024
)

var (
	ErrSessionNotFound = errors.New("secure channel session expired")
	ErrReplay          = errors.New("replay")
	ErrInvalidEnvelope = errors.New("invalid envelope")
)

// Window1024 implements a 1024-bit sliding anti-replay window matching MMWX's Check(seq).
type Window1024 struct {
	maxSeq uint64
	bitmap [16]uint64
}

// WouldAccept reports whether seq would be accepted without mutating window state.
func (w *Window1024) WouldAccept(seq uint64) bool {
	if seq == 0 {
		return false
	}
	if seq <= w.maxSeq {
		diff := w.maxSeq - seq
		if diff >= ReplayWindowSize {
			return false
		}
		wordIdx, bitIdx := diff>>6, diff&63
		return (w.bitmap[wordIdx] & (1 << bitIdx)) == 0
	}
	return true
}

// Check validates and records seq in the 1024-bit sliding window.
// seq == 0, duplicate seq, and seq lagging >= 1024 behind maxSeq are rejected.
func (w *Window1024) Check(seq uint64) bool {
	if seq == 0 {
		return false
	}
	if seq <= w.maxSeq {
		diff := w.maxSeq - seq
		if diff >= ReplayWindowSize {
			return false
		}
		wordIdx, bitIdx := diff>>6, diff&63
		if (w.bitmap[wordIdx] & (1 << bitIdx)) != 0 {
			return false
		}
		w.bitmap[wordIdx] |= 1 << bitIdx
		return true
	}
	w.shiftLeft(seq - w.maxSeq)
	w.maxSeq = seq
	w.bitmap[0] |= 1
	return true
}

func (w *Window1024) shiftLeft(shift uint64) {
	if shift == 0 {
		return
	}
	if shift >= ReplayWindowSize {
		w.bitmap = [16]uint64{}
		return
	}
	wordShift := int(shift >> 6)
	bitShift := uint(shift & 63)

	var next [16]uint64
	for i := 0; i < 16; i++ {
		dst := i + wordShift
		if dst < 16 {
			next[dst] |= w.bitmap[i] << bitShift
		}
		if bitShift != 0 && dst+1 < 16 {
			next[dst+1] |= w.bitmap[i] >> (64 - bitShift)
		}
	}
	w.bitmap = next
}

// SessionKeys holds the 88-byte HKDF-SHA256 derived key material.
type SessionKeys struct {
	C2SKey [32]byte
	S2CKey [32]byte
	C2SIV  [12]byte
	S2CIV  [12]byte
}

// DeriveSessionKeys derives 88 bytes of key material using dual X25519 ECDH + HKDF-SHA256:
// IKM  = ss_eph || ss_static
// Salt = client_pub || server_eph_pub
// Info = "securechan-v2\n" + session_id
func DeriveSessionKeys(ssEph, ssStatic, clientPub, serverEphPub []byte, sessionID string) (SessionKeys, error) {
	var keys SessionKeys
	if len(ssEph) != 32 || len(ssStatic) != 32 || len(clientPub) != 32 || len(serverEphPub) != 32 {
		return keys, errors.New("invalid key length for derivation")
	}

	ikm := make([]byte, 64)
	copy(ikm[0:32], ssEph)
	copy(ikm[32:64], ssStatic)

	salt := make([]byte, 64)
	copy(salt[0:32], clientPub)
	copy(salt[32:64], serverEphPub)

	info := "securechan-v2\n" + sessionID
	okm, err := hkdf.Key(sha256.New, ikm, salt, info, 88)
	if err != nil {
		return keys, fmt.Errorf("hkdf: %w", err)
	}

	copy(keys.C2SKey[:], okm[0:32])
	copy(keys.S2CKey[:], okm[32:64])
	copy(keys.C2SIV[:], okm[64:76])
	copy(keys.S2CIV[:], okm[76:88])
	return keys, nil
}

// BuildNonce constructs the 12-byte AES-256-GCM nonce:
// base_iv[0:4] || (base_iv[4:12] ^ uint64_be(seq)).
func BuildNonce(baseIV [12]byte, seq uint64) [12]byte {
	var nonce [12]byte
	copy(nonce[:], baseIV[:])
	var seqBuf [8]byte
	binary.BigEndian.PutUint64(seqBuf[:], seq)
	for i := 0; i < 8; i++ {
		nonce[4+i] ^= seqBuf[i]
	}
	return nonce
}

// SealEnvelope encrypts plaintext with AES-256-GCM (AAD=nil) and returns
// Base64(0x01 || uint64_be(seq) || ciphertext || tag16).
func SealEnvelope(aead cipher.AEAD, baseIV [12]byte, seq uint64, plaintext []byte) string {
	nonce := BuildNonce(baseIV, seq)
	out := make([]byte, 9, 9+len(plaintext)+aead.Overhead())
	out[0] = ProtocolVersion
	binary.BigEndian.PutUint64(out[1:9], seq)
	out = aead.Seal(out, nonce[:], plaintext, nil)
	return base64.StdEncoding.EncodeToString(out)
}

// OpenEnvelopeBase64 decodes a Base64 envelope, validates version and length, and decrypts.
// If window != nil, it enforces the 1024-bit anti-replay window.
func OpenEnvelopeBase64(aead cipher.AEAD, baseIV [12]byte, window *Window1024, b64Body []byte) ([]byte, uint64, error) {
	raw := make([]byte, base64.StdEncoding.DecodedLen(len(b64Body)))
	n, err := base64.StdEncoding.Decode(raw, b64Body)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: base64 decode: %v", ErrInvalidEnvelope, err)
	}
	raw = raw[:n]
	if len(raw) < MinEnvelopeBytes {
		return nil, 0, fmt.Errorf("%w: too short (%d bytes)", ErrInvalidEnvelope, len(raw))
	}
	if raw[0] != ProtocolVersion {
		return nil, 0, fmt.Errorf("%w: unsupported version 0x%02x", ErrInvalidEnvelope, raw[0])
	}
	seq := binary.BigEndian.Uint64(raw[1:9])
	if window != nil && !window.WouldAccept(seq) {
		return nil, seq, ErrReplay
	}

	nonce := BuildNonce(baseIV, seq)
	pt, err := aead.Open(nil, nonce[:], raw[9:], nil)
	if err != nil {
		return nil, seq, fmt.Errorf("gcm open: %w", err)
	}
	if window != nil && !window.Check(seq) {
		return nil, seq, ErrReplay
	}
	return pt, seq, nil
}

// Session represents an active server-side securechan v2 session.
type Session struct {
	ID         string
	keys       SessionKeys
	c2sAEAD    cipher.AEAD
	s2cAEAD    cipher.AEAD
	mu         sync.Mutex
	recvWindow Window1024
	sendSeq    uint64
	lastActive time.Time
}

// Decrypt decrypts an incoming Base64 C2S envelope, enforcing the 1024-bit anti-replay window.
func (s *Session) Decrypt(b64Body []byte) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pt, _, err := OpenEnvelopeBase64(s.c2sAEAD, s.keys.C2SIV, &s.recvWindow, b64Body)
	if err != nil {
		return nil, err
	}
	return pt, nil
}

// Encrypt encrypts an outgoing S2C plaintext payload with an incrementing sendSeq (starting at 1).
func (s *Session) Encrypt(plaintext []byte) string {
	s.mu.Lock()
	s.sendSeq++
	seq := s.sendSeq
	s.mu.Unlock()
	return SealEnvelope(s.s2cAEAD, s.keys.S2CIV, seq, plaintext)
}

// HandshakeRequest is the JSON request for POST /api/securechan/handshake.
type HandshakeRequest struct {
	ClientPubB64 string `json:"client_pub_b64"`
	Audience     string `json:"audience"`
	Proto        string `json:"proto"`
}

// HandshakeResponse is the JSON response for POST /api/securechan/handshake.
type HandshakeResponse struct {
	BackendProof *string `json:"backend_proof"`
	Proto        string  `json:"proto"`
	RuntimeProof string  `json:"runtime_proof"`
	ServerPubB64 string  `json:"server_pub_b64"`
	SessionID    string  `json:"session_id"`
}

// Manager manages securechan v2 handshakes and active in-memory sessions.
type Manager struct {
	staticPriv  *ecdh.PrivateKey
	runtimePriv ed25519.PrivateKey
	runtimePub  ed25519.PublicKey

	mu       sync.RWMutex
	sessions map[string]*Session
	idleTTL  time.Duration
	nowFunc  func() time.Time
}

// NewManager creates a securechan Manager. If staticPriv or runtimePriv are nil,
// fresh ephemeral keys are generated.
func NewManager(staticPriv *ecdh.PrivateKey, runtimePriv ed25519.PrivateKey) (*Manager, error) {
	if staticPriv == nil {
		var err error
		staticPriv, err = ecdh.X25519().GenerateKey(rand.Reader)
		if err != nil {
			return nil, fmt.Errorf("generate static x25519 key: %w", err)
		}
	}
	var runtimePub ed25519.PublicKey
	if len(runtimePriv) == 0 {
		var err error
		runtimePub, runtimePriv, err = ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, fmt.Errorf("generate runtime ed25519 key: %w", err)
		}
	} else {
		runtimePub = runtimePriv.Public().(ed25519.PublicKey)
	}

	return &Manager{
		staticPriv:  staticPriv,
		runtimePriv: runtimePriv,
		runtimePub:  runtimePub,
		sessions:    make(map[string]*Session),
		idleTTL:     SessionIdleTTL,
		nowFunc:     time.Now,
	}, nil
}

// StaticPublicKey returns the server's static X25519 public key.
func (m *Manager) StaticPublicKey() *ecdh.PublicKey {
	return m.staticPriv.PublicKey()
}

// RuntimePublicKey returns the server's Ed25519 runtime public key.
func (m *Manager) RuntimePublicKey() ed25519.PublicKey {
	return m.runtimePub
}

// Handshake performs a securechan v2 handshake and stores the resulting session in memory.
func (m *Manager) Handshake(req HandshakeRequest) (*HandshakeResponse, error) {
	if req.Proto != "" && req.Proto != "v2" {
		return nil, fmt.Errorf("unsupported proto %q", req.Proto)
	}
	clientPubBytes, err := base64.StdEncoding.DecodeString(req.ClientPubB64)
	if err != nil || len(clientPubBytes) != 32 {
		return nil, errors.New("invalid client_pub_b64")
	}
	clientPub, err := ecdh.X25519().NewPublicKey(clientPubBytes)
	if err != nil {
		return nil, fmt.Errorf("invalid client x25519 key: %w", err)
	}

	serverEphPriv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate ephemeral key: %w", err)
	}
	serverEphPubBytes := serverEphPriv.PublicKey().Bytes()
	serverPubB64 := base64.StdEncoding.EncodeToString(serverEphPubBytes)

	var sidBytes [16]byte
	if _, err := rand.Read(sidBytes[:]); err != nil {
		return nil, fmt.Errorf("generate session_id: %w", err)
	}
	sessionID := hex.EncodeToString(sidBytes[:])

	ssEph, err := serverEphPriv.ECDH(clientPub)
	if err != nil {
		return nil, fmt.Errorf("ecdh ephemeral: %w", err)
	}
	ssStatic, err := m.staticPriv.ECDH(clientPub)
	if err != nil {
		return nil, fmt.Errorf("ecdh static: %w", err)
	}

	keys, err := DeriveSessionKeys(ssEph, ssStatic, clientPubBytes, serverEphPubBytes, sessionID)
	if err != nil {
		return nil, err
	}

	c2sBlock, err := aes.NewCipher(keys.C2SKey[:])
	if err != nil {
		return nil, err
	}
	c2sAEAD, err := cipher.NewGCM(c2sBlock)
	if err != nil {
		return nil, err
	}
	s2cBlock, err := aes.NewCipher(keys.S2CKey[:])
	if err != nil {
		return nil, err
	}
	s2cAEAD, err := cipher.NewGCM(s2cBlock)
	if err != nil {
		return nil, err
	}

	proofMsg := "mmwx-runtime-proof-v1\n" + sessionID + "\n" + req.ClientPubB64 + "\n" + serverPubB64 + "\n" + req.Audience
	runtimeProofSig := ed25519.Sign(m.runtimePriv, []byte(proofMsg))
	runtimeProofB64 := base64.StdEncoding.EncodeToString(runtimeProofSig)

	now := m.nowFunc().UTC()
	sess := &Session{
		ID:         sessionID,
		keys:       keys,
		c2sAEAD:    c2sAEAD,
		s2cAEAD:    s2cAEAD,
		lastActive: now,
	}

	m.mu.Lock()
	m.evictExpiredLocked(now)
	m.sessions[sessionID] = sess
	m.mu.Unlock()

	return &HandshakeResponse{
		BackendProof: nil,
		Proto:        "v2",
		RuntimeProof: runtimeProofB64,
		ServerPubB64: serverPubB64,
		SessionID:    sessionID,
	}, nil
}

// GetSession retrieves an active session by ID and refreshes its 30-minute idle TTL.
func (m *Manager) GetSession(sessionID string) (*Session, bool) {
	if sessionID == "" {
		return nil, false
	}
	now := m.nowFunc().UTC()

	m.mu.RLock()
	sess, ok := m.sessions[sessionID]
	m.mu.RUnlock()
	if !ok {
		return nil, false
	}

	sess.mu.Lock()
	expired := now.Sub(sess.lastActive) >= m.idleTTL
	if !expired {
		sess.lastActive = now
	}
	sess.mu.Unlock()

	if expired {
		m.mu.Lock()
		delete(m.sessions, sessionID)
		m.mu.Unlock()
		return nil, false
	}
	return sess, true
}

func (m *Manager) evictExpiredLocked(now time.Time) {
	for id, sess := range m.sessions {
		sess.mu.Lock()
		expired := now.Sub(sess.lastActive) >= m.idleTTL
		sess.mu.Unlock()
		if expired {
			delete(m.sessions, id)
		}
	}
}
