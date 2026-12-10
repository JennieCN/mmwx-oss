package main

import (
	"bufio"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"mmwx-oss/internal/agentws"
	"mmwx-oss/internal/securechan"
)

const (
	wsAcceptGUID    = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	wsHKDFInfo      = "mmx-secure-ws-v1\n"
	wsDialTimeout   = 15 * time.Second
	wsMaxFrameBytes = agentws.DefaultMaxFrameBytes

	wsOpContinuation byte = 0x0
	wsOpText         byte = 0x1
	wsOpBinary       byte = 0x2
	wsOpClose        byte = 0x8
	wsOpPing         byte = 0x9
	wsOpPong         byte = 0xA
)

var errWSClosed = errors.New("WebSocket 连接已关闭")

// wsClientSession 封装客户端侧的 RFC 6455 WebSocket 连接与会话加密状态。
type wsClientSession struct {
	conn net.Conn
	br   *bufio.Reader

	writeMu sync.Mutex
	closed  atomic.Bool

	cipherMu sync.RWMutex
	cipher   *wsClientCipher
}

type wsClientCipher struct {
	c2sAEAD cipher.AEAD
	s2cAEAD cipher.AEAD
	c2sIV   [12]byte
	s2cIV   [12]byte
	window  securechan.Window1024
	txSeq   atomic.Uint64
}

// dialAgentWS 发起 RFC 6455 WebSocket 握手，强制携带 User-Agent: miaomiaowux/0.1。
func dialAgentWS(ctx context.Context, rawURL string, tlsInsecure bool) (*wsClientSession, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("解析 master_url 失败: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "ws" && scheme != "wss" {
		return nil, fmt.Errorf("不支持的 WebSocket 协议 %q", u.Scheme)
	}

	host := u.Hostname()
	port := u.Port()
	if port == "" {
		if scheme == "wss" {
			port = "443"
		} else {
			port = "80"
		}
	}
	dialAddr := net.JoinHostPort(host, port)

	dialer := &net.Dialer{Timeout: wsDialTimeout}
	var nc net.Conn
	if scheme == "wss" {
		tlsDialer := &tls.Dialer{
			NetDialer: dialer,
			Config: &tls.Config{
				MinVersion:         tls.VersionTLS12,
				ServerName:         host,
				InsecureSkipVerify: tlsInsecure,
			},
		}
		nc, err = tlsDialer.DialContext(ctx, "tcp", dialAddr)
	} else {
		nc, err = dialer.DialContext(ctx, "tcp", dialAddr)
	}
	if err != nil {
		return nil, fmt.Errorf("连接主控 %s 失败: %w", dialAddr, err)
	}

	// 握手阶段设置超时，避免对端挂起阻塞。
	deadline := time.Now().Add(wsDialTimeout)
	if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		deadline = ctxDeadline
	}
	_ = nc.SetDeadline(deadline)

	var keyBytes [16]byte
	if _, err := rand.Read(keyBytes[:]); err != nil {
		_ = nc.Close()
		return nil, fmt.Errorf("生成 Sec-WebSocket-Key 失败: %w", err)
	}
	wsKey := base64.StdEncoding.EncodeToString(keyBytes[:])

	reqURI := u.RequestURI()
	if reqURI == "" {
		reqURI = agentws.AgentWSPath
	}

	var req strings.Builder
	req.WriteString("GET " + reqURI + " HTTP/1.1\r\n")
	req.WriteString("Host: " + u.Host + "\r\n")
	req.WriteString("Upgrade: websocket\r\n")
	req.WriteString("Connection: Upgrade\r\n")
	req.WriteString("Sec-WebSocket-Version: 13\r\n")
	req.WriteString("Sec-WebSocket-Key: " + wsKey + "\r\n")
	req.WriteString("User-Agent: " + agentws.RequiredUserAgent + "\r\n")
	req.WriteString("\r\n")

	if _, err := io.WriteString(nc, req.String()); err != nil {
		_ = nc.Close()
		return nil, fmt.Errorf("发送 WS 握手请求失败: %w", err)
	}

	br := bufio.NewReader(nc)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodGet})
	if err != nil {
		_ = nc.Close()
		return nil, fmt.Errorf("读取 WS 握手响应失败: %w", err)
	}
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusSwitchingProtocols {
		_ = nc.Close()
		return nil, fmt.Errorf("WS 握手被拒绝: HTTP %d", resp.StatusCode)
	}
	wantAccept := computeWSAccept(wsKey)
	if gotAccept := strings.TrimSpace(resp.Header.Get("Sec-WebSocket-Accept")); gotAccept != wantAccept {
		_ = nc.Close()
		return nil, fmt.Errorf("WS 握手 Sec-WebSocket-Accept 校验失败")
	}

	// 握手完成后清除整体 deadline，后续由读循环按帧续期。
	_ = nc.SetDeadline(time.Time{})
	return &wsClientSession{
		conn: nc,
		br:   br,
	}, nil
}

func computeWSAccept(key string) string {
	h := sha1.New()
	_, _ = io.WriteString(h, key)
	_, _ = io.WriteString(h, wsAcceptGUID)
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// PerformKeyExchange 执行 key_exchange -> key_exchange_resp 握手、Ed25519 强制验签与会话密钥派生。
// 任何验签缺失或失败均立即返回错误（fail closed），绝不降级明文。
func (c *wsClientSession) PerformKeyExchange(masterPubKey ed25519.PublicKey, timeout time.Duration) error {
	if len(masterPubKey) != ed25519.PublicKeySize {
		return errors.New("主控 Ed25519 公钥无效")
	}
	agentPriv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return fmt.Errorf("生成探针临时 X25519 密钥失败: %w", err)
	}
	agentPubBytes := agentPriv.PublicKey().Bytes()

	if err := c.SendFrame(agentws.FrameKeyExchange, agentws.KeyExchangePayload{
		AgentEphemeralPub: base64.StdEncoding.EncodeToString(agentPubBytes),
	}); err != nil {
		return fmt.Errorf("发送 key_exchange 帧失败: %w", err)
	}

	frame, err := c.ReadFrame(timeout)
	if err != nil {
		return fmt.Errorf("读取 key_exchange_resp 帧失败: %w", err)
	}
	if frame.Type != agentws.FrameKeyExchangeResp {
		return fmt.Errorf("期望 key_exchange_resp 帧，实际收到 %q", frame.Type)
	}

	var resp agentws.KeyExchangeRespPayload
	if err := decodeJSON(frame.Payload, &resp); err != nil {
		return fmt.Errorf("解析 key_exchange_resp 失败: %w", err)
	}

	masterEphBytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(resp.MasterEphemeralPub))
	if err != nil || len(masterEphBytes) != 32 {
		return errors.New("key_exchange_resp 中 master_ephemeral_pub 非法")
	}

	sigRaw := strings.TrimSpace(resp.Signature)
	if sigRaw == "" {
		return errors.New("key_exchange_resp 缺少主控 Ed25519 签名（fail closed）")
	}
	sigBytes, err := base64.StdEncoding.DecodeString(sigRaw)
	if err != nil || len(sigBytes) != ed25519.SignatureSize {
		return errors.New("key_exchange_resp 主控签名格式非法（fail closed）")
	}
	if !ed25519.Verify(masterPubKey, masterEphBytes, sigBytes) {
		return errors.New("key_exchange_resp 主控 Ed25519 验签失败（fail closed）")
	}

	masterEphPub, err := ecdh.X25519().NewPublicKey(masterEphBytes)
	if err != nil {
		return fmt.Errorf("解析 master_ephemeral_pub 失败: %w", err)
	}
	shared, err := agentPriv.ECDH(masterEphPub)
	if err != nil {
		return fmt.Errorf("计算 X25519 ECDH 共享密钥失败: %w", err)
	}

	salt := make([]byte, 64)
	copy(salt[0:32], agentPubBytes)
	copy(salt[32:64], masterEphBytes)

	okm, err := hkdf.Key(sha256.New, shared, salt, wsHKDFInfo, 88)
	if err != nil {
		return fmt.Errorf("HKDF 派生会话密钥失败: %w", err)
	}

	c2sBlock, err := aes.NewCipher(okm[0:32])
	if err != nil {
		return err
	}
	c2sAEAD, err := cipher.NewGCM(c2sBlock)
	if err != nil {
		return err
	}
	s2cBlock, err := aes.NewCipher(okm[32:64])
	if err != nil {
		return err
	}
	s2cAEAD, err := cipher.NewGCM(s2cBlock)
	if err != nil {
		return err
	}

	cc := &wsClientCipher{
		c2sAEAD: c2sAEAD,
		s2cAEAD: s2cAEAD,
	}
	copy(cc.c2sIV[:], okm[64:76])
	copy(cc.s2cIV[:], okm[76:88])

	c.cipherMu.Lock()
	c.cipher = cc
	c.cipherMu.Unlock()
	return nil
}

// SendFrame 编码并发送一帧消息：建立加密会话前为明文 Text 帧，建立后为 AES-256-GCM 加密 Binary 帧。
func (c *wsClientSession) SendFrame(frameType string, payload any) error {
	raw, err := agentws.EncodeFrame(frameType, payload)
	if err != nil {
		return err
	}

	c.cipherMu.RLock()
	cc := c.cipher
	c.cipherMu.RUnlock()

	if cc == nil {
		return c.writeMaskedFrame(wsOpText, raw)
	}
	enc := cc.encrypt(raw)
	return c.writeMaskedFrame(wsOpBinary, enc)
}

// ReadFrame 读取并解包一帧消息；建立加密会话后仅接受加密 Binary 帧，拒绝明文降级。
func (c *wsClientSession) ReadFrame(timeout time.Duration) (agentws.WSFrame, error) {
	if timeout > 0 {
		_ = c.conn.SetReadDeadline(time.Now().Add(timeout))
	}

	var msgOp byte
	var buf []byte
	for {
		fin, opcode, payload, err := c.readRawFrame()
		if err != nil {
			return agentws.WSFrame{}, err
		}
		switch opcode {
		case wsOpPing:
			_ = c.writeControl(wsOpPong, payload)
			continue
		case wsOpPong:
			continue
		case wsOpClose:
			_ = c.Close()
			return agentws.WSFrame{}, io.EOF
		case wsOpText, wsOpBinary:
			if msgOp != 0 {
				return agentws.WSFrame{}, errors.New("收到非法交错的数据帧")
			}
			msgOp = opcode
			buf = append(buf, payload...)
		case wsOpContinuation:
			if msgOp == 0 {
				return agentws.WSFrame{}, errors.New("收到孤立的续传帧")
			}
			buf = append(buf, payload...)
		default:
			return agentws.WSFrame{}, fmt.Errorf("不支持的 WebSocket opcode 0x%x", opcode)
		}

		if int64(len(buf)) > wsMaxFrameBytes {
			return agentws.WSFrame{}, fmt.Errorf("WebSocket 消息超过上限 %d 字节", wsMaxFrameBytes)
		}
		if fin {
			break
		}
	}

	c.cipherMu.RLock()
	cc := c.cipher
	c.cipherMu.RUnlock()

	if cc != nil {
		if msgOp != wsOpBinary {
			return agentws.WSFrame{}, errors.New("加密会话已建立但收到明文帧，拒绝降级")
		}
		plain, err := cc.decrypt(buf)
		if err != nil {
			return agentws.WSFrame{}, fmt.Errorf("解密下行帧失败: %w", err)
		}
		buf = plain
	}

	return agentws.DecodeFrame(buf)
}

// Close 发送 WS Close 控制帧并关闭底层连接（幂等安全）。
func (c *wsClientSession) Close() error {
	if c.closed.CompareAndSwap(false, true) {
		_ = c.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		_ = c.writeControl(wsOpClose, nil)
		return c.conn.Close()
	}
	return nil
}

func (c *wsClientSession) readRawFrame() (fin bool, opcode byte, payload []byte, err error) {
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
	if length > uint64(wsMaxFrameBytes) {
		return false, 0, nil, fmt.Errorf("WebSocket 帧长度超限: %d", length)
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

func (c *wsClientSession) writeControl(opcode byte, payload []byte) error {
	if len(payload) > 125 {
		payload = payload[:125]
	}
	return c.writeMaskedFrame(opcode, payload)
}

// writeMaskedFrame 按 RFC 6455 客户端规范发送带 4 字节随机掩码的帧。
func (c *wsClientSession) writeMaskedFrame(opcode byte, payload []byte) error {
	if c.closed.Load() && opcode != wsOpClose {
		return errWSClosed
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	var hdr [10]byte
	hdr[0] = 0x80 | (opcode & 0x0F)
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
	if _, err := rand.Read(mask[:]); err != nil {
		return fmt.Errorf("生成帧掩码失败: %w", err)
	}
	frame := make([]byte, hdrLen+4+n)
	copy(frame[:hdrLen], hdr[:hdrLen])
	copy(frame[hdrLen:hdrLen+4], mask[:])
	for i := 0; i < n; i++ {
		frame[hdrLen+4+i] = payload[i] ^ mask[i&3]
	}
	_, err := c.conn.Write(frame)
	return err
}

func (s *wsClientCipher) encrypt(plaintext []byte) []byte {
	seq := s.txSeq.Add(1)
	nonce := securechan.BuildNonce(s.c2sIV, seq)
	out := make([]byte, 9, 9+len(plaintext)+s.c2sAEAD.Overhead())
	out[0] = securechan.ProtocolVersion
	binary.BigEndian.PutUint64(out[1:9], seq)
	return s.c2sAEAD.Seal(out, nonce[:], plaintext, out[:9])
}

func (s *wsClientCipher) decrypt(envelope []byte) ([]byte, error) {
	if len(envelope) < securechan.MinEnvelopeBytes {
		return nil, securechan.ErrInvalidEnvelope
	}
	if envelope[0] != securechan.ProtocolVersion {
		return nil, fmt.Errorf("%w: 不支持的版本 0x%02x", securechan.ErrInvalidEnvelope, envelope[0])
	}
	seq := binary.BigEndian.Uint64(envelope[1:9])
	if !s.window.WouldAccept(seq) {
		return nil, fmt.Errorf("%w: 序号 %d 重放或越界", securechan.ErrReplay, seq)
	}
	nonce := securechan.BuildNonce(s.s2cIV, seq)
	plaintext, err := s.s2cAEAD.Open(nil, nonce[:], envelope[9:], envelope[:9])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", securechan.ErrInvalidEnvelope, err)
	}
	if !s.window.Check(seq) {
		return nil, fmt.Errorf("%w: 序号 %d 重放", securechan.ErrReplay, seq)
	}
	return plaintext, nil
}
