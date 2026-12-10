package ops

import (
	"encoding/json"
	"strings"

	"mmwx-oss/internal/rpc"
)

// RegisterSystemMisc registers notify-config, tg-bot-invites, auto-backup-config,
// database-migration-progress, node-name-multiplier-prefix, reality-domain-share,
// nginx-security, system-intervals, forward-settings, auto-limit-default-rules,
// license-settings, admin-license-usage, admin-log-files, app-cert-status,
// update-cdn-enabled, and probe-disguise-settings op handlers.
func RegisterSystemMisc(svc *Service, reg *rpc.Registry) {
	if svc == nil {
		svc = &Service{}
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}

	// notify-config (3 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "17b1e7a0c13f96ab", svc.handlePostNotifyConfigTest)
	reg.Register(rpc.ScopeAdmin, "65a0c05f7eee4ce7", svc.handlePutNotifyConfig)
	reg.Register(rpc.ScopeAdmin, "a45956f12348fcae", svc.handleGetNotifyConfig)

	// tg-bot-invites (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "1d9d918780b0dbbf", svc.handleCreateTgBotInvite)
	reg.Register(rpc.ScopeAdmin, "2ca3ca7d8496f8c3", svc.handleListTgBotInvites)

	// auto-backup-config (3 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "2ae8907176036fd3", svc.handleGetAutoBackupConfig)
	reg.Register(rpc.ScopeAdmin, "39a34973690b022f", svc.handlePutAutoBackupConfig)
	reg.Register(rpc.ScopeAdmin, "f91e0e17e55c52f7", svc.handlePutAutoBackupConfig)

	// database-migration-progress (3 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "4998ebc3a4685077", svc.handleGetDBMigrationProgress)
	reg.Register(rpc.ScopeAdmin, "8348105d7adc23c9", svc.handlePostDBMigrationProgress)
	reg.Register(rpc.ScopeAdmin, "8db8744ebca6d5da", svc.handlePostDBMigrationProgress)

	// node-name-multiplier-prefix (3 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "1e3e0271db010440", svc.handleGetNodeMultiplierPrefix)
	reg.Register(rpc.ScopeAdmin, "adf2cd07545a1709", svc.handleGetNodeMultiplierPrefix)
	reg.Register(rpc.ScopeAdmin, "ca7d4cdf409011cb", svc.handlePutNodeMultiplierPrefix)

	// reality-domain-share (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "8b8ed0a09263c11a", svc.handlePostRealityDomainShare)
	reg.Register(rpc.ScopeAdmin, "a438f7826ba0a585", svc.handleGetRealityDomainShare)

	// nginx-security (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "9181389ca5bc7c9c", svc.handleGetNginxSecurity)
	reg.Register(rpc.ScopeAdmin, "c805d60fe0ee7426", svc.handlePostNginxSecurity)

	// system-intervals (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "04d5adbb99d68658", svc.handleGetSystemIntervals)
	reg.Register(rpc.ScopeAdmin, "d4b47609fbfc0fd8", svc.handlePutSystemIntervals)

	// forward-settings (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "41d0e2e7372eadd3", svc.handleGetForwardSettings)
	reg.Register(rpc.ScopeAdmin, "5db7e726f6350e68", svc.handlePutForwardSettings)

	// auto-limit-default-rules (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "00af8853980f07b3", svc.handleGetAutoLimitDefaultRules)
	reg.Register(rpc.ScopeAdmin, "00f217bee7e901ac", svc.handlePutAutoLimitDefaultRules)

	// license-settings (3 ops, ScopeAdmin - config fields only)
	reg.Register(rpc.ScopeAdmin, "74bd7c485e538bcf", svc.handlePutLicenseSettings)
	reg.Register(rpc.ScopeAdmin, "d1a9aabf4db99337", svc.handleGetLicenseSettings)
	reg.Register(rpc.ScopeAdmin, "faf7760a89c63eda", svc.handleGetLicenseSettings)

	// admin-license-usage (2 ops, ScopeAdmin - read-only usage display)
	reg.Register(rpc.ScopeAdmin, "d0b9457c5c3abee9", svc.handleGetAdminLicenseUsage)
	reg.Register(rpc.ScopeAdmin, "8068687f07aa7545", svc.handlePostAdminLicenseUsageSync)

	// admin-log-files (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "50a2e3c46172e7dd", svc.handleGetAdminLogFiles)
	reg.Register(rpc.ScopeAdmin, "7910be08f5d03b83", svc.handleDeleteAdminLogFiles)

	// app-cert-status (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "0d51a6ec35d92f34", svc.handleGetAppCertStatus)
	reg.Register(rpc.ScopeAdmin, "127232e11a6ac070", svc.handlePostAppCertStatus)

	// update-cdn-enabled (handled in RegisterMasterStatus)

	// probe-disguise-settings (3 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "29aaa289635eb91c", svc.handleGetProbeDisguiseSettings)
	reg.Register(rpc.ScopeAdmin, "ae98a07bba7014cb", svc.handlePostProbeTask)
	reg.Register(rpc.ScopeAdmin, "4609ae7f35b02953", svc.handlePutProbeDisguiseSettings)
}

func (s *Service) handleGetNotifyConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	tpl, _, _ := s.getSystemSetting(ctx, "notify_daily_traffic_template")
	ipChange, _ := s.getSystemSettingBool(ctx, "notify_server_ip_change", false)
	tol, _, _ := s.getSystemSetting(ctx, "notify_server_tolerance_seconds")
	return map[string]any{
		"notify_daily_traffic_template":   tpl,
		"notify_server_ip_change":         ipChange,
		"notify_server_tolerance_seconds": tol,
	}, nil
}

func (s *Service) handlePutNotifyConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body map[string]any
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	if v, ok := body["notify_daily_traffic_template"].(string); ok {
		if err := s.setSystemSetting(ctx, "notify_daily_traffic_template", v); err != nil {
			return nil, internalError(err)
		}
	}
	if v, ok := body["notify_server_ip_change"].(bool); ok {
		_ = s.setSystemSettingBool(ctx, "notify_server_ip_change", v)
	}
	if v, ok := body["notify_server_tolerance_seconds"]; ok {
		_ = s.setSystemSetting(ctx, "notify_server_tolerance_seconds", anyToString(v))
	}
	return map[string]any{"ok": true}, nil
}

func (s *Service) handlePostNotifyConfigTest(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Template string `json:"template"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "preview": body.Template}, nil
}

func (s *Service) handleListTgBotInvites(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	rows, err := s.Store.DB.QueryContext(ctx, `SELECT code, kind, bind_username, created_by, COALESCE(package_id, 0), max_uses, used_count, revoked, remark, created_at FROM invite_codes ORDER BY created_at DESC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	invites := make([]map[string]any, 0)
	for rows.Next() {
		var code, kind, bindUser, createdBy, remark, createdAt string
		var pkgID, maxUses, usedCount, revoked int64
		if err := rows.Scan(&code, &kind, &bindUser, &createdBy, &pkgID, &maxUses, &usedCount, &revoked, &remark, &createdAt); err != nil {
			return nil, internalError(err)
		}
		invites = append(invites, map[string]any{
			"code":          code,
			"kind":          kind,
			"bind_username": bindUser,
			"created_by":    createdBy,
			"package_id":    pkgID,
			"max_uses":      maxUses,
			"used_count":    usedCount,
			"revoked":       revoked != 0,
			"remark":        remark,
			"created_at":    createdAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"items": invites, "invites": invites, "packages": []any{}}, nil
}

func (s *Service) handleCreateTgBotInvite(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Code      string `json:"code"`
		Kind      string `json:"kind"`
		PackageID *int64 `json:"package_id"`
		MaxUses   int    `json:"max_uses"`
		Remark    string `json:"remark"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	code := strings.TrimSpace(body.Code)
	if code == "" {
		code = "inv_" + randomHex(6)
	}
	kind := body.Kind
	if kind != "bind" {
		kind = "new"
	}
	if body.MaxUses <= 0 {
		body.MaxUses = 1
	}
	_, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO invite_codes (code, kind, created_by, package_id, max_uses, remark)
		VALUES (?, ?, ?, ?, ?, ?)`,
		code, kind, req.Session.Username, body.PackageID, body.MaxUses, body.Remark)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"code": code, "kind": kind, "max_uses": body.MaxUses}, nil
}

func (s *Service) handleGetAutoBackupConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	cfg := map[string]any{"enabled": false}
	_, _ = s.getSystemSettingJSON(ctx, "auto_backup_config", &cfg)
	lastRun, _, _ := s.getSystemSetting(ctx, "auto_backup_last_run")
	return map[string]any{"config": cfg, "last_run": lastRun}, nil
}

func (s *Service) handlePutAutoBackupConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body map[string]any
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body == nil {
		body = map[string]any{}
	}
	if err := s.setSystemSettingJSON(reqContext(req), "auto_backup_config", body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"config": body, "ok": true}, nil
}

func (s *Service) handleGetDBMigrationProgress(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	rows, err := s.Store.DB.QueryContext(ctx, `SELECT version FROM schema_migrations ORDER BY version ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	versions := make([]string, 0)
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, internalError(err)
		}
		versions = append(versions, v)
	}
	desc, _, _ := s.getSystemSetting(ctx, "database_migration_description")
	return map[string]any{"versions": versions, "description": desc, "done": true}, rows.Err()
}

func (s *Service) handlePostDBMigrationProgress(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Description string `json:"description"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body.Description != "" {
		_ = s.setSystemSetting(reqContext(req), "database_migration_description", body.Description)
	}
	return map[string]any{"ok": true, "description": body.Description}, nil
}

func (s *Service) handleGetNodeMultiplierPrefix(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	val, _, err := s.getSystemSetting(reqContext(req), "node_name_multiplier_prefix")
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"prefix": val, "node_name_multiplier_prefix": val}, nil
}

func (s *Service) handlePutNodeMultiplierPrefix(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Prefix string `json:"prefix"`
		Alt    string `json:"node_name_multiplier_prefix"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	val := body.Prefix
	if val == "" {
		val = body.Alt
	}
	if err := s.setSystemSetting(reqContext(req), "node_name_multiplier_prefix", val); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"prefix": val, "ok": true}, nil
}

func (s *Service) handleGetRealityDomainShare(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	var domains, blocked []string
	_, _ = s.getSystemSettingJSON(ctx, "reality_domains", &domains)
	_, _ = s.getSystemSettingJSON(ctx, "reality_domains_blocked", &blocked)
	if domains == nil {
		domains = []string{}
	}
	if blocked == nil {
		blocked = []string{}
	}
	return map[string]any{"domains": domains, "blocked": blocked}, nil
}

func (s *Service) handlePostRealityDomainShare(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Count   int      `json:"count"`
		Domains []string `json:"domains"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	if body.Domains != nil {
		if err := s.setSystemSettingJSON(ctx, "reality_domains", body.Domains); err != nil {
			return nil, internalError(err)
		}
	}
	var domains []string
	_, _ = s.getSystemSettingJSON(ctx, "reality_domains", &domains)
	if domains == nil {
		domains = []string{}
	}
	if body.Count > 0 && body.Count < len(domains) {
		domains = domains[:body.Count]
	}
	return map[string]any{"domains": domains, "ok": true}, nil
}

func (s *Service) handleGetNginxSecurity(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	cfg := map[string]any{}
	_, _ = s.getSystemSettingJSON(reqContext(req), "nginx_security", &cfg)
	return map[string]any{"config": cfg, "master_upgrade": false}, nil
}

func (s *Service) handlePostNginxSecurity(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body map[string]any
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body == nil {
		body = map[string]any{}
	}
	if err := s.setSystemSettingJSON(reqContext(req), "nginx_security", body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"config": body, "ok": true}, nil
}

func (s *Service) handleGetSystemIntervals(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	cfg := map[string]any{}
	_, _ = s.getSystemSettingJSON(reqContext(req), "system_intervals", &cfg)
	return map[string]any{"intervals": cfg}, nil
}

func (s *Service) handlePutSystemIntervals(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body map[string]any
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body == nil {
		body = map[string]any{}
	}
	if err := s.setSystemSettingJSON(reqContext(req), "system_intervals", body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"intervals": body, "ok": true}, nil
}

func (s *Service) handleGetForwardSettings(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	hide, err := s.getSystemSettingBool(reqContext(req), "forward_hide_exit_nodes", false)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"hide_exit_nodes": hide}, nil
}

func (s *Service) handlePutForwardSettings(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		HideExitNodes bool `json:"hide_exit_nodes"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingBool(reqContext(req), "forward_hide_exit_nodes", body.HideExitNodes); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"hide_exit_nodes": body.HideExitNodes, "ok": true}, nil
}

func (s *Service) handleGetAutoLimitDefaultRules(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var rules []any
	_, _ = s.getSystemSettingJSON(reqContext(req), "auto_limit_default_rules", &rules)
	if rules == nil {
		rules = []any{}
	}
	return map[string]any{"rules": rules}, nil
}

func (s *Service) handlePutAutoLimitDefaultRules(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Rules []any `json:"rules"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body.Rules == nil {
		body.Rules = []any{}
	}
	if err := s.setSystemSettingJSON(reqContext(req), "auto_limit_default_rules", body.Rules); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"rules": body.Rules, "ok": true}, nil
}

func (s *Service) handleGetLicenseSettings(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	key, _, _ := s.getSystemSetting(ctx, "license_key")
	status, _, _ := s.getSystemSetting(ctx, "license_status")
	badge, _, _ := s.getSystemSetting(ctx, "license_badge_display")
	return map[string]any{
		"license_key":           key,
		"license_status":        status,
		"license_badge_display": badge,
	}, nil
}

func (s *Service) handlePutLicenseSettings(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		LicenseKey string `json:"license_key"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSetting(reqContext(req), "license_key", strings.TrimSpace(body.LicenseKey)); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"license_key": strings.TrimSpace(body.LicenseKey), "ok": true}, nil
}

func (s *Service) handleGetAdminLicenseUsage(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	var servers, nodes, users int64
	_ = s.Store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM remote_servers`).Scan(&servers)
	_ = s.Store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM nodes`).Scan(&nodes)
	_ = s.Store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&users)
	return map[string]any{
		"servers": servers,
		"nodes":   nodes,
		"users":   users,
	}, nil
}

func (s *Service) handlePostAdminLicenseUsageSync(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	return s.handleGetAdminLicenseUsage(req)
}

func (s *Service) handleGetAdminLogFiles(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `SELECT id, task_name, status, started_at, duration_ms, COALESCE(detail, '') FROM task_runs ORDER BY id DESC LIMIT 100`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	logs := make([]map[string]any, 0)
	for rows.Next() {
		var id, durationMs int64
		var taskName, status, startedAt, detail string
		if err := rows.Scan(&id, &taskName, &status, &startedAt, &durationMs, &detail); err != nil {
			return nil, internalError(err)
		}
		logs = append(logs, map[string]any{
			"id":          id,
			"task_name":   taskName,
			"status":      status,
			"started_at":  startedAt,
			"duration_ms": durationMs,
			"detail":      detail,
		})
	}
	return map[string]any{"files": logs, "items": logs}, rows.Err()
}

func (s *Service) handleDeleteAdminLogFiles(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if _, err := s.Store.DB.ExecContext(reqContext(req), `DELETE FROM task_runs`); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"cleared": true, "ok": true}, nil
}

func (s *Service) handleGetAppCertStatus(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	status := map[string]any{"ready": false}
	_, _ = s.getSystemSettingJSON(reqContext(req), "app_cert_status", &status)
	return status, nil
}

func (s *Service) handlePostAppCertStatus(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body map[string]any
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body == nil {
		body = map[string]any{"ready": true}
	}
	if err := s.setSystemSettingJSON(reqContext(req), "app_cert_status", body); err != nil {
		return nil, internalError(err)
	}
	return body, nil
}

func (s *Service) handleGetUpdateCDNEnabled(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	enabled, err := s.getSystemSettingBool(reqContext(req), "update_cdn_enabled", false)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"enabled": enabled}, nil
}

func (s *Service) handlePutUpdateCDNEnabled(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingBool(reqContext(req), "update_cdn_enabled", body.Enabled); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"enabled": body.Enabled, "ok": true}, nil
}

func (s *Service) handleGetProbeDisguiseSettings(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `SELECT key, value FROM system_settings WHERE key LIKE 'probe_disguise_%' ORDER BY key ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	settings := make(map[string]any)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, internalError(err)
		}
		var parsed any
		if json.Unmarshal([]byte(v), &parsed) == nil {
			settings[k] = parsed
		} else {
			settings[k] = v
		}
	}
	return map[string]any{"settings": settings}, rows.Err()
}

func (s *Service) handlePutProbeDisguiseSettings(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body map[string]any
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	for k, v := range body {
		if !strings.HasPrefix(k, "probe_disguise_") {
			continue
		}
		if err := s.setSystemSettingJSON(ctx, k, v); err != nil {
			return nil, internalError(err)
		}
	}
	return map[string]any{"ok": true}, nil
}

func (s *Service) handlePostProbeTask(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Task string `json:"task"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	_ = s.setSystemSetting(reqContext(req), "probe_last_task", strings.TrimSpace(body.Task))
	return map[string]any{"task": strings.TrimSpace(body.Task), "started": true}, nil
}
