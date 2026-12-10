package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	DefaultListenAddr   = "127.0.0.1:12889"
	DefaultDataDir      = "./data"
	DefaultDriver       = "sqlite"
	DefaultSQLiteFile   = "mmwx.db"
	DefaultPGHost       = "127.0.0.1"
	DefaultPGPort       = 5432
	DefaultPGDatabase   = "mmwx"
	DefaultPGUsername   = "mmwx"
	DefaultPGSSLMode    = "prefer"
	DefaultMaxOpenConns = 30
	DefaultMaxIdleConns = 10
)

// DatabaseConfig mirrors the MMWX v0.6.3 database.json & MMWX_DATABASE_* contract.
type DatabaseConfig struct {
	Driver              string `json:"driver"`
	Path                string `json:"path,omitempty"`
	Host                string `json:"host,omitempty"`
	Port                int    `json:"port,omitempty"`
	Database            string `json:"database,omitempty"`
	Username            string `json:"username,omitempty"`
	Password            string `json:"password,omitempty"`
	SSLMode             string `json:"ssl_mode,omitempty"`
	MaxOpenConns        int    `json:"max_open_conns,omitempty"`
	MaxIdleConns        int    `json:"max_idle_conns,omitempty"`
	EnvironmentOverride bool   `json:"environment_override,omitempty"`
}

// Config holds top-level application configuration.
type Config struct {
	DataDir    string
	ListenAddr string
	TLSCert    string
	TLSKey     string
	Database   DatabaseConfig
}

// TLSEnabled reports whether TLS certificate and key paths are configured.
func (c Config) TLSEnabled() bool {
	return c.TLSCert != "" && c.TLSKey != ""
}

// LoadOptions specifies explicit CLI overrides for LoadWithOptions.
type LoadOptions struct {
	DataDir    string
	ListenAddr string
	TLSCert    string
	TLSKey     string
}

// DefaultDatabaseConfig returns the default SQLite-backed database configuration for dataDir.
func DefaultDatabaseConfig(dataDir string) DatabaseConfig {
	return DatabaseConfig{
		Driver:       DefaultDriver,
		Path:         filepath.Join(dataDir, DefaultSQLiteFile),
		Host:         DefaultPGHost,
		Port:         DefaultPGPort,
		Database:     DefaultPGDatabase,
		Username:     DefaultPGUsername,
		SSLMode:      DefaultPGSSLMode,
		MaxOpenConns: DefaultMaxOpenConns,
		MaxIdleConns: DefaultMaxIdleConns,
	}
}

// Load resolves configuration from environment variables and <dataDir>/database.json.
// Explicit overrides (if non-empty) take precedence for dataDir and listenAddr.
func Load(dataDirOverride, listenAddrOverride string) (*Config, error) {
	return LoadWithOptions(LoadOptions{
		DataDir:    dataDirOverride,
		ListenAddr: listenAddrOverride,
	})
}

// LoadWithOptions resolves configuration from explicit options, environment variables,
// and <dataDir>/database.json.
func LoadWithOptions(opts LoadOptions) (*Config, error) {
	dataDir := strings.TrimSpace(opts.DataDir)
	if dataDir == "" {
		dataDir = strings.TrimSpace(os.Getenv("MMWX_DATA_DIR"))
	}
	if dataDir == "" {
		dataDir = DefaultDataDir
	}

	listenAddr := strings.TrimSpace(opts.ListenAddr)
	if listenAddr == "" {
		listenAddr = strings.TrimSpace(os.Getenv("MMWX_LISTEN_ADDR"))
	}
	if listenAddr == "" {
		listenAddr = DefaultListenAddr
	}

	tlsCert := strings.TrimSpace(opts.TLSCert)
	if tlsCert == "" {
		tlsCert = strings.TrimSpace(os.Getenv("MMWX_TLS_CERT"))
	}
	tlsKey := strings.TrimSpace(opts.TLSKey)
	if tlsKey == "" {
		tlsKey = strings.TrimSpace(os.Getenv("MMWX_TLS_KEY"))
	}
	if (tlsCert == "") != (tlsKey == "") {
		return nil, fmt.Errorf("both --tls-cert/MMWX_TLS_CERT and --tls-key/MMWX_TLS_KEY must be set together")
	}

	dbCfg := DefaultDatabaseConfig(dataDir)

	dbJSONPath := filepath.Join(dataDir, "database.json")
	if raw, err := os.ReadFile(dbJSONPath); err == nil {
		var fileCfg DatabaseConfig
		if err := json.Unmarshal(raw, &fileCfg); err != nil {
			return nil, fmt.Errorf("parse %s: %w", dbJSONPath, err)
		}
		mergeDatabaseConfig(&dbCfg, fileCfg)
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("read %s: %w", dbJSONPath, err)
	}

	if hasDatabaseEnvOverride() {
		dbCfg.EnvironmentOverride = true
		if err := applyDatabaseEnv(&dbCfg); err != nil {
			return nil, err
		}
	}

	if dbCfg.Driver == "" {
		dbCfg.Driver = DefaultDriver
	}
	dbCfg.Driver = strings.ToLower(strings.TrimSpace(dbCfg.Driver))
	if dbCfg.Driver == "postgresql" {
		dbCfg.Driver = "postgres"
	}
	if dbCfg.Driver == "sqlite" && strings.TrimSpace(dbCfg.Path) == "" {
		dbCfg.Path = filepath.Join(dataDir, DefaultSQLiteFile)
	}
	if dbCfg.MaxOpenConns <= 0 {
		dbCfg.MaxOpenConns = DefaultMaxOpenConns
	}
	if dbCfg.MaxIdleConns <= 0 {
		dbCfg.MaxIdleConns = DefaultMaxIdleConns
	}

	return &Config{
		DataDir:    dataDir,
		ListenAddr: listenAddr,
		TLSCert:    tlsCert,
		TLSKey:     tlsKey,
		Database:   dbCfg,
	}, nil
}

func mergeDatabaseConfig(dst *DatabaseConfig, src DatabaseConfig) {
	if src.Driver != "" {
		dst.Driver = src.Driver
	}
	if src.Path != "" {
		dst.Path = src.Path
	}
	if src.Host != "" {
		dst.Host = src.Host
	}
	if src.Port > 0 {
		dst.Port = src.Port
	}
	if src.Database != "" {
		dst.Database = src.Database
	}
	if src.Username != "" {
		dst.Username = src.Username
	}
	if src.Password != "" {
		dst.Password = src.Password
	}
	if src.SSLMode != "" {
		dst.SSLMode = src.SSLMode
	}
	if src.MaxOpenConns > 0 {
		dst.MaxOpenConns = src.MaxOpenConns
	}
	if src.MaxIdleConns > 0 {
		dst.MaxIdleConns = src.MaxIdleConns
	}
}

func hasDatabaseEnvOverride() bool {
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "MMWX_DATABASE_") {
			parts := strings.SplitN(kv, "=", 2)
			if len(parts) == 2 && strings.TrimSpace(parts[1]) != "" {
				return true
			}
		}
	}
	return false
}

func applyDatabaseEnv(cfg *DatabaseConfig) error {
	if v := strings.TrimSpace(os.Getenv("MMWX_DATABASE_DRIVER")); v != "" {
		cfg.Driver = v
	}
	if v := strings.TrimSpace(os.Getenv("MMWX_DATABASE_PATH")); v != "" {
		cfg.Path = v
	}
	if v := strings.TrimSpace(os.Getenv("MMWX_DATABASE_HOST")); v != "" {
		cfg.Host = v
	}
	if v := strings.TrimSpace(os.Getenv("MMWX_DATABASE_PORT")); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p <= 0 {
			return fmt.Errorf("invalid MMWX_DATABASE_PORT %q", v)
		}
		cfg.Port = p
	}
	if v := strings.TrimSpace(os.Getenv("MMWX_DATABASE_NAME")); v != "" {
		cfg.Database = v
	}
	if v := strings.TrimSpace(os.Getenv("MMWX_DATABASE_DATABASE")); v != "" {
		cfg.Database = v
	}
	if v := strings.TrimSpace(os.Getenv("MMWX_DATABASE_USERNAME")); v != "" {
		cfg.Username = v
	}
	if v := strings.TrimSpace(os.Getenv("MMWX_DATABASE_USER")); v != "" {
		cfg.Username = v
	}
	if v, ok := os.LookupEnv("MMWX_DATABASE_PASSWORD"); ok && v != "" {
		cfg.Password = v
	}
	if v := strings.TrimSpace(os.Getenv("MMWX_DATABASE_SSL_MODE")); v != "" {
		cfg.SSLMode = v
	}
	if v := strings.TrimSpace(os.Getenv("MMWX_DATABASE_MAX_OPEN_CONNS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return fmt.Errorf("invalid MMWX_DATABASE_MAX_OPEN_CONNS %q", v)
		}
		cfg.MaxOpenConns = n
	}
	if v := strings.TrimSpace(os.Getenv("MMWX_DATABASE_MAX_IDLE_CONNS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return fmt.Errorf("invalid MMWX_DATABASE_MAX_IDLE_CONNS %q", v)
		}
		cfg.MaxIdleConns = n
	}
	return nil
}

// PostgresDSN builds a PostgreSQL connection string from the config.
func (c DatabaseConfig) PostgresDSN() string {
	host := c.Host
	if host == "" {
		host = DefaultPGHost
	}
	port := c.Port
	if port <= 0 {
		port = DefaultPGPort
	}
	dbName := c.Database
	if dbName == "" {
		dbName = DefaultPGDatabase
	}
	user := c.Username
	if user == "" {
		user = DefaultPGUsername
	}
	sslMode := c.SSLMode
	if sslMode == "" {
		sslMode = DefaultPGSSLMode
	}
	return fmt.Sprintf(
		"host=%s port=%d dbname=%s user=%s password=%s sslmode=%s",
		host, port, dbName, user, c.Password, sslMode,
	)
}
