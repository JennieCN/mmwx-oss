package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mmwx-oss/internal/config"

	_ "modernc.org/sqlite"
)

const (
	DefaultBusyTimeoutMs      = 5000
	DefaultSQLiteMaxOpenConns = 4
	DefaultSQLiteMaxIdleConns = 2
	DefaultSQLiteConnMaxIdle  = 5 * time.Minute
)

var (
	// ErrPostgresNotImplemented is returned when PostgreSQL runtime execution is requested
	// before Phase 1+ PostgreSQL dialect support is wired.
	ErrPostgresNotImplemented = errors.New("postgres driver routing is a placeholder: TODO implement pgx dialect & migrations")
)

// Store wraps the underlying *sql.DB and configuration metadata.
type Store struct {
	DB     *sql.DB
	Driver string
	DSN    string
}

// Open initializes a database connection according to cfg.
// For SQLite, it ensures the parent directory exists and configures per-connection
// pragmas (journal_mode=WAL, busy_timeout=5000, foreign_keys=ON) in the DSN so every
// connection acquired from the pool inherits them.
func Open(ctx context.Context, cfg config.DatabaseConfig) (*Store, error) {
	driver := strings.ToLower(strings.TrimSpace(cfg.Driver))
	if driver == "" {
		driver = config.DefaultDriver
	}

	switch driver {
	case "sqlite":
		if strings.TrimSpace(cfg.Path) == "" {
			return nil, errors.New("sqlite path must not be empty")
		}
		if err := os.MkdirAll(filepath.Dir(cfg.Path), 0o755); err != nil {
			return nil, fmt.Errorf("create sqlite dir: %w", err)
		}
		dsn := buildSQLiteDSN(cfg.Path)
		db, err := sql.Open("sqlite", dsn)
		if err != nil {
			return nil, fmt.Errorf("open sqlite: %w", err)
		}
		maxOpen := cfg.MaxOpenConns
		if maxOpen <= 0 || maxOpen == config.DefaultMaxOpenConns {
			maxOpen = DefaultSQLiteMaxOpenConns
		}
		maxIdle := cfg.MaxIdleConns
		if maxIdle <= 0 || maxIdle == config.DefaultMaxIdleConns {
			maxIdle = DefaultSQLiteMaxIdleConns
		}
		if maxIdle > maxOpen {
			maxIdle = maxOpen
		}
		db.SetMaxOpenConns(maxOpen)
		db.SetMaxIdleConns(maxIdle)
		db.SetConnMaxIdleTime(DefaultSQLiteConnMaxIdle)
		if err := db.PingContext(ctx); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("ping sqlite: %w", err)
		}
		// Explicitly enforce WAL mode on the file (persisted in DB header) and verify pragmas.
		if _, err := db.ExecContext(ctx, "PRAGMA journal_mode = WAL;"); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("enable WAL mode: %w", err)
		}
		return &Store{
			DB:     db,
			Driver: "sqlite",
			DSN:    dsn,
		}, nil

	case "postgres":
		// TODO: Register github.com/jackc/pgx/v5/stdlib and implement PostgreSQL dialect migrations.
		dsn := cfg.PostgresDSN()
		return nil, fmt.Errorf("%w (parsed dsn: %s)", ErrPostgresNotImplemented, redactDSN(dsn))

	default:
		return nil, fmt.Errorf("unsupported database driver %q", cfg.Driver)
	}
}

// Close closes the underlying database pool.
func (s *Store) Close() error {
	if s == nil || s.DB == nil {
		return nil
	}
	return s.DB.Close()
}

// buildSQLiteDSN builds a modernc.org/sqlite DSN with _pragma query parameters so that
// every connection opened by database/sql automatically receives foreign_keys=ON,
// busy_timeout=5000, and journal_mode=WAL.
func buildSQLiteDSN(dbPath string) string {
	u := url.URL{
		Scheme: "file",
		Path:   filepath.ToSlash(dbPath),
	}
	q := url.Values{}
	q.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", DefaultBusyTimeoutMs))
	q.Add("_pragma", "foreign_keys(ON)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "synchronous(NORMAL)")
	u.RawQuery = q.Encode()
	return u.String()
}

func redactDSN(dsn string) string {
	parts := strings.Split(dsn, " ")
	for i, p := range parts {
		if strings.HasPrefix(p, "password=") {
			parts[i] = "password=***"
		}
	}
	return strings.Join(parts, " ")
}
