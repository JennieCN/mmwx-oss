package agentws

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http/httptest"
	"testing"
)

// TestLoadOrCreateSigningKeyPersistenceAndKeyExchange 验证签名私钥首次生成并落库、
// 重启后加载一致，且注入到 Server 后 key_exchange 响应携带可被 master_public_key 验签的非空签名。
func TestLoadOrCreateSigningKeyPersistenceAndKeyExchange(t *testing.T) {
	ctx := context.Background()
	db := openMigratedTestDB(t)

	// 首次启动：应生成 Ed25519 私钥并持久化私钥与公钥到 system_settings
	priv1, err := LoadOrCreateSigningKey(ctx, db)
	if err != nil {
		t.Fatalf("首次 LoadOrCreateSigningKey 失败: %v", err)
	}
	if len(priv1) != ed25519.PrivateKeySize {
		t.Fatalf("期望 Ed25519 私钥长度为 %d，实际 %d", ed25519.PrivateKeySize, len(priv1))
	}

	var storedPrivB64, storedPubB64 string
	if err := db.QueryRowContext(ctx, `SELECT value FROM system_settings WHERE key = ?`, SettingMasterSigningPrivateKey).Scan(&storedPrivB64); err != nil {
		t.Fatalf("查询落库签名私钥失败: %v", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT value FROM system_settings WHERE key = ?`, SettingMasterPublicKey).Scan(&storedPubB64); err != nil {
		t.Fatalf("查询落库主控公钥失败: %v", err)
	}

	storedPubBytes, err := base64.StdEncoding.DecodeString(storedPubB64)
	if err != nil || len(storedPubBytes) != ed25519.PublicKeySize {
		t.Fatalf("落库 master_public_key 无效: len=%d err=%v", len(storedPubBytes), err)
	}
	wantPub := priv1.Public().(ed25519.PublicKey)
	if !bytes.Equal(storedPubBytes, wantPub) {
		t.Fatalf("落库 master_public_key 与私钥派生公钥不一致")
	}

	// 模拟重启再次启动：应从 DB 加载同一把私钥
	priv2, err := LoadOrCreateSigningKey(ctx, db)
	if err != nil {
		t.Fatalf("重启后 LoadOrCreateSigningKey 失败: %v", err)
	}
	if !bytes.Equal(priv1, priv2) {
		t.Fatalf("重启后加载的签名私钥与首次生成不一致")
	}

	// 将加载到的私钥注入 Agent WS Server，验证 key_exchange 响应签名非空且可被落库公钥验证
	srv := NewServer(db)
	srv.SigningPrivKey = priv2
	defer srv.Close()

	ts := httptest.NewServer(srv)
	defer ts.Close()

	c, _, err := dialTestWS(t, ts.URL, RequiredUserAgent, "10.10.0.1")
	if err != nil {
		t.Fatalf("连接 Agent WS 失败: %v", err)
	}
	defer c.Close()

	agentPriv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("生成探针临时 X25519 密钥失败: %v", err)
	}
	if err := c.sendFrame(FrameKeyExchange, KeyExchangePayload{
		AgentEphemeralPub: base64.StdEncoding.EncodeToString(agentPriv.PublicKey().Bytes()),
	}); err != nil {
		t.Fatalf("发送 key_exchange 失败: %v", err)
	}

	f, err := c.readFrame()
	if err != nil || f.Type != FrameKeyExchangeResp {
		t.Fatalf("期望收到 key_exchange_resp，实际 frame=%+v err=%v", f, err)
	}
	var kxResp KeyExchangeRespPayload
	if err := json.Unmarshal(f.Payload, &kxResp); err != nil {
		t.Fatalf("解析 key_exchange_resp 失败: %v", err)
	}
	if kxResp.Signature == "" {
		t.Fatalf("期望 key_exchange_resp.signature 非空")
	}
	masterPubBytes, err := base64.StdEncoding.DecodeString(kxResp.MasterEphemeralPub)
	if err != nil || len(masterPubBytes) != 32 {
		t.Fatalf("master_ephemeral_pub 无效: len=%d err=%v", len(masterPubBytes), err)
	}
	sigBytes, err := base64.StdEncoding.DecodeString(kxResp.Signature)
	if err != nil || len(sigBytes) != ed25519.SignatureSize {
		t.Fatalf("signature 解码失败或长度异常: len=%d err=%v", len(sigBytes), err)
	}
	if !ed25519.Verify(ed25519.PublicKey(storedPubBytes), masterPubBytes, sigBytes) {
		t.Fatalf("使用 system_settings.master_public_key 验签 key_exchange_resp 失败")
	}
}

// TestLoadOrCreateSigningKeyEdgeCases 验证边界情况：空库报错、损坏密文报错、32 字节 Seed 兼容并同步公钥。
func TestLoadOrCreateSigningKeyEdgeCases(t *testing.T) {
	ctx := context.Background()

	// 场景 1：db 为 nil 必须显式返回错误
	if _, err := LoadOrCreateSigningKey(ctx, nil); err == nil {
		t.Fatalf("db 为 nil 时应返回错误")
	}

	// 场景 2：库中存储损坏的 Base64 或非法长度私钥时应返回错误，避免静默轮换主控身份
	db := openMigratedTestDB(t)
	if _, err := db.ExecContext(ctx, `
		INSERT INTO system_settings (key, value, updated_at)
		VALUES (?, 'not-valid-base64!!!', CURRENT_TIMESTAMP)`,
		SettingMasterSigningPrivateKey,
	); err != nil {
		t.Fatalf("写入损坏测试数据失败: %v", err)
	}
	if _, err := LoadOrCreateSigningKey(ctx, db); err == nil {
		t.Fatalf("损坏的私钥数据应返回错误")
	}

	// 场景 3：库中存储 32 字节 Ed25519 Seed 时应正常展开为 64 字节私钥并同步 master_public_key
	dbSeed := openMigratedTestDB(t)
	wantPub, wantPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("生成 Ed25519 密钥失败: %v", err)
	}
	seedB64 := base64.StdEncoding.EncodeToString(wantPriv.Seed())
	if _, err := dbSeed.ExecContext(ctx, `
		INSERT INTO system_settings (key, value, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)`,
		SettingMasterSigningPrivateKey, seedB64,
	); err != nil {
		t.Fatalf("写入 Seed 失败: %v", err)
	}
	loadedPriv, err := LoadOrCreateSigningKey(ctx, dbSeed)
	if err != nil {
		t.Fatalf("从 32 字节 Seed 加载私钥失败: %v", err)
	}
	if !bytes.Equal(loadedPriv, wantPriv) {
		t.Fatalf("从 Seed 展开的私钥不匹配")
	}
	var syncedPubB64 string
	if err := dbSeed.QueryRowContext(ctx, `SELECT value FROM system_settings WHERE key = ?`, SettingMasterPublicKey).Scan(&syncedPubB64); err != nil {
		t.Fatalf("读取同步后的 master_public_key 失败: %v", err)
	}
	if syncedPubB64 != base64.StdEncoding.EncodeToString(wantPub) {
		t.Fatalf("同步的 master_public_key 不匹配: got=%q", syncedPubB64)
	}
}
