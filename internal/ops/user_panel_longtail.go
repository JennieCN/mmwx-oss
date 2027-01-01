package ops

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"database/sql"
	"encoding/base32"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

// RegisterUserPanelLongtail registers login/2FA public ops, index pages,
// probe-page, settings/2FA, and dashboard longtail ops (47 ops total).
func RegisterUserPanelLongtail(svc *Service, reg *rpc.Registry) {
	if svc == nil {
		svc = &Service{}
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}

	// Public / pre-login ops (8 ops, ScopeUser RegisterPublic)
	reg.RegisterPublic(rpc.ScopeUser, "af27c2a2aa96215b", svc.handlePublicDomainCheck)
	reg.RegisterPublic(rpc.ScopeUser, "d3667e1b9632610e", svc.handlePublic2FARecoveryLogin)
	reg.RegisterPublic(rpc.ScopeUser, "e267e7b0d144409f", svc.handlePublic2FACodeLogin)
	reg.RegisterPublic(rpc.ScopeUser, "e84a3c1a795d55be", svc.handlePublicGetSystemSettingJSON("captcha_config", map[string]any{
		"enabled":  false,
		"provider": "none",
		"site_key": "",
	}))
	reg.RegisterPublic(rpc.ScopeUser, "178178240b76b6b5", svc.handlePublicPanelConfig)
	reg.RegisterPublic(rpc.ScopeUser, "1cc154aa90bce5bd", svc.handlePublicPanelDomain)
	reg.RegisterPublic(rpc.ScopeUser, "1e9a7bc3bbac9b61", svc.handlePublicGetSystemSettingJSON("branding", map[string]any{
		"name":     "MMWX",
		"title":    "MMWX",
		"subtitle": "",
		"logo":     "",
	}))
	reg.RegisterPublic(rpc.ScopeUser, "8d636507a61793fa", svc.handlePublicRefetchInterval)

	// Settings / 2FA / Password (5 ops, ScopeUser)
	reg.Register(rpc.ScopeUser, "86be0d12e03bac6e", svc.handleUserGet2FAStatus)
	reg.Register(rpc.ScopeUser, "0b7605838a2c30df", svc.handleUserSetup2FA)
	reg.Register(rpc.ScopeUser, "e2995d541a002ebb", svc.handleUserEnable2FA)
	reg.Register(rpc.ScopeUser, "f7177b055561206a", svc.handleUserDisable2FA)
	reg.Register(rpc.ScopeUser, "b5932f25937da06e", svc.handleUserChangePassword)

	// Shared node test / health report (1 op, ScopeUser)
	reg.Register(rpc.ScopeUser, "941c184d98d3fec8", svc.handleUserNodeHealthReport)

	// Index-RmyMUiDm user ops (12 ops, ScopeUser)
	reg.Register(rpc.ScopeUser, "33eec771d7c4427d", svc.handleUserIndexOverview)
	reg.Register(rpc.ScopeUser, "66a47b707255a848", svc.handleUserGenerateQRCode)
	reg.Register(rpc.ScopeUser, "6ada6023847d95c0", svc.handleUserAnnouncements)
	reg.Register(rpc.ScopeUser, "6b0856c86aeafb3a", svc.handleUserSessionAction)
	reg.Register(rpc.ScopeUser, "6d580fac13a02792", svc.handleUserTelegramBinding)
	reg.Register(rpc.ScopeUser, "8c9ec059c6f590c3", svc.handleUserActiveSessions)
	reg.Register(rpc.ScopeUser, "d5d72fdc8d0da145", svc.handleUserSwitchOrRevokeSession)
	reg.Register(rpc.ScopeUser, "d7f51baec9b35af1", svc.handleUserPutUIState)
	reg.Register(rpc.ScopeUser, "dcc0406805094624", svc.handleUserDeleteSavedItem)
	reg.Register(rpc.ScopeUser, "e7272ed525d2f403", svc.handleUserRememberMe)
	reg.Register(rpc.ScopeUser, "ff1f6d7f55aa12dd", svc.handleUserListSavedSessions)
	reg.Register(rpc.ScopeUser, "fff31ea559d3d650", svc.handleUserSaveNamedSession)

	// Index-Y6mTf8NN user ops (4 ops, ScopeUser)
	reg.Register(rpc.ScopeUser, "61ad2af61d577b98", svc.handleUserTrafficSummary)
	reg.Register(rpc.ScopeUser, "8721157cbbb3e22f", svc.handleUserTrafficNodes)
	reg.Register(rpc.ScopeUser, "d3df32eef05d2933", svc.handleUserUpdatePackageAssignment)
	reg.Register(rpc.ScopeUser, "e8b35fbb6be26e4a", svc.handleUserTrafficLive)

	// Probe-page admin ops (3 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "112411b24469f99d", svc.handleGetSystemSettingJSON("probe_page_settings", map[string]any{
		"enabled":      false,
		"title":        "",
		"subtitle":     "",
		"show_offline": true,
	}))
	reg.Register(rpc.ScopeAdmin, "209398eb23b1daa9", svc.handleGetSystemSettingJSON("probe_page_layout", map[string]any{
		"columns":      3,
		"show_traffic": true,
		"show_speed":   true,
		"nodes":        []any{},
	}))
	reg.Register(rpc.ScopeAdmin, "986e93a0bad87fcd", svc.handleGetSystemSettingJSON("probe_page_display", map[string]any{
		"theme":            "auto",
		"refresh_interval": 10,
		"public":           false,
	}))

	// Index-RmyMUiDm admin ops (4 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "4060477b9b89a267", svc.handleAdminOverrideScriptsEnabled)
	reg.Register(rpc.ScopeAdmin, "49622c4eb2df888f", svc.handleAdminIndexOverview)
	reg.Register(rpc.ScopeAdmin, "60714435d2954a69", svc.handleAdminUpdateCheck)
	reg.Register(rpc.ScopeAdmin, "7cca98762df7607a", svc.handleAdminDatabaseStatus)

	// Index-Y6mTf8NN admin ops (10 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "140074508658afce", svc.handleAdminNodeConnections)
	reg.Register(rpc.ScopeAdmin, "28d6d37f9eb3e458", svc.handleAdminActiveUsers)
	reg.Register(rpc.ScopeAdmin, "375b1839c97b790f", svc.handleAdminNodeTotals)
	reg.Register(rpc.ScopeAdmin, "39b6dc29b0e71be7", svc.handleAdminExchangeRates)
	reg.Register(rpc.ScopeAdmin, "4e64659fd8bd9731", svc.handleAdminUserSpeeds)
	reg.Register(rpc.ScopeAdmin, "4ea57993050010d1", svc.handleAdminUserPeriodLedger)
	reg.Register(rpc.ScopeAdmin, "68fe1566533374c0", svc.handleAdminLandingSources)
	reg.Register(rpc.ScopeAdmin, "6e2932329c3ec02d", svc.handleAdminNodeDateDetail)
	reg.Register(rpc.ScopeAdmin, "7d875b19e28b94a8", svc.handleAdminUserConnections)
	reg.Register(rpc.ScopeAdmin, "b3213cfcb0ddf3c5", svc.handleAdminTrafficNodeUsers)
}

// --- Public / Pre-login handlers ---

func (s *Service) handlePublicGetSystemSettingJSON(key string, defaults map[string]any) rpc.Handler {
	return func(req *rpc.Request) (any, error) {
		return s.getSystemSettingMap(req, key, defaults)
	}
}

func (s *Service) handlePublicDomainCheck(req *rpc.Request) (any, error) {
	var body struct {
		Domain string `json:"domain"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	domain := strings.TrimSpace(body.Domain)
	if err := s.setSystemSetting(reqContext(req), "last_domain_check", domain); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"ok":      true,
		"valid":   domain != "",
		"allowed": true,
		"domain":  domain,
	}, nil
}

const (
	max2FAAttemptsPerToken = 5
	max2FAUserFailures     = 5
	max2FAIPFailures       = 10
	twoFAFailureWindow     = 15 * time.Minute
)

type twoFAPendingRecord struct {
	Username  string `json:"username"`
	ExpiresAt string `json:"expires_at"`
	Attempts  int    `json:"attempts"`
}

type resolved2FAUser struct {
	UserID        int64
	Username      string
	Email         string
	Nickname      string
	AvatarURL     string
	Role          string
	TotpSecret    string
	TotpEnabled   int
	RecoveryJSON  string
	PendingKey    string
	PendingRecord *twoFAPendingRecord
	PendingRaw    string
}

func twoFAClientIP(req *rpc.Request) string {
	if req != nil {
		if ip := strings.TrimSpace(req.ClientIP); ip != "" {
			return ip
		}
	}
	return "127.0.0.1"
}

func twoFARateLimitError() error {
	return rpc.NewStatusError(429, map[string]any{"error": "too many 2FA attempts, please try again later"})
}

func (s *Service) countRecent2FAFailures(ctx context.Context, ip, username string) (ipCount, userCount int, err error) {
	cutoff := time.Now().UTC().Add(-twoFAFailureWindow).Format("2006-01-02 15:04:05")
	if ip != "" {
		if err = s.Store.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM security_events WHERE kind IN ('2fa_fail', '2fa_locked') AND ip = ? AND at >= ?`,
			ip, cutoff,
		).Scan(&ipCount); err != nil {
			return 0, 0, err
		}
	}
	if username != "" {
		if err = s.Store.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM security_events WHERE kind IN ('2fa_fail', '2fa_locked') AND username = ? AND at >= ?`,
			username, cutoff,
		).Scan(&userCount); err != nil {
			return 0, 0, err
		}
	}
	return ipCount, userCount, nil
}

func (s *Service) is2FARateLimited(ctx context.Context, ip, username string) (bool, error) {
	ipCount, userCount, err := s.countRecent2FAFailures(ctx, ip, username)
	if err != nil {
		return false, err
	}
	if ip != "" && ipCount >= max2FAIPFailures {
		return true, nil
	}
	if username != "" && userCount >= max2FAUserFailures {
		return true, nil
	}
	return false, nil
}

func (s *Service) incrementPending2FAAttempts(ctx context.Context, u *resolved2FAUser) (attempts int, locked bool) {
	if u == nil || u.PendingKey == "" || s.Store == nil || s.Store.DB == nil {
		return 0, false
	}
	curRaw := u.PendingRaw
	curRec := u.PendingRecord
	for i := 0; i < 4; i++ {
		if curRec == nil {
			raw, ok, err := s.getSystemSetting(ctx, u.PendingKey)
			if err != nil || !ok {
				return max2FAAttemptsPerToken, true
			}
			var parsed twoFAPendingRecord
			if json.Unmarshal([]byte(raw), &parsed) != nil {
				_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM system_settings WHERE key = ?`, u.PendingKey)
				return max2FAAttemptsPerToken, true
			}
			curRaw = raw
			curRec = &parsed
		}
		nextAttempts := curRec.Attempts + 1
		if nextAttempts >= max2FAAttemptsPerToken {
			_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM system_settings WHERE key = ?`, u.PendingKey)
			return nextAttempts, true
		}
		nextRec := twoFAPendingRecord{
			Username:  curRec.Username,
			ExpiresAt: curRec.ExpiresAt,
			Attempts:  nextAttempts,
		}
		nextBytes, err := json.Marshal(nextRec)
		if err != nil {
			return nextAttempts, false
		}
		res, err := s.Store.DB.ExecContext(ctx,
			`UPDATE system_settings SET value = ? WHERE key = ? AND value = ?`,
			string(nextBytes), u.PendingKey, curRaw,
		)
		if err != nil {
			return nextAttempts, false
		}
		if n, _ := res.RowsAffected(); n > 0 {
			u.PendingRaw = string(nextBytes)
			u.PendingRecord = &nextRec
			return nextAttempts, false
		}
		curRec = nil
	}
	return max2FAAttemptsPerToken, true
}

func (s *Service) record2FAFailure(ctx context.Context, req *rpc.Request, u *resolved2FAUser, username, reason string) bool {
	if s.Store == nil || s.Store.DB == nil {
		return false
	}
	ip := twoFAClientIP(req)
	uname := strings.TrimSpace(username)
	if u != nil && u.Username != "" {
		uname = u.Username
	}
	attempts, tokenLocked := s.incrementPending2FAAttempts(ctx, u)
	prevIP, prevUser, _ := s.countRecent2FAFailures(ctx, ip, uname)
	locked := tokenLocked ||
		(uname != "" && prevUser+1 >= max2FAUserFailures) ||
		(ip != "" && prevIP+1 >= max2FAIPFailures)
	if locked && u != nil && u.PendingKey != "" {
		_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM system_settings WHERE key = ?`, u.PendingKey)
	}
	kind := "2fa_fail"
	if locked {
		kind = "2fa_locked"
	}
	detail := fmt.Sprintf("reason=%s attempts=%d user_failures=%d", reason, attempts, prevUser+1)
	nowStr := time.Now().UTC().Format("2006-01-02 15:04:05")
	_, _ = s.Store.DB.ExecContext(ctx, `
		INSERT INTO security_events (at, ip, kind, path, username, detail, actor)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, nowStr, ip, kind, "/api/2fa", uname, detail, "")
	return locked
}

func (s *Service) resolve2FAUser(req *rpc.Request, twoFactorToken, username, password string) (*resolved2FAUser, error) {
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	ip := twoFAClientIP(req)
	tok := strings.TrimSpace(twoFactorToken)
	uname := strings.TrimSpace(username)
	pendingKey := ""
	var pendingRec *twoFAPendingRecord
	pendingRaw := ""
	verifiedByToken := false

	if limited, err := s.is2FARateLimited(ctx, ip, ""); err != nil {
		return nil, internalError(err)
	} else if limited {
		return nil, twoFARateLimitError()
	}

	if tok != "" {
		key := "2fa_pending:" + tok
		raw, ok, err := s.getSystemSetting(ctx, key)
		if err != nil {
			return nil, internalError(err)
		}
		if !ok || strings.TrimSpace(raw) == "" {
			if s.record2FAFailure(ctx, req, nil, uname, "unknown_or_expired_token") {
				return nil, twoFARateLimitError()
			}
			return nil, rpc.NewStatusError(401, map[string]any{"error": "invalid or expired 2FA token"})
		}
		var pending twoFAPendingRecord
		if err := json.Unmarshal([]byte(raw), &pending); err != nil ||
			strings.TrimSpace(pending.Username) == "" ||
			strings.TrimSpace(pending.ExpiresAt) == "" {
			_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM system_settings WHERE key = ?`, key)
			if s.record2FAFailure(ctx, req, nil, uname, "malformed_token") {
				return nil, twoFARateLimitError()
			}
			return nil, rpc.NewStatusError(401, map[string]any{"error": "invalid or expired 2FA token"})
		}
		exp, parseErr := time.Parse(time.RFC3339, strings.TrimSpace(pending.ExpiresAt))
		if parseErr != nil || !exp.After(time.Now().UTC()) {
			_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM system_settings WHERE key = ?`, key)
			if s.record2FAFailure(ctx, req, nil, strings.TrimSpace(pending.Username), "expired_token") {
				return nil, twoFARateLimitError()
			}
			return nil, rpc.NewStatusError(401, map[string]any{"error": "invalid or expired 2FA token"})
		}
		if pending.Attempts >= max2FAAttemptsPerToken {
			_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM system_settings WHERE key = ?`, key)
			return nil, twoFARateLimitError()
		}
		uname = strings.TrimSpace(pending.Username)
		pendingKey = key
		pendingRec = &pending
		pendingRaw = raw
		verifiedByToken = true
	} else if uname == "" || password == "" {
		if s.record2FAFailure(ctx, req, nil, uname, "missing_credentials") {
			return nil, twoFARateLimitError()
		}
		return nil, rpc.NewStatusError(401, map[string]any{"error": "invalid or expired 2FA token"})
	}

	if limited, err := s.is2FARateLimited(ctx, ip, uname); err != nil {
		return nil, internalError(err)
	} else if limited {
		return nil, twoFARateLimitError()
	}

	var u resolved2FAUser
	var passwordHash string
	var isActive int
	err := s.Store.DB.QueryRowContext(ctx,
		`SELECT rowid, username, COALESCE(email, ''), COALESCE(nickname, ''), COALESCE(avatar_url, ''), role, password_hash, COALESCE(totp_secret, ''), COALESCE(totp_enabled, 0), COALESCE(recovery_codes, '[]'), COALESCE(is_active, 1) FROM users WHERE username = ?`,
		uname,
	).Scan(&u.UserID, &u.Username, &u.Email, &u.Nickname, &u.AvatarURL, &u.Role, &passwordHash, &u.TotpSecret, &u.TotpEnabled, &u.RecoveryJSON, &isActive)
	if err == sql.ErrNoRows || isActive == 0 {
		if pendingKey != "" {
			_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM system_settings WHERE key = ?`, pendingKey)
		}
		if s.record2FAFailure(ctx, req, nil, uname, "unknown_or_inactive_user") {
			return nil, twoFARateLimitError()
		}
		return nil, rpc.NewStatusError(401, map[string]any{"error": "invalid or expired 2FA token"})
	}
	if err != nil {
		return nil, internalError(err)
	}
	u.PendingKey = pendingKey
	u.PendingRecord = pendingRec
	u.PendingRaw = pendingRaw
	if !verifiedByToken || password != "" {
		if ok := auth.VerifyPassword(passwordHash, password); !ok {
			if s.record2FAFailure(ctx, req, &u, u.Username, "invalid_password") {
				return nil, twoFARateLimitError()
			}
			return nil, rpc.NewStatusError(401, map[string]any{"error": "invalid credentials"})
		}
	}
	if u.TotpEnabled == 0 {
		return nil, rpc.NewStatusError(400, map[string]any{"error": "2FA is not enabled for this user"})
	}
	return &u, nil
}

func (s *Service) issue2FASessionResponse(req *rpc.Request, u *resolved2FAUser) (map[string]any, error) {
	if s.AuthMgr == nil {
		return nil, internalError(fmt.Errorf("auth manager is not initialized"))
	}
	ctx := reqContext(req)
	if u.PendingKey != "" {
		if err := s.requireDB(); err != nil {
			return nil, err
		}
		res, err := s.Store.DB.ExecContext(ctx, `DELETE FROM system_settings WHERE key = ?`, u.PendingKey)
		if err != nil {
			return nil, internalError(err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return nil, internalError(err)
		}
		if n == 0 {
			return nil, rpc.NewStatusError(401, map[string]any{"error": "invalid or expired 2FA token"})
		}
	}
	sess, err := s.AuthMgr.CreateSession(ctx, u.UserID, u.Username, u.Role)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"success":      true,
		"ok":           true,
		"verified":     true,
		"requires_2fa": false,
		"token":        sess.Token,
		"expires_at":   sess.ExpiresAt.UTC().Format(time.RFC3339Nano),
		"username":     u.Username,
		"email":        u.Email,
		"nickname":     u.Nickname,
		"avatar_url":   u.AvatarURL,
		"role":         u.Role,
		"is_admin":     strings.EqualFold(u.Role, "admin"),
	}, nil
}

func (s *Service) handlePublic2FARecoveryLogin(req *rpc.Request) (any, error) {
	var body struct {
		TwoFactorToken string `json:"two_factor_token"`
		RecoveryCode   string `json:"recovery_code"`
		Username       string `json:"username"`
		Password       string `json:"password"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if strings.TrimSpace(body.RecoveryCode) == "" {
		return nil, badRequest("recovery_code is required")
	}
	if strings.TrimSpace(body.TwoFactorToken) == "" && strings.TrimSpace(body.Username) == "" {
		return nil, badRequest("two_factor_token is required")
	}
	u, err := s.resolve2FAUser(req, body.TwoFactorToken, body.Username, body.Password)
	if err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	var codes []string
	_ = json.Unmarshal([]byte(u.RecoveryJSON), &codes)
	if len(codes) == 0 {
		if s.record2FAFailure(ctx, req, u, u.Username, "invalid_recovery_code") {
			return nil, twoFARateLimitError()
		}
		return nil, rpc.NewStatusError(401, map[string]any{"error": "invalid recovery code"})
	}
	matchedIdx := -1
	for i, c := range codes {
		if c == strings.TrimSpace(body.RecoveryCode) {
			matchedIdx = i
			break
		}
	}
	if matchedIdx < 0 {
		if s.record2FAFailure(ctx, req, u, u.Username, "invalid_recovery_code") {
			return nil, twoFARateLimitError()
		}
		return nil, rpc.NewStatusError(401, map[string]any{"error": "invalid recovery code"})
	}
	if s.AuthMgr == nil {
		return nil, internalError(fmt.Errorf("auth manager is not initialized"))
	}
	updated := make([]string, 0, len(codes)-1)
	updated = append(updated, codes[:matchedIdx]...)
	updated = append(updated, codes[matchedIdx+1:]...)
	b, _ := json.Marshal(updated)

	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, internalError(err)
	}
	defer func() { _ = tx.Rollback() }()

	if u.PendingKey != "" {
		delRes, err := tx.ExecContext(ctx, `DELETE FROM system_settings WHERE key = ?`, u.PendingKey)
		if err != nil {
			return nil, internalError(err)
		}
		if n, _ := delRes.RowsAffected(); n == 0 {
			return nil, rpc.NewStatusError(401, map[string]any{"error": "invalid or expired 2FA token"})
		}
	}
	updRes, err := tx.ExecContext(ctx,
		`UPDATE users SET recovery_codes = ?, updated_at = CURRENT_TIMESTAMP WHERE username = ? AND recovery_codes = ?`,
		string(b), u.Username, u.RecoveryJSON,
	)
	if err != nil {
		return nil, internalError(err)
	}
	if n, _ := updRes.RowsAffected(); n == 0 {
		return nil, rpc.NewStatusError(401, map[string]any{"error": "invalid recovery code"})
	}
	if err := tx.Commit(); err != nil {
		return nil, internalError(err)
	}
	// Pending token has been atomically consumed in the transaction above.
	u.PendingKey = ""
	resp, err := s.issue2FASessionResponse(req, u)
	if err != nil {
		return nil, err
	}
	_ = s.setSystemSetting(ctx, "2fa_recovery_last", u.Username)
	return resp, nil
}

func (s *Service) handlePublic2FACodeLogin(req *rpc.Request) (any, error) {
	var body struct {
		TwoFactorToken string `json:"two_factor_token"`
		Code           string `json:"code"`
		Username       string `json:"username"`
		Password       string `json:"password"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	code := strings.TrimSpace(body.Code)
	if code == "" {
		return nil, badRequest("code is required")
	}
	if strings.TrimSpace(body.TwoFactorToken) == "" && strings.TrimSpace(body.Username) == "" {
		return nil, badRequest("two_factor_token is required")
	}
	u, err := s.resolve2FAUser(req, body.TwoFactorToken, body.Username, body.Password)
	if err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	if strings.TrimSpace(u.TotpSecret) == "" || !verifyTOTPCode(u.TotpSecret, code, time.Now()) {
		if s.record2FAFailure(ctx, req, u, u.Username, "invalid_totp_code") {
			return nil, twoFARateLimitError()
		}
		return nil, rpc.NewStatusError(401, map[string]any{"error": "invalid 2FA code"})
	}
	resp, err := s.issue2FASessionResponse(req, u)
	if err != nil {
		return nil, err
	}
	_ = s.setSystemSetting(ctx, "2fa_login_last", u.Username)
	return resp, nil
}

func (s *Service) handlePublicPanelConfig(req *rpc.Request) (any, error) {
	ctx := reqContext(req)
	cfg := map[string]any{
		"panel_name":      "MMWX",
		"allow_register":  false,
		"captcha_enabled": false,
		"version":         "v0.6.3",
	}
	_, _ = s.getSystemSettingJSON(ctx, "panel_public_config", &cfg)
	return map[string]any{"config": cfg, "ok": true}, nil
}

func (s *Service) handlePublicPanelDomain(req *rpc.Request) (any, error) {
	domain, _, err := s.getSystemSetting(reqContext(req), "panel_domain")
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"domain": domain, "ok": true}, nil
}

func (s *Service) handlePublicRefetchInterval(req *rpc.Request) (any, error) {
	raw, ok, err := s.getSystemSetting(reqContext(req), "public_refetch_interval")
	if err != nil {
		return nil, internalError(err)
	}
	interval := 30
	if ok {
		if v, convErr := strconv.Atoi(strings.TrimSpace(raw)); convErr == nil && v > 0 {
			interval = v
		}
	}
	return map[string]any{"interval": interval, "public_refetch_interval": interval}, nil
}

// --- TOTP helpers (RFC 6238, stdlib only) ---

func generateBase32Secret(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return strings.TrimRight(base32.StdEncoding.EncodeToString(b), "=")
}

func generateRecoveryCodes(count int) []string {
	codes := make([]string, 0, count)
	for i := 0; i < count; i++ {
		codes = append(codes, strings.ToUpper(randomHex(4)))
	}
	return codes
}

func verifyTOTPCode(secret, code string, now time.Time) bool {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return false
	}
	normalized := strings.ToUpper(strings.TrimRight(strings.TrimSpace(secret), "="))
	if pad := len(normalized) % 8; pad != 0 {
		normalized += strings.Repeat("=", 8-pad)
	}
	key, err := base32.StdEncoding.DecodeString(normalized)
	if err != nil || len(key) == 0 {
		return false
	}
	step := now.Unix() / 30
	for offset := int64(-1); offset <= 1; offset++ {
		if totpAtStep(key, uint64(step+offset)) == code {
			return true
		}
	}
	return false
}

func totpAtStep(key []byte, counter uint64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	bin := (int(sum[off]&0x7f) << 24) |
		(int(sum[off+1]&0xff) << 16) |
		(int(sum[off+2]&0xff) << 8) |
		int(sum[off+3]&0xff)
	return fmt.Sprintf("%06d", bin%1000000)
}

// --- Settings / 2FA / Password handlers ---

func (s *Service) handleUserGet2FAStatus(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	var enabled int
	var recoveryJSON string
	err := s.Store.DB.QueryRowContext(reqContext(req),
		`SELECT totp_enabled, recovery_codes FROM users WHERE username = ?`,
		req.Session.Username).Scan(&enabled, &recoveryJSON)
	if err == sql.ErrNoRows {
		return map[string]any{"enabled": false, "totp_enabled": false, "has_recovery_codes": false, "recovery_codes_count": 0}, nil
	}
	if err != nil {
		return nil, internalError(err)
	}
	var codes []string
	_ = json.Unmarshal([]byte(recoveryJSON), &codes)
	return map[string]any{
		"enabled":              enabled != 0,
		"totp_enabled":         enabled != 0,
		"has_recovery_codes":   len(codes) > 0,
		"recovery_codes_count": len(codes),
	}, nil
}

func (s *Service) handleUserSetup2FA(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	var body struct {
		Code   string `json:"code"`
		Secret string `json:"secret"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	secret := strings.TrimSpace(body.Secret)
	if strings.TrimSpace(body.Code) != "" {
		return s.enableUser2FAWithCode(ctx, req.Session.Username, body.Code)
	}
	if secret == "" {
		secret = generateBase32Secret(20)
	}
	if _, err := s.Store.DB.ExecContext(ctx,
		`UPDATE users SET totp_secret = ?, updated_at = CURRENT_TIMESTAMP WHERE username = ?`,
		secret, req.Session.Username); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"ok":          true,
		"enabled":     false,
		"secret":      secret,
		"otpauth_url": fmt.Sprintf("otpauth://totp/MMWX:%s?secret=%s&issuer=MMWX", req.Session.Username, secret),
	}, nil
}

func (s *Service) handleUserEnable2FA(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if strings.TrimSpace(body.Code) == "" {
		return nil, badRequest("code is required")
	}
	return s.enableUser2FAWithCode(reqContext(req), req.Session.Username, body.Code)
}

func (s *Service) enableUser2FAWithCode(ctx context.Context, username, code string) (any, error) {
	var secret, recoveryJSON string
	err := s.Store.DB.QueryRowContext(ctx,
		`SELECT totp_secret, recovery_codes FROM users WHERE username = ?`, username).Scan(&secret, &recoveryJSON)
	if err == sql.ErrNoRows {
		return nil, notFound("user not found")
	}
	if err != nil {
		return nil, internalError(err)
	}
	if secret != "" && !verifyTOTPCode(secret, code, time.Now()) {
		return nil, rpc.NewStatusError(401, map[string]any{"error": "invalid 2FA code"})
	}
	if secret == "" {
		secret = generateBase32Secret(20)
	}
	var codes []string
	_ = json.Unmarshal([]byte(recoveryJSON), &codes)
	if len(codes) == 0 {
		codes = generateRecoveryCodes(8)
	}
	codesJSON, _ := json.Marshal(codes)
	if _, err := s.Store.DB.ExecContext(ctx,
		`UPDATE users SET totp_secret = ?, totp_enabled = 1, recovery_codes = ?, updated_at = CURRENT_TIMESTAMP WHERE username = ?`,
		secret, string(codesJSON), username); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"ok":             true,
		"enabled":        true,
		"totp_enabled":   true,
		"recovery_codes": codes,
	}, nil
}

func (s *Service) handleUserDisable2FA(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	var body struct {
		Password string `json:"password"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body.Password == "" {
		return nil, badRequest("password is required")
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
	ok := auth.VerifyPassword(passwordHash, body.Password)
	if !ok {
		return nil, rpc.NewStatusError(401, map[string]any{"error": "invalid password"})
	}
	if _, err := s.Store.DB.ExecContext(ctx,
		`UPDATE users SET totp_enabled = 0, totp_secret = '', recovery_codes = '[]', updated_at = CURRENT_TIMESTAMP WHERE username = ?`,
		req.Session.Username); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"ok": true, "success": true, "enabled": false, "totp_enabled": false}, nil
}

func (s *Service) handleUserChangePassword(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	var body struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body.CurrentPassword == "" || body.NewPassword == "" {
		return nil, badRequest("current_password and new_password are required")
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
	ok := auth.VerifyPassword(passwordHash, body.CurrentPassword)
	if !ok {
		return nil, rpc.NewStatusError(401, map[string]any{"error": "invalid current password"})
	}
	newHash, err := auth.HashPassword(body.NewPassword)
	if err != nil {
		return nil, badRequest(err.Error())
	}
	if _, err := s.Store.DB.ExecContext(ctx,
		`UPDATE users SET password_hash = ?, updated_at = CURRENT_TIMESTAMP WHERE username = ?`,
		newHash, req.Session.Username); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"ok": true, "success": true}, nil
}

// --- Shared / Index-RmyMUiDm user handlers ---

func (s *Service) handleUserNodeHealthReport(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var body struct {
		Params  []any  `json:"params"`
		NodeID  int64  `json:"node_id"`
		Healthy bool   `json:"healthy"`
		Label   string `json:"label"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body.NodeID == 0 {
		body.NodeID = extractParamInt64(req, 0, "node_id")
	}
	_ = s.setSystemSettingJSON(reqContext(req), fmt.Sprintf("node_health_report:%s:%d", req.Session.Username, body.NodeID), map[string]any{
		"node_id": body.NodeID,
		"healthy": body.Healthy,
		"label":   body.Label,
	})
	return map[string]any{
		"ok":      true,
		"success": true,
		"node_id": body.NodeID,
		"healthy": body.Healthy,
		"label":   body.Label,
	}, nil
}

func (s *Service) handleUserIndexOverview(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	var activeNodes int64
	if s.Store != nil && s.Store.DB != nil {
		_ = s.Store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM nodes WHERE username = ? AND enabled = 1`, req.Session.Username).Scan(&activeNodes)
	}
	return map[string]any{
		"ok":           true,
		"username":     req.Session.Username,
		"role":         req.Session.Role,
		"active_nodes": activeNodes,
	}, nil
}

func (s *Service) handleUserGenerateQRCode(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	var token, shortCode string
	err := s.Store.DB.QueryRowContext(ctx, `SELECT token, COALESCE(user_short_code, '') FROM user_tokens WHERE username = ?`, req.Session.Username).Scan(&token, &shortCode)
	if err == sql.ErrNoRows {
		token = randomHex(16)
		shortCode = randomHex(4)
		_, _ = s.Store.DB.ExecContext(ctx, `INSERT INTO user_tokens (username, token, user_short_code) VALUES (?, ?, ?)`, req.Session.Username, token, shortCode)
	} else if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"ok":         true,
		"token":      token,
		"short_code": shortCode,
		"qr_payload": "/sub/" + token,
	}, nil
}

func (s *Service) handleUserAnnouncements(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req),
		`SELECT id, type, title, body, node_id, created_at FROM announcements ORDER BY id DESC LIMIT 50`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, nodeID int64
		var typ, title, bodyText, createdAt string
		if err := rows.Scan(&id, &typ, &title, &bodyText, &nodeID, &createdAt); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"id":         id,
			"type":       typ,
			"title":      title,
			"body":       bodyText,
			"node_id":    nodeID,
			"created_at": createdAt,
		})
	}
	return map[string]any{"items": items, "announcements": items}, rows.Err()
}

func (s *Service) handleUserSessionAction(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var body struct {
		Params []any `json:"params"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	_ = s.setSystemSettingJSON(reqContext(req), "user_last_action:"+req.Session.Username, body.Params)
	return map[string]any{"ok": true, "success": true}, nil
}

func (s *Service) handleUserTelegramBinding(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	var tgID sql.NullInt64
	var tgUsername string
	var tgBoundAt sql.NullString
	var tgNotify int
	err := s.Store.DB.QueryRowContext(reqContext(req),
		`SELECT telegram_id, telegram_username, telegram_bound_at, tg_notify_enabled FROM users WHERE username = ?`,
		req.Session.Username).Scan(&tgID, &tgUsername, &tgBoundAt, &tgNotify)
	if err == sql.ErrNoRows {
		return map[string]any{"bound": false, "telegram_id": nil, "telegram_username": "", "tg_notify_enabled": false}, nil
	}
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"bound":             tgID.Valid && tgID.Int64 != 0,
		"telegram_id":       tgID.Int64,
		"telegram_username": tgUsername,
		"telegram_bound_at": tgBoundAt.String,
		"tg_notify_enabled": tgNotify != 0,
	}, nil
}

func (s *Service) handleUserActiveSessions(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req),
		`SELECT token, expires_at, created_at FROM sessions WHERE username = ? ORDER BY created_at DESC LIMIT 50`,
		req.Session.Username)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var tok, exp, created string
		if err := rows.Scan(&tok, &exp, &created); err != nil {
			return nil, internalError(err)
		}
		prefix := tok
		if len(prefix) > 8 {
			prefix = prefix[:8] + "..."
		}
		items = append(items, map[string]any{
			"session":    prefix,
			"expires_at": exp,
			"created_at": created,
		})
	}
	return map[string]any{"items": items, "sessions": items}, rows.Err()
}

func (s *Service) handleUserSwitchOrRevokeSession(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	sessName := strings.TrimSpace(extractQueryValue(req, "session"))
	if sessName == "" {
		var body struct {
			Session string `json:"session"`
		}
		_ = decodeBody(req, &body)
		sessName = strings.TrimSpace(body.Session)
	}
	_ = s.setSystemSetting(reqContext(req), "user_active_workspace:"+req.Session.Username, sessName)
	return map[string]any{"ok": true, "success": true, "session": sessName}, nil
}

func (s *Service) handleUserPutUIState(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var body struct {
		State any `json:"state"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingJSON(reqContext(req), "user_ui_state:"+req.Session.Username, body.State); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"ok": true, "state": body.State}, nil
}

func (s *Service) handleUserDeleteSavedItem(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var body struct {
		Params []any `json:"params"`
		ID     any   `json:"id"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	idStr := anyToString(body.ID)
	if idStr == "" {
		idStr = extractParamString(req, 0)
	}
	if idStr == "" {
		idStr = extractQueryValue(req, "id")
	}
	_ = s.setSystemSetting(reqContext(req), "user_last_deleted:"+req.Session.Username, idStr)
	return map[string]any{"ok": true, "deleted": true, "id": idStr}, nil
}

func (s *Service) handleUserRememberMe(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var body struct {
		RememberMe bool `json:"remember_me"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingBool(reqContext(req), "user_remember_me:"+req.Session.Username, body.RememberMe); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"ok": true, "remember_me": body.RememberMe}, nil
}

func (s *Service) handleUserListSavedSessions(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0)
	_, _ = s.getSystemSettingJSON(reqContext(req), "user_saved_sessions:"+req.Session.Username, &items)
	return map[string]any{"items": items, "sessions": items}, nil
}

func (s *Service) handleUserSaveNamedSession(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var body struct {
		Session any    `json:"session"`
		Name    string `json:"name"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	key := "user_saved_sessions:" + req.Session.Username
	items := make([]map[string]any, 0)
	_, _ = s.getSystemSettingJSON(ctx, key, &items)
	entry := map[string]any{
		"name":       strings.TrimSpace(body.Name),
		"session":    body.Session,
		"updated_at": time.Now().UTC().Format(time.RFC3339),
	}
	items = append(items, entry)
	if err := s.setSystemSettingJSON(ctx, key, items); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"ok": true, "session": body.Session, "name": entry["name"]}, nil
}

// --- Index-Y6mTf8NN user handlers ---

func (s *Service) handleUserTrafficSummary(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	var up, down, totalUp, totalDown int64
	_ = s.Store.DB.QueryRowContext(reqContext(req),
		`SELECT COALESCE(SUM(uplink), 0), COALESCE(SUM(downlink), 0), COALESCE(SUM(total_uplink), 0), COALESCE(SUM(total_downlink), 0)
		 FROM user_traffic WHERE username = ?`, req.Session.Username).Scan(&up, &down, &totalUp, &totalDown)
	return map[string]any{
		"username":       req.Session.Username,
		"uplink":         up,
		"downlink":       down,
		"total_uplink":   totalUp,
		"total_downlink": totalDown,
		"total":          up + down,
	}, nil
}

func (s *Service) handleUserTrafficNodes(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req),
		`SELECT node_id, node_name, date, uplink, downlink FROM traffic_daily_user_nodes WHERE username = ? ORDER BY date DESC, node_id ASC LIMIT 100`,
		req.Session.Username)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var nodeID int64
		var nodeName, date string
		var up, down float64
		if err := rows.Scan(&nodeID, &nodeName, &date, &up, &down); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"node_id":   nodeID,
			"node_name": nodeName,
			"date":      date,
			"uplink":    up,
			"downlink":  down,
		})
	}
	return map[string]any{"username": req.Session.Username, "items": items, "nodes": items}, rows.Err()
}

func (s *Service) handleUserUpdatePackageAssignment(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	var body struct {
		AssignmentID int64 `json:"assignment_id"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if body.AssignmentID <= 0 {
		return nil, badRequest("assignment_id is required")
	}
	ctx := reqContext(req)
	var owner string
	err := s.Store.DB.QueryRowContext(ctx, `SELECT username FROM user_package_assignments WHERE id = ?`, body.AssignmentID).Scan(&owner)
	if err == sql.ErrNoRows {
		return nil, notFound("assignment not found")
	}
	if err != nil {
		return nil, internalError(err)
	}
	if owner != req.Session.Username {
		return nil, rpc.NewStatusError(403, map[string]any{"error": "forbidden"})
	}
	if _, err := s.Store.DB.ExecContext(ctx, `UPDATE user_package_assignments SET updated_at = CURRENT_TIMESTAMP WHERE id = ?`, body.AssignmentID); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"ok": true, "assignment_id": body.AssignmentID}, nil
}

func (s *Service) handleUserTrafficLive(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	var up, down int64
	_ = s.Store.DB.QueryRowContext(reqContext(req),
		`SELECT COALESCE(SUM(uplink), 0), COALESCE(SUM(downlink), 0) FROM user_traffic WHERE username = ?`,
		req.Session.Username).Scan(&up, &down)
	return map[string]any{
		"username":       req.Session.Username,
		"uplink":         up,
		"downlink":       down,
		"upload_speed":   0,
		"download_speed": 0,
	}, nil
}

// --- Admin handlers (index-RmyMUiDm & index-Y6mTf8NN) ---

func (s *Service) handleAdminOverrideScriptsEnabled(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	enabled, err := s.getSystemSettingBool(reqContext(req), "override_scripts_enabled", false)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"enabled": enabled, "override_scripts_enabled": enabled}, nil
}

func (s *Service) handleAdminIndexOverview(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	var usersCount, nodesCount, serversCount int64
	_ = s.Store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&usersCount)
	_ = s.Store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM nodes`).Scan(&nodesCount)
	_ = s.Store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM xray_servers`).Scan(&serversCount)
	return map[string]any{
		"ok":      true,
		"users":   usersCount,
		"nodes":   nodesCount,
		"servers": serversCount,
	}, nil
}

func (s *Service) handleAdminUpdateCheck(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	return map[string]any{
		"current_version": "v0.6.3",
		"latest_version":  "v0.6.3",
		"has_update":      false,
		"checked_at":      time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func (s *Service) handleAdminDatabaseStatus(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	var tablesCount int64
	_ = s.Store.DB.QueryRowContext(reqContext(req), `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table'`).Scan(&tablesCount)
	return map[string]any{
		"driver":       "sqlite3",
		"status":       "ok",
		"tables_count": tablesCount,
		"ok":           true,
	}, nil
}

func (s *Service) handleAdminNodeConnections(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req),
		`SELECT id, node_name, protocol, enabled FROM nodes ORDER BY id ASC LIMIT 200`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, enabled int64
		var name, proto string
		if err := rows.Scan(&id, &name, &proto, &enabled); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"id":          id,
			"node_name":   name,
			"protocol":    proto,
			"enabled":     enabled != 0,
			"connections": 0,
		})
	}
	return map[string]any{"nodes": items, "connections": items, "items": items}, rows.Err()
}

func (s *Service) handleAdminActiveUsers(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	days := 30
	if raw := extractQueryValue(req, "days"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			days = v
		}
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req),
		`SELECT username, role, is_active FROM users WHERE is_active = 1 ORDER BY username ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var uname, role string
		var active int64
		if err := rows.Scan(&uname, &role, &active); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"username":  uname,
			"role":      role,
			"is_active": active != 0,
		})
	}
	return map[string]any{"days": days, "count": len(items), "users": items, "items": items}, rows.Err()
}

func (s *Service) handleAdminNodeTotals(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	date := strings.TrimSpace(extractQueryValue(req, "date"))
	query := `SELECT server_id, tag, type, date, uplink, downlink FROM traffic_daily_nodes`
	var args []any
	if date != "" {
		query += ` WHERE date = ?`
		args = append(args, date)
	}
	query += ` ORDER BY date DESC, server_id ASC LIMIT 200`
	rows, err := s.Store.DB.QueryContext(reqContext(req), query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var serverID, up, down int64
		var tag, typ, d string
		if err := rows.Scan(&serverID, &tag, &typ, &d, &up, &down); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"server_id": serverID,
			"tag":       tag,
			"type":      typ,
			"date":      d,
			"uplink":    up,
			"downlink":  down,
		})
	}
	return map[string]any{"date": date, "items": items, "nodes": items}, rows.Err()
}

func (s *Service) handleAdminExchangeRates(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rates := map[string]any{
		"CNY": 1.0,
		"USD": 0.14,
		"EUR": 0.13,
		"HKD": 1.09,
	}
	_, _ = s.getSystemSettingJSON(reqContext(req), "exchange_rates", &rates)
	return map[string]any{"rates": rates, "ok": true}, nil
}

func (s *Service) handleAdminUserSpeeds(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req),
		`SELECT username, server_id, node_id, bucket, peak_up, peak_down, peak_at FROM user_speed_peaks ORDER BY peak_at DESC LIMIT 100`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var uname, bucket, peakAt string
		var serverID, nodeID, peakUp, peakDown int64
		if err := rows.Scan(&uname, &serverID, &nodeID, &bucket, &peakUp, &peakDown, &peakAt); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"username":  uname,
			"server_id": serverID,
			"node_id":   nodeID,
			"bucket":    bucket,
			"peak_up":   peakUp,
			"peak_down": peakDown,
			"peak_at":   peakAt,
		})
	}
	return map[string]any{"items": items, "speeds": items}, rows.Err()
}

func (s *Service) handleAdminUserPeriodLedger(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	date := strings.TrimSpace(extractQueryValue(req, "date"))
	query := `SELECT server_id, username, date, uplink, downlink FROM traffic_daily_users`
	var args []any
	if date != "" {
		query += ` WHERE date = ?`
		args = append(args, date)
	}
	query += ` ORDER BY date DESC, username ASC LIMIT 200`
	rows, err := s.Store.DB.QueryContext(reqContext(req), query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var serverID, up, down int64
		var uname, d string
		if err := rows.Scan(&serverID, &uname, &d, &up, &down); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"server_id": serverID,
			"username":  uname,
			"date":      d,
			"uplink":    up,
			"downlink":  down,
		})
	}
	return map[string]any{"date": date, "items": items, "ledger": items}, rows.Err()
}

func (s *Service) handleAdminLandingSources(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req),
		`SELECT id, name, host, port, is_primary FROM xray_servers ORDER BY id ASC LIMIT 100`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, port, isPrimary int64
		var name, host string
		if err := rows.Scan(&id, &name, &host, &port, &isPrimary); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"id":         id,
			"name":       name,
			"host":       host,
			"port":       port,
			"is_primary": isPrimary != 0,
		})
	}
	return map[string]any{"items": items, "sources": items}, rows.Err()
}

func (s *Service) handleAdminNodeDateDetail(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "node_id")
	date := strings.TrimSpace(extractQueryValue(req, "date"))
	query := `SELECT server_id, node_id, username, date, uplink, downlink FROM traffic_daily_user_nodes WHERE 1=1`
	var args []any
	if nodeID > 0 {
		query += ` AND node_id = ?`
		args = append(args, nodeID)
	}
	if date != "" {
		query += ` AND date = ?`
		args = append(args, date)
	}
	query += ` ORDER BY date DESC, username ASC LIMIT 200`
	rows, err := s.Store.DB.QueryContext(reqContext(req), query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var serverID, nid int64
		var uname, d string
		var up, down float64
		if err := rows.Scan(&serverID, &nid, &uname, &d, &up, &down); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"server_id": serverID,
			"node_id":   nid,
			"username":  uname,
			"date":      d,
			"uplink":    up,
			"downlink":  down,
		})
	}
	return map[string]any{"node_id": nodeID, "date": date, "items": items}, rows.Err()
}

func (s *Service) handleAdminUserConnections(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req),
		`SELECT username, server_id, node_id, ip, last_seen, hits FROM user_conn_ip_history ORDER BY last_seen DESC LIMIT 200`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var uname, ip, lastSeen string
		var serverID, nodeID, hits int64
		if err := rows.Scan(&uname, &serverID, &nodeID, &ip, &lastSeen, &hits); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"username":  uname,
			"server_id": serverID,
			"node_id":   nodeID,
			"ip":        ip,
			"last_seen": lastSeen,
			"hits":      hits,
		})
	}
	return map[string]any{"items": items, "connections": items}, rows.Err()
}

func (s *Service) handleAdminTrafficNodeUsers(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	username := strings.TrimSpace(extractQueryValue(req, "username"))
	date := strings.TrimSpace(extractQueryValue(req, "date"))
	query := `SELECT server_id, node_id, node_name, username, date, uplink, downlink FROM traffic_daily_user_nodes WHERE 1=1`
	var args []any
	if username != "" {
		query += ` AND username = ?`
		args = append(args, username)
	}
	if date != "" {
		query += ` AND date = ?`
		args = append(args, date)
	}
	query += ` ORDER BY date DESC, node_id ASC LIMIT 200`
	rows, err := s.Store.DB.QueryContext(reqContext(req), query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var serverID, nid int64
		var nodeName, uname, d string
		var up, down float64
		if err := rows.Scan(&serverID, &nid, &nodeName, &uname, &d, &up, &down); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"server_id": serverID,
			"node_id":   nid,
			"node_name": nodeName,
			"username":  uname,
			"date":      d,
			"uplink":    up,
			"downlink":  down,
		})
	}
	return map[string]any{"username": username, "date": date, "items": items}, rows.Err()
}
