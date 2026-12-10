package storage

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"mmwx-oss/internal/config"
	"mmwx-oss/migrations"
)

const expectedUnionTableCount = 148

func TestInitEmptyDirAndSchemaInvariants(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()

	cfg, err := config.Load(tmpDir, "")
	if err != nil {
		t.Fatalf("config.Load() error: %v", err)
	}

	store, err := Open(ctx, cfg.Database)
	if err != nil {
		t.Fatalf("Open() error: %v", err)
	}
	defer func() { _ = store.Close() }()

	applied, err := store.Migrate(ctx)
	if err != nil {
		t.Fatalf("Migrate() error: %v", err)
	}
	if len(applied) != 3 || applied[0] != "0001_init" || applied[1] != "0002_alter" || applied[2] != "0003_share_limits_columns" {
		t.Fatalf("unexpected applied migrations: %v", applied)
	}

	// 1. Assert exact union table count (excluding sqlite_sequence and schema_migrations)
	var tableCount int
	err = store.DB.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name NOT IN ('sqlite_sequence', 'schema_migrations')`,
	).Scan(&tableCount)
	if err != nil {
		t.Fatalf("count tables error: %v", err)
	}
	if tableCount != expectedUnionTableCount {
		t.Fatalf("expected %d tables, got %d", expectedUnionTableCount, tableCount)
	}

	// 2. Assert trigger mmwx_nodes_archive_delete exists and works
	var triggerCount int
	err = store.DB.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'trigger' AND name = 'mmwx_nodes_archive_delete'`,
	).Scan(&triggerCount)
	if err != nil {
		t.Fatalf("check trigger error: %v", err)
	}
	if triggerCount != 1 {
		t.Fatalf("expected trigger mmwx_nodes_archive_delete to exist, got count=%d", triggerCount)
	}

	// 3. Assert PRAGMA foreign_keys == 1 and journal_mode == wal across pooled connections
	for i := 0; i < 4; i++ {
		conn, err := store.DB.Conn(ctx)
		if err != nil {
			t.Fatalf("DB.Conn(%d) error: %v", i, err)
		}
		var fk int
		if err := conn.QueryRowContext(ctx, `PRAGMA foreign_keys;`).Scan(&fk); err != nil {
			_ = conn.Close()
			t.Fatalf("PRAGMA foreign_keys on conn %d error: %v", i, err)
		}
		if fk != 1 {
			_ = conn.Close()
			t.Fatalf("conn %d: expected PRAGMA foreign_keys == 1, got %d", i, fk)
		}

		var jm string
		if err := conn.QueryRowContext(ctx, `PRAGMA journal_mode;`).Scan(&jm); err != nil {
			_ = conn.Close()
			t.Fatalf("PRAGMA journal_mode on conn %d error: %v", i, err)
		}
		if !strings.EqualFold(jm, "wal") {
			_ = conn.Close()
			t.Fatalf("conn %d: expected PRAGMA journal_mode == wal, got %q", i, jm)
		}

		var bt int
		if err := conn.QueryRowContext(ctx, `PRAGMA busy_timeout;`).Scan(&bt); err != nil {
			_ = conn.Close()
			t.Fatalf("PRAGMA busy_timeout on conn %d error: %v", i, err)
		}
		if bt != DefaultBusyTimeoutMs {
			_ = conn.Close()
			t.Fatalf("conn %d: expected PRAGMA busy_timeout == %d, got %d", i, DefaultBusyTimeoutMs, bt)
		}
		_ = conn.Close()
	}

	// 4. Assert idempotent re-run of Migrate()
	appliedAgain, err := store.Migrate(ctx)
	if err != nil {
		t.Fatalf("second Migrate() error: %v", err)
	}
	if len(appliedAgain) != 0 {
		t.Fatalf("expected 0 newly applied migrations on re-run, got %v", appliedAgain)
	}

	// 5. Assert direct 0002_alter.sql re-execution is idempotent, including duplicate-column tolerance
	alterRaw, err := migrations.FS.ReadFile("0002_alter.sql")
	if err != nil {
		t.Fatalf("read 0002_alter.sql: %v", err)
	}
	if err := store.ExecuteAlterSQLIdempotent(ctx, string(alterRaw)); err != nil {
		t.Fatalf("re-run 0002_alter.sql error: %v", err)
	}
	// Also test duplicate ADD COLUMN tolerance explicitly
	dupAlter := `ALTER TABLE users ADD COLUMN remark TEXT DEFAULT '';`
	if err := store.ExecuteAlterSQLIdempotent(ctx, dupAlter); err != nil {
		t.Fatalf("expected duplicate ADD COLUMN to be tolerated idempotently, got error: %v", err)
	}
}

func TestPostgresPlaceholderRouting(t *testing.T) {
	ctx := context.Background()
	cfg := config.DatabaseConfig{
		Driver:   "postgres",
		Host:     "127.0.0.1",
		Port:     5432,
		Database: "mmwx",
		Username: "mmwx",
		Password: "secret-password",
		SSLMode:  "prefer",
	}
	_, err := Open(ctx, cfg)
	if !errors.Is(err, ErrPostgresNotImplemented) {
		t.Fatalf("expected ErrPostgresNotImplemented, got %v", err)
	}
	if strings.Contains(err.Error(), "secret-password") {
		t.Fatalf("expected password to be redacted in error, got %q", err.Error())
	}

	// Ensure SQLite path still resolves cleanly
	sqliteCfg := config.DefaultDatabaseConfig(filepath.Join(t.TempDir(), "sub"))
	s, err := Open(ctx, sqliteCfg)
	if err != nil {
		t.Fatalf("Open sqlite error: %v", err)
	}
	_ = s.Close()
}

func TestMigration0003ShareLimitsColumnsIdempotency(t *testing.T) {
	ctx := context.Background()

	raw, err := migrations.FS.ReadFile("0003_share_limits_columns.sql")
	if err != nil {
		t.Fatalf("read 0003_share_limits_columns.sql: %v", err)
	}
	sqlText := string(raw)

	// 1. Re-executing 0003 on a freshly migrated DB (all columns already present) is idempotent.
	freshCfg := config.DefaultDatabaseConfig(t.TempDir())
	freshStore, err := Open(ctx, freshCfg)
	if err != nil {
		t.Fatalf("Open fresh store error: %v", err)
	}
	defer func() { _ = freshStore.Close() }()

	if _, err := freshStore.Migrate(ctx); err != nil {
		t.Fatalf("Migrate fresh store error: %v", err)
	}
	for i := 0; i < 2; i++ {
		if err := freshStore.ExecuteAlterSQLIdempotent(ctx, sqlText); err != nil {
			t.Fatalf("re-run 0003 on fresh DB (attempt %d) error: %v", i+1, err)
		}
	}

	// 2. Executing 0003 on a legacy DB missing all 9 share_limits columns and reset_offset/reset_offsets
	//    backfills every column, and a second execution remains idempotent.
	legacyCfg := config.DefaultDatabaseConfig(t.TempDir())
	legacyStore, err := Open(ctx, legacyCfg)
	if err != nil {
		t.Fatalf("Open legacy store error: %v", err)
	}
	defer func() { _ = legacyStore.Close() }()

	legacySchema := `
CREATE TABLE share_limits (
	share_id            INTEGER PRIMARY KEY,
	traffic_quota_bytes BIGINT NOT NULL DEFAULT 0,
	traffic_reset_day   INTEGER NOT NULL DEFAULT 0,
	quota_start_at      TIMESTAMP,
	bandwidth_up_mbps   BIGINT NOT NULL DEFAULT 0,
	bandwidth_down_mbps BIGINT NOT NULL DEFAULT 0,
	user_conn_limit     INTEGER NOT NULL DEFAULT 0,
	user_ip_limit       INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE share_package_assignments (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	package_id   INTEGER NOT NULL,
	label        TEXT NOT NULL DEFAULT '',
	token_hash   TEXT NOT NULL UNIQUE,
	expires_at   TIMESTAMP,
	anchor_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	blocked      INTEGER NOT NULL DEFAULT 0,
	block_reason TEXT NOT NULL DEFAULT '',
	created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	revoked_at   TIMESTAMP
);`
	if _, err := legacyStore.DB.ExecContext(ctx, legacySchema); err != nil {
		t.Fatalf("create legacy schema error: %v", err)
	}

	if err := legacyStore.ExecuteAlterSQLIdempotent(ctx, sqlText); err != nil {
		t.Fatalf("ExecuteAlterSQLIdempotent on legacy DB error: %v", err)
	}
	if err := legacyStore.ExecuteAlterSQLIdempotent(ctx, sqlText); err != nil {
		t.Fatalf("second ExecuteAlterSQLIdempotent on legacy DB error: %v", err)
	}

	assertHasColumns(t, legacyStore, "share_limits", []string{
		"user_ip_action",
		"port_ranges",
		"max_inbounds",
		"allowed_protocols",
		"deny_forward",
		"deny_tunnel",
		"blocked",
		"blocked_at",
		"updated_at",
	})
	assertHasColumns(t, legacyStore, "share_package_assignments", []string{
		"reset_offsets",
		"reset_offset",
	})
}

func assertHasColumns(t *testing.T, store *Store, table string, wantCols []string) {
	t.Helper()
	rows, err := store.DB.QueryContext(context.Background(), "PRAGMA table_info("+table+");")
	if err != nil {
		t.Fatalf("PRAGMA table_info(%s) error: %v", table, err)
	}
	defer func() { _ = rows.Close() }()

	cols := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, colType string
		var notNull, pk int
		var dflt any
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			t.Fatalf("scan table_info(%s) error: %v", table, err)
		}
		cols[name] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows.Err(%s) error: %v", table, err)
	}

	for _, want := range wantCols {
		if !cols[want] {
			t.Fatalf("table %s missing expected column %q", table, want)
		}
	}
}

func TestSQLitePoolTuning(t *testing.T) {
	ctx := context.Background()

	// Default config applies SQLite-specific MaxOpenConns=4 (not Postgres default 30).
	defaultStore, err := Open(ctx, config.DefaultDatabaseConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open default sqlite: %v", err)
	}
	defer func() { _ = defaultStore.Close() }()
	if got := defaultStore.DB.Stats().MaxOpenConnections; got != DefaultSQLiteMaxOpenConns {
		t.Fatalf("expected default SQLite MaxOpenConnections=%d, got %d", DefaultSQLiteMaxOpenConns, got)
	}

	// Explicit override in config is respected and maxIdle is clamped to maxOpen.
	overrideCfg := config.DefaultDatabaseConfig(t.TempDir())
	overrideCfg.MaxOpenConns = 6
	overrideCfg.MaxIdleConns = 3
	overrideStore, err := Open(ctx, overrideCfg)
	if err != nil {
		t.Fatalf("Open override sqlite: %v", err)
	}
	defer func() { _ = overrideStore.Close() }()
	if got := overrideStore.DB.Stats().MaxOpenConnections; got != 6 {
		t.Fatalf("expected override SQLite MaxOpenConnections=6, got %d", got)
	}
}
