package scheduler

import (
	"context"
	"database/sql"
	"io/fs"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"mmwx-oss/migrations"

	_ "modernc.org/sqlite"
)

func openInMemorySchedulerDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open(:memory:): %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })

	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		t.Fatalf("fs.ReadDir(migrations.FS): %v", err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		raw, err := fs.ReadFile(migrations.FS, name)
		if err != nil {
			t.Fatalf("read migration %s: %v", name, err)
		}
		if _, err := db.Exec(string(raw)); err != nil {
			if strings.Contains(err.Error(), "duplicate column name") {
				continue
			}
			t.Fatalf("exec migration %s: %v", name, err)
		}
	}
	return db
}

type mockProber struct {
	mu   sync.Mutex
	reqs []ProbeRequest
}

func (m *mockProber) Probe(_ context.Context, req ProbeRequest) (ProbeResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reqs = append(m.reqs, req)
	return ProbeResult{
		Skipped: false,
		Probed:  len(req.Targets),
		Detail:  "mocked",
	}, nil
}

func (m *mockProber) Requests() []ProbeRequest {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]ProbeRequest, len(m.reqs))
	copy(out, m.reqs)
	return out
}

func TestAllSpecTasksRegisteredAndValid(t *testing.T) {
	store := struct{ DB *sql.DB }{DB: openInMemorySchedulerDB(t)}
	sched := NewScheduler(store.DB, WithAllSpecTasks())

	tasks := sched.Tasks()
	if len(tasks) != 72 {
		t.Fatalf("expected 72 registered tasks (74 - 2 skipped), got %d", len(tasks))
	}

	seenNames := make(map[string]bool, len(tasks))
	seenSpecIDs := make(map[int]string, len(tasks))
	modeCounts := make(map[string]int)

	for _, ti := range tasks {
		if ti.Name == "" {
			t.Fatalf("task has empty name: %+v", ti)
		}
		if seenNames[ti.Name] {
			t.Fatalf("duplicate task name: %q", ti.Name)
		}
		seenNames[ti.Name] = true

		if ti.SpecID < 1 || ti.SpecID > 74 {
			t.Fatalf("task %q has out-of-range SpecID %d", ti.Name, ti.SpecID)
		}
		if ti.SpecID == 55 || ti.SpecID == 67 {
			t.Fatalf("forbidden SpecID %d (%q) must not be registered", ti.SpecID, ti.Name)
		}
		if prev, dup := seenSpecIDs[ti.SpecID]; dup {
			t.Fatalf("duplicate SpecID %d between %q and %q", ti.SpecID, prev, ti.Name)
		}
		seenSpecIDs[ti.SpecID] = ti.Name

		if ti.Subsystem == "" {
			t.Fatalf("task %q (#%d) missing Subsystem", ti.Name, ti.SpecID)
		}
		if ti.Tier != TierMinute && ti.Tier != TierHour && ti.Tier != TierDay {
			t.Fatalf("task %q (#%d) invalid Tier %q", ti.Name, ti.SpecID, ti.Tier)
		}
		if ti.Interval <= 0 {
			t.Fatalf("task %q (#%d) non-positive Interval %v", ti.Name, ti.SpecID, ti.Interval)
		}
		switch ti.Mode {
		case ModeSQL, ModeProbe, ModeNoop:
			modeCounts[ti.Mode]++
		default:
			t.Fatalf("task %q (#%d) invalid Mode %q", ti.Name, ti.SpecID, ti.Mode)
		}
		if ti.Mode == ModeNoop && ti.TODO == "" {
			t.Fatalf("noop task %q (#%d) must document TODO", ti.Name, ti.SpecID)
		}
	}

	for id := 1; id <= 74; id++ {
		if id == 55 || id == 67 {
			if _, ok := seenSpecIDs[id]; ok {
				t.Fatalf("SpecID %d should be skipped", id)
			}
			continue
		}
		if _, ok := seenSpecIDs[id]; !ok {
			t.Fatalf("missing SpecID %d", id)
		}
	}

	t.Logf("Registered 72 tasks: sql=%d probe=%d noop=%d skipped=2",
		modeCounts[ModeSQL], modeCounts[ModeProbe], modeCounts[ModeNoop])
}

func TestTrafficSubsystemSQLTasks(t *testing.T) {
	store := struct{ DB *sql.DB }{DB: openInMemorySchedulerDB(t)}
	ctx := context.Background()
	now := time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)
	clk := newMockClock(now)

	sched := NewScheduler(store.DB, WithClock(clk), WithAllSpecTasks())

	// Seed server & snapshots
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO remote_servers (id, name, token, status, system_rx_cycle, system_tx_cycle)
		VALUES (1, 's1', 'tok1', 'connected', 100, 200)`); err != nil {
		t.Fatalf("seed remote_servers: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO node_traffic_snapshots (server_id, tag, type, date, uplink, downlink)
		VALUES (1, 'vmess-1', 'inbound', '2026-12-09', 500, 1500)`); err != nil {
		t.Fatalf("seed node_traffic_snapshots: %v", err)
	}

	// #8 traffic_audit_hourly: insert row with wrong day & hod
	targetHour := time.Date(2026, 12, 9, 14, 0, 0, 0, time.UTC).Unix() / 3600
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO traffic_audit_hourly (server_id, hour, username, inbound_tag, outbound_tag, host, day, hod, visits, uplink, downlink)
		VALUES (1, ?, 'u1', 'in1', 'out1', 'example.com', '1999-01-01', 99, 1, 10, 20)`, targetHour); err != nil {
		t.Fatalf("seed traffic_audit_hourly: %v", err)
	}
	if err := sched.RunOnce(ctx, "traffic_audit_hourly"); err != nil {
		t.Fatalf("RunOnce traffic_audit_hourly: %v", err)
	}
	var gotDay string
	var gotHod int
	if err := store.DB.QueryRowContext(ctx, `SELECT day, hod FROM traffic_audit_hourly WHERE hour = ?`, targetHour).Scan(&gotDay, &gotHod); err != nil {
		t.Fatalf("query traffic_audit_hourly: %v", err)
	}
	if gotDay != "2026-12-09" || gotHod != 14 {
		t.Fatalf("expected day=2026-12-09 hod=14, got day=%s hod=%d", gotDay, gotHod)
	}

	// #4 traffic_ledger_peaks_prune: old (>30d) vs recent
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO user_conn_ip_history (username, server_id, node_id, ip, first_seen, last_seen, hits) VALUES
		('u1', 1, 1, '1.1.1.1', '2026-10-01 00:00:00', '2026-10-01 00:00:00', 1),
		('u1', 1, 1, '2.2.2.2', '2026-12-09 10:00:00', '2026-12-09 10:00:00', 1)`); err != nil {
		t.Fatalf("seed user_conn_ip_history: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO user_speed_peaks (username, server_id, node_id, bucket, peak_up, peak_down, peak_at) VALUES
		('u1', 1, 1, '2026-10-01', 10, 20, '2026-10-01 00:00:00'),
		('u1', 1, 1, '2026-12-09', 30, 40, '2026-12-09 10:00:00')`); err != nil {
		t.Fatalf("seed user_speed_peaks: %v", err)
	}
	if err := sched.RunOnce(ctx, "traffic_ledger_peaks_prune"); err != nil {
		t.Fatalf("RunOnce traffic_ledger_peaks_prune: %v", err)
	}
	var ipCount, peakCount int
	_ = store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_conn_ip_history`).Scan(&ipCount)
	_ = store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_speed_peaks`).Scan(&peakCount)
	if ipCount != 1 || peakCount != 1 {
		t.Fatalf("expected 1 remaining ip/peak row, got ip=%d peak=%d", ipCount, peakCount)
	}

	// #6 traffic_snapshot_backfill + #5 traffic_ledger_daily_audit + #7 system_traffic_offset_resync
	if err := sched.RunOnce(ctx, "traffic_snapshot_backfill"); err != nil {
		t.Fatalf("RunOnce traffic_snapshot_backfill: %v", err)
	}
	var dailyNodes int
	_ = store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM traffic_daily_nodes WHERE date = '2026-12-09'`).Scan(&dailyNodes)
	if dailyNodes != 1 {
		t.Fatalf("expected 1 backfilled traffic_daily_nodes row, got %d", dailyNodes)
	}
	if err := sched.RunOnce(ctx, "traffic_ledger_daily_audit"); err != nil {
		t.Fatalf("RunOnce traffic_ledger_daily_audit: %v", err)
	}
	if err := sched.RunOnce(ctx, "system_traffic_offset_resync"); err != nil {
		t.Fatalf("RunOnce system_traffic_offset_resync: %v", err)
	}
	var sysSnapCount int
	_ = store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM server_system_traffic_snapshots WHERE server_id = 1`).Scan(&sysSnapCount)
	if sysSnapCount != 1 {
		t.Fatalf("expected 1 server_system_traffic_snapshots row, got %d", sysSnapCount)
	}
}

func TestLimitsSubsystemSQLTasks(t *testing.T) {
	store := struct{ DB *sql.DB }{DB: openInMemorySchedulerDB(t)}
	ctx := context.Background()
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	clk := newMockClock(now)

	sched := NewScheduler(store.DB, WithClock(clk), WithAllSpecTasks())

	// #14 auto_limit_events_cleanup
	oldTs := now.Add(-31 * 24 * time.Hour).Unix()
	recentTs := now.Add(-2 * 24 * time.Hour).Unix()
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO auto_limit_events (server_id, event, ts_unix) VALUES
		(1, 'old_evt', ?),
		(1, 'recent_evt', ?)`, oldTs, recentTs); err != nil {
		t.Fatalf("seed auto_limit_events: %v", err)
	}
	if err := sched.RunOnce(ctx, "auto_limit_events_cleanup"); err != nil {
		t.Fatalf("RunOnce auto_limit_events_cleanup: %v", err)
	}
	var evtCount int
	_ = store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM auto_limit_events`).Scan(&evtCount)
	if evtCount != 1 {
		t.Fatalf("expected 1 remaining auto_limit_events row, got %d", evtCount)
	}

	// #12 server_daily_guard
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO remote_servers (id, name, token, status) VALUES (1, 's1', 'tok1', 'connected')`); err != nil {
		t.Fatalf("seed remote_servers: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO server_daily_guard (server_id, enabled, limit_bytes, trigger_percent, resume_percent, state)
		VALUES (1, 1, 1000, 90, 70, '')`); err != nil {
		t.Fatalf("seed server_daily_guard: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO server_traffic_samples (server_id, bucket, uplink, downlink)
		VALUES (1, ?, 450, 500)`, now.Add(-1*time.Hour).Unix()); err != nil {
		t.Fatalf("seed server_traffic_samples: %v", err)
	}
	if err := sched.RunOnce(ctx, "server_daily_guard"); err != nil {
		t.Fatalf("RunOnce server_daily_guard: %v", err)
	}
	var guardState string
	var rollingBytes int64
	if err := store.DB.QueryRowContext(ctx, `SELECT state, rolling_bytes FROM server_daily_guard WHERE server_id = 1`).Scan(&guardState, &rollingBytes); err != nil {
		t.Fatalf("query server_daily_guard: %v", err)
	}
	if guardState != "triggered" || rollingBytes != 950 {
		t.Fatalf("expected triggered/950, got %s/%d", guardState, rollingBytes)
	}
}

func TestReconcileSubsystemSQLTasks(t *testing.T) {
	store := struct{ DB *sql.DB }{DB: openInMemorySchedulerDB(t)}
	ctx := context.Background()
	sched := NewScheduler(store.DB, WithAllSpecTasks())

	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO users (username, password_hash) VALUES ('u1', 'h')`); err != nil {
		t.Fatalf("seed users: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO remote_servers (id, name, token, status) VALUES (1, 's1', 'tok1', 'connected')`); err != nil {
		t.Fatalf("seed remote_servers: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO nodes (id, username, raw_url, node_name, protocol, parsed_config, clash_config, enabled)
		VALUES (1, 'u1', 'vless://x', 'n1', 'vless', '{}', '{}', 1)`); err != nil {
		t.Fatalf("seed nodes: %v", err)
	}

	// #17 orphan_xray_client_cleaner: 1 valid, 1 orphan user, 1 orphan server
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO user_inbound_configs (username, server_id, inbound_tag, protocol, credential_json) VALUES
		('u1', 1, 'in1', 'vless', '{}'),
		('ghost', 1, 'in1', 'vless', '{}'),
		('u1', 999, 'in1', 'vless', '{}')`); err != nil {
		t.Fatalf("seed user_inbound_configs: %v", err)
	}
	if err := sched.RunOnce(ctx, "orphan_xray_client_cleaner"); err != nil {
		t.Fatalf("RunOnce orphan_xray_client_cleaner: %v", err)
	}
	var cfgCount int
	_ = store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_inbound_configs`).Scan(&cfgCount)
	if cfgCount != 1 {
		t.Fatalf("expected 1 valid user_inbound_configs row, got %d", cfgCount)
	}

	// #22, #23, #24 task_runs recording
	for _, name := range []string{"node_tls_fingerprint_backfill", "node_vless_flow_backfill", "routed_builtin_credential_repair"} {
		if err := sched.RunOnce(ctx, name); err != nil {
			t.Fatalf("RunOnce %s: %v", name, err)
		}
	}
	var runsCount int
	_ = store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM task_runs`).Scan(&runsCount)
	if runsCount != 3 {
		t.Fatalf("expected 3 task_runs rows, got %d", runsCount)
	}
}

func TestForwardMeshSubsystemSQLTasks(t *testing.T) {
	store := struct{ DB *sql.DB }{DB: openInMemorySchedulerDB(t)}
	ctx := context.Background()
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	clk := newMockClock(now)

	sched := NewScheduler(store.DB, WithClock(clk), WithAllSpecTasks())

	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO users (username, password_hash) VALUES ('u1', 'h')`); err != nil {
		t.Fatalf("seed users: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO nodes (id, username, raw_url, node_name, protocol, parsed_config, clash_config)
		VALUES (1, 'u1', 'vless://x', 'n1', 'vless', '{}', '{}')`); err != nil {
		t.Fatalf("seed nodes: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO forward_chains (id, name) VALUES (1, 'c1')`); err != nil {
		t.Fatalf("seed forward_chains: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO forward_user_ports (parent_node_id, username, chain_id, port) VALUES
		(1, 'u1', 1, 10001),
		(999, 'u1', 1, 10002)`); err != nil {
		t.Fatalf("seed forward_user_ports: %v", err)
	}
	if err := sched.RunOnce(ctx, "forward_user_port_reconcile"); err != nil {
		t.Fatalf("RunOnce forward_user_port_reconcile: %v", err)
	}
	var portCount int
	_ = store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM forward_user_ports`).Scan(&portCount)
	if portCount != 1 {
		t.Fatalf("expected 1 valid forward_user_ports row, got %d", portCount)
	}

	// #34 forward_probe_metrics_evict
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO forward_hop_metrics (server_id, rule_id, upstream_addr, at) VALUES
		(1, 'r1', '1.1.1.1:443', '2026-11-01 00:00:00'),
		(1, 'r1', '1.1.1.1:443', '2026-12-09 10:00:00')`); err != nil {
		t.Fatalf("seed forward_hop_metrics: %v", err)
	}
	if err := sched.RunOnce(ctx, "forward_probe_metrics_evict"); err != nil {
		t.Fatalf("RunOnce forward_probe_metrics_evict: %v", err)
	}
	var metricCount int
	_ = store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM forward_hop_metrics`).Scan(&metricCount)
	if metricCount != 1 {
		t.Fatalf("expected 1 remaining forward_hop_metrics row, got %d", metricCount)
	}
}

func TestSubFedAndSystemSQLTasks(t *testing.T) {
	store := struct{ DB *sql.DB }{DB: openInMemorySchedulerDB(t)}
	ctx := context.Background()
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	clk := newMockClock(now)

	sched := NewScheduler(store.DB, WithClock(clk), WithAllSpecTasks())

	// #48 share_package_expire_revoke
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO share_package_assignments (id, package_id, token_hash, expires_at) VALUES
		(1, 1, 'hash-expired', '2026-12-09 11:00:00'),
		(2, 1, 'hash-active',  '2026-12-10 12:00:00')`); err != nil {
		t.Fatalf("seed share_package_assignments: %v", err)
	}
	if err := sched.RunOnce(ctx, "share_package_expire_revoke"); err != nil {
		t.Fatalf("RunOnce share_package_expire_revoke: %v", err)
	}
	var blocked1, blocked2 int
	var reason1 string
	_ = store.DB.QueryRowContext(ctx, `SELECT blocked, block_reason FROM share_package_assignments WHERE id = 1`).Scan(&blocked1, &reason1)
	_ = store.DB.QueryRowContext(ctx, `SELECT blocked FROM share_package_assignments WHERE id = 2`).Scan(&blocked2)
	if blocked1 != 1 || reason1 != "expired" || blocked2 != 0 {
		t.Fatalf("unexpected share revoke state: id1=(%d,%q) id2=%d", blocked1, reason1, blocked2)
	}

	// #53 firewall_whitelist_cleanup
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO firewall_whitelist (id, server_id, username, ip, updated_at) VALUES
		(1, 1, 'u1', '1.1.1.1', '2026-10-01 00:00:00'),
		(2, 1, 'u1', '2.2.2.2', '2026-12-08 00:00:00')`); err != nil {
		t.Fatalf("seed firewall_whitelist: %v", err)
	}
	if err := sched.RunOnce(ctx, "firewall_whitelist_cleanup"); err != nil {
		t.Fatalf("RunOnce firewall_whitelist_cleanup: %v", err)
	}
	var fwCount int
	_ = store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM firewall_whitelist`).Scan(&fwCount)
	if fwCount != 1 {
		t.Fatalf("expected 1 remaining firewall_whitelist row, got %d", fwCount)
	}

	// #70 bruteforce_ip_ban_cleanup
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO ip_bans (ip, reason, expires_at, permanent) VALUES
		('10.0.0.1', 'temp-expired', '2026-12-09 11:00:00', 0),
		('10.0.0.2', 'perm-expired', '2026-12-09 11:00:00', 1),
		('10.0.0.3', 'temp-valid',   '2026-12-10 12:00:00', 0)`); err != nil {
		t.Fatalf("seed ip_bans: %v", err)
	}
	if err := sched.RunOnce(ctx, "bruteforce_ip_ban_cleanup"); err != nil {
		t.Fatalf("RunOnce bruteforce_ip_ban_cleanup: %v", err)
	}
	var banCount int
	_ = store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM ip_bans`).Scan(&banCount)
	if banCount != 2 {
		t.Fatalf("expected 2 remaining ip_bans rows (permanent + valid), got %d", banCount)
	}

	// #60 sqlite_wal_checkpoint & #61 database_health_check
	if err := sched.RunOnce(ctx, "sqlite_wal_checkpoint"); err != nil {
		t.Fatalf("RunOnce sqlite_wal_checkpoint: %v", err)
	}
	if err := sched.RunOnce(ctx, "database_health_check"); err != nil {
		t.Fatalf("RunOnce database_health_check: %v", err)
	}
}

func TestInjectableProberAndDefaultNoopProber(t *testing.T) {
	store := struct{ DB *sql.DB }{DB: openInMemorySchedulerDB(t)}
	ctx := context.Background()

	// Seed minimal probe targets
	_, _ = store.DB.ExecContext(ctx, `INSERT INTO remote_servers (id, name, token, status) VALUES (1, 'srv-hk', 't1', 'connected')`)
	_, _ = store.DB.ExecContext(ctx, `INSERT INTO users (username, password_hash) VALUES ('u1', 'h')`)
	_, _ = store.DB.ExecContext(ctx, `INSERT INTO nodes (id, username, raw_url, node_name, protocol, parsed_config, clash_config, enabled, probe_enabled) VALUES (1, 'u1', 'vless://x', 'hk-1', 'vless', '{}', '{}', 1, 1)`)

	// 1. Default Prober (noopProber) must run all probe tasks without error or network call
	defaultSched := NewScheduler(store.DB, WithAllSpecTasks())
	for _, ti := range defaultSched.Tasks() {
		if ti.Mode == ModeProbe {
			if err := defaultSched.RunOnce(ctx, ti.Name); err != nil {
				t.Fatalf("default noopProber failed on %q: %v", ti.Name, err)
			}
		}
	}

	// 2. Custom mockProber receives ProbeRequests for key probe tasks (#31, #36, #38, #39, #41, #42, #45, #57)
	mp := &mockProber{}
	probeSched := NewScheduler(store.DB, WithProber(mp), WithAllSpecTasks())
	probeTasks := []string{
		"forward_entry_probe",
		"wg_relay_probe",
		"node_reachability_probe",
		"node_blocked_recovery_check",
		"streaming_ai_unlock_daily",
		"return_route_daily",
		"server_region_isp_sync",
		"master_domain_health_check",
	}
	for _, name := range probeTasks {
		if err := probeSched.RunOnce(ctx, name); err != nil {
			t.Fatalf("mockProber RunOnce(%q): %v", name, err)
		}
	}

	reqs := mp.Requests()
	if len(reqs) != len(probeTasks) {
		t.Fatalf("expected %d probe requests, got %d", len(probeTasks), len(reqs))
	}

	seen := make(map[string]ProbeRequest, len(reqs))
	for _, r := range reqs {
		seen[r.TaskName] = r
	}
	if len(seen["node_reachability_probe"].Targets) != 1 || seen["node_reachability_probe"].Targets[0] != "node:1:hk-1" {
		t.Fatalf("unexpected node_reachability_probe targets: %+v", seen["node_reachability_probe"].Targets)
	}
	if len(seen["server_region_isp_sync"].Targets) != 1 || seen["server_region_isp_sync"].Targets[0] != "srv-hk" {
		t.Fatalf("unexpected server_region_isp_sync targets: %+v", seen["server_region_isp_sync"].Targets)
	}
}
