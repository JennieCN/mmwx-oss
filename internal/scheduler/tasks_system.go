package scheduler

import (
	"context"
	"errors"
	"time"
)

func (s *Scheduler) registerSystemTasks() {
	// --- Subsystem 7: 证书、域名健康与自定义 CSS (#54, #56-#58; #55 跳过) ---

	// #54 ACME/TLS 证书自动续期
	s.registerProbe(
		54, "acme_cert_auto_renew", "system", TierDay, 0,
		[]string{"certificates", "dns_providers"},
		"Check expiring ACME/TLS certificates and renew via Prober",
		s.loadRenewableCertTargets,
	)

	// #55 App-Secure 许可证证书续签 — 严格跳过 (forbidden)

	// #56 主控 HTTPS 自动恢复监控
	s.registerNoop(
		56, "master_https_recovery", "system", TierMinute, 30*time.Second,
		[]string{"system_settings"},
		"Monitor and recover master panel HTTPS listener",
	)

	// #57 主控/备用域名健康巡检
	s.registerProbe(
		57, "master_domain_health_check", "system", TierMinute, 15*time.Minute,
		[]string{"system_settings"},
		"Probe master/backup domain health via Prober and update master_domain_health",
		nil,
	)

	// #58 自定义 CSS 远程自动更新
	s.registerProbe(
		58, "custom_css_auto_update", "system", TierHour, 6*time.Hour,
		[]string{"system_settings"},
		"Fetch remote custom CSS updates via Prober",
		nil,
	)

	// --- Subsystem 8: 数据库维护、自动备份与日志清理 (#59-#63) ---

	// #59 数据库自动备份调度器
	s.registerNoop(
		59, "database_auto_backup", "system", TierMinute, 10*time.Minute,
		[]string{"system_settings"},
		"Check auto_backup schedule in system_settings and trigger BackupDatabase",
	)

	// #60 SQLite WAL 定期 Checkpoint
	s.Register(Task{
		Name:      "sqlite_wal_checkpoint",
		SpecID:    60,
		Subsystem: "system",
		Tier:      TierMinute,
		Tables:    nil,
		Mode:      ModeSQL,
		Run:       s.checkpointSQLiteWAL,
	})

	// #61 数据库健康检查
	s.Register(Task{
		Name:      "database_health_check",
		SpecID:    61,
		Subsystem: "system",
		Tier:      TierMinute,
		Tables:    nil,
		Mode:      ModeSQL,
		Run:       s.checkDatabaseHealth,
	})

	// #62 sessions_cleanup is registered in RegisterDefaultTasks.

	// #63 调试日志定期清理
	s.registerNoop(
		63, "debug_logs_cleanup", "system", TierMinute, 10*time.Minute,
		nil,
		"Clean up old debug log files in data/logs",
	)

	// --- Subsystem 9: Agent 升级、Child 模式 (#64-#66; #67 跳过) ---

	// #64 Agent 自动升级调度
	s.registerProbe(
		64, "agent_auto_upgrade", "system", TierHour, 0,
		[]string{"remote_servers", "federated_servers", "system_settings"},
		"Check agent_auto_upgrade_enabled and trigger remote agent upgrades via Prober",
		s.loadConnectedServerNames,
	)

	// #65 远程 Agent WS 过期连接清理
	s.registerNoop(
		65, "remote_agent_ws_cleanup", "system", TierMinute, 5*time.Minute,
		nil,
		"Sweep stale WebSocket connections in remote agent registry",
	)

	// #66 Child Mode 指标与速率上报
	s.registerNoop(
		66, "child_mode_metrics_report", "system", TierMinute, 2*time.Second,
		nil,
		"Child mode only: report traffic/speed metrics to master /api/remote/traffic and /api/remote/speed",
	)

	// #67 许可证时间单调底线持久化 — 严格跳过 (forbidden)

	// --- Subsystem 10: 安全防护与认证内存清理 (#68-#72) ---

	// #68 Master 密钥防重放缓存清理
	s.registerNoop(
		68, "master_key_replay_cache_gc", "system", TierMinute, 5*time.Minute,
		nil,
		"GC expired entries in master key anti-replay in-memory map",
	)

	// #69 SecureChan 加密会话清理
	s.registerNoop(
		69, "securechan_session_gc", "system", TierMinute, 5*time.Minute,
		nil,
		"GC expired SecureChan encrypted sessions in memory",
	)

	// #70 防暴力破解 IP 封禁清理
	s.Register(Task{
		Name:      "bruteforce_ip_ban_cleanup",
		SpecID:    70,
		Subsystem: "system",
		Tier:      TierMinute,
		Interval:  10 * time.Minute,
		Tables:    []string{"ip_bans"},
		Mode:      ModeSQL,
		Run:       s.cleanupExpiredIPBans,
	})

	// #71 订阅限流器内存清理
	s.registerNoop(
		71, "subscription_rate_limiter_gc", "system", TierMinute, 5*time.Minute,
		nil,
		"GC expired entries in subscription rate limiter in-memory map",
	)

	// #72 认证管理器内存清理
	s.registerNoop(
		72, "auth_manager_memory_gc", "system", TierMinute, 5*time.Minute,
		nil,
		"GC expired auth cache entries in memory",
	)

	// --- Subsystem 11: Telegram Bot (#73-#74) ---

	// #73 TG Bot 长轮询与命令处理
	s.registerNoop(
		73, "tgbot_long_poll", "system", TierMinute, 0,
		[]string{"tg_audit"},
		"Telegram Bot getUpdates long-polling loop (requires bot token and dispatcher)",
	)

	// #74 TG Bot 定时公告推送
	s.registerNoop(
		74, "tgbot_announcement_push", "system", TierMinute, 0,
		[]string{"announcements"},
		"Push due announcements via Telegram Bot API",
	)
}

func (s *Scheduler) loadRenewableCertTargets(ctx context.Context) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT domain FROM certificates WHERE auto_renew = 1 AND status = 'valid' ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err == nil {
			out = append(out, d)
		}
	}
	return out, rows.Err()
}

func (s *Scheduler) checkpointSQLiteWAL(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()
	_, err := s.DB.ExecContext(ctx, `PRAGMA wal_checkpoint(PASSIVE)`)
	return err
}

func (s *Scheduler) checkDatabaseHealth(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	if err := s.DB.PingContext(ctx); err != nil {
		return err
	}
	var one int
	return s.DB.QueryRowContext(ctx, `SELECT 1`).Scan(&one)
}

func (s *Scheduler) cleanupExpiredIPBans(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	nowStr := s.clock.Now().UTC().Format("2006-01-02 15:04:05")
	_, err := s.DB.ExecContext(ctx, `
		DELETE FROM ip_bans
		WHERE permanent = 0
		  AND expires_at IS NOT NULL
		  AND datetime(expires_at) < datetime(?)`,
		nowStr,
	)
	return err
}
