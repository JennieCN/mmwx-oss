package main

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"mmwx-oss/internal/securechan"
)

const (
	// 以下 op ID 均来自 internal/httpapi/setup_ops.go 与 internal/ops/remote_servers.go。
	opAuthLogin    = "28ec3383085586ea" // 管理员/用户登录（ScopeUser，/api/v3u）
	opListRemotes  = "abbb8019e9a4d16e" // 远程服务器精简列表（ScopeAdmin，/api/v3）
	opCreateRemote = "9b1c0de01a2b3c4d" // OSS 扩展：新建远程服务器并签发一次性凭据（ScopeAdmin，/api/v3）
	opDeleteRemote = "a809bbb17af94ee3" // 删除远程服务器（ScopeAdmin，/api/v3）

	rpcPathUser  = "/api/v3u"
	rpcPathAdmin = "/api/v3"

	defaultHTTPTimeout = 30 * time.Second
)

// Client 封装 mmwx-oss 面板的 securechan v2 加密会话与管理员 RPC 调用。
type Client struct {
	baseURL    string
	httpClient *http.Client

	mu         sync.Mutex
	sessionID  string
	keys       securechan.SessionKeys
	c2sAEAD    cipher.AEAD
	s2cAEAD    cipher.AEAD
	sendSeq    uint64
	recvWindow securechan.Window1024
	authToken  string
}

// NewClient 创建面板管理客户端；tlsInsecure 为 true 时跳过自签证书校验。
func NewClient(serverURL string, tlsInsecure bool) *Client {
	base := strings.TrimRight(strings.TrimSpace(serverURL), "/")
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: tlsInsecure,
		},
	}
	return &Client{
		baseURL: base,
		httpClient: &http.Client{
			Timeout:   defaultHTTPTimeout,
			Transport: tr,
		},
	}
}

type serverInfoResponse struct {
	Proto              string `json:"proto"`
	ServerStaticPubB64 string `json:"server_static_pub_b64"`
	RuntimePubB64      string `json:"runtime_pub_b64"`
}

// Handshake 执行 securechan v2 双 ECDH 握手并验证 runtime_proof。
func (c *Client) Handshake(ctx context.Context) error {
	if c.baseURL == "" {
		return errors.New("面板地址 --server 不能为空")
	}

	// 1. 拉取服务端静态 X25519 公钥与 Ed25519 运行时公钥。
	infoReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/securechan/server-info", nil)
	if err != nil {
		return fmt.Errorf("构造 server-info 请求失败: %w", err)
	}
	infoResp, err := c.httpClient.Do(infoReq)
	if err != nil {
		return fmt.Errorf("请求 /api/securechan/server-info 失败: %w", err)
	}
	defer func() { _ = infoResp.Body.Close() }()
	infoBody, err := io.ReadAll(infoResp.Body)
	if err != nil {
		return fmt.Errorf("读取 server-info 响应失败: %w", err)
	}
	if infoResp.StatusCode != http.StatusOK {
		return fmt.Errorf("获取 server-info 失败: HTTP %d: %s", infoResp.StatusCode, strings.TrimSpace(string(infoBody)))
	}

	var info serverInfoResponse
	if err := json.Unmarshal(infoBody, &info); err != nil {
		return fmt.Errorf("解析 server-info JSON 失败: %w", err)
	}
	staticPubBytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(info.ServerStaticPubB64))
	if err != nil || len(staticPubBytes) != 32 {
		return errors.New("server_static_pub_b64 非法")
	}
	serverStaticPub, err := ecdh.X25519().NewPublicKey(staticPubBytes)
	if err != nil {
		return fmt.Errorf("解析服务端静态 X25519 公钥失败: %w", err)
	}

	var runtimePub ed25519.PublicKey
	if rawRuntime := strings.TrimSpace(info.RuntimePubB64); rawRuntime != "" {
		rp, decErr := base64.StdEncoding.DecodeString(rawRuntime)
		if decErr != nil || len(rp) != ed25519.PublicKeySize {
			return errors.New("runtime_pub_b64 非法")
		}
		runtimePub = ed25519.PublicKey(rp)
	}

	// 2. 生成客户端临时 X25519 密钥对并发起 handshake。
	clientPriv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return fmt.Errorf("生成客户端 X25519 密钥失败: %w", err)
	}
	clientPubBytes := clientPriv.PublicKey().Bytes()
	clientPubB64 := base64.StdEncoding.EncodeToString(clientPubBytes)

	hsReqPayload, err := json.Marshal(securechan.HandshakeRequest{
		ClientPubB64: clientPubB64,
		Audience:     c.baseURL,
		Proto:        "v2",
	})
	if err != nil {
		return fmt.Errorf("序列化握手请求失败: %w", err)
	}
	hsReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/securechan/handshake", bytes.NewReader(hsReqPayload))
	if err != nil {
		return fmt.Errorf("构造 handshake 请求失败: %w", err)
	}
	hsReq.Header.Set("Content-Type", "application/json")

	hsResp, err := c.httpClient.Do(hsReq)
	if err != nil {
		return fmt.Errorf("请求 /api/securechan/handshake 失败: %w", err)
	}
	defer func() { _ = hsResp.Body.Close() }()
	hsBody, err := io.ReadAll(hsResp.Body)
	if err != nil {
		return fmt.Errorf("读取 handshake 响应失败: %w", err)
	}
	if hsResp.StatusCode != http.StatusOK {
		return fmt.Errorf("securechan 握手失败: HTTP %d: %s", hsResp.StatusCode, strings.TrimSpace(string(hsBody)))
	}

	var hr securechan.HandshakeResponse
	if err := json.Unmarshal(hsBody, &hr); err != nil {
		return fmt.Errorf("解析 handshake 响应失败: %w", err)
	}
	if hr.SessionID == "" {
		return errors.New("handshake 响应缺少 session_id")
	}

	serverEphBytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(hr.ServerPubB64))
	if err != nil || len(serverEphBytes) != 32 {
		return errors.New("handshake 响应中 server_pub_b64 非法")
	}
	serverEphPub, err := ecdh.X25519().NewPublicKey(serverEphBytes)
	if err != nil {
		return fmt.Errorf("解析服务端临时 X25519 公钥失败: %w", err)
	}

	// 3. 若服务端下发了 runtime_pub_b64，校验 runtime_proof 签名。
	if len(runtimePub) == ed25519.PublicKeySize {
		proofSig, decErr := base64.StdEncoding.DecodeString(strings.TrimSpace(hr.RuntimeProof))
		if decErr != nil || len(proofSig) != ed25519.SignatureSize {
			return errors.New("handshake 响应中 runtime_proof 格式非法")
		}
		proofMsg := "mmwx-runtime-proof-v1\n" + hr.SessionID + "\n" + clientPubB64 + "\n" + hr.ServerPubB64 + "\n" + c.baseURL
		if !ed25519.Verify(runtimePub, []byte(proofMsg), proofSig) {
			return errors.New("handshake runtime_proof 验签失败")
		}
	}

	// 4. 双 ECDH + HKDF-SHA256 派生 C2S/S2C 会话密钥与 IV。
	ssEph, err := clientPriv.ECDH(serverEphPub)
	if err != nil {
		return fmt.Errorf("计算临时 ECDH 失败: %w", err)
	}
	ssStatic, err := clientPriv.ECDH(serverStaticPub)
	if err != nil {
		return fmt.Errorf("计算静态 ECDH 失败: %w", err)
	}
	keys, err := securechan.DeriveSessionKeys(ssEph, ssStatic, clientPubBytes, serverEphBytes, hr.SessionID)
	if err != nil {
		return fmt.Errorf("派生 securechan 会话密钥失败: %w", err)
	}

	c2sBlock, err := aes.NewCipher(keys.C2SKey[:])
	if err != nil {
		return err
	}
	c2sAEAD, err := cipher.NewGCM(c2sBlock)
	if err != nil {
		return err
	}
	s2cBlock, err := aes.NewCipher(keys.S2CKey[:])
	if err != nil {
		return err
	}
	s2cAEAD, err := cipher.NewGCM(s2cBlock)
	if err != nil {
		return err
	}

	c.mu.Lock()
	c.sessionID = hr.SessionID
	c.keys = keys
	c.c2sAEAD = c2sAEAD
	c.s2cAEAD = s2cAEAD
	c.sendSeq = 0
	c.recvWindow = securechan.Window1024{}
	c.mu.Unlock()
	return nil
}

// CallRPC 通过已建立的 securechan v2 会话调用指定作用域 RPC 并解密响应。
func (c *Client) CallRPC(ctx context.Context, path, op string, payload any, out any) error {
	c.mu.Lock()
	if c.sessionID == "" || c.c2sAEAD == nil || c.s2cAEAD == nil {
		c.mu.Unlock()
		return errors.New("securechan 会话尚未握手")
	}
	c.sendSeq++
	seq := c.sendSeq
	sessionID := c.sessionID
	token := c.authToken
	c2sAEAD := c.c2sAEAD
	c2sIV := c.keys.C2SIV
	c.mu.Unlock()

	envelope := map[string]any{
		"op": op,
	}
	if payload != nil {
		envelope["payload"] = payload
	}
	plainReq, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("序列化 RPC 请求失败: %w", err)
	}
	encBody := securechan.SealEnvelope(c2sAEAD, c2sIV, seq, plainReq)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, strings.NewReader(encBody))
	if err != nil {
		return fmt.Errorf("构造 RPC HTTP 请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "text/plain; charset=utf-8")
	req.Header.Set("X-Secure-Channel", "v1")
	req.Header.Set("X-Session-Id", sessionID)
	if token != "" {
		// 面板 MM-Authorization 要求裸 token，不可加 Bearer 前缀。
		req.Header.Set("MM-Authorization", token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("发送 RPC %s 请求失败: %w", op, err)
	}
	defer func() { _ = resp.Body.Close() }()

	rawResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取 RPC %s 响应失败: %w", op, err)
	}

	respBody := bytes.TrimSpace(rawResp)
	if resp.Header.Get("X-Secure-Channel") == "v1" {
		c.mu.Lock()
		plainResp, _, decErr := securechan.OpenEnvelopeBase64(c.s2cAEAD, c.keys.S2CIV, &c.recvWindow, respBody)
		c.mu.Unlock()
		if decErr != nil {
			return fmt.Errorf("解密 RPC %s 响应失败 (HTTP %d): %w", op, resp.StatusCode, decErr)
		}
		respBody = plainResp
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("RPC %s 返回错误 (HTTP %d): %s", op, resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("解析 RPC %s 响应 JSON 失败: %w", op, err)
		}
	}
	return nil
}

// Login 使用用户名密码调用登录 op（28ec3383085586ea）并保存鉴权 token。
func (c *Client) Login(ctx context.Context, username, password string) error {
	var res struct {
		Token   string `json:"token"`
		Role    string `json:"role"`
		IsAdmin bool   `json:"is_admin"`
	}
	err := c.CallRPC(ctx, rpcPathUser, opAuthLogin, map[string]any{
		"username": strings.TrimSpace(username),
		"password": password,
	}, &res)
	if err != nil {
		return err
	}
	if strings.TrimSpace(res.Token) == "" {
		return errors.New("登录响应缺少 token")
	}
	if !res.IsAdmin && !strings.EqualFold(res.Role, "admin") {
		return fmt.Errorf("当前账号角色为 %q，需要 admin 权限", res.Role)
	}
	c.mu.Lock()
	c.authToken = res.Token
	c.mu.Unlock()
	return nil
}

// RemoteServerItem 对应 internal/ops/remote_servers.go listRemoteServerRows 返回字段。
type RemoteServerItem struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	Status          string `json:"status"`
	IPAddress       string `json:"ip_address"`
	Domain          string `json:"domain"`
	XrayRunning     bool   `json:"xray_running"`
	XrayVersion     string `json:"xray_version"`
	ListenPort      int    `json:"listen_port"`
	TrafficLimit    int64  `json:"traffic_limit"`
	TrafficResetDay int    `json:"traffic_reset_day"`
	Region          string `json:"region"`
	Remark          string `json:"remark"`
	SortOrder       int    `json:"sort_order"`
	ProviderName    string `json:"provider_name"`
}

// ListRemotesResponse 是 list-remotes（op abbb8019e9a4d16e）的响应结构。
type ListRemotesResponse struct {
	Success bool               `json:"success"`
	Servers []RemoteServerItem `json:"servers"`
}

// ListRemotes 列出当前面板的全部远程服务器。
func (c *Client) ListRemotes(ctx context.Context) (ListRemotesResponse, error) {
	var res ListRemotesResponse
	err := c.CallRPC(ctx, rpcPathAdmin, opListRemotes, nil, &res)
	return res, err
}

// CreateRemoteRequest 是 create-remote（op 9b1c0de01a2b3c4d）的请求结构。
type CreateRemoteRequest struct {
	Name      string `json:"name"`
	IPAddress string `json:"ip_address,omitempty"`
	Domain    string `json:"domain,omitempty"`
	Region    string `json:"region,omitempty"`
	Remark    string `json:"remark,omitempty"`
}

// CreateRemoteResponse 是 create-remote 返回的一次性凭据与服务器信息。
type CreateRemoteResponse struct {
	Success    bool   `json:"success"`
	ServerID   int64  `json:"server_id"`
	Name       string `json:"name"`
	Token      string `json:"token"`
	AgentToken string `json:"agent_token"`
}

// CreateRemote 新建远程服务器并返回一次性 token / agent_token。
func (c *Client) CreateRemote(ctx context.Context, req CreateRemoteRequest) (CreateRemoteResponse, error) {
	var res CreateRemoteResponse
	err := c.CallRPC(ctx, rpcPathAdmin, opCreateRemote, req, &res)
	return res, err
}

// DeleteRemoteRequest 是 delete-remote（op a809bbb17af94ee3）的请求结构。
type DeleteRemoteRequest struct {
	ID             int64 `json:"id"`
	DeleteNodes    bool  `json:"delete_nodes,omitempty"`
	UninstallAgent bool  `json:"uninstall_agent,omitempty"`
}

// DeleteRemoteResponse 是 delete-remote 的响应结构。
type DeleteRemoteResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	ID      int64  `json:"id"`
}

// DeleteRemote 删除指定 ID 的远程服务器。
func (c *Client) DeleteRemote(ctx context.Context, req DeleteRemoteRequest) (DeleteRemoteResponse, error) {
	var res DeleteRemoteResponse
	err := c.CallRPC(ctx, rpcPathAdmin, opDeleteRemote, req, &res)
	return res, err
}
