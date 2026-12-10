package childmode

import (
	"os"
	"strings"

	"mmwx-oss/internal/config"
)

const (
	// DefaultChildListenAddr is the default HTTP listen address in child mode
	// (matching SPEC-3 / SPEC-8 child agent listen port 23889).
	DefaultChildListenAddr = "127.0.0.1:23889"
	DefaultXrayConfigPath  = "/usr/local/etc/xray/config.json"
	DefaultNginxConfigPath = "/etc/nginx/nginx.conf"
)

// Config holds runtime configuration for MMWX_MODE=child.
type Config struct {
	ListenAddr       string
	ChildAPIToken    string
	MasterURL        string
	MasterToken      string
	AgentToken       string
	ConnectionMode   string
	DataDir          string
	XrayConfigPath   string
	XrayAllowedDirs  []string
	NginxConfigPath  string
	NginxAllowedDirs []string
	CertAllowedDirs  []string
}

// ResolveConfig builds a childmode.Config from the top-level app config and
// MMWX_* child environment variables.
func ResolveConfig(appCfg *config.Config) Config {
	dataDir := config.DefaultDataDir
	listenAddr := ""
	if appCfg != nil {
		if strings.TrimSpace(appCfg.DataDir) != "" {
			dataDir = appCfg.DataDir
		}
		// Only honor appCfg.ListenAddr if explicitly overridden via flag or MMWX_LISTEN_ADDR.
		if strings.TrimSpace(appCfg.ListenAddr) != "" && appCfg.ListenAddr != config.DefaultListenAddr {
			listenAddr = appCfg.ListenAddr
		}
	}

	if listenAddr == "" {
		if v := strings.TrimSpace(os.Getenv("MMWX_CHILD_LISTEN_ADDR")); v != "" {
			listenAddr = v
		} else if p := strings.TrimSpace(os.Getenv("LISTEN_PORT")); p != "" {
			if strings.Contains(p, ":") {
				listenAddr = p
			} else {
				listenAddr = "127.0.0.1:" + p
			}
		} else {
			listenAddr = DefaultChildListenAddr
		}
	}

	connMode := strings.TrimSpace(os.Getenv("MMWX_CONNECTION_MODE"))
	if connMode == "" {
		connMode = "websocket"
	}

	masterToken := strings.TrimSpace(os.Getenv("MMWX_MASTER_TOKEN"))
	agentToken := strings.TrimSpace(os.Getenv("MMWX_AGENT_TOKEN"))
	if agentToken == "" {
		agentToken = masterToken
	}

	return Config{
		ListenAddr:       listenAddr,
		ChildAPIToken:    strings.TrimSpace(os.Getenv("MMWX_CHILD_API_TOKEN")),
		MasterURL:        strings.TrimSpace(os.Getenv("MMWX_MASTER_URL")),
		MasterToken:      masterToken,
		AgentToken:       agentToken,
		ConnectionMode:   connMode,
		DataDir:          dataDir,
		XrayConfigPath:   DefaultXrayConfigPath,
		XrayAllowedDirs:  []string{"/usr/local/etc/xray", "/etc/xray", "/opt/xray"},
		NginxConfigPath:  DefaultNginxConfigPath,
		NginxAllowedDirs: []string{"/etc/nginx", "/usr/local/nginx/conf"},
		CertAllowedDirs:  []string{"/etc/ssl", "/etc/nginx/ssl", "/etc/xray/cert", "/usr/local/etc/xray"},
	}
}
