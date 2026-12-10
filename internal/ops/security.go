package ops

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"

	"mmwx-oss/internal/rpc"
)

// RegisterSecurity registers all user/admin security, token, ban, and
// firewall whitelist RPC ops into reg.
func RegisterSecurity(svc *Service, reg *rpc.Registry) {
	if svc == nil {
		return
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}

	// api-tokens (3 ops, ScopeUser)
	reg.Register(rpc.ScopeUser, "376d9739d7595232", svc.handleListAPITokens)
	reg.Register(rpc.ScopeUser, "8a0b8a2364615757", svc.handleCreateAPIToken)
	reg.Register(rpc.ScopeUser, "b84ba3e4b0060cbb", svc.handleDeleteAPIToken)

	// user-token (2 ops, ScopeUser)
	reg.Register(rpc.ScopeUser, "4a4c2d9905013380", svc.handleGetUserToken)
	reg.Register(rpc.ScopeUser, "a80fedb976e53deb", svc.handleUpdateUserToken)

	// security-settings (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "11f2f40a135ff53d", svc.handleGetSystemSettingJSON("security_settings", nil))
	reg.Register(rpc.ScopeAdmin, "401c6fc8baf6a4cb", svc.handleSaveSystemSettingJSON("security_settings"))

	// admin-security-bans (4 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "69b1c17cb6b2b26", svc.handleListSecurityBans)
	reg.Register(rpc.ScopeAdmin, "02e7277fdfc64e55", svc.handleCreateSecurityBan)
	reg.Register(rpc.ScopeAdmin, "bba220683158926a", svc.handleDeleteSecurityBan)
	reg.Register(rpc.ScopeAdmin, "731c972d30ee76ee", svc.handleSaveBanWhitelistConfig)

	// admin-security-login-locks (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "86370649f9a86360", svc.handleListLoginLocks)
	reg.Register(rpc.ScopeAdmin, "4102c0faed84dfd3", svc.handleDeleteLoginLock)

	// firewall-token (2 ops, ScopeUser)
	reg.Register(rpc.ScopeUser, "37a9b590baad6b06", svc.handleGetFirewallToken)
	reg.Register(rpc.ScopeUser, "5c6340345dc786d2", svc.handleRotateFirewallToken)

	// firewall-whitelist-mine (2 ops, ScopeUser)
	reg.Register(rpc.ScopeUser, "1cc7ac4376e76a9a", svc.handleAddMyFirewallWhitelist)
	reg.Register(rpc.ScopeUser, "396d292370cef1d5", svc.handleDeleteMyFirewallWhitelist)

	// firewall-whitelist (3 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "92d2d484a00526a4", svc.handleGetFirewallWhitelist)
	reg.Register(rpc.ScopeAdmin, "a684e2c9849f29d8", svc.handleSaveFirewallWhitelistConfig)
	reg.Register(rpc.ScopeAdmin, "6fba54ff034f4f46", svc.handleDeleteFirewallWhitelist)
}

func randomHexToken(numBytes int) (string, error) {
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func hashTokenSHA256(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s *Service) handleListAPITokens(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT id, username, name, created_at, last_used_at
		FROM user_api_tokens
		WHERE username = ?
		ORDER BY id DESC`, req.Session.Username)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var username, name, createdAt string
		var lastUsedAt sql.NullString
		if err := rows.Scan(&id, &username, &name, &createdAt, &lastUsedAt); err != nil {
			return nil, internalError(err)
		}
		item := map[string]any{
			"id":         id,
			"username":   username,
			"name":       name,
			"created_at": createdAt,
		}
		if lastUsedAt.Valid {
			item["last_used_at"] = lastUsedAt.String
		} else {
			item["last_used_at"] = nil
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"tokens":  items,
		"success": true,
	}, nil
}

func (s *Service) handleCreateAPIToken(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	var in struct {
		Name string `json:"name"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, badRequest("name is required")
	}
	plain, err := randomHexToken(24)
	if err != nil {
		return nil, internalError(err)
	}
	plainToken := "mmwx_" + plain
	tokenHash := hashTokenSHA256(plainToken)

	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO user_api_tokens (username, name, token_hash)
		VALUES (?, ?, ?)`,
		req.Session.Username, name, tokenHash,
	)
	if err != nil {
		return nil, internalError(err)
	}
	id, _ := res.LastInsertId()

	return rpc.Response{
		Status: 201,
		Body: map[string]any{
			"id":      id,
			"name":    name,
			"token":   plainToken,
			"success": true,
		},
	}, nil
}

func (s *Service) handleDeleteAPIToken(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	rawParam := strings.TrimSpace(extractParamString(req, 0))
	if rawParam == "" {
		rawParam = strings.TrimSpace(extractQueryValue(req, "token"))
	}
	if rawParam == "" {
		rawParam = strings.TrimSpace(extractQueryValue(req, "id"))
	}
	if rawParam == "" {
		return nil, badRequest("token or id is required")
	}

	var (
		res sql.Result
		err error
	)
	if id, parseErr := strconv.ParseInt(rawParam, 10, 64); parseErr == nil && id > 0 {
		res, err = s.Store.DB.ExecContext(reqContext(req), `
			DELETE FROM user_api_tokens WHERE id = ? AND username = ?`,
			id, req.Session.Username,
		)
	} else {
		tokenHash := hashTokenSHA256(rawParam)
		res, err = s.Store.DB.ExecContext(reqContext(req), `
			DELETE FROM user_api_tokens WHERE (token_hash = ? OR token_hash = ?) AND username = ?`,
			tokenHash, rawParam, req.Session.Username,
		)
	}
	if err != nil {
		return nil, internalError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, internalError(err)
	}
	if n == 0 {
		return nil, notFound("api token not found")
	}
	return map[string]any{
		"deleted": true,
		"success": true,
	}, nil
}

func (s *Service) ensureUserToken(req *rpc.Request) (token, shortCode, customShortCode, updatedAt string, err error) {
	if err := s.requireDB(); err != nil {
		return "", "", "", "", err
	}
	err = s.Store.DB.QueryRowContext(reqContext(req), `
		SELECT token, user_short_code, custom_user_short_code, updated_at
		FROM user_tokens
		WHERE username = ?`, req.Session.Username).
		Scan(&token, &shortCode, &customShortCode, &updatedAt)
	if err == nil {
		return token, shortCode, customShortCode, updatedAt, nil
	}
	if err != sql.ErrNoRows {
		return "", "", "", "", internalError(err)
	}

	token, err = randomHexToken(16)
	if err != nil {
		return "", "", "", "", internalError(err)
	}
	shortCode, err = randomHexToken(4)
	if err != nil {
		return "", "", "", "", internalError(err)
	}
	if _, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO user_tokens (username, token, user_short_code, custom_user_short_code)
		VALUES (?, ?, ?, '')`,
		req.Session.Username, token, shortCode,
	); err != nil {
		return "", "", "", "", internalError(err)
	}
	return token, shortCode, "", "", nil
}

func (s *Service) handleGetUserToken(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	token, shortCode, customShortCode, updatedAt, err := s.ensureUserToken(req)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"token":                  token,
		"user_short_code":        shortCode,
		"custom_user_short_code": customShortCode,
		"updated_at":             updatedAt,
		"success":                true,
	}, nil
}

func (s *Service) handleUpdateUserToken(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		CustomUserShortCode string `json:"custom_user_short_code"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if _, _, _, _, err := s.ensureUserToken(req); err != nil {
		return nil, err
	}
	custom := strings.TrimSpace(in.CustomUserShortCode)
	if custom != "" {
		var conflict int
		if err := s.Store.DB.QueryRowContext(reqContext(req), `
			SELECT COUNT(*) FROM user_tokens
			WHERE username != ? AND (custom_user_short_code = ? OR user_short_code = ?)`,
			req.Session.Username, custom, custom,
		).Scan(&conflict); err != nil {
			return nil, internalError(err)
		}
		if conflict > 0 {
			return nil, rpc.NewStatusError(409, map[string]any{"error": "custom short code already in use"})
		}
	}
	if _, err := s.Store.DB.ExecContext(reqContext(req), `
		UPDATE user_tokens
		SET custom_user_short_code = ?, updated_at = CURRENT_TIMESTAMP
		WHERE username = ?`,
		custom, req.Session.Username,
	); err != nil {
		return nil, internalError(err)
	}
	token, shortCode, customShortCode, updatedAt, err := s.ensureUserToken(req)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"token":                  token,
		"user_short_code":        shortCode,
		"custom_user_short_code": customShortCode,
		"updated_at":             updatedAt,
		"success":                true,
	}, nil
}

func (s *Service) handleListSecurityBans(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT ip, reason, banned_at, expires_at, permanent, fail_count, released_at, actor
		FROM ip_bans
		WHERE released_at IS NULL
		ORDER BY banned_at DESC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	bans := make([]map[string]any, 0)
	for rows.Next() {
		var ip, reason, bannedAt, actor string
		var permanent, failCount int
		var expiresAt, releasedAt sql.NullString
		if err := rows.Scan(&ip, &reason, &bannedAt, &expiresAt, &permanent, &failCount, &releasedAt, &actor); err != nil {
			return nil, internalError(err)
		}
		item := map[string]any{
			"ip":         ip,
			"reason":     reason,
			"banned_at":  bannedAt,
			"permanent":  permanent != 0,
			"fail_count": failCount,
			"actor":      actor,
		}
		if expiresAt.Valid {
			item["expires_at"] = expiresAt.String
		} else {
			item["expires_at"] = nil
		}
		if releasedAt.Valid {
			item["released_at"] = releasedAt.String
		} else {
			item["released_at"] = nil
		}
		bans = append(bans, item)
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"bans":    bans,
		"success": true,
	}, nil
}

func (s *Service) handleCreateSecurityBan(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	var in struct {
		IP        string  `json:"ip"`
		Reason    string  `json:"reason"`
		Permanent bool    `json:"permanent"`
		ExpiresAt *string `json:"expires_at"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	ip := strings.TrimSpace(in.IP)
	if ip == "" {
		ip = strings.TrimSpace(extractParamString(req, 0))
	}
	if ip == "" {
		return nil, badRequest("ip is required")
	}
	perm := 0
	if in.Permanent {
		perm = 1
	}
	var expiresAt sql.NullString
	if in.ExpiresAt != nil && strings.TrimSpace(*in.ExpiresAt) != "" {
		expiresAt = sql.NullString{String: strings.TrimSpace(*in.ExpiresAt), Valid: true}
	}
	_, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO ip_bans (ip, reason, banned_at, expires_at, permanent, fail_count, released_at, actor)
		VALUES (?, ?, CURRENT_TIMESTAMP, ?, ?, 0, NULL, ?)
		ON CONFLICT(ip) DO UPDATE SET
			reason = excluded.reason,
			banned_at = CURRENT_TIMESTAMP,
			expires_at = excluded.expires_at,
			permanent = excluded.permanent,
			released_at = NULL,
			actor = excluded.actor`,
		ip, strings.TrimSpace(in.Reason), expiresAt, perm, req.Session.Username,
	)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"ip":      ip,
		"banned":  true,
		"success": true,
	}, nil
}

func (s *Service) handleDeleteSecurityBan(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	ip := strings.TrimSpace(extractParamString(req, 0))
	if ip == "" {
		ip = strings.TrimSpace(extractQueryValue(req, "ip"))
	}
	if unescaped, err := url.PathUnescape(ip); err == nil {
		ip = unescaped
	}
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return nil, badRequest("ip is required")
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		UPDATE ip_bans
		SET released_at = CURRENT_TIMESTAMP
		WHERE ip = ? AND released_at IS NULL`, ip)
	if err != nil {
		return nil, internalError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, internalError(err)
	}
	if n == 0 {
		return nil, notFound("ip ban not found")
	}
	return map[string]any{
		"ip":       ip,
		"unbanned": true,
		"success":  true,
	}, nil
}

func (s *Service) handleSaveBanWhitelistConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ManualEntries              []string `json:"manual_entries"`
		AutoIncludeManagedServers  bool     `json:"auto_include_managed_servers"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ManualEntries == nil {
		in.ManualEntries = []string{}
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return nil, internalError(err)
	}
	if err := s.saveSystemSettingRaw(req, "admin_security_ban_whitelist", string(raw)); err != nil {
		return nil, err
	}
	return map[string]any{
		"manual_entries":               in.ManualEntries,
		"auto_include_managed_servers": in.AutoIncludeManagedServers,
		"success":                      true,
	}, nil
}

func (s *Service) handleListLoginLocks(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT id, at, ip, kind, path, username, detail, actor
		FROM security_events
		WHERE kind LIKE '%lock%' OR kind LIKE '%login%'
		ORDER BY id DESC
		LIMIT 200`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	events := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var at, ip, kind, path, username, detail, actor string
		if err := rows.Scan(&id, &at, &ip, &kind, &path, &username, &detail, &actor); err != nil {
			return nil, internalError(err)
		}
		events = append(events, map[string]any{
			"id":       id,
			"at":       at,
			"ip":       ip,
			"kind":     kind,
			"path":     path,
			"username": username,
			"detail":   detail,
			"actor":    actor,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"events":  events,
		"bans":    []any{},
		"success": true,
	}, nil
}

func (s *Service) handleDeleteLoginLock(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	kind := strings.TrimSpace(extractParamString(req, 0))
	key := strings.TrimSpace(extractParamString(req, 1))
	if unescaped, err := url.PathUnescape(key); err == nil {
		key = unescaped
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, badRequest("lock key is required")
	}

	switch strings.ToLower(kind) {
	case "ip", "ban":
		if _, err := s.Store.DB.ExecContext(reqContext(req), `
			UPDATE ip_bans SET released_at = CURRENT_TIMESTAMP WHERE ip = ? AND released_at IS NULL`, key); err != nil {
			return nil, internalError(err)
		}
	case "user", "username":
		if _, err := s.Store.DB.ExecContext(reqContext(req), `
			DELETE FROM security_events WHERE username = ? AND (kind LIKE '%lock%' OR kind LIKE '%login%')`, key); err != nil {
			return nil, internalError(err)
		}
	default:
		if _, err := s.Store.DB.ExecContext(reqContext(req), `
			DELETE FROM security_events WHERE (ip = ? OR username = ?) AND (kind LIKE '%lock%' OR kind LIKE '%login%')`, key, key); err != nil {
			return nil, internalError(err)
		}
	}
	return map[string]any{
		"kind":     kind,
		"key":      key,
		"unlocked": true,
		"bans":     []any{},
		"events":   []any{},
		"success":  true,
	}, nil
}

func (s *Service) ensureFirewallToken(req *rpc.Request, rotate bool) (token, createdAt string, err error) {
	if err := s.requireDB(); err != nil {
		return "", "", err
	}
	if !rotate {
		err = s.Store.DB.QueryRowContext(reqContext(req), `
			SELECT token, created_at FROM firewall_tokens WHERE username = ?`,
			req.Session.Username).Scan(&token, &createdAt)
		if err == nil {
			return token, createdAt, nil
		}
		if err != sql.ErrNoRows {
			return "", "", internalError(err)
		}
	}
	token, err = randomHexToken(16)
	if err != nil {
		return "", "", internalError(err)
	}
	if _, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO firewall_tokens (username, token, created_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(username) DO UPDATE SET
			token = excluded.token,
			created_at = CURRENT_TIMESTAMP`,
		req.Session.Username, token,
	); err != nil {
		return "", "", internalError(err)
	}
	return token, "", nil
}

func (s *Service) handleGetFirewallToken(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	token, createdAt, err := s.ensureFirewallToken(req, false)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"token":      token,
		"created_at": createdAt,
		"success":    true,
	}, nil
}

func (s *Service) handleRotateFirewallToken(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	token, createdAt, err := s.ensureFirewallToken(req, true)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"token":      token,
		"created_at": createdAt,
		"success":    true,
	}, nil
}

func (s *Service) handleAddMyFirewallWhitelist(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	var in struct {
		IP       string `json:"ip"`
		ServerID int64  `json:"server_id"`
		Note     string `json:"note"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	ip := strings.TrimSpace(in.IP)
	if ip == "" {
		ip = "127.0.0.1"
	}
	if _, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO firewall_whitelist (server_id, username, ip, note)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(server_id, ip, username) DO UPDATE SET
			note = excluded.note,
			updated_at = CURRENT_TIMESTAMP`,
		in.ServerID, req.Session.Username, ip, strings.TrimSpace(in.Note),
	); err != nil {
		return nil, internalError(err)
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT id, server_id, username, ip, note, created_at, updated_at
		FROM firewall_whitelist
		WHERE username = ?
		ORDER BY id DESC`, req.Session.Username)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	entries := make([]map[string]any, 0)
	for rows.Next() {
		var id, serverID int64
		var username, entryIP, note, createdAt, updatedAt string
		if err := rows.Scan(&id, &serverID, &username, &entryIP, &note, &createdAt, &updatedAt); err != nil {
			return nil, internalError(err)
		}
		entries = append(entries, map[string]any{
			"id":         id,
			"server_id":  serverID,
			"username":   username,
			"ip":         entryIP,
			"note":       note,
			"created_at": createdAt,
			"updated_at": updatedAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"ip":      ip,
		"entries": entries,
		"success": true,
	}, nil
}

func (s *Service) handleDeleteMyFirewallWhitelist(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	ip := strings.TrimSpace(extractQueryValue(req, "ip"))
	if unescaped, err := url.QueryUnescape(ip); err == nil {
		ip = unescaped
	}
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return nil, badRequest("ip is required")
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		DELETE FROM firewall_whitelist WHERE username = ? AND ip = ?`,
		req.Session.Username, ip,
	)
	if err != nil {
		return nil, internalError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, internalError(err)
	}
	if n == 0 {
		return nil, notFound("firewall whitelist entry not found")
	}
	return map[string]any{
		"deleted": true,
		"ip":      ip,
		"success": true,
	}, nil
}

func (s *Service) handleGetFirewallWhitelist(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	cfg, err := s.getSystemSettingMap(req, "firewall_whitelist_config", map[string]any{
		"quota":      0,
		"ttl_days":   0,
		"server_ids": []int64{},
	})
	if err != nil {
		return nil, err
	}

	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT id, server_id, username, ip, note, created_at, updated_at
		FROM firewall_whitelist
		ORDER BY id DESC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	entries := make([]map[string]any, 0)
	for rows.Next() {
		var id, serverID int64
		var username, ip, note, createdAt, updatedAt string
		if err := rows.Scan(&id, &serverID, &username, &ip, &note, &createdAt, &updatedAt); err != nil {
			return nil, internalError(err)
		}
		entries = append(entries, map[string]any{
			"id":         id,
			"server_id":  serverID,
			"username":   username,
			"ip":         ip,
			"note":       note,
			"created_at": createdAt,
			"updated_at": updatedAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	cfg["entries"] = entries
	return cfg, nil
}

func (s *Service) handleSaveFirewallWhitelistConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.saveSystemSettingMap(req, "firewall_whitelist_config"); err != nil {
		return nil, err
	}
	return map[string]any{"success": true}, nil
}

func (s *Service) handleDeleteFirewallWhitelist(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	ip := strings.TrimSpace(extractQueryValue(req, "ip"))
	if unescaped, err := url.QueryUnescape(ip); err == nil {
		ip = unescaped
	}
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return nil, badRequest("ip is required")
	}
	serverIDStr := strings.TrimSpace(extractQueryValue(req, "server_id"))

	var (
		res sql.Result
		err error
	)
	if serverIDStr != "" {
		serverID, parseErr := strconv.ParseInt(serverIDStr, 10, 64)
		if parseErr != nil {
			return nil, badRequest("invalid server_id")
		}
		res, err = s.Store.DB.ExecContext(reqContext(req), `
			DELETE FROM firewall_whitelist WHERE server_id = ? AND ip = ?`,
			serverID, ip,
		)
	} else {
		res, err = s.Store.DB.ExecContext(reqContext(req), `
			DELETE FROM firewall_whitelist WHERE ip = ?`, ip)
	}
	if err != nil {
		return nil, internalError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, internalError(err)
	}
	if n == 0 {
		return nil, notFound("firewall whitelist entry not found")
	}
	return map[string]any{
		"deleted": true,
		"ip":      ip,
		"success": true,
	}, nil
}
