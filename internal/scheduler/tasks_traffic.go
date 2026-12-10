package scheduler

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func (s *Scheduler) registerTrafficTasks() {
	// #1 主流量采集调度器
	s.registerProbe(
		1, "traffic_collector_main", "traffic", TierMinute, time.Minute,
		[]string{"remote_servers", "federated_servers", "system_settings", "users"},
		"Pull per-node traffic counters from remote/federated servers via Prober",
		s.loadConnectedServerNames,
	)

	// #2 实时速率采集器
	s.registerProbe(
		2, "speed_collector_realtime", "traffic", TierMinute, 15*time.Second,
		[]string{"remote_servers", "federated_servers"},
		"Pull real-time uplink/downlink speed from connected servers via Prober",
		s.loadConnectedServerNames,
	)

	// #3 traffic_snapshot_aggregate is registered in RegisterDefaultTasks.

	// #4 流量账本采集与峰值统计
	s.Register(Task{
		Name:      "traffic_ledger_peaks_prune",
		SpecID:    4,
		Subsystem: "traffic",
		Tier:      TierMinute,
		Interval:  5 * time.Minute,
		Tables:    []string{"user_speed_peaks", "user_conn_ip_history", "system_settings"},
		Mode:      ModeSQL,
		Run:       s.pruneTrafficLedgerHistory,
	})

	// #5 流量账本每日审计
	s.Register(Task{
		Name:      "traffic_ledger_daily_audit",
		SpecID:    5,
		Subsystem: "traffic",
		Tier:      TierHour,
		Tables:    []string{"traffic_daily_meta", "traffic_daily_nodes", "task_runs"},
		Mode:      ModeSQL,
		Run:       s.auditDailyTrafficLedger,
	})

	// #6 历史流量快照迁移回填
	s.Register(Task{
		Name:      "traffic_snapshot_backfill",
		SpecID:    6,
		Subsystem: "traffic",
		Tier:      TierMinute,
		Interval:  5 * time.Minute,
		Tables:    []string{"remote_servers", "traffic_daily_meta", "node_traffic_snapshots", "traffic_daily_nodes"},
		Mode:      ModeSQL,
		Run:       s.backfillTrafficSnapshots,
	})

	// #7 系统流量偏移重同步回填
	s.Register(Task{
		Name:      "system_traffic_offset_resync",
		SpecID:    7,
		Subsystem: "traffic",
		Tier:      TierDay,
		Tables: []string{
			"system_settings", "remote_servers", "federated_servers",
			"node_traffic_snapshots", "server_system_traffic_snapshots",
		},
		Mode: ModeSQL,
		Run:  s.resyncSystemTrafficOffset,
	})

	// #8 流量审计小时表重算与清理
	s.Register(Task{
		Name:      "traffic_audit_hourly",
		SpecID:    8,
		Subsystem: "traffic",
		Tier:      TierMinute,
		Tables:    []string{"traffic_audit_hourly", "system_settings", "remote_servers", "federated_servers"},
		Mode:      ModeSQL,
		Run:       s.recalcTrafficAuditHourly,
	})
}

func (s *Scheduler) loadConnectedServerNames(ctx context.Context) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT name FROM remote_servers WHERE status = 'connected' ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil {
			out = append(out, name)
		}
	}
	return out, rows.Err()
}

func (s *Scheduler) pruneTrafficLedgerHistory(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	retentionDays := s.getSettingIntLocked(ctx, "traffic_history_retention", 30)
	cutoff := s.clock.Now().UTC().Add(-time.Duration(retentionDays) * 24 * time.Hour).Format("2006-01-02 15:04:05")

	if _, err := s.DB.ExecContext(ctx, `DELETE FROM user_conn_ip_history WHERE datetime(last_seen) < datetime(?)`, cutoff); err != nil {
		return err
	}
	_, err := s.DB.ExecContext(ctx, `DELETE FROM user_speed_peaks WHERE datetime(peak_at) < datetime(?)`, cutoff)
	return err
}

func (s *Scheduler) auditDailyTrafficLedger(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	started := s.clock.Now()
	today := started.UTC().Format("2006-01-02")

	var rowCount int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM traffic_daily_nodes WHERE date = ?`, today).Scan(&rowCount); err != nil {
		return err
	}
	if _, err := s.DB.ExecContext(ctx, `
		INSERT INTO traffic_daily_meta (key, value, updated_at)
		VALUES ('last_audit_date', ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET
			value = excluded.value,
			updated_at = CURRENT_TIMESTAMP`,
		today,
	); err != nil {
		return err
	}
	return s.recordTaskRunLocked(ctx, "traffic_ledger_daily_audit", started, "ok", fmt.Sprintf("date=%s nodes=%d", today, rowCount))
}

func (s *Scheduler) backfillTrafficSnapshots(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	var done string
	if err := s.DB.QueryRowContext(ctx, `SELECT value FROM traffic_daily_meta WHERE key = 'snapshot_backfill_done'`).Scan(&done); err == nil && done == "1" {
		return nil
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO traffic_daily_nodes (server_id, tag, type, date, uplink, downlink, updated_at)
		SELECT server_id, tag, type, date, uplink, downlink, CURRENT_TIMESTAMP
		FROM node_traffic_snapshots`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO traffic_daily_meta (key, value, updated_at)
		VALUES ('snapshot_backfill_done', '1', CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET
			value = '1',
			updated_at = CURRENT_TIMESTAMP`); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Scheduler) resyncSystemTrafficOffset(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	if val, ok := s.getSettingStrLocked(ctx, "system_traffic_offset_resync_v1_done"); ok && val == "1" {
		return nil
	}

	today := s.clock.Now().UTC().Format("2006-01-02")
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO server_system_traffic_snapshots (server_id, date, rx_cycle, tx_cycle)
		SELECT id, ?, system_rx_cycle, system_tx_cycle
		FROM remote_servers`, today); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO system_settings (key, value, updated_at)
		VALUES ('system_traffic_offset_resync_v1_done', '1', CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET
			value = '1',
			updated_at = CURRENT_TIMESTAMP`); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Scheduler) recalcTrafficAuditHourly(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	rows, err := s.DB.QueryContext(ctx, `
		SELECT hour, MIN(day), MAX(day), MIN(hod), MAX(hod)
		FROM traffic_audit_hourly
		GROUP BY hour`)
	if err != nil {
		return err
	}
	type hourFix struct {
		hour int64
		day  string
		hod  int
	}
	var fixes []hourFix
	for rows.Next() {
		var hour int64
		var minDay, maxDay string
		var minHod, maxHod int
		if err := rows.Scan(&hour, &minDay, &maxDay, &minHod, &maxHod); err != nil {
			_ = rows.Close()
			return err
		}
		t := time.Unix(hour*3600, 0).UTC()
		expectedDay := t.Format("2006-01-02")
		expectedHod := t.Hour()
		if minDay != expectedDay || maxDay != expectedDay || minHod != expectedHod || maxHod != expectedHod {
			fixes = append(fixes, hourFix{hour: hour, day: expectedDay, hod: expectedHod})
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()

	if len(fixes) == 0 {
		return nil
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, f := range fixes {
		if _, err := tx.ExecContext(ctx, `
			UPDATE traffic_audit_hourly
			SET day = ?, hod = ?
			WHERE hour = ?`,
			f.day, f.hod, f.hour,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}
