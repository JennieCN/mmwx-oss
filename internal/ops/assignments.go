package ops

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"mmwx-oss/internal/rpc"
)

func (s *Service) registerAssignmentOps(reg *rpc.Registry) {
	reg.Register(rpc.ScopeAdmin, "93aaa530540bdee8", s.handleListAssignments)
	reg.Register(rpc.ScopeAdmin, "057f10d97c00c4bc", s.handleAssignPackage)
	reg.Register(rpc.ScopeAdmin, "d16f662a4924b7dd", s.handleAssignPackage)
	reg.Register(rpc.ScopeAdmin, "072c610a3373e6cc", s.handleUpdateAssignment)
	reg.Register(rpc.ScopeAdmin, "5607942d8219cf5f", s.handleUnassignPackage)
	reg.Register(rpc.ScopeAdmin, "e92dd21646045cc6", s.handleUnassignPackage)
}

func (s *Service) handleListAssignments(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	username := strings.TrimSpace(extractQueryValue(req, "username"))
	if username == "" {
		var body struct {
			Username string `json:"username"`
		}
		_ = decodeBody(req, &body)
		username = strings.TrimSpace(body.Username)
	}

	query := `
		SELECT a.id, a.username, a.package_id, p.name,
		       COALESCE(a.package_start_date, ''), COALESCE(a.package_end_date, ''),
		       a.is_reset, a.reset_day, a.traffic_limit_override,
		       a.status, a.is_primary, a.short_code, a.created_at, a.updated_at
		FROM user_package_assignments a
		JOIN packages p ON p.id = a.package_id`
	args := make([]any, 0, 1)
	if username != "" {
		query += ` WHERE a.username = ?`
		args = append(args, username)
	}
	query += ` ORDER BY a.is_primary DESC, a.id ASC`

	rows, err := s.Store.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	assignments := make([]map[string]any, 0)
	for rows.Next() {
		var id, pkgID int64
		var uname, pkgName, startDate, endDate, status, shortCode, createdAt, updatedAt string
		var isReset, resetDay, isPrimary int
		var trafficLim sql.NullInt64
		if err := rows.Scan(
			&id, &uname, &pkgID, &pkgName,
			&startDate, &endDate, &isReset, &resetDay, &trafficLim,
			&status, &isPrimary, &shortCode, &createdAt, &updatedAt,
		); err != nil {
			return nil, internalError(err)
		}
		item := map[string]any{
			"id":                 id,
			"username":           uname,
			"package_id":         pkgID,
			"package_name":       pkgName,
			"package_start_date": startDate,
			"package_end_date":   endDate,
			"is_reset":           isReset != 0,
			"reset_day":          resetDay,
			"status":             status,
			"is_primary":         isPrimary != 0,
			"short_code":         shortCode,
			"created_at":         createdAt,
			"updated_at":         updatedAt,
		}
		if trafficLim.Valid {
			item["traffic_limit_override"] = trafficLim.Int64
		}
		assignments = append(assignments, item)
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"assignments": assignments}, nil
}

type assignPackageInput struct {
	Username             string `json:"username"`
	PackageID            int64  `json:"package_id"`
	StartDate            string `json:"start_date"`
	PackageStartDate     string `json:"package_start_date"`
	PackageEndDate       string `json:"package_end_date"`
	IsPrimary            *bool  `json:"is_primary"`
	ShortCode            string `json:"short_code"`
	TrafficLimitOverride *int64 `json:"traffic_limit_override"`
}

func (s *Service) handleAssignPackage(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in assignPackageInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" || in.PackageID <= 0 {
		return nil, badRequest("username and package_id are required")
	}

	ctx := reqContext(req)
	var cycleDays, isReset, resetDay, isPermanent int
	err := s.Store.DB.QueryRowContext(ctx,
		`SELECT cycle_days, is_reset, reset_day, is_permanent FROM packages WHERE id = ?`,
		in.PackageID).Scan(&cycleDays, &isReset, &resetDay, &isPermanent)
	if err == sql.ErrNoRows {
		return nil, notFound("package not found")
	}
	if err != nil {
		return nil, internalError(err)
	}

	startStr := strings.TrimSpace(in.PackageStartDate)
	if startStr == "" {
		startStr = strings.TrimSpace(in.StartDate)
	}
	startAt := time.Now().UTC()
	if startStr != "" {
		if parsed, err := time.Parse(time.RFC3339, startStr); err == nil {
			startAt = parsed.UTC()
		} else if parsed, err := time.Parse("2006-01-02", startStr); err == nil {
			startAt = parsed.UTC()
		}
	}

	var endDate any
	if strings.TrimSpace(in.PackageEndDate) != "" {
		endDate = strings.TrimSpace(in.PackageEndDate)
	} else if isPermanent == 0 && cycleDays > 0 {
		endDate = startAt.AddDate(0, 0, cycleDays).Format(time.RFC3339)
	}

	shortCode := strings.TrimSpace(in.ShortCode)
	if shortCode == "" {
		shortCode = generateShortCode()
	}

	isPrimary := 0
	if in.IsPrimary != nil && *in.IsPrimary {
		isPrimary = 1
	}

	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, internalError(err)
	}
	defer func() { _ = tx.Rollback() }()

	if isPrimary == 1 {
		if _, err := tx.ExecContext(ctx,
			`UPDATE user_package_assignments SET is_primary = 0 WHERE username = ?`, in.Username); err != nil {
			return nil, internalError(err)
		}
	}

	res, err := tx.ExecContext(ctx, `
		INSERT INTO user_package_assignments (
			username, package_id, package_start_date, package_end_date,
			is_reset, reset_day, traffic_limit_override, status, is_primary, short_code
		) VALUES (?, ?, ?, ?, ?, ?, ?, 'active', ?, ?)`,
		in.Username, in.PackageID, startAt.Format(time.RFC3339), endDate,
		isReset, resetDay, in.TrafficLimitOverride, isPrimary, shortCode,
	)
	if err != nil {
		if strings.Contains(err.Error(), "FOREIGN KEY") {
			return nil, notFound("user or package not found")
		}
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, rpc.NewStatusError(409, map[string]any{"error": "short_code already exists"})
		}
		return nil, internalError(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, internalError(err)
	}

	id, _ := res.LastInsertId()
	return rpc.Created(map[string]any{
		"id":         id,
		"username":   in.Username,
		"package_id": in.PackageID,
		"short_code": shortCode,
		"success":    true,
	}), nil
}

func (s *Service) handleUpdateAssignment(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ID                   int64  `json:"id"`
		AssignmentID         int64  `json:"assignment_id"`
		IsPrimary            *bool  `json:"is_primary"`
		Status               string `json:"status"`
		PackageEndDate       string `json:"package_end_date"`
		TrafficLimitOverride *int64 `json:"traffic_limit_override"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	id := in.ID
	if id <= 0 {
		id = in.AssignmentID
	}
	if id <= 0 {
		id = extractParamInt64(req, 0, "id")
	}
	if id <= 0 {
		return nil, badRequest("assignment id is required")
	}

	ctx := reqContext(req)
	var username string
	if err := s.Store.DB.QueryRowContext(ctx, `SELECT username FROM user_package_assignments WHERE id = ?`, id).Scan(&username); err != nil {
		if err == sql.ErrNoRows {
			return nil, notFound("assignment not found")
		}
		return nil, internalError(err)
	}

	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, internalError(err)
	}
	defer func() { _ = tx.Rollback() }()

	if in.IsPrimary != nil && *in.IsPrimary {
		if _, err := tx.ExecContext(ctx,
			`UPDATE user_package_assignments SET is_primary = 0 WHERE username = ?`, username); err != nil {
			return nil, internalError(err)
		}
	}

	setClauses := []string{"updated_at = CURRENT_TIMESTAMP"}
	args := make([]any, 0)
	if in.IsPrimary != nil {
		setClauses = append(setClauses, "is_primary = ?")
		args = append(args, boolToInt(in.IsPrimary))
	}
	if strings.TrimSpace(in.Status) != "" {
		setClauses = append(setClauses, "status = ?")
		args = append(args, strings.TrimSpace(in.Status))
	}
	if strings.TrimSpace(in.PackageEndDate) != "" {
		setClauses = append(setClauses, "package_end_date = ?")
		args = append(args, strings.TrimSpace(in.PackageEndDate))
	}
	if in.TrafficLimitOverride != nil {
		setClauses = append(setClauses, "traffic_limit_override = ?")
		args = append(args, *in.TrafficLimitOverride)
	}
	args = append(args, id)

	q := `UPDATE user_package_assignments SET ` + strings.Join(setClauses, ", ") + ` WHERE id = ?`
	if _, err := tx.ExecContext(ctx, q, args...); err != nil {
		return nil, internalError(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"id": id, "success": true}, nil
}

func (s *Service) handleUnassignPackage(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ID           int64 `json:"id"`
		AssignmentID int64 `json:"assignment_id"`
		Data         struct {
			ID           int64 `json:"id"`
			AssignmentID int64 `json:"assignment_id"`
		} `json:"data"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	id := in.AssignmentID
	if id <= 0 {
		id = in.ID
	}
	if id <= 0 {
		id = in.Data.AssignmentID
	}
	if id <= 0 {
		id = in.Data.ID
	}
	if id <= 0 {
		id = extractParamInt64(req, 0, "id")
	}
	if id <= 0 {
		return nil, badRequest("assignment_id is required")
	}

	username := strings.TrimSpace(extractParamString(req, 0))
	ctx := reqContext(req)
	var res sql.Result
	var err error
	if username != "" && fmt.Sprintf("%d", id) != username {
		res, err = s.Store.DB.ExecContext(ctx,
			`DELETE FROM user_package_assignments WHERE id = ? AND username = ?`, id, username)
	} else {
		res, err = s.Store.DB.ExecContext(ctx,
			`DELETE FROM user_package_assignments WHERE id = ?`, id)
	}
	if err != nil {
		return nil, internalError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, notFound("assignment not found")
	}
	return map[string]any{"id": id, "deleted": true}, nil
}

func generateShortCode() string {
	var buf [6]byte
	_, _ = rand.Read(buf[:])
	return hex.EncodeToString(buf[:])
}
