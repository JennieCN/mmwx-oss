package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	tmp := t.TempDir()
	cfg, err := Load(tmp, "")
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.ListenAddr != DefaultListenAddr {
		t.Fatalf("expected ListenAddr %q, got %q", DefaultListenAddr, cfg.ListenAddr)
	}
	if cfg.Database.Driver != "sqlite" {
		t.Fatalf("expected driver sqlite, got %q", cfg.Database.Driver)
	}
	wantPath := filepath.Join(tmp, DefaultSQLiteFile)
	if cfg.Database.Path != wantPath {
		t.Fatalf("expected sqlite path %q, got %q", wantPath, cfg.Database.Path)
	}
	if cfg.Database.EnvironmentOverride {
		t.Fatalf("expected EnvironmentOverride=false")
	}
	if cfg.TLSEnabled() || cfg.TLSCert != "" || cfg.TLSKey != "" {
		t.Fatalf("expected TLS disabled by default, got cert=%q key=%q", cfg.TLSCert, cfg.TLSKey)
	}
}

func TestLoadDatabaseJSONAndEnvOverride(t *testing.T) {
	tmp := t.TempDir()
	jsonPath := filepath.Join(tmp, "database.json")
	content := `{"driver":"postgres","host":"10.0.0.2","port":5433,"database":"custom_db","username":"custom_user","ssl_mode":"require"}`
	if err := os.WriteFile(jsonPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write database.json: %v", err)
	}

	cfg, err := Load(tmp, "0.0.0.0:19000")
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.ListenAddr != "0.0.0.0:19000" {
		t.Fatalf("expected ListenAddr 0.0.0.0:19000, got %q", cfg.ListenAddr)
	}
	if cfg.Database.Driver != "postgres" || cfg.Database.Host != "10.0.0.2" || cfg.Database.Port != 5433 {
		t.Fatalf("unexpected database.json load: %+v", cfg.Database)
	}
	if cfg.Database.EnvironmentOverride {
		t.Fatalf("expected EnvironmentOverride=false when no MMWX_DATABASE_* env set")
	}

	t.Setenv("MMWX_DATABASE_HOST", "192.168.1.50")
	t.Setenv("MMWX_DATABASE_PASSWORD", "s3cr3t")
	cfgEnv, err := Load(tmp, "")
	if err != nil {
		t.Fatalf("Load() with env error: %v", err)
	}
	if !cfgEnv.Database.EnvironmentOverride {
		t.Fatalf("expected EnvironmentOverride=true when MMWX_DATABASE_* env set")
	}
	if cfgEnv.Database.Host != "192.168.1.50" || cfgEnv.Database.Password != "s3cr3t" {
		t.Fatalf("unexpected env override result: %+v", cfgEnv.Database)
	}
}

func TestLoadTLSFlagsAndEnvOverride(t *testing.T) {
	tmp := t.TempDir()

	// Default: TLS disabled when neither flags nor env vars are provided.
	t.Setenv("MMWX_TLS_CERT", "")
	t.Setenv("MMWX_TLS_KEY", "")
	cfgDefault, err := LoadWithOptions(LoadOptions{DataDir: tmp})
	if err != nil {
		t.Fatalf("LoadWithOptions default error: %v", err)
	}
	if cfgDefault.TLSEnabled() || cfgDefault.TLSCert != "" || cfgDefault.TLSKey != "" {
		t.Fatalf("expected TLS disabled by default, got cert=%q key=%q", cfgDefault.TLSCert, cfgDefault.TLSKey)
	}

	// Environment variables enable TLS when both are provided.
	t.Setenv("MMWX_TLS_CERT", "/env/cert.pem")
	t.Setenv("MMWX_TLS_KEY", "/env/key.pem")
	cfgEnv, err := LoadWithOptions(LoadOptions{DataDir: tmp})
	if err != nil {
		t.Fatalf("LoadWithOptions env error: %v", err)
	}
	if !cfgEnv.TLSEnabled() || cfgEnv.TLSCert != "/env/cert.pem" || cfgEnv.TLSKey != "/env/key.pem" {
		t.Fatalf("unexpected env TLS config: cert=%q key=%q", cfgEnv.TLSCert, cfgEnv.TLSKey)
	}

	// Explicit flag overrides take precedence over environment variables.
	cfgFlag, err := LoadWithOptions(LoadOptions{
		DataDir: tmp,
		TLSCert: "/flag/cert.pem",
		TLSKey:  "/flag/key.pem",
	})
	if err != nil {
		t.Fatalf("LoadWithOptions flag override error: %v", err)
	}
	if !cfgFlag.TLSEnabled() || cfgFlag.TLSCert != "/flag/cert.pem" || cfgFlag.TLSKey != "/flag/key.pem" {
		t.Fatalf("unexpected flag override TLS config: cert=%q key=%q", cfgFlag.TLSCert, cfgFlag.TLSKey)
	}
}

func TestLoadTLSRequiresPair(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("MMWX_TLS_CERT", "")
	t.Setenv("MMWX_TLS_KEY", "")

	if _, err := LoadWithOptions(LoadOptions{DataDir: tmp, TLSCert: "/only/cert.pem"}); err == nil {
		t.Fatalf("expected error when only --tls-cert is provided")
	}
	if _, err := LoadWithOptions(LoadOptions{DataDir: tmp, TLSKey: "/only/key.pem"}); err == nil {
		t.Fatalf("expected error when only --tls-key is provided")
	}

	t.Setenv("MMWX_TLS_CERT", "/env/only-cert.pem")
	if _, err := LoadWithOptions(LoadOptions{DataDir: tmp}); err == nil {
		t.Fatalf("expected error when only MMWX_TLS_CERT is set")
	}

	t.Setenv("MMWX_TLS_CERT", "")
	t.Setenv("MMWX_TLS_KEY", "/env/only-key.pem")
	if _, err := LoadWithOptions(LoadOptions{DataDir: tmp}); err == nil {
		t.Fatalf("expected error when only MMWX_TLS_KEY is set")
	}
}
