package main

import (
	"context"
	"path/filepath"
	"testing"

	"mmwx-oss/internal/config"
	"mmwx-oss/internal/storage"
)

func setupSyntheticSourceDB(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	srcDir := t.TempDir()

	cfg, err := config.Load(srcDir, "")
	if err != nil {
		t.Fatalf("config.Load(src) error: %v", err)
	}
	store, err := storage.Open(ctx, cfg.Database)
	if err != nil {
		t.Fatalf("storage.Open(src) error: %v", err)
	}
	defer func() { _ = store.Close() }()

	if _, err := store.Migrate(ctx); err != nil {
		t.Fatalf("store.Migrate(src) error: %v", err)
	}

	stmts := []string{
		`INSERT INTO packages (id, name, description, traffic_limit_bytes, cycle_days) VALUES (1, 'Pro', 'Test pkg', 107374182400, 30);`,
		`INSERT INTO users (username, password_hash, email, role, is_active, package_id, totp_secret, totp_enabled, recovery_codes)
		 VALUES ('alice', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'alice@example.com', 'user', 1, 1, 'SECRET_TOTP', 1, '["code1"]');`,
		`INSERT INTO user_tokens (username, token, user_short_code) VALUES ('alice', 'sub-uuid-1234', 'abc');`,
		`INSERT INTO remote_servers (id, name, token, pull_token, agent_token, ip_address)
		 VALUES (10, 'sg-node-1', 'prod-server-secret', 'prod-pull-secret', 'prod-agent-secret', '1.2.3.4');`,
		`INSERT INTO nodes (id, username, raw_url, node_name, protocol, parsed_config, clash_config, server_id)
		 VALUES (100, 'alice', 'vless://uuid@1.2.3.4:443', 'SG 01', 'vless', '{}', '{}', 10);`,
		`INSERT INTO subscribe_files (id, name, url, filename, type) VALUES (1, 'clash', 'https://example.com/sub', 'clash.yaml', 'create');`,
		`INSERT INTO user_package_assignments (id, username, package_id, status, is_primary, short_code)
		 VALUES (50, 'alice', 1, 'active', 1, 'sc50');`,
		`INSERT INTO package_assignment_inbound_configs (id, assignment_id, username, server_id, inbound_tag, protocol, email, credential_json)
		 VALUES (200, 50, 'alice', 10, 'vless-in', 'vless', 'alice@example.com', '{"id":"uuid-1"}');`,
		`INSERT INTO package_assignment_subaccounts (id, assignment_id, username, routed_node_id, email, credential_json)
		 VALUES (300, 50, 'alice', 100, 'alice-sub@example.com', '{"id":"uuid-2"}');`,
		`INSERT INTO package_assignment_billing_emails (assignment_id, email)
		 VALUES (50, 'alice@example.com');`,
		// Sensitive tables that must be skipped:
		`INSERT INTO sessions (token, username, expires_at) VALUES ('login-sess-token', 'alice', datetime('now', '+7 days'));`,
		`INSERT INTO user_api_tokens (id, username, name, token_hash) VALUES (1, 'alice', 'cli', 'sha256-hash');`,
		`INSERT INTO open_api_keys (id, name, key_id, secret) VALUES (1, 'ci', 'kid', 'ksecret');`,
		`INSERT INTO firewall_tokens (username, token) VALUES ('alice', 'fw-secret');`,
		`INSERT INTO webauthn_credentials (id, username, credential_id, credential) VALUES (1, 'alice', 'cred-1', '{}');`,
		`INSERT INTO dns_providers (id, name, provider_type, credentials) VALUES (1, 'cf', 'cloudflare', '{"api_token":"secret"}');`,
		`INSERT INTO certificates (id, domain, email, cert_pem, key_pem) VALUES (1, 'example.com', 'admin@example.com', 'CERT', 'PRIVKEY');`,
		`INSERT INTO notify_channels (id, name, type, params) VALUES (1, 'tg', 'telegram', '{"bot_token":"secret"}');`,
	}
	for _, s := range stmts {
		if _, err := store.DB.ExecContext(ctx, s); err != nil {
			t.Fatalf("seed source sql failed (%s): %v", s, err)
		}
	}

	return filepath.Join(srcDir, config.DefaultSQLiteFile)
}

func TestRunFullImportRedactsSecretsAndIsIdempotent(t *testing.T) {
	ctx := context.Background()
	srcPath := setupSyntheticSourceDB(t)
	targetDir := t.TempDir()

	report, err := Run(ctx, Options{
		SourcePath: srcPath,
		TargetDir:  targetDir,
	})
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if report.ForeignKeyViolations != 0 {
		t.Fatalf("expected 0 FK violations, got %d", report.ForeignKeyViolations)
	}
	if report.TotalSourceRows != report.TotalImportedRows || report.TotalImportedRows != report.TotalTargetRows {
		t.Fatalf("row count mismatch: source=%d imported=%d target=%d",
			report.TotalSourceRows, report.TotalImportedRows, report.TotalTargetRows)
	}

	// Open target DB to verify sensitive redactions & skipped tables.
	cfg, err := config.Load(targetDir, "")
	if err != nil {
		t.Fatalf("config.Load(target) error: %v", err)
	}
	dstStore, err := storage.Open(ctx, cfg.Database)
	if err != nil {
		t.Fatalf("storage.Open(target) error: %v", err)
	}
	defer func() { _ = dstStore.Close() }()

	var pwHash, totpSecret, recoveryCodes string
	var totpEnabled int
	if err := dstStore.DB.QueryRowContext(
		ctx,
		`SELECT password_hash, totp_secret, totp_enabled, recovery_codes FROM users WHERE username = 'alice'`,
	).Scan(&pwHash, &totpSecret, &totpEnabled, &recoveryCodes); err != nil {
		t.Fatalf("query imported user error: %v", err)
	}
	if pwHash != "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy" {
		t.Fatalf("expected bcrypt password_hash preserved, got %q", pwHash)
	}
	if totpSecret != "" || totpEnabled != 0 || recoveryCodes != "" {
		t.Fatalf("expected 2FA secrets cleared, got secret=%q enabled=%d codes=%q", totpSecret, totpEnabled, recoveryCodes)
	}

	var srvToken, pullToken, agentToken string
	if err := dstStore.DB.QueryRowContext(
		ctx,
		`SELECT token, pull_token, agent_token FROM remote_servers WHERE id = 10`,
	).Scan(&srvToken, &pullToken, &agentToken); err != nil {
		t.Fatalf("query imported remote_server error: %v", err)
	}
	if srvToken != "__redacted_token_1__" || pullToken != "__redacted_pull_token_1__" || agentToken != "__redacted_agent_token_1__" {
		t.Fatalf("expected remote_servers credentials redacted, got token=%q pull=%q agent=%q", srvToken, pullToken, agentToken)
	}

	for _, secTable := range []string{"sessions", "user_api_tokens", "open_api_keys", "firewall_tokens", "webauthn_credentials", "dns_providers", "certificates", "notify_channels"} {
		cnt, err := countTableRows(ctx, dstStore.DB, secTable, "")
		if err != nil {
			t.Fatalf("count %s error: %v", secTable, err)
		}
		if cnt != 0 {
			t.Fatalf("expected security table %s to have 0 rows, got %d", secTable, cnt)
		}
	}

	// Idempotent second run on the same target directory.
	report2, err := Run(ctx, Options{
		SourcePath: srcPath,
		TargetDir:  targetDir,
	})
	if err != nil {
		t.Fatalf("second Run() error: %v", err)
	}
	if len(report2.NewlyAppliedMigrations) != 0 {
		t.Fatalf("expected 0 newly applied migrations on re-run, got %v", report2.NewlyAppliedMigrations)
	}
	if report2.TotalTargetRows != report.TotalTargetRows {
		t.Fatalf("expected identical target rows on re-run: first=%d second=%d", report.TotalTargetRows, report2.TotalTargetRows)
	}
}

func TestRunSelectedTablesRespectsSecuritySkip(t *testing.T) {
	ctx := context.Background()
	srcPath := setupSyntheticSourceDB(t)
	targetDir := t.TempDir()

	report, err := Run(ctx, Options{
		SourcePath: srcPath,
		TargetDir:  targetDir,
		Tables:     []string{"packages", "users", "sessions"},
	})
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if len(report.Tables) != 2 {
		t.Fatalf("expected 2 migrated tables (packages, users), got %d", len(report.Tables))
	}
	if len(report.Skipped) != 1 || report.Skipped[0].Table != "sessions" {
		t.Fatalf("expected sessions in Skipped, got %+v", report.Skipped)
	}
}
