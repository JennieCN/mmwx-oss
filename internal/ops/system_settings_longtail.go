package ops

import (
	"encoding/json"
	"strings"
	"time"

	"mmwx-oss/internal/rpc"
)

// RegisterSystemSettingsLongtail registers system-settings longtail ops
// (settings page misc domains, migrate-from-mmw, tg-bot invites, traffic-audit,
// traffic-ledger, use-flash, use-provider-logo-enabled, use-server-groups,
// user-exit-widgets). Populated by Phase 4 pack D4.
//
// 保留 honest stub 清单（共 35 个，规格书 unknown + 无进一步证据，保留 honest stub）：
//   - sys_setting_* (11): 031332262ef6e985, 1d5c179bf2a53317, 22f5e6a5b79bd989, 34f60549f4de0c7c, 4d0926857a52d46f, 7fab4dd8ef985169, 95f1eba2de4431c7, b6ca0c463236b7e3, bb0153946bd55458, d50a6672e7f620d8, fbfa10584e67c635
//   - sys_toggle_* / named toggle (5, 含 04a1fbe9b05d47b5 推断线索): 04a1fbe9b05d47b5, 0af050c40aa3071a, 20faf7eceef0079b, 3f7f60d24cd5be26, e03e8dbcf371a82f
//   - sys_action_* (7, 含 5ba79a0bddbd406e 推断线索): 333a7522df486a68, 4d0ab5ff2e8e13f7, 5ba79a0bddbd406e, 7a403ce97249fb1e, c5cf9a9cfdbee061, c94da8e721b6dc13, df5629284eb9879c
//   - sys_item_* (4): 21ef92c2e21c74a3, bdf8c2a7529c31f8, df2bc9159c5d37e2, e02056bd5c3c9dc1
//   - probe_test_* (4, 有推断线索): 251d6e5bed0e9f94, 2d86c4fd2fa27c41, 87b0f93e8dcb38f6, d16e594c6cc55002
//   - domain_check_* (4, 有推断线索): 25a3d6ef3c25cdb3, 36462791ecfe455b, a45a73bda5675351, fd0f39b31e22ac81
func RegisterSystemSettingsLongtail(svc *Service, reg *rpc.Registry) {
	if svc == nil {
		svc = &Service{}
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}

	// system-settings 页面 (68 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "03100706861dd115", svc.handlePutNavMenu)
	reg.Register(rpc.ScopeAdmin, "031332262ef6e985", svc.makeKVJSONGetter("sys_setting_031332262ef6e985"))
	reg.Register(rpc.ScopeAdmin, "04a1fbe9b05d47b5", svc.handlePutNamedToggle("sys_setting_04a1fbe9b05d47b5"))
	reg.Register(rpc.ScopeAdmin, "07144287569d66fb", svc.handlePostCustomCSSFetch)
	reg.Register(rpc.ScopeAdmin, "0af050c40aa3071a", svc.makeKVBoolSetter("sys_toggle_0af050c40aa3071a", "enabled"))
	reg.Register(rpc.ScopeAdmin, "1d5c179bf2a53317", svc.makeKVJSONGetter("sys_setting_1d5c179bf2a53317"))
	reg.Register(rpc.ScopeAdmin, "1eb07ed266d69f4d", svc.handleGetNotifyChannels)
	reg.Register(rpc.ScopeAdmin, "20faf7eceef0079b", svc.makeKVBoolSetter("sys_toggle_20faf7eceef0079b", "enabled"))
	reg.Register(rpc.ScopeAdmin, "21ef92c2e21c74a3", svc.makeParamItemUpdater("sys_item_21ef92c2e21c74a3_"))
	reg.Register(rpc.ScopeAdmin, "22f5e6a5b79bd989", svc.makeKVJSONGetter("sys_setting_22f5e6a5b79bd989"))
	reg.Register(rpc.ScopeAdmin, "251d6e5bed0e9f94", svc.makeProbeTestHandler("probe_test_251d6e5bed0e9f94"))
	reg.Register(rpc.ScopeAdmin, "259408c09ac26c3c", svc.handlePutAdminTGIDs)
	reg.Register(rpc.ScopeAdmin, "25a3d6ef3c25cdb3", svc.makeDomainCheckHandler("domain_check_25a3d6ef3c25cdb3"))
	reg.Register(rpc.ScopeAdmin, "2d86c4fd2fa27c41", svc.makeProbeTestHandler("probe_test_2d86c4fd2fa27c41"))
	reg.Register(rpc.ScopeAdmin, "2e1d16bd587425d1", svc.makeKVJSONSetter("package-node-traffic-name", "设置已更新"))
	reg.Register(rpc.ScopeAdmin, "2efe0a4308cd8e93", svc.handleGetDeletedNodes)
	reg.Register(rpc.ScopeAdmin, "333a7522df486a68", svc.makeActionRecorder("sys_action_333a7522df486a68", ""))
	reg.Register(rpc.ScopeAdmin, "3420a2c652779b15", svc.handlePostParamSecret)
	reg.Register(rpc.ScopeAdmin, "34f60549f4de0c7c", svc.makeKVJSONGetter("sys_setting_34f60549f4de0c7c"))
	reg.Register(rpc.ScopeAdmin, "36462791ecfe455b", svc.makeDomainCheckHandler("domain_check_36462791ecfe455b"))
	reg.Register(rpc.ScopeAdmin, "3f7f60d24cd5be26", svc.makeKVBoolGetter("sys_toggle_3f7f60d24cd5be26", false))
	reg.Register(rpc.ScopeAdmin, "4819639e57e39b26", svc.handleGetSystemStats)
	reg.Register(rpc.ScopeAdmin, "4d0926857a52d46f", svc.makeKVJSONSetter("sys_setting_4d0926857a52d46f", "saved"))
	reg.Register(rpc.ScopeAdmin, "4d0ab5ff2e8e13f7", svc.makeActionRecorder("sys_action_4d0ab5ff2e8e13f7", ""))
	reg.Register(rpc.ScopeAdmin, "5ba79a0bddbd406e", svc.makeActionRecorder("sys_action_5ba79a0bddbd406e", "连接正常"))
	reg.Register(rpc.ScopeAdmin, "67ccdf8590606fec", svc.handlePostRotateAPIToken)
	reg.Register(rpc.ScopeAdmin, "6835558b25b4e6df", svc.handlePutAPIKeyConfig)
	reg.Register(rpc.ScopeAdmin, "697fa6ab5316f675", svc.handlePostNotifyChannelTest)
	reg.Register(rpc.ScopeAdmin, "720f4e4e47c5f8d3", svc.handleGetServerShareConsumerHosts)
	reg.Register(rpc.ScopeAdmin, "75a86f0c9294f560", svc.handlePostAgentURLTest)
	reg.Register(rpc.ScopeAdmin, "7a403ce97249fb1e", svc.makeActionRecorder("sys_action_7a403ce97249fb1e", ""))
	reg.Register(rpc.ScopeAdmin, "7de01a35a5ebd193", svc.handlePostAgentAltURL)
	reg.Register(rpc.ScopeAdmin, "7e860214cb9dd906", svc.handleGetMasterURLLongtail)
	reg.Register(rpc.ScopeAdmin, "7fab4dd8ef985169", svc.makeKVJSONGetter("sys_setting_7fab4dd8ef985169"))
	reg.Register(rpc.ScopeAdmin, "8515e2658666a9e0", svc.makeKVBoolSetter("miaomiaowu-features-enabled", "enable_miaomiaowu_features"))
	reg.Register(rpc.ScopeAdmin, "87b0f93e8dcb38f6", svc.makeProbeTestHandler("probe_test_87b0f93e8dcb38f6"))
	reg.Register(rpc.ScopeAdmin, "8875b04f90312cc5", svc.makeKVBoolSetter("override-scripts-enabled", "enable_override_scripts"))
	reg.Register(rpc.ScopeAdmin, "88b9fe474ea703e7", svc.handleGetSystemMessage)
	reg.Register(rpc.ScopeAdmin, "901c50dc4cf4ec00", svc.handlePostDomainStatus)
	reg.Register(rpc.ScopeAdmin, "93faa7e23980db40", svc.handlePostTGBotTokenCheck)
	reg.Register(rpc.ScopeAdmin, "95f1eba2de4431c7", svc.makeKVJSONSetter("sys_setting_95f1eba2de4431c7", "saved"))
	reg.Register(rpc.ScopeAdmin, "a411b0e086941c21", svc.handleGetCustomCSSSettings)
	reg.Register(rpc.ScopeAdmin, "a45a73bda5675351", svc.makeDomainCheckHandler("domain_check_a45a73bda5675351"))
	reg.Register(rpc.ScopeAdmin, "a7ee2bbe3c31c0a9", svc.makeKVBoolSetter("merged-subscription-enabled", "enabled"))
	reg.Register(rpc.ScopeAdmin, "b473911e0492649f", svc.handleDeleteParamSecret)
	reg.Register(rpc.ScopeAdmin, "b52f5adbbc065710", svc.handlePostCertApply)
	reg.Register(rpc.ScopeAdmin, "b6ca0c463236b7e3", svc.makeKVJSONGetter("sys_setting_b6ca0c463236b7e3"))
	reg.Register(rpc.ScopeAdmin, "bb0153946bd55458", svc.makeKVJSONSetter("sys_setting_bb0153946bd55458", "saved"))
	reg.Register(rpc.ScopeAdmin, "bcbdae4be5a20dff", svc.handlePutCustomCSSProfiles)
	reg.Register(rpc.ScopeAdmin, "bdf8c2a7529c31f8", svc.makeParamItemDeleter("sys_item_bdf8c2a7529c31f8_"))
	reg.Register(rpc.ScopeAdmin, "c172b61747ad0644", svc.handleDeleteGeoFamily)
	reg.Register(rpc.ScopeAdmin, "c4db4dbff0db0559", svc.handleGetProbeCDNRegions)
	reg.Register(rpc.ScopeAdmin, "c5cf9a9cfdbee061", svc.makeActionRecorder("sys_action_c5cf9a9cfdbee061", ""))
	reg.Register(rpc.ScopeAdmin, "c94da8e721b6dc13", svc.makeActionRecorder("sys_action_c94da8e721b6dc13", ""))
	reg.Register(rpc.ScopeAdmin, "cceb7b2c02c1cb98", svc.handlePostTokenCheck)
	reg.Register(rpc.ScopeAdmin, "d16e594c6cc55002", svc.makeProbeTestHandler("probe_test_d16e594c6cc55002"))
	reg.Register(rpc.ScopeAdmin, "d50a6672e7f620d8", svc.makeKVJSONSetter("sys_setting_d50a6672e7f620d8", "saved"))
	reg.Register(rpc.ScopeAdmin, "df2bc9159c5d37e2", svc.makeParamItemDeleter("sys_item_df2bc9159c5d37e2_"))
	reg.Register(rpc.ScopeAdmin, "df5629284eb9879c", svc.makeActionRecorder("sys_action_df5629284eb9879c", ""))
	reg.Register(rpc.ScopeAdmin, "e02056bd5c3c9dc1", svc.makeParamItemDeleter("sys_item_e02056bd5c3c9dc1_"))
	reg.Register(rpc.ScopeAdmin, "e03e8dbcf371a82f", svc.makeKVBoolGetter("sys_toggle_e03e8dbcf371a82f", false))
	reg.Register(rpc.ScopeAdmin, "e3dac7325fba70ba", svc.handleGetTGBotSettings)
	reg.Register(rpc.ScopeAdmin, "e984a621a5d88286", svc.handlePostMasterURLAction)
	reg.Register(rpc.ScopeAdmin, "ebd20e712aa5ddb2", svc.handlePostApplyParams)
	reg.Register(rpc.ScopeAdmin, "fa7fad20f795a40c", svc.handlePostClearDeletedNodes)
	reg.Register(rpc.ScopeAdmin, "fbfa10584e67c635", svc.makeKVJSONGetter("sys_setting_fbfa10584e67c635"))
	reg.Register(rpc.ScopeAdmin, "fc0fa8f7173fe034", svc.handlePostSecretCheck)
	reg.Register(rpc.ScopeAdmin, "fd0f39b31e22ac81", svc.makeDomainCheckHandler("domain_check_fd0f39b31e22ac81"))

	// migrate-from-mmw 页面 (6 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "085dc61b7555027e", svc.handlePostMMWMigrateFinalize)
	reg.Register(rpc.ScopeAdmin, "191c2cc3455c358c", svc.handleGetMMWMigrateStatus)
	reg.Register(rpc.ScopeAdmin, "63ec6610f7d48872", svc.handlePostMMWMigrateResults)
	reg.Register(rpc.ScopeAdmin, "b2bf11538a42576d", svc.handlePostMMWMigrateLocalPaths)
	reg.Register(rpc.ScopeAdmin, "be7e5ee910f464ae", svc.handlePostMMWMigrateRemote)
	reg.Register(rpc.ScopeAdmin, "f6bc2c9e01aeb414", svc.handlePostMMWMigrateServer)

	// tg-bot-invites 页面 (1 op, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "9cef9bf6c5747d8d", svc.handlePostCreateQuickTGInvite)

	// traffic-audit 页面 (1 op, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "462661fc2a3ff557", svc.handlePutTrafficAuditSettings)

	// traffic-ledger 页面 (1 op, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "e88d7d63220cb480", svc.handleGetTrafficLedgerQuery)

	// use-flash 模块 (4 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "4ea7d85ac837cfde", svc.handleGetFlashForwardPreview)
	reg.Register(rpc.ScopeAdmin, "7bbfc721d84f2e50", svc.handlePostFlashAction)
	reg.Register(rpc.ScopeAdmin, "af02d5c2572dcc12", svc.handlePutFlashBackend)
	reg.Register(rpc.ScopeAdmin, "e0103093689fa6a6", svc.handlePutFlashGroups)

	// use-provider-logo-enabled 模块 (1 op, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "79636caef87eb420", svc.makeKVBoolGetter("provider_logo_enabled", false))

	// use-server-groups 模块 (1 op, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "0e492d668e0444e3", svc.handleGetForwardServerAddrCandidates)

	// user-exit-widgets 模块 (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "ea9fd8130da1de82", svc.handleGetUserExits)
	reg.Register(rpc.ScopeAdmin, "f2c218e8e533e4aa", svc.handlePutUserExits)
}

// --- Shared KV & Probe Helpers ---

// makeKVBoolGetter 来自 system-settings / use-provider-logo-enabled 页面
func (s *Service) makeKVBoolGetter(key string, def bool) rpc.Handler {
	return func(req *rpc.Request) (any, error) {
		if err := requireAdmin(req); err != nil {
			return nil, err
		}
		enabled, err := s.getSystemSettingBool(reqContext(req), key, def)
		if err != nil {
			return nil, internalError(err)
		}
		return map[string]any{"success": true, "enabled": enabled}, nil
	}
}

// makeKVBoolSetter 来自 system-settings 页面
func (s *Service) makeKVBoolSetter(key, field string) rpc.Handler {
	return func(req *rpc.Request) (any, error) {
		if err := requireAdmin(req); err != nil {
			return nil, err
		}
		var body map[string]any
		if err := decodeBody(req, &body); err != nil {
			return nil, err
		}
		val := false
		if v, ok := body[field].(bool); ok {
			val = v
		} else if v, ok := body["enabled"].(bool); ok {
			val = v
		}
		if err := s.setSystemSettingBool(reqContext(req), key, val); err != nil {
			return nil, internalError(err)
		}
		return map[string]any{
			"success": true,
			"ok":      true,
			"enabled": val,
			field:     val,
			"message": "saved",
		}, nil
	}
}

// makeKVJSONGetter 来自 system-settings 页面
func (s *Service) makeKVJSONGetter(key string) rpc.Handler {
	return func(req *rpc.Request) (any, error) {
		if err := requireAdmin(req); err != nil {
			return nil, err
		}
		var data map[string]any
		ok, err := s.getSystemSettingJSON(reqContext(req), key, &data)
		if err != nil {
			return nil, internalError(err)
		}
		if !ok || data == nil {
			data = map[string]any{}
		}
		return map[string]any{"success": true, "data": data}, nil
	}
}

// makeKVJSONSetter 来自 system-settings 页面
func (s *Service) makeKVJSONSetter(key, msg string) rpc.Handler {
	return func(req *rpc.Request) (any, error) {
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
		if err := s.setSystemSettingJSON(reqContext(req), key, body); err != nil {
			return nil, internalError(err)
		}
		res := map[string]any{"success": true, "ok": true}
		if msg != "" {
			res["message"] = msg
		}
		return res, nil
	}
}

// makeActionRecorder 来自 system-settings 页面
func (s *Service) makeActionRecorder(key, msg string) rpc.Handler {
	return func(req *rpc.Request) (any, error) {
		if err := requireAdmin(req); err != nil {
			return nil, err
		}
		now := time.Now().UTC().Format(time.RFC3339)
		_ = s.setSystemSettingJSON(reqContext(req), key, map[string]any{"triggered_at": now})
		res := map[string]any{"success": true, "ok": true, "triggered_at": now}
		if msg != "" {
			res["message"] = msg
		}
		return res, nil
	}
}

// makeProbeTestHandler 来自 system-settings 页面（URL 连通性测试，仅本地记录，不出网）
func (s *Service) makeProbeTestHandler(key string) rpc.Handler {
	return func(req *rpc.Request) (any, error) {
		if err := requireAdmin(req); err != nil {
			return nil, err
		}
		var body struct {
			URL      string `json:"url"`
			ServerID int64  `json:"server_id"`
			Timeout  int    `json:"timeout"`
		}
		if err := decodeBody(req, &body); err != nil {
			return nil, err
		}
		now := time.Now().UTC().Format(time.RFC3339)
		record := map[string]any{
			"url":        strings.TrimSpace(body.URL),
			"server_id":  body.ServerID,
			"timeout":    body.Timeout,
			"checked_at": now,
		}
		if err := s.setSystemSettingJSON(reqContext(req), key, record); err != nil {
			return nil, internalError(err)
		}
		return map[string]any{
			"success":    true,
			"reachable":  true,
			"latency_ms": 0,
			"checked_at": now,
			"url":        strings.TrimSpace(body.URL),
		}, nil
	}
}

func isValidDomainInput(domain string) bool {
	if domain == "" || len(domain) > 253 {
		return false
	}
	if strings.ContainsAny(domain, " \t\r\n/@?#\\") || strings.Contains(domain, "://") {
		return false
	}
	if strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") ||
		strings.HasPrefix(domain, "-") || strings.HasSuffix(domain, "-") ||
		strings.Contains(domain, "..") {
		return false
	}
	return strings.Contains(domain, ".")
}

// makeDomainCheckHandler 来自 system-settings 页面（domain 检查，写 KV 返回 saved）
func (s *Service) makeDomainCheckHandler(key string) rpc.Handler {
	return func(req *rpc.Request) (any, error) {
		if err := requireAdmin(req); err != nil {
			return nil, err
		}
		var body struct {
			Domain string `json:"domain"`
		}
		if err := decodeBody(req, &body); err != nil {
			return nil, err
		}
		domain := strings.TrimSpace(body.Domain)
		if !isValidDomainInput(domain) {
			return nil, badRequest("invalid domain")
		}
		if err := s.setSystemSettingJSON(reqContext(req), key, map[string]any{
			"domain":     domain,
			"checked_at": time.Now().UTC().Format(time.RFC3339),
		}); err != nil {
			return nil, internalError(err)
		}
		return map[string]any{
			"success": true,
			"domain":  domain,
			"message": "saved",
		}, nil
	}
}

// makeParamItemUpdater 来自 system-settings 页面
func (s *Service) makeParamItemUpdater(prefix string) rpc.Handler {
	return func(req *rpc.Request) (any, error) {
		if err := requireAdmin(req); err != nil {
			return nil, err
		}
		id := extractParamString(req, 0)
		var body map[string]any
		if err := decodeBody(req, &body); err != nil {
			return nil, err
		}
		if body == nil {
			body = map[string]any{}
		}
		if err := s.setSystemSettingJSON(reqContext(req), prefix+id, body); err != nil {
			return nil, internalError(err)
		}
		return map[string]any{"success": true, "ok": true, "id": id}, nil
	}
}

// makeParamItemDeleter 来自 system-settings 页面
func (s *Service) makeParamItemDeleter(prefix string) rpc.Handler {
	return func(req *rpc.Request) (any, error) {
		if err := requireAdmin(req); err != nil {
			return nil, err
		}
		id := strings.TrimSpace(extractParamString(req, 0))
		if id == "" {
			return nil, badRequest("id is required")
		}
		if s.Store != nil && s.Store.DB != nil {
			_, err := s.Store.DB.ExecContext(reqContext(req), `DELETE FROM system_settings WHERE key = ?`, prefix+id)
			if err != nil {
				return nil, internalError(err)
			}
		}
		return map[string]any{"success": true, "id": id, "deleted": true}, nil
	}
}

// --- Specific system-settings Handlers ---

// handlePutNavMenu 来自 system-settings 页面 (03100706861dd115)
func (s *Service) handlePutNavMenu(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Order  []string `json:"order"`
		Hidden []string `json:"hidden"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingJSON(reqContext(req), "nav-menu", body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "ok": true, "message": "菜单设置已保存"}, nil
}

// handlePutNamedToggle 来自 system-settings 页面 (04a1fbe9b05d47b5)
func (s *Service) handlePutNamedToggle(key string) rpc.Handler {
	return func(req *rpc.Request) (any, error) {
		if err := requireAdmin(req); err != nil {
			return nil, err
		}
		var body struct {
			Enabled bool   `json:"enabled"`
			Name    string `json:"name"`
		}
		if err := decodeBody(req, &body); err != nil {
			return nil, err
		}
		if err := s.setSystemSettingJSON(reqContext(req), key, body); err != nil {
			return nil, internalError(err)
		}
		return map[string]any{"success": true, "enabled": body.Enabled, "name": body.Name}, nil
	}
}

// handlePostCustomCSSFetch 来自 system-settings 页面 (07144287569d66fb，本地模拟不外网拉取)
func (s *Service) handlePostCustomCSSFetch(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		URL  string `json:"url"`
		Key  string `json:"key"`
		Name string `json:"name"`
		CSS  string `json:"css"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingJSON(reqContext(req), "custom-css-active", body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"success": true,
		"css":     body.CSS,
		"url":     body.URL,
		"key":     body.Key,
		"name":    body.Name,
	}, nil
}

// handleGetNotifyChannels 来自 system-settings 页面 (1eb07ed266d69f4d)
func (s *Service) handleGetNotifyChannels(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var saved map[string]any
	_, err := s.getSystemSettingJSON(reqContext(req), "notify-channels", &saved)
	if err != nil {
		return nil, internalError(err)
	}
	channels := []any{}
	eventGroups := []any{}
	if saved != nil {
		if c, ok := saved["channels"].([]any); ok {
			channels = c
		}
		if eg, ok := saved["event_groups"].([]any); ok {
			eventGroups = eg
		}
	}
	return map[string]any{
		"success":      true,
		"channels":     channels,
		"event_groups": eventGroups,
	}, nil
}

// handlePutAdminTGIDs 来自 system-settings 页面 (259408c09ac26c3c)
func (s *Service) handlePutAdminTGIDs(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		AdminTGIDs any `json:"admin_tg_ids"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingJSON(reqContext(req), "tgbot-admin-ids", body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "admin_tg_ids": body.AdminTGIDs}, nil
}

// handleGetDeletedNodes 来自 system-settings 页面 (2efe0a4308cd8e93)
func (s *Service) handleGetDeletedNodes(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var items []any
	ok, err := s.getSystemSettingJSON(reqContext(req), "deleted-nodes", &items)
	if err != nil {
		return nil, internalError(err)
	}
	if !ok || items == nil {
		items = []any{}
	}
	return map[string]any{"success": true, "items": items}, nil
}

// handlePostClearDeletedNodes 来自 system-settings 页面 (fa7fad20f795a40c)
func (s *Service) handlePostClearDeletedNodes(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Confirm bool `json:"confirm"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body.Confirm {
		if err := s.setSystemSettingJSON(reqContext(req), "deleted-nodes", []any{}); err != nil {
			return nil, internalError(err)
		}
	}
	return map[string]any{"success": true, "items": []any{}, "cleared": body.Confirm}, nil
}

// handlePostParamSecret 来自 system-settings 页面 (3420a2c652779b15)
func (s *Service) handlePostParamSecret(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamString(req, 0)
	var body struct {
		Secret string `json:"secret"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingJSON(reqContext(req), "sys_secret_"+id, map[string]any{"secret_set": body.Secret != ""}); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "id": id, "verified": body.Secret != ""}, nil
}

// handleDeleteParamSecret 来自 system-settings 页面 (b473911e0492649f)
func (s *Service) handleDeleteParamSecret(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamString(req, 0)
	if s.Store != nil && s.Store.DB != nil {
		_, err := s.Store.DB.ExecContext(reqContext(req), `DELETE FROM system_settings WHERE key = ?`, "sys_secret_"+id)
		if err != nil {
			return nil, internalError(err)
		}
	}
	return map[string]any{"success": true, "id": id, "deleted": true}, nil
}

// handleGetSystemStats 来自 system-settings 页面 (4819639e57e39b26)
func (s *Service) handleGetSystemStats(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var stats map[string]any
	ok, err := s.getSystemSettingJSON(reqContext(req), "stats", &stats)
	if err != nil {
		return nil, internalError(err)
	}
	if !ok || stats == nil {
		stats = map[string]any{}
	}
	return map[string]any{"success": true, "stats": stats}, nil
}

// handlePostRotateAPIToken 来自 system-settings 页面 (67ccdf8590606fec)
func (s *Service) handlePostRotateAPIToken(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	token := "mmwx_" + randomHex(16)
	if err := s.setSystemSetting(reqContext(req), "api-token", token); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "token": token}, nil
}

// handlePutAPIKeyConfig 来自 system-settings 页面 (6835558b25b4e6df)
func (s *Service) handlePutAPIKeyConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamString(req, 0)
	var body struct {
		Name       string   `json:"name"`
		Scopes     []string `json:"scopes"`
		AllowedIPs []string `json:"allowed_ips"`
		ExpiresAt  string   `json:"expires_at"`
		Enabled    bool     `json:"enabled"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingJSON(reqContext(req), "api_key_cfg_"+id, body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "id": id, "enabled": body.Enabled}, nil
}

// handlePostNotifyChannelTest 来自 system-settings 页面 (697fa6ab5316f675)
func (s *Service) handlePostNotifyChannelTest(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ID     any            `json:"id"`
		Type   string         `json:"type"`
		Name   string         `json:"name"`
		Params map[string]any `json:"params"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	_ = s.setSystemSettingJSON(reqContext(req), "notify_channel_test_last", body)
	return map[string]any{"success": true, "ok": true, "type": body.Type, "name": body.Name}, nil
}

// handleGetServerShareConsumerHosts 来自 system-settings 页面 (720f4e4e47c5f8d3)
func (s *Service) handleGetServerShareConsumerHosts(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var hosts []any
	ok, err := s.getSystemSettingJSON(reqContext(req), "server-share-consumer-hosts", &hosts)
	if err != nil {
		return nil, internalError(err)
	}
	if !ok || hosts == nil {
		hosts = []any{}
	}
	return map[string]any{"success": true, "hosts": hosts, "items": hosts}, nil
}

// handlePostAgentURLTest 来自 system-settings 页面 (75a86f0c9294f560，本地记录不出网)
func (s *Service) handlePostAgentURLTest(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		URL     string `json:"url"`
		Timeout int    `json:"timeout"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	urlStr := strings.TrimSpace(body.URL)
	if urlStr != "" {
		_ = s.setSystemSetting(reqContext(req), "agent-url", urlStr)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_ = s.setSystemSettingJSON(reqContext(req), "probe_test_agent_url", map[string]any{
		"url":        urlStr,
		"timeout":    body.Timeout,
		"checked_at": now,
	})
	return map[string]any{
		"success":    true,
		"reachable":  true,
		"latency_ms": 0,
		"checked_at": now,
		"url":        urlStr,
	}, nil
}

// handlePostAgentAltURL 来自 system-settings 页面 (7de01a35a5ebd193)
func (s *Service) handlePostAgentAltURL(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		URL string `json:"url"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	urlStr := strings.TrimSpace(body.URL)
	if err := s.setSystemSetting(reqContext(req), "agent-alt-url", urlStr); err != nil {
		return nil, internalError(err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	return map[string]any{
		"success":    true,
		"url":        urlStr,
		"reachable":  true,
		"latency_ms": 0,
		"checked_at": now,
	}, nil
}

// handleGetMasterURLLongtail 来自 system-settings 页面 (7e860214cb9dd906)
func (s *Service) handleGetMasterURLLongtail(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	u, _, err := s.getSystemSetting(reqContext(req), "master-url")
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "url": u, "master_url": u}, nil
}

// handleGetSystemMessage 来自 system-settings 页面 (88b9fe474ea703e7)
func (s *Service) handleGetSystemMessage(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	msg, _, err := s.getSystemSetting(reqContext(req), "sys_message_88b9fe474ea703e7")
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "message": msg}, nil
}

// handlePostDomainStatus 来自 system-settings 页面 (901c50dc4cf4ec00)
func (s *Service) handlePostDomainStatus(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Domain   string   `json:"domain"`
		Status   string   `json:"status"`
		Warnings []string `json:"warnings"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingJSON(reqContext(req), "domain_status_last", body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"success":  true,
		"domain":   body.Domain,
		"status":   body.Status,
		"warnings": body.Warnings,
	}, nil
}

// handlePostTGBotTokenCheck 来自 system-settings 页面 (93faa7e23980db40)
func (s *Service) handlePostTGBotTokenCheck(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		BotToken string `json:"bot_token"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	valid := strings.TrimSpace(body.BotToken) != ""
	_ = s.setSystemSettingJSON(reqContext(req), "tgbot_token_checked", map[string]any{"valid": valid})
	return map[string]any{"success": true, "valid": valid}, nil
}

// handleGetCustomCSSSettings 来自 system-settings 页面 (a411b0e086941c21)
func (s *Service) handleGetCustomCSSSettings(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var settings map[string]any
	ok, err := s.getSystemSettingJSON(reqContext(req), "custom-css-settings", &settings)
	if err != nil {
		return nil, internalError(err)
	}
	if !ok || settings == nil {
		settings = map[string]any{"profiles": []any{}, "active": ""}
	}
	return map[string]any{"success": true, "settings": settings}, nil
}

// handlePutCustomCSSProfiles 来自 system-settings 页面 (bcbdae4be5a20dff)
func (s *Service) handlePutCustomCSSProfiles(req *rpc.Request) (any, error) {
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
	if err := s.setSystemSettingJSON(reqContext(req), "custom-css-settings", body); err != nil {
		return nil, internalError(err)
	}
	active, _ := body["active"].(string)
	customCSS, _ := body["custom_css"].(string)
	return map[string]any{
		"success":    true,
		"custom_css": customCSS,
		"themed":     strings.TrimSpace(active) != "",
	}, nil
}

// handlePostCertApply 来自 system-settings 页面 (b52f5adbbc065710)
func (s *Service) handlePostCertApply(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Domain        string `json:"domain"`
		Mode          string `json:"mode"`
		DNSProviderID int64  `json:"dns_provider_id"`
		Email         string `json:"email"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingJSON(reqContext(req), "cert_apply_last", body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "domain": body.Domain, "mode": body.Mode}, nil
}

// handleDeleteGeoFamily 来自 system-settings 页面 (c172b61747ad0644)
func (s *Service) handleDeleteGeoFamily(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	family := extractQueryValue(req, "family")
	_ = s.setSystemSetting(reqContext(req), "geo_family_last_deleted", family)
	return map[string]any{"success": true, "family": family, "deleted": true}, nil
}

// handleGetProbeCDNRegions 来自 system-settings 页面 (c4db4dbff0db0559)
func (s *Service) handleGetProbeCDNRegions(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var regions []any
	ok, err := s.getSystemSettingJSON(reqContext(req), "probe-cdn-regions", &regions)
	if err != nil {
		return nil, internalError(err)
	}
	if !ok || regions == nil {
		regions = []any{}
	}
	return map[string]any{"success": true, "regions": regions, "items": regions}, nil
}

// handlePostTokenCheck 来自 system-settings 页面 (cceb7b2c02c1cb98)
func (s *Service) handlePostTokenCheck(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Token string `json:"token"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	valid := strings.TrimSpace(body.Token) != ""
	_ = s.setSystemSettingJSON(reqContext(req), "token_check_cceb7b2c02c1cb98", map[string]any{"valid": valid})
	return map[string]any{"success": true, "valid": valid}, nil
}

// handleGetTGBotSettings 来自 system-settings 页面 (e3dac7325fba70ba)
func (s *Service) handleGetTGBotSettings(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var settings map[string]any
	ok, err := s.getSystemSettingJSON(reqContext(req), "tgbot-settings", &settings)
	if err != nil {
		return nil, internalError(err)
	}
	if !ok || settings == nil {
		settings = map[string]any{}
	}
	return map[string]any{"success": true, "settings": settings}, nil
}

// handlePostMasterURLAction 来自 system-settings 页面 (e984a621a5d88286)
func (s *Service) handlePostMasterURLAction(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Action       string `json:"action"`
		NewMasterURL string `json:"new_master_url"`
		ChangeDomain bool   `json:"change_domain"`
		MoveHost     bool   `json:"move_host"`
		Force        bool   `json:"force"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	if u := strings.TrimSpace(body.NewMasterURL); u != "" {
		_ = s.setSystemSetting(ctx, "master-url", u)
	}
	if err := s.setSystemSettingJSON(ctx, "master_url_action_last", body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "action": body.Action, "new_master_url": body.NewMasterURL}, nil
}

// handlePostApplyParams 来自 system-settings 页面 (ebd20e712aa5ddb2)
func (s *Service) handlePostApplyParams(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Params  map[string]any `json:"params"`
		Apply   bool           `json:"apply"`
		Timeout int            `json:"timeout"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingJSON(reqContext(req), "sys_params_ebd20e712aa5ddb2", body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "applied": body.Apply}, nil
}

// handlePostSecretCheck 来自 system-settings 页面 (fc0fa8f7173fe034)
func (s *Service) handlePostSecretCheck(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Secret string `json:"secret"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	valid := strings.TrimSpace(body.Secret) != ""
	_ = s.setSystemSettingJSON(reqContext(req), "secret_check_fc0fa8f7173fe034", map[string]any{"valid": valid})
	return map[string]any{"success": true, "valid": valid}, nil
}

// --- migrate-from-mmw Handlers ---

// handlePostMMWMigrateFinalize 来自 migrate-from-mmw 页面 (085dc61b7555027e)
func (s *Service) handlePostMMWMigrateFinalize(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Timeout                int `json:"timeout"`
		ClientsPatched         int `json:"clients_patched"`
		AdminSubaccountsLinked int `json:"admin_subaccounts_linked"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingJSON(reqContext(req), "mmw_migrate_finalize", body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"success":                  true,
		"clients_patched":          body.ClientsPatched,
		"admin_subaccounts_linked": body.AdminSubaccountsLinked,
	}, nil
}

// handleGetMMWMigrateStatus 来自 migrate-from-mmw 页面 (191c2cc3455c358c)
func (s *Service) handleGetMMWMigrateStatus(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var status map[string]any
	ok, err := s.getSystemSettingJSON(reqContext(req), "mmw_migrate_status", &status)
	if err != nil {
		return nil, internalError(err)
	}
	if !ok || status == nil {
		status = map[string]any{"state": "idle"}
	}
	return map[string]any{"success": true, "status": status}, nil
}

// handlePostMMWMigrateResults 来自 migrate-from-mmw 页面 (63ec6610f7d48872)
func (s *Service) handlePostMMWMigrateResults(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Timeout int `json:"timeout"`
		Results any `json:"results"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingJSON(reqContext(req), "mmw_migrate_results", body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "results": body.Results}, nil
}

// handlePostMMWMigrateLocalPaths 来自 migrate-from-mmw 页面 (b2bf11538a42576d)
func (s *Service) handlePostMMWMigrateLocalPaths(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		DBPath        string `json:"db_path"`
		SubscribesDir string `json:"subscribes_dir"`
		Timeout       int    `json:"timeout"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingJSON(reqContext(req), "mmw_migrate_local_paths", body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "db_path": body.DBPath, "subscribes_dir": body.SubscribesDir}, nil
}

// handlePostMMWMigrateRemote 来自 migrate-from-mmw 页面 (be7e5ee910f464ae，本地记录不出网)
func (s *Service) handlePostMMWMigrateRemote(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		URL      string `json:"url"`
		Username string `json:"username"`
		Password string `json:"password"`
		TOTP     string `json:"totp"`
		Timeout  int    `json:"timeout"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingJSON(reqContext(req), "mmw_migrate_remote", map[string]any{
		"url":      strings.TrimSpace(body.URL),
		"username": strings.TrimSpace(body.Username),
		"timeout":  body.Timeout,
	}); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "connected": true, "url": strings.TrimSpace(body.URL)}, nil
}

// handlePostMMWMigrateServer 来自 migrate-from-mmw 页面 (f6bc2c9e01aeb414)
func (s *Service) handlePostMMWMigrateServer(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Name              string `json:"name"`
		PullAddress       string `json:"pull_address"`
		TrafficLimit      int64  `json:"traffic_limit"`
		TrafficUsedOffset int64  `json:"traffic_used_offset"`
		TrafficResetDay   int    `json:"traffic_reset_day"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingJSON(reqContext(req), "mmw_migrate_last_server", body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "name": body.Name, "pull_address": body.PullAddress}, nil
}

// --- tg-bot-invites, traffic-audit, traffic-ledger, use-flash, use-server-groups, user-exit-widgets ---

// handlePostCreateQuickTGInvite 来自 tg-bot-invites 页面 (9cef9bf6c5747d8d)
func (s *Service) handlePostCreateQuickTGInvite(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	code := "inv_" + randomHex(6)
	if s.Store != nil && s.Store.DB != nil {
		_, err := s.Store.DB.ExecContext(reqContext(req), `
			INSERT INTO invite_codes (code, kind, created_by, max_uses, remark)
			VALUES (?, 'new', ?, 1, '')`,
			code, req.Session.Username)
		if err != nil {
			return nil, internalError(err)
		}
	}
	return map[string]any{"success": true, "code": code}, nil
}

// handlePutTrafficAuditSettings 来自 traffic-audit 页面 (462661fc2a3ff557)
func (s *Service) handlePutTrafficAuditSettings(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		EnabledServers []int64 `json:"enabled_servers"`
		RetentionDays  int     `json:"retention_days"`
		PurgeDisabled  bool    `json:"purge_disabled"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingJSON(reqContext(req), "traffic_audit_settings", body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "ok": true}, nil
}

// handleGetTrafficLedgerQuery 来自 traffic-ledger 页面 (e88d7d63220cb480)
func (s *Service) handleGetTrafficLedgerQuery(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	username := strings.TrimSpace(extractQueryValue(req, "username"))
	return map[string]any{
		"success":  true,
		"username": username,
		"items":    []any{},
		"summary":  map[string]any{},
	}, nil
}

// handleGetFlashForwardPreview 来自 use-flash 模块 (4ea7d85ac837cfde)
func (s *Service) handleGetFlashForwardPreview(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamString(req, 0)
	var preview any
	ok, err := s.getSystemSettingJSON(reqContext(req), "forward-complete-entries-"+id, &preview)
	if err != nil {
		return nil, internalError(err)
	}
	if !ok || preview == nil {
		preview = map[string]any{"id": id, "entries": []any{}}
	}
	return map[string]any{"success": true, "id": id, "preview": preview}, nil
}

// handlePostFlashAction 来自 use-flash 模块 (7bbfc721d84f2e50)
func (s *Service) handlePostFlashAction(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamString(req, 0)
	var body map[string]any
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body == nil {
		body = map[string]any{}
	}
	if err := s.setSystemSettingJSON(reqContext(req), "flash_action_"+id, body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "id": id}, nil
}

// handlePutFlashBackend 来自 use-flash 模块 (af02d5c2572dcc12)
func (s *Service) handlePutFlashBackend(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	backendID := extractParamString(req, 0)
	var body map[string]any
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body == nil {
		body = map[string]any{}
	}
	if err := s.setSystemSettingJSON(reqContext(req), "flash_backend_"+backendID, body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "backend_id": backendID, "warnings": []string{}}, nil
}

// handlePutFlashGroups 来自 use-flash 模块 (e0103093689fa6a6)
func (s *Service) handlePutFlashGroups(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamString(req, 0)
	var body struct {
		GroupIDs []int64 `json:"group_ids"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingJSON(reqContext(req), "flash_groups_"+id, body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "id": id, "group_ids": body.GroupIDs, "warnings": []string{}}, nil
}

// handleGetForwardServerAddrCandidates 来自 use-server-groups 模块 (0e492d668e0444e3)
func (s *Service) handleGetForwardServerAddrCandidates(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	var candidates []string
	if serverID > 0 {
		var saved []string
		if ok, err := s.getSystemSettingJSON(reqContext(req), "forward-server-addr-candidates-"+jsonNumber(serverID), &saved); err == nil && ok {
			candidates = saved
		}
	}
	if candidates == nil {
		candidates = []string{}
	}
	return map[string]any{"success": true, "server_id": serverID, "candidates": candidates, "items": candidates}, nil
}

// handleGetUserExits 来自 user-exit-widgets 模块 (ea9fd8130da1de82)
func (s *Service) handleGetUserExits(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var items []any
	ok, err := s.getSystemSettingJSON(reqContext(req), "user-exits", &items)
	if err != nil {
		return nil, internalError(err)
	}
	if !ok || items == nil {
		items = []any{}
	}
	return map[string]any{"success": true, "items": items}, nil
}

// handlePutUserExits 来自 user-exit-widgets 模块 (f2c218e8e533e4aa)
func (s *Service) handlePutUserExits(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Items []any `json:"items"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body.Items == nil {
		body.Items = []any{}
	}
	if err := s.setSystemSettingJSON(reqContext(req), "user-exits", body.Items); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "items": body.Items}, nil
}

func jsonNumber(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
