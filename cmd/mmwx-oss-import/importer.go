package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"mmwx-oss/internal/config"
	"mmwx-oss/internal/storage"

	_ "modernc.org/sqlite"
)

// Options configures a production-to-OSS SQLite import run.
type Options struct {
	SourcePath string
	TargetDir  string
	Tables     []string
}

// TableReport records the migration outcome for a single table.
type TableReport struct {
	Table        string
	RawSourceRows int
	SourceRows   int
	ImportedRows int
	TargetRows   int
	RedactedCols []string
	Note         string
}

// SkippedTable records a table that was intentionally skipped for security or scope reasons.
type SkippedTable struct {
	Table      string
	SourceRows int
	Reason     string
}

// Report summarizes the full import run, row reconciliation, and FK checks.
type Report struct {
	SourcePath             string
	TargetDBPath           string
	NewlyAppliedMigrations []string
	Tables                 []TableReport
	Skipped                []SkippedTable
	TotalSourceRows        int
	TotalImportedRows      int
	TotalTargetRows        int
	ForeignKeyViolations   int
}

type redactorFunc func(rowIdx int) any

type tableRule struct {
	Name         string
	WhereClause  string
	RedactedCols map[string]redactorFunc // column -> redactor
	Note         string
}

// defaultBusinessTables lists all user, package, node, subscription, forward, and
// active traffic tables in parent-before-child topological order.
var defaultBusinessTables = []tableRule{
	{Name: "system_config"},
	{Name: "system_settings"},
	{Name: "packages"},
	{
		Name: "users",
		RedactedCols: map[string]redactorFunc{
			"totp_secret":    func(int) any { return "" },
			"totp_enabled":   func(int) any { return 0 },
			"recovery_codes": func(int) any { return "" },
		},
		Note: "bcrypt password_hash preserved; 2FA secrets cleared",
	},
	{Name: "user_tokens", Note: "subscription tokens & short codes preserved"},
	{Name: "user_settings"},
	{Name: "user_outbounds"},
	{Name: "routing_rule_presets"},
	{Name: "external_subscriptions"},
	{Name: "proxy_provider_configs"},
	{
		Name: "remote_servers",
		RedactedCols: map[string]redactorFunc{
			"token":       func(i int) any { return fmt.Sprintf("__redacted_token_%d__", i) },
			"pull_token":  func(i int) any { return fmt.Sprintf("__redacted_pull_token_%d__", i) },
			"agent_token": func(i int) any { return fmt.Sprintf("__redacted_agent_token_%d__", i) },
		},
		Note: "server metadata preserved for FK integrity; agent/pull tokens redacted to unique placeholders",
	},
	{Name: "server_groups"},
	{Name: "server_group_members"},
	{Name: "server_return_routes"},
	{Name: "server_unlocks"},
	{Name: "nodes"},
	{Name: "node_unlocks"},
	{Name: "subscribe_files"},
	{Name: "custom_rules"},
	{Name: "custom_rule_applications"},
	{Name: "user_subscriptions"},
	{Name: "user_merged_subscriptions"},
	{Name: "subscription_links"},
	{Name: "user_package_assignments"},
	{Name: "user_package_overlays"},
	{
		Name:        "package_assignment_inbound_configs",
		WhereClause: "EXISTS (SELECT 1 FROM remote_servers rs WHERE rs.id = server_id)",
		Note:        "orphan rows referencing deleted remote_servers excluded for FK integrity",
	},
	{Name: "package_assignment_subaccounts"},
	{Name: "package_assignment_billing_emails"},
	{Name: "package_assignment_traffic_carry"},
	{Name: "user_subaccounts"},
	{Name: "user_inbound_configs"},
	{Name: "forward_chains"},
	{Name: "forward_chain_nodes"},
	{Name: "forward_chain_hops"},
	{Name: "forward_chain_server_addrs"},
	{Name: "forward_groups"},
	{Name: "forward_group_members"},
	{Name: "forward_user_ports"},
	{Name: "forward_server_lan_addrs"},
	{Name: "user_traffic"},
	{Name: "user_traffic_cycle_carry"},
	{Name: "user_traffic_records"},
	{Name: "user_email_traffic"},
	{Name: "node_traffic"},
}

// securitySkippedTables maps sensitive auth/token/credential tables that must never be migrated.
var securitySkippedTables = map[string]string{
	"sessions":             "登录 session token 不迁移（新面板要求重新登录）",
	"user_api_tokens":      "用户 API 登录令牌不迁移（新面板需重新签发）",
	"open_api_keys":        "OpenAPI 密钥与 secret 不迁移（留待新面板重新配置）",
	"firewall_tokens":      "防火墙认证 token 不迁移（需新面板重新下发）",
	"webauthn_credentials": "WebAuthn/Passkey 凭据绑定域名与设备，不迁移（需重新绑定）",
	"dns_providers":        "DNS 服务商 API 凭据暂不迁移（留待下阶段安全迁移方案）",
	"certificates":         "TLS 私钥与证书暂不迁移（留待下阶段安全迁移方案）",
	"notify_channels":      "通知渠道 Bot/Webhook 密钥暂不迁移（留待下阶段安全迁移方案）",
	"mesh_accounts":        "Mesh 账户凭据暂不迁移（留待下阶段安全迁移方案）",
	"federated_servers":    "联邦服务器凭据暂不迁移（留待下阶段安全迁移方案）",
}

// Run executes the schema migration on target, imports allowed tables in topological order,
// reconciles row counts, and verifies PRAGMA foreign_key_check.
func Run(ctx context.Context, opts Options) (*Report, error) {
	if strings.TrimSpace(opts.SourcePath) == "" {
		return nil, errors.New("--source must not be empty")
	}
	if strings.TrimSpace(opts.TargetDir) == "" {
		return nil, errors.New("--target must not be empty")
	}
	if _, err := os.Stat(opts.SourcePath); err != nil {
		return nil, fmt.Errorf("stat source db %s: %w", opts.SourcePath, err)
	}

	srcDB, err := openReadOnlySQLite(ctx, opts.SourcePath)
	if err != nil {
		return nil, fmt.Errorf("open source db: %w", err)
	}
	defer func() { _ = srcDB.Close() }()

	cfg, err := config.Load(opts.TargetDir, "")
	if err != nil {
		return nil, fmt.Errorf("load target config: %w", err)
	}
	store, err := storage.Open(ctx, cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("open target db: %w", err)
	}
	defer func() { _ = store.Close() }()

	applied, err := store.Migrate(ctx)
	if err != nil {
		return nil, fmt.Errorf("migrate target db: %w", err)
	}

	report := &Report{
		SourcePath:             opts.SourcePath,
		TargetDBPath:           cfg.Database.Path,
		NewlyAppliedMigrations: applied,
	}

	plan, skipped, err := buildMigrationPlan(ctx, srcDB, opts.Tables)
	if err != nil {
		return nil, err
	}
	report.Skipped = skipped

	tx, err := store.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin target tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Allow INSERT OR REPLACE on parent rows during idempotent re-runs while still
	// enforcing all foreign keys at COMMIT and via PRAGMA foreign_key_check.
	if _, err := tx.ExecContext(ctx, `PRAGMA defer_foreign_keys = ON;`); err != nil {
		return nil, fmt.Errorf("defer foreign keys: %w", err)
	}

	for _, rule := range plan {
		tr, err := migrateTable(ctx, srcDB, tx, rule)
		if err != nil {
			return nil, fmt.Errorf("migrate table %s: %w", rule.Name, err)
		}
		report.Tables = append(report.Tables, tr)
		report.TotalSourceRows += tr.SourceRows
		report.TotalImportedRows += tr.ImportedRows
	}

	if violations, err := checkForeignKeys(ctx, tx); err != nil {
		return nil, fmt.Errorf("pre-commit foreign_key_check: %w", err)
	} else if len(violations) > 0 {
		return nil, fmt.Errorf("pre-commit foreign_key_check failed (%d violations): %v", len(violations), violations)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit import tx: %w", err)
	}

	// Reconcile target row counts after commit.
	for i := range report.Tables {
		tr := &report.Tables[i]
		cnt, err := countTableRows(ctx, store.DB, tr.Table, "")
		if err != nil {
			return nil, fmt.Errorf("count target rows %s: %w", tr.Table, err)
		}
		tr.TargetRows = cnt
		report.TotalTargetRows += cnt
		if tr.SourceRows != tr.ImportedRows {
			return nil, fmt.Errorf("row count mismatch on %s: source=%d imported=%d", tr.Table, tr.SourceRows, tr.ImportedRows)
		}
		if tr.TargetRows < tr.ImportedRows {
			return nil, fmt.Errorf("target row count smaller than imported on %s: imported=%d target=%d", tr.Table, tr.ImportedRows, tr.TargetRows)
		}
	}

	violations, err := checkForeignKeys(ctx, store.DB)
	if err != nil {
		return nil, fmt.Errorf("foreign_key_check: %w", err)
	}
	report.ForeignKeyViolations = len(violations)
	if len(violations) > 0 {
		return report, fmt.Errorf("foreign_key_check failed with %d violations (first: %s)", len(violations), violations[0])
	}

	return report, nil
}

func openReadOnlySQLite(ctx context.Context, dbPath string) (*sql.DB, error) {
	absPath, err := filepath.Abs(dbPath)
	if err != nil {
		return nil, err
	}
	u := url.URL{
		Scheme: "file",
		Path:   filepath.ToSlash(absPath),
	}
	q := url.Values{}
	q.Add("mode", "ro")
	q.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", storage.DefaultBusyTimeoutMs))
	u.RawQuery = q.Encode()

	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func buildMigrationPlan(ctx context.Context, srcDB *sql.DB, requested []string) ([]tableRule, []SkippedTable, error) {
	var skipped []SkippedTable

	// Record all security-skipped tables present in source DB.
	secNames := make([]string, 0, len(securitySkippedTables))
	for name := range securitySkippedTables {
		secNames = append(secNames, name)
	}
	sort.Strings(secNames)

	reqSet := make(map[string]bool)
	for _, t := range requested {
		t = strings.TrimSpace(t)
		if t != "" {
			reqSet[t] = true
		}
	}

	for _, name := range secNames {
		if len(reqSet) > 0 && !reqSet[name] {
			continue
		}
		exists, err := tableExists(ctx, srcDB, name)
		if err != nil {
			return nil, nil, err
		}
		if !exists {
			continue
		}
		cnt, err := countTableRows(ctx, srcDB, name, "")
		if err != nil {
			return nil, nil, err
		}
		skipped = append(skipped, SkippedTable{
			Table:      name,
			SourceRows: cnt,
			Reason:     securitySkippedTables[name],
		})
	}

	ruleMap := make(map[string]tableRule, len(defaultBusinessTables))
	for _, r := range defaultBusinessTables {
		ruleMap[r.Name] = r
	}

	var plan []tableRule
	if len(reqSet) == 0 {
		for _, r := range defaultBusinessTables {
			exists, err := tableExists(ctx, srcDB, r.Name)
			if err != nil {
				return nil, nil, err
			}
			if exists {
				plan = append(plan, r)
			}
		}
		return plan, skipped, nil
	}

	// Preserve topological order for known default tables, then append any extra
	// explicitly requested non-security tables.
	added := make(map[string]bool)
	for _, r := range defaultBusinessTables {
		if !reqSet[r.Name] {
			continue
		}
		exists, err := tableExists(ctx, srcDB, r.Name)
		if err != nil {
			return nil, nil, err
		}
		if !exists {
			return nil, nil, fmt.Errorf("requested table %q does not exist in source db", r.Name)
		}
		plan = append(plan, r)
		added[r.Name] = true
	}
	for name := range reqSet {
		if added[name] {
			continue
		}
		if _, isSec := securitySkippedTables[name]; isSec {
			continue
		}
		exists, err := tableExists(ctx, srcDB, name)
		if err != nil {
			return nil, nil, err
		}
		if !exists {
			return nil, nil, fmt.Errorf("requested table %q does not exist in source db", name)
		}
		plan = append(plan, tableRule{Name: name})
	}

	return plan, skipped, nil
}

func migrateTable(ctx context.Context, srcDB *sql.DB, dstTx *sql.Tx, rule tableRule) (TableReport, error) {
	tr := TableReport{
		Table: rule.Name,
		Note:  rule.Note,
	}

	srcCols, err := getTableColumns(ctx, srcDB, rule.Name)
	if err != nil {
		return tr, err
	}
	dstCols, err := getTableColumns(ctx, dstTx, rule.Name)
	if err != nil {
		return tr, err
	}
	srcSet := make(map[string]bool, len(srcCols))
	for _, c := range srcCols {
		srcSet[c] = true
	}

	var cols []string
	for _, c := range dstCols {
		if srcSet[c] {
			cols = append(cols, c)
		}
	}
	if len(cols) == 0 {
		return tr, fmt.Errorf("no overlapping columns between source and target for %s", rule.Name)
	}

	rawCnt, err := countTableRows(ctx, srcDB, rule.Name, "")
	if err != nil {
		return tr, err
	}
	tr.RawSourceRows = rawCnt

	cnt, err := countTableRows(ctx, srcDB, rule.Name, rule.WhereClause)
	if err != nil {
		return tr, err
	}
	tr.SourceRows = cnt
	if cnt == 0 {
		return tr, nil
	}

	quotedCols := make([]string, len(cols))
	placeholders := make([]string, len(cols))
	redactedIdx := make(map[int]redactorFunc)
	for i, c := range cols {
		quotedCols[i] = quoteIdent(c)
		placeholders[i] = "?"
		if fn, ok := rule.RedactedCols[c]; ok {
			redactedIdx[i] = fn
			tr.RedactedCols = append(tr.RedactedCols, c)
		}
	}

	selectSQL := fmt.Sprintf("SELECT %s FROM %s", strings.Join(quotedCols, ", "), quoteIdent(rule.Name))
	if rule.WhereClause != "" {
		selectSQL += " WHERE " + rule.WhereClause
	}
	insertSQL := fmt.Sprintf(
		"INSERT OR REPLACE INTO %s (%s) VALUES (%s)",
		quoteIdent(rule.Name),
		strings.Join(quotedCols, ", "),
		strings.Join(placeholders, ", "),
	)

	rows, err := srcDB.QueryContext(ctx, selectSQL)
	if err != nil {
		return tr, err
	}
	defer func() { _ = rows.Close() }()

	stmt, err := dstTx.PrepareContext(ctx, insertSQL)
	if err != nil {
		return tr, err
	}
	defer func() { _ = stmt.Close() }()

	vals := make([]any, len(cols))
	scanPtrs := make([]any, len(cols))
	for i := range vals {
		scanPtrs[i] = &vals[i]
	}

	rowIdx := 0
	for rows.Next() {
		rowIdx++
		if err := rows.Scan(scanPtrs...); err != nil {
			return tr, err
		}
		for idx, fn := range redactedIdx {
			vals[idx] = fn(rowIdx)
		}
		if _, err := stmt.ExecContext(ctx, vals...); err != nil {
			return tr, err
		}
		tr.ImportedRows++
	}
	if err := rows.Err(); err != nil {
		return tr, err
	}

	return tr, nil
}

type queryable interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func tableExists(ctx context.Context, q queryable, table string) (bool, error) {
	var exists int
	err := q.QueryRowContext(
		ctx,
		`SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ? LIMIT 1`,
		table,
	).Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func countTableRows(ctx context.Context, q queryable, table, whereClause string) (int, error) {
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s", quoteIdent(table))
	if whereClause != "" {
		query += " WHERE " + whereClause
	}
	var cnt int
	err := q.QueryRowContext(ctx, query).Scan(&cnt)
	return cnt, err
}

func getTableColumns(ctx context.Context, q queryable, table string) ([]string, error) {
	rows, err := q.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(%s)", quoteIdent(table)))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var cols []string
	for rows.Next() {
		var cid int
		var name, colType string
		var notNull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			return nil, err
		}
		cols = append(cols, name)
	}
	return cols, rows.Err()
}

func checkForeignKeys(ctx context.Context, q queryable) ([]string, error) {
	rows, err := q.QueryContext(ctx, `PRAGMA foreign_key_check`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var violations []string
	for rows.Next() {
		var table, parent string
		var rowid, fkid int
		if err := rows.Scan(&table, &rowid, &parent, &fkid); err != nil {
			return nil, err
		}
		violations = append(violations, fmt.Sprintf("table=%s rowid=%d parent=%s fkid=%d", table, rowid, parent, fkid))
	}
	return violations, rows.Err()
}

func quoteIdent(ident string) string {
	return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
}
