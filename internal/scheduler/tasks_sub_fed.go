package scheduler

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func (s *Scheduler) registerSubFedTasks() {
	// #46 订阅变更实时推送检查
	s.registerNoop(
		46, "subscription_change_push", "sub_fed", TierMinute, 0,
		[]string{"packages", "user_package_assignments"},
		"Detect subscription changes and push updates to official clients",
	)

	// #47 Rule Provider 规则集刷新
	s.registerProbe(
		47, "rule_provider_refresh", "sub_fed", TierMinute, 0,
		[]string{"rule_providers"},
		"Fetch remote rule provider contents via Prober",
		s.loadRuleProviderTargets,
	)

	// #48 分享套餐到期自动吊销
	s.Register(Task{
		Name:      "share_package_expire_revoke",
		SpecID:    48,
		Subsystem: "sub_fed",
		Tier:      TierMinute,
		Tables:    []string{"share_package_assignments", "share_packages"},
		Mode:      ModeSQL,
		Run:       s.revokeExpiredSharePackages,
	})

	// #49 分享服务器配额同步
	s.Register(Task{
		Name:      "share_quota_sync",
		SpecID:    49,
		Subsystem: "sub_fed",
		Tier:      TierMinute,
		Tables:    []string{"share_limits", "shared_server_inbounds", "shared_servers"},
		Mode:      ModeSQL,
		Run:       s.syncShareQuotas,
	})

	// #50 联邦共享套餐同步
	s.registerProbe(
		50, "federation_package_sync", "sub_fed", TierMinute, 5*time.Minute,
		[]string{"federation_packages", "federation_package_servers", "server_groups", "server_group_members"},
		"Sync federation packages from remote owners via Prober",
		s.loadFederationPackageTargets,
	)

	// #51 联邦服务器状态轮询
	s.registerProbe(
		51, "federation_server_status_poll", "sub_fed", TierMinute, 5*time.Second,
		[]string{"federated_servers", "federation_owner_pins", "remote_servers", "system_settings"},
		"Poll federated server status via Prober",
		s.loadFederatedServerTargets,
	)

	// #52 联邦限流器清扫
	s.Register(Task{
		Name:      "federation_limiter_sweeper",
		SpecID:    52,
		Subsystem: "sub_fed",
		Tier:      TierMinute,
		Interval:  10 * time.Minute,
		Tables:    []string{"federated_servers", "federation_limiter_configs"},
		Mode:      ModeSQL,
		Run:       s.sweepFederationLimiters,
	})

	// #53 防火墙白名单过期清理
	s.Register(Task{
		Name:      "firewall_whitelist_cleanup",
		SpecID:    53,
		Subsystem: "sub_fed",
		Tier:      TierHour,
		Tables:    []string{"firewall_whitelist", "system_settings"},
		Mode:      ModeSQL,
		Run:       s.cleanupFirewallWhitelist,
	})
}

func (s *Scheduler) loadRuleProviderTargets(ctx context.Context) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT name FROM rule_providers WHERE source <> 'manual' AND remote_url <> '' ORDER BY id ASC`)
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

func (s *Scheduler) loadFederationPackageTargets(ctx context.Context) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, owner_url FROM federation_packages ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id int64
		var url string
		if err := rows.Scan(&id, &url); err == nil {
			out = append(out, fmt.Sprintf("fedpkg:%d:%s", id, url))
		}
	}
	return out, rows.Err()
}

func (s *Scheduler) loadFederatedServerTargets(ctx context.Context) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT server_id, owner_url FROM federated_servers ORDER BY server_id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var sid int64
		var url string
		if err := rows.Scan(&sid, &url); err == nil {
			out = append(out, fmt.Sprintf("fedsrv:%d:%s", sid, url))
		}
	}
	return out, rows.Err()
}

func (s *Scheduler) revokeExpiredSharePackages(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	nowStr := s.clock.Now().UTC().Format("2006-01-02 15:04:05")
	_, err := s.DB.ExecContext(ctx, `
		UPDATE share_package_assignments
		SET revoked_at = CURRENT_TIMESTAMP,
		    blocked = 1,
		    block_reason = CASE WHEN block_reason = '' THEN 'expired' ELSE block_reason END
		WHERE revoked_at IS NULL
		  AND expires_at IS NOT NULL
		  AND datetime(expires_at) < datetime(?)`,
		nowStr,
	)
	return err
}

func (s *Scheduler) syncShareQuotas(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	if _, err := s.DB.ExecContext(ctx, `
		DELETE FROM shared_server_inbounds
		WHERE share_id NOT IN (SELECT id FROM shared_servers WHERE revoked_at IS NULL)`); err != nil {
		return err
	}
	_, err := s.DB.ExecContext(ctx, `
		DELETE FROM share_limits
		WHERE share_id NOT IN (SELECT id FROM shared_servers)`)
	return err
}

func (s *Scheduler) sweepFederationLimiters(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	_, err := s.DB.ExecContext(ctx, `
		DELETE FROM federation_limiter_configs
		WHERE server_id NOT IN (SELECT server_id FROM federated_servers)`)
	return err
}

func (s *Scheduler) cleanupFirewallWhitelist(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	ttlDays := s.getSettingIntLocked(ctx, "firewall_whitelist_ttl_days", 30)
	cutoff := s.clock.Now().UTC().Add(-time.Duration(ttlDays) * 24 * time.Hour).Format("2006-01-02 15:04:05")
	_, err := s.DB.ExecContext(ctx, `DELETE FROM firewall_whitelist WHERE datetime(updated_at) < datetime(?)`, cutoff)
	return err
}
