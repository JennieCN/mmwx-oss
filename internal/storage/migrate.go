package storage

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"mmwx-oss/migrations"
)

const createSchemaMigrationsSQL = `
CREATE TABLE IF NOT EXISTS schema_migrations (
	version TEXT PRIMARY KEY,
	applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);`

// Migrate runs all embedded SQL migrations in lexicographical order.
func (s *Store) Migrate(ctx context.Context) ([]string, error) {
	return s.MigrateFromFS(ctx, migrations.FS)
}

// MigrateFromFS runs all *.sql migrations from the given fs.FS in order.
// It is idempotent: already-recorded versions in schema_migrations are skipped.
func (s *Store) MigrateFromFS(ctx context.Context, fsys fs.FS) ([]string, error) {
	if s == nil || s.DB == nil {
		return nil, fmt.Errorf("store is not initialized")
	}
	if s.Driver != "sqlite" {
		// TODO: Add PostgreSQL dialect migration runner when pgx driver is enabled.
		return nil, fmt.Errorf("%w: cannot run migrations for driver %q", ErrPostgresNotImplemented, s.Driver)
	}

	if _, err := s.DB.ExecContext(ctx, createSchemaMigrationsSQL); err != nil {
		return nil, fmt.Errorf("ensure schema_migrations: %w", err)
	}

	entries, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		return nil, fmt.Errorf("glob migrations: %w", err)
	}
	sort.Strings(entries)

	var newlyApplied []string
	for _, name := range entries {
		version := strings.TrimSuffix(filepath.Base(name), ".sql")
		applied, err := s.isMigrationApplied(ctx, version)
		if err != nil {
			return newlyApplied, err
		}
		if applied {
			continue
		}

		raw, err := fs.ReadFile(fsys, name)
		if err != nil {
			return newlyApplied, fmt.Errorf("read migration %s: %w", name, err)
		}
		if err := s.applyMigrationTx(ctx, version, string(raw)); err != nil {
			return newlyApplied, fmt.Errorf("apply migration %s: %w", name, err)
		}
		newlyApplied = append(newlyApplied, version)
	}
	return newlyApplied, nil
}

// ExecuteAlterSQLIdempotent executes an ALTER/incremental SQL script directly
// (outside schema_migrations tracking) while tolerating SQLite's "duplicate column name"
// error so 0002-style incremental scripts are safe on re-execution.
func (s *Store) ExecuteAlterSQLIdempotent(ctx context.Context, sqlText string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, stmt := range splitSQLStatements(sqlText) {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			if isIgnorableAlterErr(stmt, err) {
				continue
			}
			return fmt.Errorf("exec %q: %w", truncateSQL(stmt), err)
		}
	}
	return tx.Commit()
}

func (s *Store) isMigrationApplied(ctx context.Context, version string) (bool, error) {
	var exists int
	err := s.DB.QueryRowContext(
		ctx,
		`SELECT 1 FROM schema_migrations WHERE version = ? LIMIT 1`,
		version,
	).Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check migration %s: %w", version, err)
	}
	return true, nil
}

func (s *Store) applyMigrationTx(ctx context.Context, version, sqlText string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, stmt := range splitSQLStatements(sqlText) {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			if isIgnorableAlterErr(stmt, err) {
				continue
			}
			return fmt.Errorf("exec %q: %w", truncateSQL(stmt), err)
		}
	}

	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO schema_migrations (version) VALUES (?)`,
		version,
	); err != nil {
		return fmt.Errorf("record migration %s: %w", version, err)
	}
	return tx.Commit()
}

func isIgnorableAlterErr(stmt string, err error) bool {
	if err == nil {
		return false
	}
	upperStmt := strings.ToUpper(strings.TrimSpace(stmt))
	if strings.HasPrefix(upperStmt, "ALTER TABLE") && strings.Contains(upperStmt, "ADD COLUMN") {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "duplicate column name") {
			return true
		}
	}
	return false
}

func truncateSQL(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 80 {
		return s[:77] + "..."
	}
	return s
}

// splitSQLStatements splits a SQL script into individual statements while respecting
// string literals, line comments (--), and CREATE TRIGGER ... BEGIN ... END; blocks.
func splitSQLStatements(sqlText string) []string {
	var stmts []string
	var cur strings.Builder

	inSingle := false
	inDouble := false
	inTriggerBody := false

	lines := strings.Split(sqlText, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inSingle && !inDouble && (trimmed == "" || strings.HasPrefix(trimmed, "--")) {
			continue
		}

		for i := 0; i < len(line); i++ {
			ch := line[i]
			if inSingle {
				cur.WriteByte(ch)
				if ch == '\'' {
					if i+1 < len(line) && line[i+1] == '\'' {
						cur.WriteByte(line[i+1])
						i++
					} else {
						inSingle = false
					}
				}
				continue
			}
			if inDouble {
				cur.WriteByte(ch)
				if ch == '"' {
					if i+1 < len(line) && line[i+1] == '"' {
						cur.WriteByte(line[i+1])
						i++
					} else {
						inDouble = false
					}
				}
				continue
			}

			if ch == '-' && i+1 < len(line) && line[i+1] == '-' {
				break
			}
			if ch == '\'' {
				inSingle = true
				cur.WriteByte(ch)
				continue
			}
			if ch == '"' {
				inDouble = true
				cur.WriteByte(ch)
				continue
			}

			if ch == ';' {
				bufUpper := strings.ToUpper(cur.String())
				if !inTriggerBody && strings.Contains(bufUpper, "CREATE TRIGGER") && strings.Contains(bufUpper, "BEGIN") {
					inTriggerBody = true
				}
				if inTriggerBody {
					cur.WriteByte(ch)
					if strings.HasSuffix(strings.TrimSpace(bufUpper), "END") {
						inTriggerBody = false
						stmt := strings.TrimSpace(cur.String())
						if stmt != "" && stmt != ";" {
							stmts = append(stmts, stmt)
						}
						cur.Reset()
					}
					continue
				}
				stmt := strings.TrimSpace(cur.String())
				if stmt != "" {
					stmts = append(stmts, stmt)
				}
				cur.Reset()
				continue
			}

			cur.WriteByte(ch)
		}
		if cur.Len() > 0 {
			cur.WriteByte('\n')
		}
	}

	if rem := strings.TrimSpace(cur.String()); rem != "" {
		stmts = append(stmts, rem)
	}
	return stmts
}
