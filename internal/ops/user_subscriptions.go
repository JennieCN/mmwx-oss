package ops

import (
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"

	"mmwx-oss/internal/rpc"
)

// RegisterUserSubscriptions registers user-subscriptions, subscription-output-format,
// user-routed-outbounds, routed-outbounds, subscribe-files gaps, templates,
// default-template, rule-templates-visibility, override-scripts, rule-providers,
// proxy-provider-configs, and redeem-template op handlers.
func RegisterUserSubscriptions(svc *Service, reg *rpc.Registry) {
	if svc == nil {
		svc = &Service{}
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}

	// user-subscriptions (3 ops)
	reg.Register(rpc.ScopeAdmin, "db5d95eba49d5d7e", svc.handleAdminListUserSubscriptions)
	reg.Register(rpc.ScopeUser, "57cae132ea8415aa", svc.handleUserListSubscriptions)
	reg.Register(rpc.ScopeUser, "6cc12cbfd467719f", svc.handleUserSubscriptionSummary)

	// subscription-output-format (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "4c60fb5f3f09d887", svc.handleGetSubscriptionOutputFormat)
	reg.Register(rpc.ScopeAdmin, "6ff8d21e81e5a975", svc.handlePutSubscriptionOutputFormat)

	// user-routed-outbounds (2 ops)
	reg.Register(rpc.ScopeAdmin, "8a4475127b7e88a0", svc.handleAdminListUserRoutedOutbounds)
	reg.Register(rpc.ScopeUser, "640519888aa2369f", svc.handleUserListRoutedOutbounds)

	// routed-outbounds (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "a85a3ebde81eb460", svc.handleListRoutedOutbounds)
	reg.Register(rpc.ScopeAdmin, "a88192563cab1608", svc.handleDeleteRoutedOutbound)

	// subscribe-files gaps (2 ops, ScopeUser)
	reg.Register(rpc.ScopeUser, "74fbc8e94f3bbc9f", svc.handleUpdateSubscribeFileNodes)
	reg.Register(rpc.ScopeUser, "2e7a4e5456e5ee15", svc.handleCreateSubscribeFile)

	// templates (3 ops, ScopeUser)
	reg.Register(rpc.ScopeUser, "0e5ac739d369dc2b", svc.handleUpdateTemplate)
	reg.Register(rpc.ScopeUser, "4b04d6a4d054ba3e", svc.handleCreateTemplate)
	reg.Register(rpc.ScopeUser, "f858f60ebc18800c", svc.handleDeleteTemplate)

	// default-template (3 ops)
	reg.Register(rpc.ScopeAdmin, "cfdc183d5f024acf", svc.handleAdminGetDefaultTemplate)
	reg.Register(rpc.ScopeAdmin, "e94ceb5050af344f", svc.handleAdminPutDefaultTemplate)
	reg.Register(rpc.ScopeUser, "7884ebdf176b2af9", svc.handleUserGetDefaultTemplate)

	// rule-templates-visibility (2 ops, ScopeUser)
	reg.Register(rpc.ScopeUser, "489747ea5a2e3f87", svc.handlePutRuleTemplatesVisibility)
	reg.Register(rpc.ScopeUser, "8a7762a677893f55", svc.handleGetRuleTemplatesVisibility)

	// override-scripts (3 ops, ScopeUser)
	reg.Register(rpc.ScopeUser, "198fc8c18961174d", svc.handlePutOverrideScript)
	reg.Register(rpc.ScopeUser, "6fa465304ddfb1ba", svc.handleDeleteOverrideScript)
	reg.Register(rpc.ScopeUser, "f0aaa0e23b1fc2bc", svc.handleListOverrideScripts)

	// rule-providers (3 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "04d8ef4d0c334bd7", svc.handleUpdateRuleProvider)
	reg.Register(rpc.ScopeAdmin, "2f3b2f4d2d64adb0", svc.handleCreateRuleProvider)
	reg.Register(rpc.ScopeAdmin, "b6edc31ab61c3a06", svc.handleListRuleProviders)

	// proxy-provider-configs (4 ops, ScopeUser)
	reg.Register(rpc.ScopeUser, "ee3ebd4984f563e2", svc.handleListProxyProviderConfigs)
	reg.Register(rpc.ScopeUser, "3af6492e553c9d13", svc.handleDeleteProxyProviderConfig)
	reg.Register(rpc.ScopeUser, "9198b1cbca2ea8f0", svc.handleUpdateProxyProviderConfig)
	reg.Register(rpc.ScopeUser, "d085f3ce54ef9cb9", svc.handleCreateProxyProviderConfig)

	// redeem-template (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "e5ae716c617f6048", svc.handlePutRedeemTemplate)
	reg.Register(rpc.ScopeAdmin, "f20f13eabd123b5d", svc.handleGetRedeemTemplate)
}

func (s *Service) handleAdminListUserSubscriptions(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	username := strings.TrimSpace(extractQueryValue(req, "username"))
	query := `
		SELECT us.username, us.subscription_id, COALESCE(sf.name, ''), COALESCE(sf.filename, ''), us.created_at
		FROM user_subscriptions us
		LEFT JOIN subscribe_files sf ON sf.id = us.subscription_id
		WHERE 1=1`
	args := make([]any, 0, 1)
	if username != "" {
		query += ` AND us.username = ?`
		args = append(args, username)
	}
	query += ` ORDER BY us.username ASC, us.subscription_id ASC`
	return s.scanUserSubscriptions(req, query, args...)
}

func (s *Service) handleUserListSubscriptions(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	return s.scanUserSubscriptions(req, `
		SELECT us.username, us.subscription_id, COALESCE(sf.name, ''), COALESCE(sf.filename, ''), us.created_at
		FROM user_subscriptions us
		LEFT JOIN subscribe_files sf ON sf.id = us.subscription_id
		WHERE us.username = ?
		ORDER BY us.subscription_id ASC`, req.Session.Username)
}

func (s *Service) handleUserSubscriptionSummary(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	return s.handleUserListSubscriptions(req)
}

func (s *Service) scanUserSubscriptions(req *rpc.Request, query string, args ...any) (any, error) {
	rows, err := s.Store.DB.QueryContext(reqContext(req), query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var username, name, filename, createdAt string
		var subID int64
		if err := rows.Scan(&username, &subID, &name, &filename, &createdAt); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"username":        username,
			"subscription_id": subID,
			"name":            name,
			"filename":        filename,
			"created_at":      createdAt,
		})
	}
	return map[string]any{"items": items, "subscriptions": items}, rows.Err()
}

func (s *Service) handleGetSubscriptionOutputFormat(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	val, ok, err := s.getSystemSetting(reqContext(req), "subscription_output_format")
	if err != nil {
		return nil, internalError(err)
	}
	if !ok || strings.TrimSpace(val) == "" {
		val = "clash"
	}
	return map[string]any{"subscription_output_format": val}, nil
}

func (s *Service) handlePutSubscriptionOutputFormat(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Format string `json:"subscription_output_format"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	fmtVal := strings.TrimSpace(body.Format)
	if fmtVal == "" {
		fmtVal = "clash"
	}
	if err := s.setSystemSetting(reqContext(req), "subscription_output_format", fmtVal); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"subscription_output_format": fmtVal, "ok": true}, nil
}

func (s *Service) handleAdminListUserRoutedOutbounds(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := strings.TrimSpace(extractQueryValue(req, "server_id"))
	username := strings.TrimSpace(extractQueryValue(req, "username"))
	query := `SELECT id, username, server_id, inbound_tag, outbound_tag, outbound_json, created_at FROM user_outbounds WHERE 1=1`
	args := make([]any, 0, 2)
	if serverID != "" {
		if sid, err := strconv.ParseInt(serverID, 10, 64); err == nil {
			query += ` AND server_id = ?`
			args = append(args, sid)
		}
	}
	if username != "" {
		query += ` AND username = ?`
		args = append(args, username)
	}
	query += ` ORDER BY id DESC`
	items, err := s.scanUserOutbounds(req, query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"outbounds": items, "routing": items, "rules": items, "items": items}, nil
}

func (s *Service) handleUserListRoutedOutbounds(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	items, err := s.scanUserOutbounds(req, `SELECT id, username, server_id, inbound_tag, outbound_tag, outbound_json, created_at FROM user_outbounds WHERE username = ? ORDER BY id DESC`, req.Session.Username)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"items": items, "outbounds": items}, nil
}

func (s *Service) handleListRoutedOutbounds(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	items, err := s.scanUserOutbounds(req, `SELECT id, username, server_id, inbound_tag, outbound_tag, outbound_json, created_at FROM user_outbounds ORDER BY id DESC`)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"items": items}, nil
}

func (s *Service) handleDeleteRoutedOutbound(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		return nil, badRequest("id is required")
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `DELETE FROM user_outbounds WHERE id = ?`, id)
	if err != nil {
		return nil, internalError(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, notFound("routed outbound not found")
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

func (s *Service) scanUserOutbounds(req *rpc.Request, query string, args ...any) ([]map[string]any, error) {
	rows, err := s.Store.DB.QueryContext(reqContext(req), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, sid int64
		var username, inTag, outTag, outJSON, createdAt string
		if err := rows.Scan(&id, &username, &sid, &inTag, &outTag, &outJSON, &createdAt); err != nil {
			return nil, err
		}
		items = append(items, map[string]any{
			"id":            id,
			"username":      username,
			"server_id":     sid,
			"inbound_tag":   inTag,
			"outbound_tag":  outTag,
			"outbound_json": outJSON,
			"created_at":    createdAt,
		})
	}
	return items, rows.Err()
}

func (s *Service) handleUpdateSubscribeFileNodes(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		return nil, badRequest("subscribe file id is required")
	}
	var body struct {
		SelectedNodeIDs []int64 `json:"selected_node_ids"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body.SelectedNodeIDs == nil {
		body.SelectedNodeIDs = []int64{}
	}
	raw, _ := json.Marshal(body.SelectedNodeIDs)
	ctx := reqContext(req)
	var res sql.Result
	var err error
	if strings.EqualFold(req.Session.Role, "admin") {
		res, err = s.Store.DB.ExecContext(ctx, `UPDATE subscribe_files SET selected_node_ids = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, string(raw), id)
	} else {
		res, err = s.Store.DB.ExecContext(ctx, `UPDATE subscribe_files SET selected_node_ids = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND (created_by = ? OR created_by = '')`, string(raw), id, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, notFound("subscribe file not found")
	}
	return map[string]any{"id": id, "selected_node_ids": body.SelectedNodeIDs, "ok": true}, nil
}

func (s *Service) handleCreateTemplate(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var body struct {
		Name             string `json:"name"`
		Category         string `json:"category"`
		TemplateURL      string `json:"template_url"`
		RuleSource       string `json:"rule_source"`
		UseProxy         bool   `json:"use_proxy"`
		EnableIncludeAll bool   `json:"enable_include_all"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		return nil, badRequest("name is required")
	}
	cat := strings.TrimSpace(body.Category)
	if cat != "surge" {
		cat = "clash"
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO templates (name, category, template_url, rule_source, use_proxy, enable_include_all, created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		name, cat, body.TemplateURL, body.RuleSource, boolToInt(&body.UseProxy), boolToInt(&body.EnableIncludeAll), req.Session.Username)
	if err != nil {
		return nil, internalError(err)
	}
	id, _ := res.LastInsertId()
	return map[string]any{"id": id, "name": name, "category": cat}, nil
}

func (s *Service) handleUpdateTemplate(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		return nil, badRequest("template id is required")
	}
	var body struct {
		Name             string `json:"name"`
		Category         string `json:"category"`
		TemplateURL      string `json:"template_url"`
		RuleSource       string `json:"rule_source"`
		UseProxy         bool   `json:"use_proxy"`
		EnableIncludeAll bool   `json:"enable_include_all"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	cat := strings.TrimSpace(body.Category)
	if cat != "surge" {
		cat = "clash"
	}
	ctx := reqContext(req)
	var res sql.Result
	var err error
	if strings.EqualFold(req.Session.Role, "admin") {
		res, err = s.Store.DB.ExecContext(ctx, `
			UPDATE templates SET name = COALESCE(NULLIF(?, ''), name), category = ?, template_url = ?, rule_source = ?,
			use_proxy = ?, enable_include_all = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			strings.TrimSpace(body.Name), cat, body.TemplateURL, body.RuleSource, boolToInt(&body.UseProxy), boolToInt(&body.EnableIncludeAll), id)
	} else {
		res, err = s.Store.DB.ExecContext(ctx, `
			UPDATE templates SET name = COALESCE(NULLIF(?, ''), name), category = ?, template_url = ?, rule_source = ?,
			use_proxy = ?, enable_include_all = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND (created_by = ? OR created_by = '')`,
			strings.TrimSpace(body.Name), cat, body.TemplateURL, body.RuleSource, boolToInt(&body.UseProxy), boolToInt(&body.EnableIncludeAll), id, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, notFound("template not found")
	}
	return map[string]any{"id": id, "ok": true}, nil
}

func (s *Service) handleDeleteTemplate(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		return nil, badRequest("template id is required")
	}
	ctx := reqContext(req)
	var res sql.Result
	var err error
	if strings.EqualFold(req.Session.Role, "admin") {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM templates WHERE id = ?`, id)
	} else {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM templates WHERE id = ? AND (created_by = ? OR created_by = '')`, id, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, notFound("template not found")
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

func (s *Service) handleAdminGetDefaultTemplate(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	return s.readDefaultTemplate(req)
}

func (s *Service) handleUserGetDefaultTemplate(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	return s.readDefaultTemplate(req)
}

func (s *Service) readDefaultTemplate(req *rpc.Request) (any, error) {
	val, _, err := s.getSystemSetting(reqContext(req), "default_template")
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"default_template": val, "template": val}, nil
}

func (s *Service) handleAdminPutDefaultTemplate(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		DefaultTemplate string `json:"default_template"`
		Template        string `json:"template"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	val := strings.TrimSpace(body.DefaultTemplate)
	if val == "" {
		val = strings.TrimSpace(body.Template)
	}
	if err := s.setSystemSetting(reqContext(req), "default_template", val); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"default_template": val, "ok": true}, nil
}

func (s *Service) handleGetRuleTemplatesVisibility(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var hidden []string
	key := "rule_templates_visibility:" + req.Session.Username
	ok, err := s.getSystemSettingJSON(reqContext(req), key, &hidden)
	if err != nil {
		return nil, internalError(err)
	}
	if !ok || hidden == nil {
		hidden = []string{}
	}
	return map[string]any{"hidden": hidden}, nil
}

func (s *Service) handlePutRuleTemplatesVisibility(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var body struct {
		Hidden []string `json:"hidden"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body.Hidden == nil {
		body.Hidden = []string{}
	}
	key := "rule_templates_visibility:" + req.Session.Username
	if err := s.setSystemSettingJSON(reqContext(req), key, body.Hidden); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"hidden": body.Hidden, "ok": true}, nil
}

func (s *Service) handleListOverrideScripts(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	var rows *sql.Rows
	var err error
	if strings.EqualFold(req.Session.Role, "admin") {
		rows, err = s.Store.DB.QueryContext(ctx, `SELECT id, username, name, hook, content, enabled, sort_order, created_at, updated_at FROM override_scripts ORDER BY sort_order ASC, id ASC`)
	} else {
		rows, err = s.Store.DB.QueryContext(ctx, `SELECT id, username, name, hook, content, enabled, sort_order, created_at, updated_at FROM override_scripts WHERE username = ? ORDER BY sort_order ASC, id ASC`, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, sortOrder int64
		var enabled int
		var username, name, hook, content, createdAt, updatedAt string
		if err := rows.Scan(&id, &username, &name, &hook, &content, &enabled, &sortOrder, &createdAt, &updatedAt); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"id":         id,
			"username":   username,
			"name":       name,
			"hook":       hook,
			"content":    content,
			"enabled":    enabled != 0,
			"sort_order": sortOrder,
			"created_at": createdAt,
			"updated_at": updatedAt,
		})
	}
	return map[string]any{"items": items, "scripts": items}, rows.Err()
}

func (s *Service) handlePutOverrideScript(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	var body struct {
		Name      string `json:"name"`
		Hook      string `json:"hook"`
		Content   string `json:"content"`
		Enabled   *bool  `json:"enabled"`
		SortOrder int    `json:"sort_order"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	enabled := 1
	if body.Enabled != nil && !*body.Enabled {
		enabled = 0
	}
	ctx := reqContext(req)
	if id <= 0 {
		if strings.TrimSpace(body.Name) == "" {
			return nil, badRequest("name is required")
		}
		res, err := s.Store.DB.ExecContext(ctx, `
			INSERT INTO override_scripts (username, name, hook, content, enabled, sort_order)
			VALUES (?, ?, ?, ?, ?, ?)`,
			req.Session.Username, strings.TrimSpace(body.Name), body.Hook, body.Content, enabled, body.SortOrder)
		if err != nil {
			return nil, internalError(err)
		}
		newID, _ := res.LastInsertId()
		return map[string]any{"id": newID, "ok": true}, nil
	}
	var res sql.Result
	var err error
	if strings.EqualFold(req.Session.Role, "admin") {
		res, err = s.Store.DB.ExecContext(ctx, `
			UPDATE override_scripts SET name = COALESCE(NULLIF(?, ''), name), hook = ?, content = ?, enabled = ?, sort_order = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			strings.TrimSpace(body.Name), body.Hook, body.Content, enabled, body.SortOrder, id)
	} else {
		res, err = s.Store.DB.ExecContext(ctx, `
			UPDATE override_scripts SET name = COALESCE(NULLIF(?, ''), name), hook = ?, content = ?, enabled = ?, sort_order = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND username = ?`,
			strings.TrimSpace(body.Name), body.Hook, body.Content, enabled, body.SortOrder, id, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, notFound("override script not found")
	}
	return map[string]any{"id": id, "ok": true}, nil
}

func (s *Service) handleDeleteOverrideScript(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		return nil, badRequest("id is required")
	}
	ctx := reqContext(req)
	var res sql.Result
	var err error
	if strings.EqualFold(req.Session.Role, "admin") {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM override_scripts WHERE id = ?`, id)
	} else {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM override_scripts WHERE id = ? AND username = ?`, id, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, notFound("override script not found")
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

func (s *Service) handleListRuleProviders(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT id, name, display_name, source, remote_url, refresh_minutes, content, COALESCE(last_fetch_at, ''), last_fetch_error, created_at, updated_at
		FROM rule_providers ORDER BY id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, refresh int64
		var name, display, source, remoteURL, content, lastFetchAt, lastFetchErr, createdAt, updatedAt string
		if err := rows.Scan(&id, &name, &display, &source, &remoteURL, &refresh, &content, &lastFetchAt, &lastFetchErr, &createdAt, &updatedAt); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"id":               id,
			"name":             name,
			"display_name":     display,
			"source":           source,
			"remote_url":       remoteURL,
			"refresh_minutes":  refresh,
			"content":          content,
			"last_fetch_at":    lastFetchAt,
			"last_fetch_error": lastFetchErr,
			"created_at":       createdAt,
			"updated_at":       updatedAt,
		})
	}
	return map[string]any{"items": items, "providers": items}, rows.Err()
}

func (s *Service) handleCreateRuleProvider(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Name           string `json:"name"`
		DisplayName    string `json:"display_name"`
		Source         string `json:"source"`
		RemoteURL      string `json:"remote_url"`
		RefreshMinutes int    `json:"refresh_minutes"`
		Content        string `json:"content"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		return nil, badRequest("name is required")
	}
	if body.Source == "" {
		body.Source = "manual"
	}
	if body.RefreshMinutes <= 0 {
		body.RefreshMinutes = 1440
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO rule_providers (name, display_name, source, remote_url, refresh_minutes, content)
		VALUES (?, ?, ?, ?, ?, ?)`,
		name, body.DisplayName, body.Source, body.RemoteURL, body.RefreshMinutes, body.Content)
	if err != nil {
		return nil, internalError(err)
	}
	id, _ := res.LastInsertId()
	return map[string]any{"id": id, "name": name}, nil
}

func (s *Service) handleUpdateRuleProvider(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		return nil, badRequest("id is required")
	}
	var body struct {
		Name           string `json:"name"`
		DisplayName    string `json:"display_name"`
		Source         string `json:"source"`
		RemoteURL      string `json:"remote_url"`
		RefreshMinutes int    `json:"refresh_minutes"`
		Content        string `json:"content"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		UPDATE rule_providers SET
			name = COALESCE(NULLIF(?, ''), name),
			display_name = ?,
			source = COALESCE(NULLIF(?, ''), source),
			remote_url = ?,
			refresh_minutes = CASE WHEN ? > 0 THEN ? ELSE refresh_minutes END,
			content = ?,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		strings.TrimSpace(body.Name), body.DisplayName, strings.TrimSpace(body.Source), body.RemoteURL, body.RefreshMinutes, body.RefreshMinutes, body.Content, id)
	if err != nil {
		return nil, internalError(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, notFound("rule provider not found")
	}
	return map[string]any{"id": id, "ok": true}, nil
}

func (s *Service) handleListProxyProviderConfigs(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	var rows *sql.Rows
	var err error
	if strings.EqualFold(req.Session.Role, "admin") {
		rows, err = s.Store.DB.QueryContext(ctx, `SELECT id, username, external_subscription_id, name, type, COALESCE(process_mode, 'client'), created_at, updated_at FROM proxy_provider_configs ORDER BY id ASC`)
	} else {
		rows, err = s.Store.DB.QueryContext(ctx, `SELECT id, username, external_subscription_id, name, type, COALESCE(process_mode, 'client'), created_at, updated_at FROM proxy_provider_configs WHERE username = ? ORDER BY id ASC`, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, extID int64
		var username, name, typ, mode, createdAt, updatedAt string
		if err := rows.Scan(&id, &username, &extID, &name, &typ, &mode, &createdAt, &updatedAt); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"id":                       id,
			"username":                 username,
			"external_subscription_id": extID,
			"name":                     name,
			"type":                     typ,
			"process_mode":             mode,
			"created_at":               createdAt,
			"updated_at":               updatedAt,
		})
	}
	return map[string]any{"items": items, "configs": items}, rows.Err()
}

func (s *Service) handleCreateProxyProviderConfig(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var body struct {
		ExternalSubscriptionID int64  `json:"external_subscription_id"`
		Name                   string `json:"name"`
		Type                   string `json:"type"`
		ProcessMode            string `json:"process_mode"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body.ExternalSubscriptionID <= 0 || strings.TrimSpace(body.Name) == "" {
		return nil, badRequest("external_subscription_id and name are required")
	}
	if body.Type == "" {
		body.Type = "http"
	}
	if body.ProcessMode == "" {
		body.ProcessMode = "client"
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO proxy_provider_configs (username, external_subscription_id, name, type, process_mode)
		VALUES (?, ?, ?, ?, ?)`,
		req.Session.Username, body.ExternalSubscriptionID, strings.TrimSpace(body.Name), body.Type, body.ProcessMode)
	if err != nil {
		return nil, internalError(err)
	}
	id, _ := res.LastInsertId()
	return map[string]any{"id": id, "name": strings.TrimSpace(body.Name), "process_mode": body.ProcessMode}, nil
}

func (s *Service) handleUpdateProxyProviderConfig(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		return nil, badRequest("id is required")
	}
	var body struct {
		Name        string `json:"name"`
		ProcessMode string `json:"process_mode"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	var res sql.Result
	var err error
	if strings.EqualFold(req.Session.Role, "admin") {
		res, err = s.Store.DB.ExecContext(ctx, `
			UPDATE proxy_provider_configs SET name = COALESCE(NULLIF(?, ''), name), process_mode = COALESCE(NULLIF(?, ''), process_mode), updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			strings.TrimSpace(body.Name), strings.TrimSpace(body.ProcessMode), id)
	} else {
		res, err = s.Store.DB.ExecContext(ctx, `
			UPDATE proxy_provider_configs SET name = COALESCE(NULLIF(?, ''), name), process_mode = COALESCE(NULLIF(?, ''), process_mode), updated_at = CURRENT_TIMESTAMP WHERE id = ? AND username = ?`,
			strings.TrimSpace(body.Name), strings.TrimSpace(body.ProcessMode), id, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, notFound("proxy provider config not found")
	}
	return map[string]any{"id": id, "ok": true}, nil
}

func (s *Service) handleDeleteProxyProviderConfig(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		return nil, badRequest("id is required")
	}
	ctx := reqContext(req)
	var res sql.Result
	var err error
	if strings.EqualFold(req.Session.Role, "admin") {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM proxy_provider_configs WHERE id = ?`, id)
	} else {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM proxy_provider_configs WHERE id = ? AND username = ?`, id, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, notFound("proxy provider config not found")
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

func (s *Service) handleGetRedeemTemplate(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	val, _, err := s.getSystemSetting(reqContext(req), "redeem_template")
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"redeem_template": val}, nil
}

func (s *Service) handlePutRedeemTemplate(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		RedeemTemplate string `json:"redeem_template"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSetting(reqContext(req), "redeem_template", body.RedeemTemplate); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"redeem_template": body.RedeemTemplate, "ok": true}, nil
}
