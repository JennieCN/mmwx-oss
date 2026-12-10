package scheduler

import (
	"context"
	"errors"
	"time"
)

func (s *Scheduler) registerLimitTasks() {
	// #9 expired_packages_reconcile is registered in RegisterDefaultTasks.

	// #10 服务器流量重置保护
	s.registerNoop(
		10, "server_traffic_reset_guard", "limits", TierHour, 0,
		[]string{"remote_servers", "system_settings"},
		"Check server monthly traffic_reset_day and reset traffic_used_offset guard",
	)

	// #11 流量超限快速通道检查
	s.registerNoop(
		11, "traffic_limit_fast_track", "limits", TierMinute, 15*time.Second,
		[]string{"users", "user_package_assignments"},
		"Fast-track channel trigger into TrafficLimitEnforcer.CheckAll",
	)

	// #12 服务器每日流量保护 (DailyGuard)
	s.Register(Task{
		Name:      "server_daily_guard",
		SpecID:    12,
		Subsystem: "limits",
		Tier:      TierMinute,
		Tables:    []string{"server_daily_guard", "remote_servers", "federated_servers", "node_traffic", "server_traffic_samples"},
		Mode:      ModeSQL,
		Run:       s.checkServerDailyGuard,
	})

	// #13 每日流量播报与套餐到期通知
	s.registerNoop(
		13, "daily_traffic_and_expiry_notify", "limits", TierMinute, 0,
		[]string{"remote_servers", "federated_servers", "packages", "node_traffic", "nodes", "system_settings", "traffic_threshold_notified"},
		"Requires Telegram/webhook notification dispatcher integration",
	)

	// #14 自动限速事件 30 天记录清理
	s.Register(Task{
		Name:      "auto_limit_events_cleanup",
		SpecID:    14,
		Subsystem: "limits",
		Tier:      TierHour,
		Tables:    []string{"auto_limit_events"},
		Mode:      ModeSQL,
		Run:       s.cleanupAutoLimitEvents,
	})
}

func (s *Scheduler) checkServerDailyGuard(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	now := s.clock.Now().UTC()
	nowUnix := now.Unix()
	cutoffBucket := now.Add(-24 * time.Hour).Unix()

	rows, err := s.DB.QueryContext(ctx, `
		SELECT g.server_id, g.enabled, g.limit_bytes, g.trigger_percent, g.resume_percent, g.state
		FROM server_daily_guard g
		JOIN remote_servers s ON s.id = g.server_id
		WHERE g.enabled <> 0 OR g.state <> ''`)
	if err != nil {
		return err
	}
	type guardRow struct {
		serverID       int64
		enabled        int
		limitBytes     int64
		triggerPercent int64
		resumePercent  int64
		state          string
	}
	var items []guardRow
	for rows.Next() {
		var r guardRow
		if err := rows.Scan(&r.serverID, &r.enabled, &r.limitBytes, &r.triggerPercent, &r.resumePercent, &r.state); err != nil {
			_ = rows.Close()
			return err
		}
		items = append(items, r)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()

	if len(items) == 0 {
		return nil
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, it := range items {
		var rolling int64
		if err := tx.QueryRowContext(ctx, `
			SELECT COALESCE(SUM(uplink + downlink), 0)
			FROM server_traffic_samples
			WHERE server_id = ? AND bucket >= ?`,
			it.serverID, cutoffBucket,
		).Scan(&rolling); err != nil {
			return err
		}

		newState := it.state
		stateAtUpdate := false
		if it.enabled == 0 {
			if newState != "" {
				newState = ""
				stateAtUpdate = true
			}
		} else if it.limitBytes > 0 {
			triggerBytes := it.limitBytes * it.triggerPercent / 100
			resumeBytes := it.limitBytes * it.resumePercent / 100
			if it.state == "" && rolling >= triggerBytes {
				newState = "triggered"
				stateAtUpdate = true
			} else if it.state != "" && rolling <= resumeBytes {
				newState = ""
				stateAtUpdate = true
			}
		}

		if stateAtUpdate {
			if _, err := tx.ExecContext(ctx, `
				UPDATE server_daily_guard
				SET rolling_bytes = ?, checked_at = ?, state = ?, state_at = ?
				WHERE server_id = ?`,
				rolling, nowUnix, newState, nowUnix, it.serverID,
			); err != nil {
				return err
			}
		} else {
			if _, err := tx.ExecContext(ctx, `
				UPDATE server_daily_guard
				SET rolling_bytes = ?, checked_at = ?
				WHERE server_id = ?`,
				rolling, nowUnix, it.serverID,
			); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *Scheduler) cleanupAutoLimitEvents(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	cutoffUnix := s.clock.Now().UTC().Add(-30 * 24 * time.Hour).Unix()
	_, err := s.DB.ExecContext(ctx, `DELETE FROM auto_limit_events WHERE ts_unix < ?`, cutoffUnix)
	return err
}
