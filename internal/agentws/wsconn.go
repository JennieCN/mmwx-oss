package agentws

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"mmwx-oss/internal/securechan"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// WebSocket opcodes per RFC 6455.
const (
	opContinuation byte = 0x0
	opText         byte = 0x1
	opBinary       byte = 0x2
	opClose        byte = 0x8
	opPing         byte = 0x9
	opPong         byte = 0xA
)

var (
	errNotWebSocket = errors.New("not a websocket upgrade request")
	errConnClosed   = errors.New("websocket connection closed")
)

// wsConn is a clean-room RFC 6455 WebSocket connection over net.Conn.
type wsConn struct {
	conn net.Conn
	br   *bufio.Reader

	writeMu sync.Mutex
	closed  atomic.Bool

	// Optional X25519 + AES-256-GCM session cipher negotiated via key_exchange.
	cipherMu sync.RWMutex
	sess     *wsCipherSession
}

type wsCipherSession struct {
	c2sAEAD cipher.AEAD
	s2cAEAD cipher.AEAD
	c2sIV   [12]byte
	s2cIV   [12]byte
	window  securechan.Window1024
	txSeq   atomic.Uint64
}

func upgradeWebSocket(w http.ResponseWriter, r *http.Request) (*wsConn, error) {
	if r.Method != http.MethodGet {
		return nil, fmt.Errorf("%w: method %s", errNotWebSocket, r.Method)
	}
	if !headerContainsToken(r.Header, "Connection", "upgrade") ||
		!strings.EqualFold(strings.TrimSpace(r.Header.Get("Upgrade")), "websocket") {
		return nil, errNotWebSocket
	}
	wsKey := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if wsKey == "" {
		return nil, fmt.Errorf("%w: missing Sec-WebSocket-Key", errNotWebSocket)
	}
	if ver := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Version")); ver != "13" {
		return nil, fmt.Errorf("%w: unsupported Sec-WebSocket-Version %q", errNotWebSocket, ver)
	}

	hj, ok := w.(http.Hijacker)
	if !ok {
		return nil, errors.New("response writer does not support hijacking")
	}

	acceptKey := computeWebSocketAccept(wsKey)
	netConn, rw, err := hj.Hijack()
	if err != nil {
		return nil, fmt.Errorf("hijack websocket conn: %w", err)
	}

	resp := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + acceptKey + "\r\n\r\n"
	if _, err := rw.WriteString(resp); err != nil {
		_ = netConn.Close()
		return nil, fmt.Errorf("write 101 handshake: %w", err)
	}
	if err := rw.Flush(); err != nil {
		_ = netConn.Close()
		return nil, fmt.Errorf("flush 101 handshake: %w", err)
	}

	return &wsConn{
		conn: netConn,
		br:   rw.Reader,
	}, nil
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

func (c *wsConn) SetReadDeadline(t time.Time) error {
	return c.conn.SetReadDeadline(t)
}

func (c *wsConn) Close() error {
	if c.closed.CompareAndSwap(false, true) {
		_ = c.writeControl(opClose, nil)
		return c.conn.Close()
	}
	return nil
}

func (c *wsConn) hasCipher() bool {
	c.cipherMu.RLock()
	defer c.cipherMu.RUnlock()
	return c.sess != nil
}

func (c *wsConn) enableCipher(agentPub []byte) (masterPub []byte, err error) {
	if len(agentPub) != 32 {
		return nil, fmt.Errorf("invalid agent_ephemeral_pub length %d", len(agentPub))
	}
	curve := ecdh.X25519()
	peerPub, err := curve.NewPublicKey(agentPub)
	if err != nil {
		return nil, fmt.Errorf("parse agent_ephemeral_pub: %w", err)
	}
	priv, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate master ephemeral key: %w", err)
	}
	shared, err := priv.ECDH(peerPub)
	if err != nil {
		return nil, fmt.Errorf("ecdh: %w", err)
	}

	masterPubBytes := priv.PublicKey().Bytes()
	salt := make([]byte, 64)
	copy(salt[0:32], agentPub)
	copy(salt[32:64], masterPubBytes)

	okm, err := hkdf.Key(sha256.New, shared, salt, "mmx-secure-ws-v1\n", 88)
	if err != nil {
		return nil, fmt.Errorf("hkdf: %w", err)
	}

	c2sBlock, err := aes.NewCipher(okm[0:32])
	if err != nil {
		return nil, err
	}
	c2sAEAD, err := cipher.NewGCM(c2sBlock)
	if err != nil {
		return nil, err
	}
	s2cBlock, err := aes.NewCipher(okm[32:64])
	if err != nil {
		return nil, err
	}
	s2cAEAD, err := cipher.NewGCM(s2cBlock)
	if err != nil {
		return nil, err
	}

	sess := &wsCipherSession{
		c2sAEAD: c2sAEAD,
		s2cAEAD: s2cAEAD,
	}
	copy(sess.c2sIV[:], okm[64:76])
	copy(sess.s2cIV[:], okm[76:88])

	c.cipherMu.Lock()
	c.sess = sess
	c.cipherMu.Unlock()

	return masterPubBytes, nil
}

func (c *wsConn) readMessage(maxBytes int64) (byte, []byte, error) {
	var msgOp byte
	var buf []byte

	for {
		fin, opcode, payload, err := c.readFrame(maxBytes)
		if err != nil {
			return 0, nil, err
		}

		switch opcode {
		case opPing:
			_ = c.writeControl(opPong, payload)
			continue
		case opPong:
			continue
		case opClose:
			_ = c.Close()
			return 0, nil, io.EOF
		case opText, opBinary:
			if msgOp != 0 {
				return 0, nil, errors.New("unexpected new data frame before previous message finished")
			}
			msgOp = opcode
			buf = append(buf, payload...)
		case opContinuation:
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

	if msgOp == opBinary {
		c.cipherMu.RLock()
		sess := c.sess
		c.cipherMu.RUnlock()
		if sess != nil {
			plaintext, err := sess.decrypt(buf)
			if err != nil {
				return 0, nil, err
			}
			return msgOp, plaintext, nil
		}
	}

	return msgOp, buf, nil
}

func (c *wsConn) readFrame(maxBytes int64) (fin bool, opcode byte, payload []byte, err error) {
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

func (c *wsConn) writePlainText(data []byte) error {
	return c.writeFrame(opText, data)
}

func (c *wsConn) writeEncryptedOrPlain(data []byte) error {
	c.cipherMu.RLock()
	sess := c.sess
	c.cipherMu.RUnlock()
	if sess == nil {
		return c.writeFrame(opText, data)
	}
	enc := sess.encrypt(data)
	return c.writeFrame(opBinary, enc)
}

func (c *wsConn) writeControl(opcode byte, payload []byte) error {
	if len(payload) > 125 {
		payload = payload[:125]
	}
	return c.writeFrame(opcode, payload)
}

func (c *wsConn) writeFrame(opcode byte, payload []byte) error {
	if c.closed.Load() && opcode != opClose {
		return errConnClosed
	}

	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	var hdr [10]byte
	hdr[0] = 0x80 | (opcode & 0x0F)
	n := len(payload)
	hdrLen := 2
	switch {
	case n <= 125:
		hdr[1] = byte(n)
	case n <= 65535:
		hdr[1] = 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(n))
		hdrLen = 4
	default:
		hdr[1] = 127
		binary.BigEndian.PutUint64(hdr[2:10], uint64(n))
		hdrLen = 10
	}

	if _, err := c.conn.Write(hdr[:hdrLen]); err != nil {
		return err
	}
	if n > 0 {
		if _, err := c.conn.Write(payload); err != nil {
			return err
		}
	}
	return nil
}

func (s *wsCipherSession) encrypt(plaintext []byte) []byte {
	seq := s.txSeq.Add(1)
	nonce := securechan.BuildNonce(s.s2cIV, seq)
	out := make([]byte, 1+8, 1+8+len(plaintext)+s.s2cAEAD.Overhead())
	out[0] = securechan.ProtocolVersion
	binary.BigEndian.PutUint64(out[1:9], seq)
	return s.s2cAEAD.Seal(out, nonce[:], plaintext, out[:9])
}

func (s *wsCipherSession) decrypt(envelope []byte) ([]byte, error) {
	if len(envelope) < securechan.MinEnvelopeBytes {
		return nil, securechan.ErrInvalidEnvelope
	}
	if envelope[0] != securechan.ProtocolVersion {
		return nil, fmt.Errorf("%w: unsupported version %d", securechan.ErrInvalidEnvelope, envelope[0])
	}
	seq := binary.BigEndian.Uint64(envelope[1:9])
	if !s.window.Check(seq) {
		return nil, fmt.Errorf("%w: replay or out-of-window seq %d", securechan.ErrReplay, seq)
	}
	nonce := securechan.BuildNonce(s.c2sIV, seq)
	plaintext, err := s.c2sAEAD.Open(nil, nonce[:], envelope[9:], envelope[:9])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", securechan.ErrInvalidEnvelope, err)
	}
	return plaintext, nil
}
