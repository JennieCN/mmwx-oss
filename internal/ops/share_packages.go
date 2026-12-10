package ops

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"

	"mmwx-oss/internal/rpc"
)

func (s *Service) registerSharePackageOps(reg *rpc.Registry) {
	// share-packages (4 ops)
	reg.Register(rpc.ScopeAdmin, "dd54fd142afb6c1c", s.handleListSharePackages)
	reg.Register(rpc.ScopeAdmin, "080a03c35965fc54", s.handleCreateSharePackage)
	reg.Register(rpc.ScopeAdmin, "abac20895810e4a0", s.handleUpdateSharePackage)
	reg.Register(rpc.ScopeAdmin, "0909c77c386c322f", s.handleDeleteSharePackage)

	// share-package-assignments (4 ops)
	reg.Register(rpc.ScopeAdmin, "623213b66bfb7127", s.handleListSharePackageAssignments)
	reg.Register(rpc.ScopeAdmin, "c34cf6646d8dcc0c", s.handleCreateSharePackageAssignment)
	reg.Register(rpc.ScopeAdmin, "6b5473d581be78b1", s.handleResetSharePackageAssignment)
	reg.Register(rpc.ScopeAdmin, "5163487445ae0d06", s.handleRevokeSharePackageAssignment)
}

func (s *Service) handleListSharePackages(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT id, name, description, servers, quota_bytes, reset_mode, reset_day,
		       cycle_days, direction, default_days, grace_days, allow_manage_xray,
		       hide_multiplier, limits, created_at, updated_at
		FROM share_packages
		ORDER BY id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var name, description, serversRaw, resetMode, direction, limitsRaw, createdAt, updatedAt string
		var quotaBytes int64
		var resetDay, cycleDays, defaultDays, graceDays, allowManageXray, hideMultiplier int
		if err := rows.Scan(
			&id, &name, &description, &serversRaw, &quotaBytes, &resetMode, &resetDay,
			&cycleDays, &direction, &defaultDays, &graceDays, &allowManageXray,
			&hideMultiplier, &limitsRaw, &createdAt, &updatedAt,
		); err != nil {
			return nil, internalError(err)
		}
		var servers []any
		if err := json.Unmarshal([]byte(serversRaw), &servers); err != nil || servers == nil {
			servers = []any{}
		}
		var limits map[string]any
		if err := json.Unmarshal([]byte(limitsRaw), &limits); err != nil || limits == nil {
			limits = map[string]any{}
		}
		items = append(items, map[string]any{
			"id":                id,
			"name":              name,
			"description":       description,
			"servers":           servers,
			"quota_bytes":       quotaBytes,
			"reset_mode":        resetMode,
			"reset_day":         resetDay,
			"cycle_days":        cycleDays,
			"direction":         direction,
			"default_days":      defaultDays,
			"grace_days":        graceDays,
			"allow_manage_xray": allowManageXray != 0,
			"hide_multiplier":   hideMultiplier != 0,
			"limits":            limits,
			"created_at":        createdAt,
			"updated_at":        updatedAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"share_packages": items,
		"success":        true,
	}, nil
}

type sharePackageInput struct {
	ID              int64           `json:"id"`
	Name            string          `json:"name"`
	Description     *string         `json:"description"`
	Servers         json.RawMessage `json:"servers"`
	QuotaBytes      *int64          `json:"quota_bytes"`
	ResetMode       *string         `json:"reset_mode"`
	ResetDay        *int            `json:"reset_day"`
	CycleDays       *int            `json:"cycle_days"`
	Direction       *string         `json:"direction"`
	DefaultDays     *int            `json:"default_days"`
	GraceDays       *int            `json:"grace_days"`
	AllowManageXray *bool           `json:"allow_manage_xray"`
	HideMultiplier  *bool           `json:"hide_multiplier"`
	Limits          json.RawMessage `json:"limits"`
}

func (s *Service) handleCreateSharePackage(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in sharePackageInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, badRequest("name is required")
	}

	desc := ""
	if in.Description != nil {
		desc = *in.Description
	}
	serversJSON := "[]"
	if len(in.Servers) > 0 && string(in.Servers) != "null" {
		serversJSON = string(in.Servers)
	}
	var quotaBytes int64
	if in.QuotaBytes != nil {
		quotaBytes = *in.QuotaBytes
	}
	resetMode := "monthly"
	if in.ResetMode != nil && strings.TrimSpace(*in.ResetMode) != "" {
		resetMode = strings.TrimSpace(*in.ResetMode)
	}
	resetDay := 1
	if in.ResetDay != nil {
		resetDay = *in.ResetDay
	}
	cycleDays := 30
	if in.CycleDays != nil {
		cycleDays = *in.CycleDays
	}
	direction := "both"
	if in.Direction != nil && strings.TrimSpace(*in.Direction) != "" {
		direction = strings.TrimSpace(*in.Direction)
	}
	defaultDays := 30
	if in.DefaultDays != nil {
		defaultDays = *in.DefaultDays
	}
	graceDays := 7
	if in.GraceDays != nil {
		graceDays = *in.GraceDays
	}
	allowManageXray := 0
	if in.AllowManageXray != nil && *in.AllowManageXray {
		allowManageXray = 1
	}
	hideMultiplier := 0
	if in.HideMultiplier != nil && *in.HideMultiplier {
		hideMultiplier = 1
	}
	limitsJSON := "{}"
	if len(in.Limits) > 0 && string(in.Limits) != "null" {
		limitsJSON = string(in.Limits)
	}

	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO share_packages (
			name, description, servers, quota_bytes, reset_mode, reset_day,
			cycle_days, direction, default_days, grace_days, allow_manage_xray,
			hide_multiplier, limits
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		name, desc, serversJSON, quotaBytes, resetMode, resetDay,
		cycleDays, direction, defaultDays, graceDays, allowManageXray,
		hideMultiplier, limitsJSON,
	)
	if err != nil {
		return nil, internalError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, internalError(err)
	}
	return rpc.Created(map[string]any{
		"id":      id,
		"name":    name,
		"success": true,
	}), nil
}

func (s *Service) handleUpdateSharePackage(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in sharePackageInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		id = in.ID
	}
	if id <= 0 {
		return nil, badRequest("id is required")
	}

	ctx := reqContext(req)
	var exists int
	if err := s.Store.DB.QueryRowContext(ctx, `SELECT 1 FROM share_packages WHERE id = ?`, id).Scan(&exists); err != nil {
		if err == sql.ErrNoRows {
			return nil, notFound("share package not found")
		}
		return nil, internalError(err)
	}

	setClauses := []string{"updated_at = CURRENT_TIMESTAMP"}
	args := make([]any, 0)

	if name := strings.TrimSpace(in.Name); name != "" {
		setClauses = append(setClauses, "name = ?")
		args = append(args, name)
	}
	if in.Description != nil {
		setClauses = append(setClauses, "description = ?")
		args = append(args, *in.Description)
	}
	if len(in.Servers) > 0 && string(in.Servers) != "null" {
		setClauses = append(setClauses, "servers = ?")
		args = append(args, string(in.Servers))
	}
	if in.QuotaBytes != nil {
		setClauses = append(setClauses, "quota_bytes = ?")
		args = append(args, *in.QuotaBytes)
	}
	if in.ResetMode != nil {
		setClauses = append(setClauses, "reset_mode = ?")
		args = append(args, strings.TrimSpace(*in.ResetMode))
	}
	if in.ResetDay != nil {
		setClauses = append(setClauses, "reset_day = ?")
		args = append(args, *in.ResetDay)
	}
	if in.CycleDays != nil {
		setClauses = append(setClauses, "cycle_days = ?")
		args = append(args, *in.CycleDays)
	}
	if in.Direction != nil {
		setClauses = append(setClauses, "direction = ?")
		args = append(args, strings.TrimSpace(*in.Direction))
	}
	if in.DefaultDays != nil {
		setClauses = append(setClauses, "default_days = ?")
		args = append(args, *in.DefaultDays)
	}
	if in.GraceDays != nil {
		setClauses = append(setClauses, "grace_days = ?")
		args = append(args, *in.GraceDays)
	}
	if in.AllowManageXray != nil {
		v := 0
		if *in.AllowManageXray {
			v = 1
		}
		setClauses = append(setClauses, "allow_manage_xray = ?")
		args = append(args, v)
	}
	if in.HideMultiplier != nil {
		v := 0
		if *in.HideMultiplier {
			v = 1
		}
		setClauses = append(setClauses, "hide_multiplier = ?")
		args = append(args, v)
	}
	if len(in.Limits) > 0 && string(in.Limits) != "null" {
		setClauses = append(setClauses, "limits = ?")
		args = append(args, string(in.Limits))
	}

	args = append(args, id)
	q := `UPDATE share_packages SET ` + strings.Join(setClauses, ", ") + ` WHERE id = ?`
	if _, err := s.Store.DB.ExecContext(ctx, q, args...); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"id":      id,
		"success": true,
	}, nil
}

func (s *Service) handleDeleteSharePackage(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		var body struct {
			ID int64 `json:"id"`
		}
		if err := decodeBody(req, &body); err != nil {
			return nil, err
		}
		id = body.ID
	}
	if id <= 0 {
		return nil, badRequest("id is required")
	}

	ctx := reqContext(req)
	res, err := s.Store.DB.ExecContext(ctx, `DELETE FROM share_packages WHERE id = ?`, id)
	if err != nil {
		return nil, internalError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, internalError(err)
	}
	if n == 0 {
		return nil, notFound("share package not found")
	}
	_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM share_package_assignments WHERE package_id = ?`, id)
	return map[string]any{
		"id":      id,
		"deleted": true,
		"success": true,
	}, nil
}

func (s *Service) handleListSharePackageAssignments(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	pkgID := extractParamInt64(req, 0, "package_id")
	if pkgID <= 0 {
		var body struct {
			PackageID int64 `json:"package_id"`
		}
		if err := decodeBody(req, &body); err != nil {
			return nil, err
		}
		pkgID = body.PackageID
	}

	ctx := reqContext(req)
	var (
		rows *sql.Rows
		err  error
	)
	if pkgID > 0 {
		rows, err = s.Store.DB.QueryContext(ctx, `
			SELECT id, package_id, label, expires_at, anchor_at, reset_offset,
			       blocked, block_reason, created_at, revoked_at
			FROM share_package_assignments
			WHERE package_id = ?
			ORDER BY id ASC`, pkgID)
	} else {
		rows, err = s.Store.DB.QueryContext(ctx, `
			SELECT id, package_id, label, expires_at, anchor_at, reset_offset,
			       blocked, block_reason, created_at, revoked_at
			FROM share_package_assignments
			ORDER BY id ASC`)
	}
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, packageID, resetOffset int64
		var label, anchorAt, blockReason, createdAt string
		var expiresAt, revokedAt sql.NullString
		var blocked int
		if err := rows.Scan(
			&id, &packageID, &label, &expiresAt, &anchorAt, &resetOffset,
			&blocked, &blockReason, &createdAt, &revokedAt,
		); err != nil {
			return nil, internalError(err)
		}
		item := map[string]any{
			"id":           id,
			"package_id":   packageID,
			"label":        label,
			"anchor_at":    anchorAt,
			"reset_offset": resetOffset,
			"blocked":      blocked != 0,
			"block_reason": blockReason,
			"created_at":   createdAt,
		}
		if expiresAt.Valid {
			item["expires_at"] = expiresAt.String
		} else {
			item["expires_at"] = nil
		}
		if revokedAt.Valid {
			item["revoked_at"] = revokedAt.String
		} else {
			item["revoked_at"] = nil
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"assignments": items,
		"success":     true,
	}, nil
}

func (s *Service) handleCreateSharePackageAssignment(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		PackageID int64  `json:"package_id"`
		Label     string `json:"label"`
		Days      int    `json:"days"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.PackageID <= 0 {
		return nil, badRequest("package_id is required")
	}

	ctx := reqContext(req)
	var defaultDays int
	err := s.Store.DB.QueryRowContext(ctx,
		`SELECT default_days FROM share_packages WHERE id = ?`, in.PackageID).Scan(&defaultDays)
	if err == sql.ErrNoRows {
		return nil, notFound("share package not found")
	}
	if err != nil {
		return nil, internalError(err)
	}

	days := in.Days
	if days == 0 {
		days = defaultDays
	}
	var expiresAt sql.NullString
	if days > 0 {
		expiresAt = sql.NullString{
			String: time.Now().UTC().Add(time.Duration(days) * 24 * time.Hour).Format("2006-01-02 15:04:05"),
			Valid:  true,
		}
	}

	rawToken, tokenHash, err := generateShareToken()
	if err != nil {
		return nil, internalError(err)
	}
	label := strings.TrimSpace(in.Label)
	res, err := s.Store.DB.ExecContext(ctx, `
		INSERT INTO share_package_assignments (package_id, label, token_hash, expires_at)
		VALUES (?, ?, ?, ?)`,
		in.PackageID, label, tokenHash, expiresAt,
	)
	if err != nil {
		return nil, internalError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, internalError(err)
	}
	resp := map[string]any{
		"id":         id,
		"package_id": in.PackageID,
		"label":      label,
		"token":      rawToken,
		"success":    true,
	}
	if expiresAt.Valid {
		resp["expires_at"] = expiresAt.String
	} else {
		resp["expires_at"] = nil
	}
	return rpc.Created(resp), nil
}

func (s *Service) handleResetSharePackageAssignment(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		var in struct {
			ID int64 `json:"id"`
		}
		if err := decodeBody(req, &in); err != nil {
			return nil, err
		}
		id = in.ID
	}
	if id <= 0 {
		return nil, badRequest("id is required")
	}

	res, err := s.Store.DB.ExecContext(reqContext(req), `
		UPDATE share_package_assignments
		SET anchor_at = CURRENT_TIMESTAMP, reset_offset = 0, blocked = 0, block_reason = ''
		WHERE id = ?`, id)
	if err != nil {
		return nil, internalError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, internalError(err)
	}
	if n == 0 {
		return nil, notFound("share package assignment not found")
	}
	return map[string]any{
		"id":      id,
		"reset":   true,
		"success": true,
	}, nil
}

func (s *Service) handleRevokeSharePackageAssignment(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		var in struct {
			ID int64 `json:"id"`
		}
		if err := decodeBody(req, &in); err != nil {
			return nil, err
		}
		id = in.ID
	}
	if id <= 0 {
		return nil, badRequest("id is required")
	}

	ctx := reqContext(req)
	res, err := s.Store.DB.ExecContext(ctx, `
		UPDATE share_package_assignments
		SET revoked_at = CURRENT_TIMESTAMP
		WHERE id = ?`, id)
	if err != nil {
		return nil, internalError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, internalError(err)
	}
	if n == 0 {
		return nil, notFound("share package assignment not found")
	}
	_, _ = s.Store.DB.ExecContext(ctx, `
		UPDATE shared_servers SET revoked_at = CURRENT_TIMESTAMP WHERE assignment_id = ?`, id)
	return map[string]any{
		"id":      id,
		"revoked": true,
		"success": true,
	}, nil
}

func generateShareToken() (raw string, hash string, err error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	raw = hex.EncodeToString(buf)
	sum := sha256.Sum256([]byte(raw))
	hash = hex.EncodeToString(sum[:])
	return raw, hash, nil
}
