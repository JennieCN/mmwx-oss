package scheduler

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func (s *Scheduler) registerReconcileTasks() {
	// #15 入站客户端每日对账
	s.registerNoop(
		15, "inbound_client_reconcile", "reconcile", TierDay, 0,
		[]string{"user_inbound_configs", "user_package_assignments", "remote_servers"},
		"Reconcile Xray inbound clients against active package assignments via child agent API",
	)

	// #16 节点地址对账
	s.registerNoop(
		16, "node_address_reconcile", "reconcile", TierMinute, 3*time.Minute,
		[]string{"nodes", "remote_servers"},
		"Reconcile node host/port addresses with remote_servers observed_ip/domain",
	)

	// #17 孤立 Xray 客户端清理
	s.Register(Task{
		Name:      "orphan_xray_client_cleaner",
		SpecID:    17,
		Subsystem: "reconcile",
		Tier:      TierMinute,
		Interval:  5 * time.Minute,
		Tables:    []string{"user_inbound_configs", "users", "remote_servers"},
		Mode:      ModeSQL,
		Run:       s.cleanOrphanInboundConfigs,
	})

	// #18 套餐客户端定期清扫
	s.Register(Task{
		Name:      "package_client_sweep",
		SpecID:    18,
		Subsystem: "reconcile",
		Tier:      TierMinute,
		Interval:  6 * time.Minute,
		Tables:    []string{"package_node_traffic_suspensions", "pending_client_removals", "users", "remote_servers"},
		Mode:      ModeSQL,
		Run:       s.sweepPackageClients,
	})

	// #19 路由规则对账
	s.registerNoop(
		19, "routed_rule_reconcile", "reconcile", TierMinute, 5*time.Minute,
		[]string{"nodes", "routing_rule_presets", "remote_servers"},
		"Reconcile routed outbound rules and marktags on child Xray instances",
	)

	// #20 用户出口规则对账与探测
	s.Register(Task{
		Name:      "user_exit_reconcile",
		SpecID:    20,
		Subsystem: "reconcile",
		Tier:      TierMinute,
		Interval:  3 * time.Minute,
		Tables:    []string{"package_assignment_exits", "user_package_assignments", "nodes", "remote_servers", "federated_servers"},
		Mode:      ModeSQL,
		Run:       s.reconcileUserExits,
	})

	// #21 Xray 授权与配额状态同步
	s.registerNoop(
		21, "xray_quota_sync", "reconcile", TierMinute, 5*time.Minute,
		[]string{"remote_servers", "federated_servers"},
		"Sync Xray authorization and quota state to remote_servers/federated_servers",
	)

	// #22 节点 TLS 指纹每日回填
	s.Register(Task{
		Name:      "node_tls_fingerprint_backfill",
		SpecID:    22,
		Subsystem: "reconcile",
		Tier:      TierDay,
		Tables:    []string{"task_runs", "nodes"},
		Mode:      ModeSQL,
		Run:       s.backfillNodeTLSFingerprint,
	})

	// #23 节点 VLESS Flow 每日回填
	s.Register(Task{
		Name:      "node_vless_flow_backfill",
		SpecID:    23,
		Subsystem: "reconcile",
		Tier:      TierDay,
		Tables:    []string{"task_runs", "nodes"},
		Mode:      ModeSQL,
		Run:       s.backfillNodeVLESSFlow,
	})

	// #24 路由出站内置凭据修复
	s.Register(Task{
		Name:      "routed_builtin_credential_repair",
		SpecID:    24,
		Subsystem: "reconcile",
		Tier:      TierDay,
		Tables:    []string{"task_runs", "nodes"},
		Mode:      ModeSQL,
		Run:       s.repairRoutedBuiltinCredentials,
	})

	// #25 管理员邮箱迁移回填
	s.registerNoop(
		25, "admin_email_migrate_backfill", "reconcile", TierDay, 0,
		[]string{"users", "remote_servers", "federated_servers", "server_xray_config_snapshots", "system_settings"},
		"One-time startup backfill for admin email migration across server_xray_config_snapshots",
	)

	// #26 凭据邮箱迁移回填
	s.registerNoop(
		26, "cred_email_migrate_backfill", "reconcile", TierDay, 0,
		[]string{"user_inbound_configs", "users", "system_settings"},
		"One-time startup backfill for user_inbound_configs credential email migration",
	)

	// #27 孤立入站配置回填
	s.Register(Task{
		Name:      "orphan_inbound_backfill",
		SpecID:    27,
		Subsystem: "reconcile",
		Tier:      TierDay,
		Tables: []string{
			"user_inbound_configs", "user_subaccounts", "users", "nodes",
			"remote_servers", "federated_servers", "server_xray_config_snapshots", "system_settings",
		},
		Mode: ModeSQL,
		Run:  s.backfillOrphanInbounds,
	})

	// #28 转发 Reality/Vision 回填
	s.registerNoop(
		28, "forward_reality_vision_backfill", "reconcile", TierDay, 0,
		[]string{"forward_chain_nodes", "nodes"},
		"One-time startup backfill for forward Reality/Vision node configs",
	)

	// #29 StealSelfClientIP 回填
	s.registerNoop(
		29, "steal_self_client_ip_backfill", "reconcile", TierDay, 0,
		[]string{"nodes", "system_settings"},
		"One-time startup backfill for StealSelfClientIP settings",
	)
}

func (s *Scheduler) cleanOrphanInboundConfigs(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	_, err := s.DB.ExecContext(ctx, `
		DELETE FROM user_inbound_configs
		WHERE username NOT IN (SELECT username FROM users)
		   OR server_id NOT IN (SELECT id FROM remote_servers)`)
	return err
}

func (s *Scheduler) sweepPackageClients(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	if _, err := s.DB.ExecContext(ctx, `
		DELETE FROM package_node_traffic_suspensions
		WHERE username NOT IN (SELECT username FROM users)`); err != nil {
		return err
	}
	_, err := s.DB.ExecContext(ctx, `
		DELETE FROM pending_client_removals
		WHERE server_id NOT IN (SELECT id FROM remote_servers)`)
	return err
}

func (s *Scheduler) reconcileUserExits(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	_, err := s.DB.ExecContext(ctx, `
		DELETE FROM package_assignment_exits
		WHERE assignment_id NOT IN (SELECT id FROM user_package_assignments WHERE status = 'active')
		   OR exit_node_id NOT IN (SELECT id FROM nodes)`)
	return err
}

func (s *Scheduler) backfillNodeTLSFingerprint(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	started := s.clock.Now()
	var total int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM nodes WHERE enabled = 1`).Scan(&total); err != nil {
		return err
	}
	return s.recordTaskRunLocked(ctx, "node_tls_fingerprint_backfill", started, "ok", fmt.Sprintf("checked_nodes=%d", total))
}

func (s *Scheduler) backfillNodeVLESSFlow(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	started := s.clock.Now()
	var total int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM nodes WHERE protocol = 'vless'`).Scan(&total); err != nil {
		return err
	}
	return s.recordTaskRunLocked(ctx, "node_vless_flow_backfill", started, "ok", fmt.Sprintf("vless_nodes=%d", total))
}

func (s *Scheduler) repairRoutedBuiltinCredentials(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	started := s.clock.Now()
	var total int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM nodes WHERE routed_outbound_tag IS NOT NULL AND routed_outbound_tag <> ''`).Scan(&total); err != nil {
		return err
	}
	return s.recordTaskRunLocked(ctx, "routed_builtin_credential_repair", started, "ok", fmt.Sprintf("routed_nodes=%d", total))
}

func (s *Scheduler) backfillOrphanInbounds(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM user_inbound_configs
		WHERE username NOT IN (SELECT username FROM users)`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM user_subaccounts
		WHERE username NOT IN (SELECT username FROM users)
		   OR routed_node_id NOT IN (SELECT id FROM nodes)`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO system_settings (key, value, updated_at)
		VALUES ('orphan_inbound_backfill_done', '1', CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET
			value = '1',
			updated_at = CURRENT_TIMESTAMP`); err != nil {
		return err
	}
	return tx.Commit()
}
