package ops

import (
	"context"
	"database/sql"
	"strings"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func (s *Service) registerUserOps(reg *rpc.Registry) {
	reg.Register(rpc.ScopeAdmin, "cfc61a9a14a7cbf8", s.handleListUsers)
	reg.Register(rpc.ScopeAdmin, "5bae3dc265c27a1c", s.handleCreateUser)
	reg.Register(rpc.ScopeAdmin, "f6593aac184fe4b2", s.handleUpdateUser)
	reg.Register(rpc.ScopeAdmin, "ffd222f88dc9bdf6", s.handleUpdateUserPassword)
	reg.Register(rpc.ScopeAdmin, "7c2785a42d6715e7", s.handleUpdateUserLimits)
	reg.Register(rpc.ScopeAdmin, "5f3b38c43e7d48fe", s.handleUpdateUserTrafficLimit)
	reg.Register(rpc.ScopeAdmin, "ac3e7fc59a13ed1b", s.handleReorderUsers)
	reg.Register(rpc.ScopeAdmin, "f9e137bedba0cd3d", s.handleDeleteUser)
}

func (s *Service) handleListUsers(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	rows, err := s.Store.DB.QueryContext(ctx, `
		SELECT username, COALESCE(email, ''), COALESCE(nickname, ''), COALESCE(avatar_url, ''),
		       role, is_active, COALESCE(remark, ''), sort_order,
		       traffic_limit_override, speed_limit_override, device_limit_override, ip_limit_override,
		       created_at, updated_at
		FROM users
		ORDER BY sort_order ASC, created_at ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	users := make([]map[string]any, 0)
	for rows.Next() {
		var username, email, nickname, avatarURL, role, remark string
		var isActive, sortOrder int
		var trafficLim, deviceLim, ipLim sql.NullInt64
		var speedLim sql.NullFloat64
		var createdAt, updatedAt string
		if err := rows.Scan(
			&username, &email, &nickname, &avatarURL,
			&role, &isActive, &remark, &sortOrder,
			&trafficLim, &speedLim, &deviceLim, &ipLim,
			&createdAt, &updatedAt,
		); err != nil {
			return nil, internalError(err)
		}
		item := map[string]any{
			"username":   username,
			"email":      email,
			"nickname":   nickname,
			"avatar_url": avatarURL,
			"role":       role,
			"is_active":  isActive != 0,
			"remark":     remark,
			"sort_order": sortOrder,
			"created_at": createdAt,
			"updated_at": updatedAt,
		}
		if trafficLim.Valid {
			item["traffic_limit_override"] = trafficLim.Int64
		}
		if speedLim.Valid {
			item["speed_limit_override"] = speedLim.Float64
		}
		if deviceLim.Valid {
			item["device_limit_override"] = deviceLim.Int64
		}
		if ipLim.Valid {
			item["ip_limit_override"] = ipLim.Int64
		}
		users = append(users, item)
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"users": users,
	}, nil
}

type createUserInput struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Nickname string `json:"nickname"`
	Password string `json:"password"`
	Remark   string `json:"remark"`
	Role     string `json:"role"`
}

func (s *Service) handleCreateUser(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in createUserInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" {
		return nil, badRequest("username is required")
	}
	if in.Password == "" {
		return nil, badRequest("password is required")
	}
	role := strings.ToLower(strings.TrimSpace(in.Role))
	if role == "" {
		role = "user"
	}
	if role != "user" && role != "admin" {
		return nil, badRequest("invalid role")
	}

	ctx := reqContext(req)
	if role == "admin" {
		initialized, err := s.isSystemInitialized(ctx)
		if err != nil {
			return nil, internalError(err)
		}
		if initialized {
			return nil, rpc.NewStatusError(403, map[string]any{
				"error": "system already initialized: cannot create additional admin user",
			})
		}
	}

	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return nil, badRequest(err.Error())
	}

	_, err = s.Store.DB.ExecContext(ctx, `
		INSERT INTO users (username, password_hash, email, nickname, role, remark, is_active)
		VALUES (?, ?, ?, ?, ?, ?, 1)`,
		in.Username, hash, nullIfEmpty(in.Email), nullIfEmpty(in.Nickname), role, nullIfEmpty(in.Remark),
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, rpc.NewStatusError(409, map[string]any{"error": "username already exists"})
		}
		return nil, internalError(err)
	}

	return rpc.Created(map[string]any{
		"username": in.Username,
		"role":     role,
		"success":  true,
	}), nil
}

type updateUserInput struct {
	Username string  `json:"username"`
	Email    *string `json:"email"`
	Nickname *string `json:"nickname"`
	Remark   *string `json:"remark"`
	Role     *string `json:"role"`
	IsActive *bool   `json:"is_active"`
}

func (s *Service) handleUpdateUser(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in updateUserInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" {
		return nil, badRequest("username is required")
	}

	ctx := reqContext(req)
	var currentRole string
	err := s.Store.DB.QueryRowContext(ctx, `SELECT role FROM users WHERE username = ?`, in.Username).Scan(&currentRole)
	if err == sql.ErrNoRows {
		return nil, notFound("user not found")
	}
	if err != nil {
		return nil, internalError(err)
	}

	if in.Role != nil {
		nextRole := strings.ToLower(strings.TrimSpace(*in.Role))
		if nextRole != "user" && nextRole != "admin" {
			return nil, badRequest("invalid role")
		}
		if nextRole == "admin" && currentRole != "admin" {
			initialized, err := s.isSystemInitialized(ctx)
			if err != nil {
				return nil, internalError(err)
			}
			if initialized {
				return nil, rpc.NewStatusError(403, map[string]any{
					"error": "system already initialized: cannot promote user to admin",
				})
			}
		}
		currentRole = nextRole
	}

	setClauses := []string{"role = ?", "updated_at = CURRENT_TIMESTAMP"}
	args := []any{currentRole}

	if in.Email != nil {
		setClauses = append(setClauses, "email = ?")
		args = append(args, nullIfEmpty(*in.Email))
	}
	if in.Nickname != nil {
		setClauses = append(setClauses, "nickname = ?")
		args = append(args, nullIfEmpty(*in.Nickname))
	}
	if in.Remark != nil {
		setClauses = append(setClauses, "remark = ?")
		args = append(args, nullIfEmpty(*in.Remark))
	}
	if in.IsActive != nil {
		active := 0
		if *in.IsActive {
			active = 1
		}
		setClauses = append(setClauses, "is_active = ?")
		args = append(args, active)
	}
	args = append(args, in.Username)

	q := `UPDATE users SET ` + strings.Join(setClauses, ", ") + ` WHERE username = ?`
	if _, err := s.Store.DB.ExecContext(ctx, q, args...); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"username": in.Username, "success": true}, nil
}

type updateUserPasswordInput struct {
	Username    string `json:"username"`
	NewPassword string `json:"new_password"`
}

func (s *Service) handleUpdateUserPassword(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in updateUserPasswordInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" || in.NewPassword == "" {
		return nil, badRequest("username and new_password are required")
	}
	hash, err := auth.HashPassword(in.NewPassword)
	if err != nil {
		return nil, badRequest(err.Error())
	}
	res, err := s.Store.DB.ExecContext(reqContext(req),
		`UPDATE users SET password_hash = ?, updated_at = CURRENT_TIMESTAMP WHERE username = ?`,
		hash, in.Username)
	if err != nil {
		return nil, internalError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, notFound("user not found")
	}
	return map[string]any{"username": in.Username, "success": true}, nil
}

type updateUserLimitsInput struct {
	Username                  string   `json:"username"`
	SpeedLimitOverride        *float64 `json:"speed_limit_override"`
	DeviceLimitOverride       *int64   `json:"device_limit_override"`
	IPLimitOverride           *int64   `json:"ip_limit_override"`
	IPOverLimitActionOverride *string  `json:"ip_over_limit_action_override"`
}

func (s *Service) handleUpdateUserLimits(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in updateUserLimitsInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" {
		return nil, badRequest("username is required")
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		UPDATE users
		SET speed_limit_override = COALESCE(?, speed_limit_override),
		    device_limit_override = COALESCE(?, device_limit_override),
		    ip_limit_override = COALESCE(?, ip_limit_override),
		    ip_over_limit_action_override = COALESCE(?, ip_over_limit_action_override),
		    updated_at = CURRENT_TIMESTAMP
		WHERE username = ?`,
		in.SpeedLimitOverride, in.DeviceLimitOverride, in.IPLimitOverride, in.IPOverLimitActionOverride, in.Username)
	if err != nil {
		return nil, internalError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, notFound("user not found")
	}
	return map[string]any{"username": in.Username, "success": true}, nil
}

type updateUserTrafficLimitInput struct {
	Username               string   `json:"username"`
	TrafficLimitOverrideGB *float64 `json:"traffic_limit_override_gb"`
	TrafficLimitOverride   *int64   `json:"traffic_limit_override"`
}

func (s *Service) handleUpdateUserTrafficLimit(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in updateUserTrafficLimitInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" {
		return nil, badRequest("username is required")
	}

	var limitBytes any
	if in.TrafficLimitOverride != nil {
		limitBytes = *in.TrafficLimitOverride
	} else if in.TrafficLimitOverrideGB != nil {
		limitBytes = int64(*in.TrafficLimitOverrideGB * 1024 * 1024 * 1024)
	}

	res, err := s.Store.DB.ExecContext(reqContext(req),
		`UPDATE users SET traffic_limit_override = ?, updated_at = CURRENT_TIMESTAMP WHERE username = ?`,
		limitBytes, in.Username)
	if err != nil {
		return nil, internalError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, notFound("user not found")
	}
	return map[string]any{"username": in.Username, "success": true}, nil
}

type reorderUsersInput struct {
	Usernames []string `json:"usernames"`
}

func (s *Service) handleReorderUsers(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in reorderUsersInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, internalError(err)
	}
	defer func() { _ = tx.Rollback() }()

	for i, uname := range in.Usernames {
		if _, err := tx.ExecContext(ctx,
			`UPDATE users SET sort_order = ?, updated_at = CURRENT_TIMESTAMP WHERE username = ?`,
			i, strings.TrimSpace(uname)); err != nil {
			return nil, internalError(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true}, nil
}

type deleteUserInput struct {
	Username string `json:"username"`
}

func (s *Service) handleDeleteUser(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in deleteUserInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	uname := strings.TrimSpace(in.Username)
	if uname == "" {
		uname = strings.TrimSpace(extractParamString(req, 0))
	}
	if uname == "" {
		return nil, badRequest("username is required")
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `DELETE FROM users WHERE username = ?`, uname)
	if err != nil {
		return nil, internalError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, notFound("user not found")
	}
	return map[string]any{"username": uname, "deleted": true}, nil
}

func (s *Service) isSystemInitialized(ctx context.Context) (bool, error) {
	var count int
	if err := s.Store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE role = 'admin'`).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func nullIfEmpty(s string) any {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return nil
	}
	return trimmed
}

func reqContext(req *rpc.Request) context.Context {
	if req != nil && req.Context != nil {
		return req.Context
	}
	return context.Background()
}
