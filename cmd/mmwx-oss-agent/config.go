package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	// DefaultHeartbeatIntervalSeconds 是默认心跳发送间隔（秒）。
	DefaultHeartbeatIntervalSeconds = 30
)

// Config 定义探针客户端的 JSON 配置结构。
type Config struct {
	MasterURL                string            `json:"master_url"`
	AgentToken               string            `json:"agent_token"`
	MasterPublicKey          string            `json:"master_public_key"`
	TLSInsecure              *bool             `json:"tls_insecure,omitempty"`
	HeartbeatIntervalSeconds int               `json:"heartbeat_interval_seconds,omitempty"`
	PublicIPv4               string            `json:"public_ipv4,omitempty"`
	MasterPubKey             ed25519.PublicKey `json:"-"`
}

// TLSInsecureEnabled 返回是否跳过服务端 TLS 证书校验（默认 true，适配自签证书面板）。
func (c Config) TLSInsecureEnabled() bool {
	if c.TLSInsecure == nil {
		return true
	}
	return *c.TLSInsecure
}

// HeartbeatInterval 返回心跳周期（未配置或非法值回退 30s）。
func (c Config) HeartbeatInterval() time.Duration {
	if c.HeartbeatIntervalSeconds <= 0 {
		return time.Duration(DefaultHeartbeatIntervalSeconds) * time.Second
	}
	return time.Duration(c.HeartbeatIntervalSeconds) * time.Second
}

// LoadConfig 从指定 JSON 文件加载并校验探针配置。
func LoadConfig(path string) (Config, error) {
	if strings.TrimSpace(path) == "" {
		return Config{}, errors.New("配置文件路径不能为空")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("读取配置文件失败: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("解析配置文件 JSON 失败: %w", err)
	}
	if err := cfg.ValidateAndNormalize(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// ValidateAndNormalize 校验配置必填项并解析主控 Ed25519 公钥。
func (c *Config) ValidateAndNormalize() error {
	c.MasterURL = strings.TrimSpace(c.MasterURL)
	c.AgentToken = strings.TrimSpace(c.AgentToken)
	c.MasterPublicKey = strings.TrimSpace(c.MasterPublicKey)
	c.PublicIPv4 = strings.TrimSpace(c.PublicIPv4)

	if c.MasterURL == "" {
		return errors.New("配置项 master_url 不能为空")
	}
	u, err := url.Parse(c.MasterURL)
	if err != nil {
		return fmt.Errorf("配置项 master_url 非法: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "ws" && scheme != "wss" {
		return fmt.Errorf("配置项 master_url 协议必须为 ws 或 wss，实际 %q", u.Scheme)
	}
	if strings.TrimSpace(u.Host) == "" {
		return errors.New("配置项 master_url 缺少主机地址")
	}

	if c.AgentToken == "" {
		return errors.New("配置项 agent_token 不能为空")
	}

	if len(c.MasterPubKey) == ed25519.PublicKeySize {
		return nil
	}
	if c.MasterPublicKey == "" {
		return errors.New("配置项 master_public_key 不能为空（强制验签，禁止空公钥）")
	}
	pubBytes, err := base64.StdEncoding.DecodeString(c.MasterPublicKey)
	if err != nil {
		return fmt.Errorf("解码 master_public_key 失败: %w", err)
	}
	if len(pubBytes) != ed25519.PublicKeySize {
		return fmt.Errorf("master_public_key 长度非法: 期望 %d 字节，实际 %d 字节", ed25519.PublicKeySize, len(pubBytes))
	}
	c.MasterPubKey = ed25519.PublicKey(pubBytes)
	return nil
}
