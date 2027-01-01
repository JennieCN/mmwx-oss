package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

const (
	OpSetupStatus       = "6aef8420eb880008" // ¤6aef8420eb880008
	OpSetupCreateAdmin  = "af571db73f44f298" // ¤af571db73f44f298
	OpAuthLogin         = "28ec3383085586ea" // ¤28ec3383085586ea
	OpUserNodes         = "88f9f1a33527490e" // ¤88f9f1a33527490e
	OpUserSettings      = "8f8d888d1bdccacd" // ¤8f8d888d1bdccacd
)

func (s *Server) registerSetupAndAuthOps() {
	s.registry.RegisterPublic(rpc.ScopeUser, OpSetupStatus, s.opSetupStatus)
	s.registry.RegisterPublic(rpc.ScopeUser, OpSetupCreateAdmin, s.opSetupCreateAdmin)
	s.registry.RegisterPublic(rpc.ScopeUser, OpAuthLogin, s.opAuthLogin)
	s.registry.Register(rpc.ScopeUser, OpUserNodes, s.opUserNodes)
	s.registry.Register(rpc.ScopeUser, OpUserSettings, s.opUserSettings)
}

func (s *Server) opSetupStatus(req *rpc.Request) (any, error) {
	var count int
	if err := s.db.QueryRowContext(req.Context, `SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return nil, err
	}
	return map[string]any{
		"needs_setup": count == 0,
		"database": map[string]any{
			"driver": s.driver,
		},
	}, nil
}

type createAdminPayload struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
}

func (s *Server) opSetupCreateAdmin(req *rpc.Request) (any, error) {
	var p createAdminPayload
	if len(req.Params) == 0 || json.Unmarshal(req.Params, &p) != nil {
		return nil, rpc.NewStatusError(http.StatusBadRequest, map[string]any{"error": "invalid request payload"})
	}
	p.Username = strings.TrimSpace(p.Username)
	p.Nickname = strings.TrimSpace(p.Nickname)
	p.Email = strings.TrimSpace(p.Email)
	if p.Username == "" || p.Password == "" {
		return nil, rpc.NewStatusError(http.StatusBadRequest, map[string]any{"error": "username and password are required"})
	}

	tx, err := s.db.BeginTx(req.Context, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var count int
	if err := tx.QueryRowContext(req.Context, `SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, rpc.NewStatusError(http.StatusForbidden, map[string]any{
			"error": "系统已初始化，无法创建初始管理员",
		})
	}

	hash, err := auth.HashPassword(p.Password)
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(req.Context, `
		INSERT INTO users (username, password_hash, email, nickname, role, is_active)
		VALUES (?, ?, ?, ?, 'admin', 1)
	`, p.Username, hash, p.Email, p.Nickname); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return rpc.Created(map[string]any{
		"username": p.Username,
		"nickname": p.Nickname,
		"email":    p.Email,
	}), nil
}

type loginPayload struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (s *Server) opAuthLogin(req *rpc.Request) (any, error) {
	var p loginPayload
	if len(req.Params) == 0 || json.Unmarshal(req.Params, &p) != nil {
		return nil, rpc.NewStatusError(http.StatusBadRequest, map[string]any{"error": "invalid request payload"})
	}
	p.Username = strings.TrimSpace(p.Username)
	if p.Username == "" || p.Password == "" {
		return nil, rpc.NewStatusError(http.StatusBadRequest, map[string]any{"error": "username and password are required"})
	}

	user, sess, err := s.authMgr.Login(req.Context, req.ClientIP, "/api/login", p.Username, p.Password)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrTooManyAttempts):
			return nil, rpc.NewStatusError(http.StatusTooManyRequests, map[string]any{
				"error": "too many login attempts, please try again later",
			})
		case errors.Is(err, auth.ErrInvalidCredentials):
			return nil, rpc.NewStatusError(http.StatusUnauthorized, map[string]any{
				"error": "invalid credentials",
			})
		default:
			return nil, err
		}
	}

	// 若用户开启了两步验证 (2FA)，撤销刚签发的会话并下发短期 pending token，强制完成二次校验后再签发正式会话。
	var totpEnabled int
	var totpSecret string
	if err := s.db.QueryRowContext(req.Context,
		`SELECT COALESCE(totp_enabled, 0), COALESCE(totp_secret, '') FROM users WHERE username = ?`,
		user.Username,
	).Scan(&totpEnabled, &totpSecret); err != nil && !errors.Is(err, sql.ErrNoRows) {
		_ = s.authMgr.DeleteSession(req.Context, sess.Token)
		return nil, err
	}
	if totpEnabled != 0 {
		_ = s.authMgr.DeleteSession(req.Context, sess.Token)
		if strings.TrimSpace(totpSecret) == "" {
			return nil, rpc.NewStatusError(http.StatusForbidden, map[string]any{
				"error": "2FA is misconfigured for this account",
			})
		}
		s.pruneExpired2FAPending(req.Context)
		twoFactorToken, err := auth.GenerateToken()
		if err != nil {
			return nil, err
		}
		pendingVal, err := json.Marshal(map[string]any{
			"username":   user.Username,
			"expires_at": time.Now().UTC().Add(5 * time.Minute).Format(time.RFC3339),
			"attempts":   0,
		})
		if err != nil {
			return nil, err
		}
		if _, err := s.db.ExecContext(req.Context,
			`INSERT INTO system_settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
			"2fa_pending:"+twoFactorToken, string(pendingVal),
		); err != nil {
			return nil, err
		}
		return map[string]any{
			"requires_2fa":     true,
			"two_factor_token": twoFactorToken,
			"username":         user.Username,
		}, nil
	}

	return map[string]any{
		"token":      sess.Token,
		"expires_at": sess.ExpiresAt.UTC().Format(time.RFC3339Nano),
		"username":   user.Username,
		"email":      user.Email,
		"nickname":   user.Nickname,
		"avatar_url": user.AvatarURL,
		"role":       user.Role,
		"is_admin":   user.Role == "admin",
	}, nil
}

// pruneExpired2FAPending opportunistically deletes expired or malformed 2fa_pending:* entries
// (bounded to 50 rows per login) so abandoned 2FA challenges do not accumulate unboundedly.
func (s *Server) pruneExpired2FAPending(ctx context.Context) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT key, value FROM system_settings WHERE key LIKE '2fa_pending:%' LIMIT 50`,
	)
	if err != nil {
		return
	}
	now := time.Now().UTC()
	var expiredKeys []string
	for rows.Next() {
		var k, v string
		if scanErr := rows.Scan(&k, &v); scanErr != nil {
			continue
		}
		var pending struct {
			ExpiresAt string `json:"expires_at"`
		}
		if json.Unmarshal([]byte(v), &pending) != nil || strings.TrimSpace(pending.ExpiresAt) == "" {
			expiredKeys = append(expiredKeys, k)
			continue
		}
		exp, parseErr := time.Parse(time.RFC3339, strings.TrimSpace(pending.ExpiresAt))
		if parseErr != nil || !exp.After(now) {
			expiredKeys = append(expiredKeys, k)
		}
	}
	_ = rows.Close()
	for _, k := range expiredKeys {
		_, _ = s.db.ExecContext(ctx, `DELETE FROM system_settings WHERE key = ?`, k)
	}
}

type nodeItem struct {
	ID       int64  `json:"id"`
	NodeName string `json:"node_name"`
	Protocol string `json:"protocol"`
	RawURL   string `json:"raw_url"`
	Enabled  bool   `json:"enabled"`
	Tag      string `json:"tag"`
	NodeType string `json:"node_type"`
}

func (s *Server) opUserNodes(req *rpc.Request) (any, error) {
	rows, err := s.db.QueryContext(req.Context, `
		SELECT id, node_name, protocol, raw_url, enabled, tag, node_type
		FROM nodes
		WHERE username = ?
		ORDER BY id ASC
	`, req.Session.Username)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	nodes := make([]nodeItem, 0)
	for rows.Next() {
		var item nodeItem
		var enabled int
		if err := rows.Scan(&item.ID, &item.NodeName, &item.Protocol, &item.RawURL, &enabled, &item.Tag, &item.NodeType); err != nil {
			return nil, err
		}
		item.Enabled = enabled != 0
		nodes = append(nodes, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return map[string]any{"nodes": nodes}, nil
}

func (s *Server) opUserSettings(req *rpc.Request) (any, error) {
	var (
		matchRule                string
		cacheExpireMinutes       int
		syncTraffic              int
		syncScope                string
		keepNodeName             int
		customRulesEnabled       int
		enableShortLink          int
		useNewTemplateSystem     int
		enableProxyProvider      int
		nodeNameFilter           string
		nodeOrderRaw             string
		defaultTemplateFilename  string
		onboardingState          string
		appendSubInfo            int
		forceSyncExternal        int
		debugEnabled             int
	)
	err := s.db.QueryRowContext(req.Context, `
		SELECT match_rule, cache_expire_minutes, sync_traffic, sync_scope, keep_node_name,
		       custom_rules_enabled, enable_short_link, use_new_template_system, enable_proxy_provider,
		       node_name_filter, node_order, default_template_filename, onboarding_state,
		       append_sub_info, force_sync_external, debug_enabled
		FROM user_settings
		WHERE username = ?
	`, req.Session.Username).Scan(
		&matchRule, &cacheExpireMinutes, &syncTraffic, &syncScope, &keepNodeName,
		&customRulesEnabled, &enableShortLink, &useNewTemplateSystem, &enableProxyProvider,
		&nodeNameFilter, &nodeOrderRaw, &defaultTemplateFilename, &onboardingState,
		&appendSubInfo, &forceSyncExternal, &debugEnabled,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return map[string]any{
			"match_rule":                "node_name",
			"cache_expire_minutes":      0,
			"sync_traffic":              false,
			"sync_scope":                "saved_only",
			"keep_node_name":            true,
			"custom_rules_enabled":      false,
			"enable_short_link":         false,
			"use_new_template_system":   true,
			"enable_proxy_provider":     false,
			"node_name_filter":          "剩余|流量|到期|订阅|时间|重置",
			"node_order":                []any{},
			"default_template_filename": "",
			"onboarding_state":          "",
			"append_sub_info":           false,
			"force_sync_external":       false,
			"debug_enabled":             false,
		}, nil
	}
	if err != nil {
		return nil, err
	}

	var nodeOrder []any
	if err := json.Unmarshal([]byte(nodeOrderRaw), &nodeOrder); err != nil {
		nodeOrder = []any{}
	}
	return map[string]any{
		"match_rule":                matchRule,
		"cache_expire_minutes":      cacheExpireMinutes,
		"sync_traffic":              syncTraffic != 0,
		"sync_scope":                syncScope,
		"keep_node_name":            keepNodeName != 0,
		"custom_rules_enabled":      customRulesEnabled != 0,
		"enable_short_link":         enableShortLink != 0,
		"use_new_template_system":   useNewTemplateSystem != 0,
		"enable_proxy_provider":     enableProxyProvider != 0,
		"node_name_filter":          nodeNameFilter,
		"node_order":                nodeOrder,
		"default_template_filename": defaultTemplateFilename,
		"onboarding_state":          onboardingState,
		"append_sub_info":           appendSubInfo != 0,
		"force_sync_external":       forceSyncExternal != 0,
		"debug_enabled":             debugEnabled != 0,
	}, nil
}
