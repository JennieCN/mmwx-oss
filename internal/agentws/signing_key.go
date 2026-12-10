package agentws

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

const (
	// SettingMasterSigningPrivateKey 是 system_settings 表中存储主控 Agent WS Ed25519 签名私钥（标准 Base64）的键名。
	SettingMasterSigningPrivateKey = "master_signing_private_key"
	// SettingMasterPublicKey 是 system_settings 表中存储主控 Ed25519 公钥（标准 Base64）的键名，与配对凭据接口共用。
	SettingMasterPublicKey = "master_public_key"
)

// LoadOrCreateSigningKey 从 system_settings 加载用于 Agent WS key_exchange 签名的 Ed25519 私钥；
// 首次启动不存在时自动生成并原子落库私钥与对应 master_public_key，确保重启后主控身份一致。
func LoadOrCreateSigningKey(ctx context.Context, db *sql.DB) (ed25519.PrivateKey, error) {
	if db == nil {
		return nil, errors.New("加载签名私钥失败: 数据库连接为空")
	}

	var rawPriv string
	err := db.QueryRowContext(ctx, `SELECT value FROM system_settings WHERE key = ?`, SettingMasterSigningPrivateKey).Scan(&rawPriv)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("查询签名私钥失败: %w", err)
	}

	if err == nil && strings.TrimSpace(rawPriv) != "" {
		priv, parseErr := decodeEd25519PrivateKey(rawPriv)
		if parseErr != nil {
			return nil, fmt.Errorf("解析已落库签名私钥失败: %w", parseErr)
		}
		if syncErr := ensureMasterPublicKey(ctx, db, priv.Public().(ed25519.PublicKey)); syncErr != nil {
			return nil, syncErr
		}
		return priv, nil
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("生成 Ed25519 签名密钥对失败: %w", err)
	}
	privB64 := base64.StdEncoding.EncodeToString(priv)
	pubB64 := base64.StdEncoding.EncodeToString(pub)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("开启持久化签名密钥事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := upsertSystemSetting(ctx, tx, SettingMasterSigningPrivateKey, privB64); err != nil {
		return nil, fmt.Errorf("写入签名私钥失败: %w", err)
	}
	if err := upsertSystemSetting(ctx, tx, SettingMasterPublicKey, pubB64); err != nil {
		return nil, fmt.Errorf("写入主控公钥失败: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("提交签名密钥事务失败: %w", err)
	}
	return priv, nil
}

// decodeEd25519PrivateKey 解析标准 Base64 编码的 64 字节私钥或 32 字节 Seed。
func decodeEd25519PrivateKey(raw string) (ed25519.PrivateKey, error) {
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(raw))
	if err != nil {
		return nil, err
	}
	switch len(decoded) {
	case ed25519.PrivateKeySize:
		return ed25519.PrivateKey(decoded), nil
	case ed25519.SeedSize:
		return ed25519.NewKeyFromSeed(decoded), nil
	default:
		return nil, fmt.Errorf("非法的 Ed25519 私钥字节长度 %d", len(decoded))
	}
}

// ensureMasterPublicKey 保证 system_settings 中的 master_public_key 与当前签名私钥派生公钥一致。
func ensureMasterPublicKey(ctx context.Context, db *sql.DB, pub ed25519.PublicKey) error {
	wantPubB64 := base64.StdEncoding.EncodeToString(pub)
	var curPub string
	err := db.QueryRowContext(ctx, `SELECT value FROM system_settings WHERE key = ?`, SettingMasterPublicKey).Scan(&curPub)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("查询主控公钥失败: %w", err)
	}
	if err == nil && strings.TrimSpace(curPub) == wantPubB64 {
		return nil
	}
	if err := upsertSystemSetting(ctx, db, SettingMasterPublicKey, wantPubB64); err != nil {
		return fmt.Errorf("同步主控公钥失败: %w", err)
	}
	return nil
}

type sqlExecer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func upsertSystemSetting(ctx context.Context, exec sqlExecer, key, value string) error {
	_, err := exec.ExecContext(ctx, `
		INSERT INTO system_settings (key, value, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP`,
		key, value,
	)
	return err
}
