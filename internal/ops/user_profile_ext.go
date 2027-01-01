package ops

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"strings"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

var shortCodeRe = regexp.MustCompile(`^[A-Za-z0-9_]{2,32}$`)

// RegisterUserProfileExt registers admin-users gaps, user-config, user-permissions-config,
// user-renewal-request, and profile op handlers.
func RegisterUserProfileExt(svc *Service, reg *rpc.Registry) {
	if svc == nil {
		svc = &Service{}
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}

	// admin-users gaps (7 ops)
	reg.Register(rpc.ScopeAdmin, "0f937b0bef3ee0a0", svc.handleAdminSetUserShortCode)
	reg.Register(rpc.ScopeAdmin, "250a0b5b20dc0177", svc.handleAdminRotateUserLinks)
	reg.Register(rpc.ScopeAdmin, "259813bb8e61c3fd", svc.handleAdminSetUserNodeOverrides)
	reg.Register(rpc.ScopeAdmin, "4b852fc9cbc060d6", svc.handleAdminBatchFixAssignments)
	reg.Register(rpc.ScopeAdmin, "ccc3999bea39911d", svc.handleAdminRenewUser)
	reg.Register(rpc.ScopeUser, "06a0ff91267b1b38", svc.handleUserTelegramBind)
	reg.Register(rpc.ScopeUser, "b6f619b8fe943ce2", svc.handleUserTelegramUnbind)

	// user-config (4 remaining ops; 0286224930af2b52 is in RegisterMasterStatus)
	reg.Register(rpc.ScopeAdmin, "7955c4ce5c24bfae", svc.handleAdminGetUserConfigNodes)
	reg.Register(rpc.ScopeAdmin, "73ec489164f3453a", svc.handleAdminGetUIConfig)
	reg.Register(rpc.ScopeAdmin, "afbfd9e7b28a02fa", svc.handleAdminPutUIConfig)
	reg.Register(rpc.ScopeUser, "f117a9285233f9a6", svc.handleUserPutNodeOrder)

	// user-permissions-config (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "62119ddb0ce815aa", svc.handleGetUserPermissionsConfig)
	reg.Register(rpc.ScopeAdmin, "b81b7c5adc209605", svc.handlePutUserPermissionsConfig)

	// user-renewal-request (2 ops, ScopeUser)
	reg.Register(rpc.ScopeUser, "4e318111786ea323", svc.handleCreateUserRenewalRequest)
	reg.Register(rpc.ScopeUser, "ec03f0c77b76bbb8", svc.handleListUserRenewalRequests)

	// profile (3 remaining ops; 4a4c2d9905013380 is in RegisterSecurity)
	reg.Register(rpc.ScopeAdmin, "aad6a1fcf1f6fe3f", svc.handleAdminGetProfile)
	reg.Register(rpc.ScopeUser, "8da7193b7bd1998f", svc.handleUserPostProfile)
	reg.Register(rpc.ScopeUser, "cd9ee14775a0b076", svc.handleUserPutProfile)
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Service) handleAdminSetUserShortCode(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Username  string `json:"username"`
		ShortCode string `json:"short_code"`
		Custom    string `json:"custom_user_short_code"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	username := strings.TrimSpace(body.Username)
	code := strings.TrimSpace(body.ShortCode)
	if code == "" {
		code = strings.TrimSpace(body.Custom)
	}
	if username == "" {
		return nil, badRequest("username is required")
	}
	if code != "" && !shortCodeRe.MatchString(code) {
		return nil, badRequest("短码只能含字母 / 数字 / 下划线")
	}
	ctx := reqContext(req)
	_, err := s.Store.DB.ExecContext(ctx, `
		INSERT INTO user_tokens (username, token, custom_user_short_code, updated_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(username) DO UPDATE SET custom_user_short_code = excluded.custom_user_short_code, updated_at = CURRENT_TIMESTAMP`,
		username, randomHex(16), code)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"username": username, "custom_user_short_code": code, "ok": true}, nil
}

func (s *Service) handleAdminRotateUserLinks(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Username    string `json:"username"`
		RotateLinks bool   `json:"rotate_links"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	username := strings.TrimSpace(body.Username)
	if username == "" {
		return nil, badRequest("username is required")
	}
	newToken := randomHex(16)
	newShort := randomHex(4)
	_, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO user_tokens (username, token, user_short_code, updated_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(username) DO UPDATE SET token = excluded.token, user_short_code = excluded.user_short_code, updated_at = CURRENT_TIMESTAMP`,
		username, newToken, newShort)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"username": username, "token": newToken, "user_short_code": newShort, "rotated": 0, "ok": true}, nil
}

func (s *Service) handleAdminSetUserNodeOverrides(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Username            string         `json:"username"`
		NodeSpeedOverrides  map[string]any `json:"node_speed_overrides"`
		NodeDeviceOverrides map[string]any `json:"node_device_overrides"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	username := strings.TrimSpace(body.Username)
	if username == "" {
		return nil, badRequest("username is required")
	}
	if body.NodeSpeedOverrides == nil {
		body.NodeSpeedOverrides = map[string]any{}
	}
	if body.NodeDeviceOverrides == nil {
		body.NodeDeviceOverrides = map[string]any{}
	}
	speedJSON, _ := json.Marshal(body.NodeSpeedOverrides)
	devJSON, _ := json.Marshal(body.NodeDeviceOverrides)
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		UPDATE users SET node_speed_limit_overrides = ?, node_device_limit_overrides = ?, updated_at = CURRENT_TIMESTAMP WHERE username = ?`,
		string(speedJSON), string(devJSON), username)
	if err != nil {
		return nil, internalError(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, notFound("user not found")
	}
	return map[string]any{"username": username, "ok": true}, nil
}

func (s *Service) handleAdminBatchFixAssignments(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		AssignmentIDs []int64 `json:"assignment_ids"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	fixed := 0
	skipped := 0
	ctx := reqContext(req)
	for _, id := range body.AssignmentIDs {
		res, err := s.Store.DB.ExecContext(ctx, `UPDATE user_package_assignments SET updated_at = CURRENT_TIMESTAMP WHERE id = ?`, id)
		if err != nil {
			skipped++
			continue
		}
		if aff, _ := res.RowsAffected(); aff > 0 {
			fixed++
		} else {
			skipped++
		}
	}
	return map[string]any{"fixed": fixed, "skipped": skipped}, nil
}

func (s *Service) handleAdminRenewUser(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Username string `json:"username"`
		Date     string `json:"date"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	username := strings.TrimSpace(body.Username)
	if username == "" {
		username = strings.TrimSpace(extractParamString(req, 0))
	}
	date := strings.TrimSpace(body.Date)
	if username == "" || date == "" {
		return nil, badRequest("username and date are required")
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `UPDATE users SET package_end_date = ?, updated_at = CURRENT_TIMESTAMP WHERE username = ?`, date, username)
	if err != nil {
		return nil, internalError(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, notFound("user not found")
	}
	return map[string]any{"username": username, "date": date, "ok": true}, nil
}

func (s *Service) handleUserTelegramBind(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	code := "bind_" + randomHex(6)
	_, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO invite_codes (code, kind, bind_username, created_by, max_uses)
		VALUES (?, 'bind', ?, ?, 1)`,
		code, req.Session.Username, req.Session.Username)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"code": code, "username": req.Session.Username, "ok": true}, nil
}

func (s *Service) handleUserTelegramUnbind(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	if _, err := s.Store.DB.ExecContext(ctx, `UPDATE users SET telegram_id = NULL, telegram_username = '', updated_at = CURRENT_TIMESTAMP WHERE username = ?`, req.Session.Username); err != nil {
		return nil, internalError(err)
	}
	_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM invite_codes WHERE kind = 'bind' AND bind_username = ?`, req.Session.Username)
	return map[string]any{"unbound": true, "ok": true}, nil
}

func (s *Service) handleAdminPutMasterURLConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body map[string]any
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	for _, k := range []string{"master_url", "subscription_url"} {
		if v, ok := body[k].(string); ok {
			if err := s.setSystemSetting(ctx, k, strings.TrimSpace(v)); err != nil {
				return nil, internalError(err)
			}
		}
	}
	if _, ok := body["local_only"]; ok {
		if err := s.setSystemSettingJSON(ctx, "user_config_local_only", body["local_only"]); err != nil {
			return nil, internalError(err)
		}
	}
	if _, ok := body["https_recovery_enabled"]; ok {
		if err := s.setSystemSettingJSON(ctx, "https_recovery_config", body); err != nil {
			return nil, internalError(err)
		}
	}
	return map[string]any{"ok": true}, nil
}

func (s *Service) handleAdminGetUserConfigNodes(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	var nodeOrderRaw string
	_ = s.Store.DB.QueryRowContext(ctx, `SELECT node_order FROM user_settings WHERE username = ?`, req.Session.Username).Scan(&nodeOrderRaw)
	var nodeOrder []any
	_ = json.Unmarshal([]byte(nodeOrderRaw), &nodeOrder)
	if nodeOrder == nil {
		nodeOrder = []any{}
	}

	rows, err := s.Store.DB.QueryContext(ctx, `SELECT id, node_name, protocol, enabled FROM nodes ORDER BY id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	nodes := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var name, proto string
		var enabled int
		if err := rows.Scan(&id, &name, &proto, &enabled); err != nil {
			return nil, internalError(err)
		}
		nodes = append(nodes, map[string]any{"id": id, "node_name": name, "protocol": proto, "enabled": enabled != 0})
	}
	return map[string]any{"nodes": nodes, "node_order": nodeOrder, "tunnels": []any{}}, rows.Err()
}

func (s *Service) handleAdminGetUIConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ui := map[string]any{}
	if _, err := s.getSystemSettingJSON(reqContext(req), "ui_config", &ui); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"ui": ui}, nil
}

func (s *Service) handleAdminPutUIConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		UI map[string]any `json:"ui"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body.UI == nil {
		body.UI = map[string]any{}
	}
	if err := s.setSystemSettingJSON(reqContext(req), "ui_config", body.UI); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"ui": body.UI, "ok": true}, nil
}

func (s *Service) handleUserPutNodeOrder(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var body struct {
		NodeOrder any `json:"node_order"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	raw, _ := json.Marshal(body.NodeOrder)
	if string(raw) == "null" {
		raw = []byte("[]")
	}
	_, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO user_settings (username, node_order, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(username) DO UPDATE SET node_order = excluded.node_order, updated_at = CURRENT_TIMESTAMP`,
		req.Session.Username, string(raw))
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"node_order": body.NodeOrder, "ok": true}, nil
}

func (s *Service) handleGetUserPermissionsConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	quota, _, _ := s.getSystemSetting(ctx, "user_quota_routed_outbound")
	daily, _, _ := s.getSystemSetting(ctx, "user_routed_outbound_daily_limit")
	enabled, _ := s.getSystemSettingBool(ctx, "user_routed_outbound_enabled", false)
	var pages []string
	_, _ = s.getSystemSettingJSON(ctx, "user_perm_pages", &pages)
	if pages == nil {
		pages = []string{}
	}
	return map[string]any{
		"quota_routed_outbound":       quota,
		"daily_limit_routed_outbound": daily,
		"routed_outbound_enabled":     enabled,
		"user_perm_pages":             pages,
	}, nil
}

func (s *Service) handlePutUserPermissionsConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body map[string]any
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	if v, ok := body["quota_routed_outbound"]; ok {
		_ = s.setSystemSetting(ctx, "user_quota_routed_outbound", anyToString(v))
	}
	if v, ok := body["daily_limit_routed_outbound"]; ok {
		_ = s.setSystemSetting(ctx, "user_routed_outbound_daily_limit", anyToString(v))
	}
	if v, ok := body["routed_outbound_enabled"].(bool); ok {
		_ = s.setSystemSettingBool(ctx, "user_routed_outbound_enabled", v)
	}
	if v, ok := body["user_perm_pages"]; ok {
		_ = s.setSystemSettingJSON(ctx, "user_perm_pages", v)
	}
	return map[string]any{"ok": true}, nil
}

func (s *Service) handleCreateUserRenewalRequest(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var body struct {
		PackageID  int64  `json:"package_id"`
		RenewDays  int    `json:"renew_days"`
		Passphrase string `json:"passphrase"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if strings.TrimSpace(body.Passphrase) == "" {
		return nil, badRequest("passphrase is required")
	}
	if body.RenewDays <= 0 {
		body.RenewDays = 30
	}
	token := "rr_" + randomHex(8)
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO renewal_requests (request_token, username, package_id, renew_days, passphrase, source, status)
		VALUES (?, ?, ?, ?, ?, 'web', 'pending')`,
		token, req.Session.Username, body.PackageID, body.RenewDays, strings.TrimSpace(body.Passphrase))
	if err != nil {
		return nil, internalError(err)
	}
	id, _ := res.LastInsertId()
	return map[string]any{"id": id, "request_token": token, "status": "pending"}, nil
}

func (s *Service) handleListUserRenewalRequests(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	var rows *sql.Rows
	var err error
	if strings.EqualFold(req.Session.Role, "admin") {
		rows, err = s.Store.DB.QueryContext(ctx, `SELECT id, request_token, username, package_id, package_name, renew_days, status, created_at FROM renewal_requests ORDER BY id DESC LIMIT 100`)
	} else {
		rows, err = s.Store.DB.QueryContext(ctx, `SELECT id, request_token, username, package_id, package_name, renew_days, status, created_at FROM renewal_requests WHERE username = ? ORDER BY id DESC LIMIT 50`, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, pkgID int64
		var renewDays int
		var token, username, pkgName, status, createdAt string
		if err := rows.Scan(&id, &token, &username, &pkgID, &pkgName, &renewDays, &status, &createdAt); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"id":            id,
			"request_token": token,
			"username":      username,
			"package_id":    pkgID,
			"package_name":  pkgName,
			"renew_days":    renewDays,
			"status":        status,
			"created_at":    createdAt,
		})
	}
	return map[string]any{"items": items}, rows.Err()
}

func (s *Service) handleAdminGetProfile(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	return s.readUserProfile(req)
}

func (s *Service) handleUserGetProfile(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	return s.readUserProfile(req)
}

func (s *Service) readUserProfile(req *rpc.Request) (any, error) {
	ctx := reqContext(req)
	var username, email, nickname, avatarURL, role, tgUsername string
	var tgNotify int
	err := s.Store.DB.QueryRowContext(ctx, `
		SELECT username, COALESCE(email, ''), COALESCE(nickname, ''), COALESCE(avatar_url, ''), role, COALESCE(telegram_username, ''), tg_notify_enabled
		FROM users WHERE username = ?`, req.Session.Username).
		Scan(&username, &email, &nickname, &avatarURL, &role, &tgUsername, &tgNotify)
	if err == sql.ErrNoRows {
		return map[string]any{"username": req.Session.Username, "role": req.Session.Role}, nil
	}
	if err != nil {
		return nil, internalError(err)
	}
	var token string
	_ = s.Store.DB.QueryRowContext(ctx, `SELECT token FROM user_tokens WHERE username = ?`, username).Scan(&token)
	return map[string]any{
		"username":          username,
		"email":             email,
		"nickname":          nickname,
		"avatar_url":        avatarURL,
		"role":              role,
		"telegram_username": tgUsername,
		"tg_notify_enabled": tgNotify != 0,
		"token":             token,
	}, nil
}

func (s *Service) handleUserPostProfile(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	var body struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
		Password        string `json:"password"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	pw := strings.TrimSpace(body.NewPassword)
	if pw == "" {
		pw = strings.TrimSpace(body.Password)
	}
	if pw == "" {
		return s.handleUserPutProfile(req)
	}
	if body.CurrentPassword == "" {
		return nil, badRequest("current_password is required")
	}
	ctx := reqContext(req)
	var passwordHash string
	err := s.Store.DB.QueryRowContext(ctx, `SELECT password_hash FROM users WHERE username = ?`, req.Session.Username).Scan(&passwordHash)
	if err == sql.ErrNoRows {
		return nil, notFound("user not found")
	}
	if err != nil {
		return nil, internalError(err)
	}
	if !auth.VerifyPassword(passwordHash, body.CurrentPassword) {
		return nil, rpc.NewStatusError(401, map[string]any{"error": "invalid current password"})
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		return nil, internalError(err)
	}
	if _, err := s.Store.DB.ExecContext(ctx, `UPDATE users SET password_hash = ?, updated_at = CURRENT_TIMESTAMP WHERE username = ?`, hash, req.Session.Username); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"ok": true}, nil
}

func (s *Service) handleUserPutProfile(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	var body struct {
		Email           *string `json:"email"`
		Nickname        *string `json:"nickname"`
		AvatarURL       *string `json:"avatar_url"`
		TgNotifyEnabled *bool   `json:"tg_notify_enabled"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	if body.Email != nil {
		_, _ = s.Store.DB.ExecContext(ctx, `UPDATE users SET email = ?, updated_at = CURRENT_TIMESTAMP WHERE username = ?`, *body.Email, req.Session.Username)
	}
	if body.Nickname != nil {
		_, _ = s.Store.DB.ExecContext(ctx, `UPDATE users SET nickname = ?, updated_at = CURRENT_TIMESTAMP WHERE username = ?`, *body.Nickname, req.Session.Username)
	}
	if body.AvatarURL != nil {
		_, _ = s.Store.DB.ExecContext(ctx, `UPDATE users SET avatar_url = ?, updated_at = CURRENT_TIMESTAMP WHERE username = ?`, *body.AvatarURL, req.Session.Username)
	}
	if body.TgNotifyEnabled != nil {
		_, _ = s.Store.DB.ExecContext(ctx, `UPDATE users SET tg_notify_enabled = ?, updated_at = CURRENT_TIMESTAMP WHERE username = ?`, boolToInt(body.TgNotifyEnabled), req.Session.Username)
	}
	return map[string]any{"ok": true}, nil
}
