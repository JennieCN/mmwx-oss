package ops

import (
	"database/sql"
	"strings"

	"mmwx-oss/internal/rpc"
)

// RegisterCustomRules registers the 5 custom-rules op handlers (ScopeUser).
func RegisterCustomRules(svc *Service, reg *rpc.Registry) {
	if svc == nil {
		svc = &Service{}
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}
	reg.Register(rpc.ScopeUser, "1f91d1c83e58015e", svc.handleCreateCustomRule)
	reg.Register(rpc.ScopeUser, "286718f255be55c6", svc.handleDeleteCustomRule)
	reg.Register(rpc.ScopeUser, "a621982d83aa6daf", svc.handleSaveCustomRule)
	reg.Register(rpc.ScopeUser, "ac44c508b8fd7f73", svc.handleToggleCustomRule)
	reg.Register(rpc.ScopeUser, "b53ba4c6b6bb8067", svc.handleListCustomRules)
}

type customRuleInput struct {
	ID      int64   `json:"id"`
	Name    string  `json:"name"`
	Type    string  `json:"type"`
	Mode    string  `json:"mode"`
	Content string  `json:"content"`
	Enabled *bool   `json:"enabled"`
}

func validCustomRuleType(t string) bool {
	switch t {
	case "dns", "rules", "rule-providers", "extend":
		return true
	default:
		return false
	}
}

func validCustomRuleMode(m string) bool {
	switch m {
	case "replace", "prepend", "append":
		return true
	default:
		return false
	}
}

func (s *Service) handleListCustomRules(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	isAdmin := strings.EqualFold(req.Session.Role, "admin")

	var rows *sql.Rows
	var err error
	if isAdmin {
		rows, err = s.Store.DB.QueryContext(ctx, `
			SELECT id, name, type, mode, content, enabled, created_by, created_at, updated_at
			FROM custom_rules ORDER BY id ASC`)
	} else {
		rows, err = s.Store.DB.QueryContext(ctx, `
			SELECT id, name, type, mode, content, enabled, created_by, created_at, updated_at
			FROM custom_rules WHERE created_by = ? OR created_by = '' ORDER BY id ASC`,
			req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var name, ruleType, mode, content, createdBy, createdAt, updatedAt string
		var enabled int
		if err := rows.Scan(&id, &name, &ruleType, &mode, &content, &enabled, &createdBy, &createdAt, &updatedAt); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"id":         id,
			"name":       name,
			"type":       ruleType,
			"mode":       mode,
			"content":    content,
			"enabled":    enabled != 0,
			"created_by": createdBy,
			"created_at": createdAt,
			"updated_at": updatedAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"custom_rules": items}, nil
}

func (s *Service) handleCreateCustomRule(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in customRuleInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return s.insertCustomRule(req, in)
}

func (s *Service) handleSaveCustomRule(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in customRuleInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ID <= 0 {
		return s.insertCustomRule(req, in)
	}

	ctx := reqContext(req)
	var owner string
	err := s.Store.DB.QueryRowContext(ctx, `SELECT created_by FROM custom_rules WHERE id = ?`, in.ID).Scan(&owner)
	if err == sql.ErrNoRows {
		return nil, notFound("custom rule not found")
	}
	if err != nil {
		return nil, internalError(err)
	}
	if !strings.EqualFold(req.Session.Role, "admin") && owner != req.Session.Username {
		return nil, rpc.NewStatusError(403, map[string]any{"error": "forbidden"})
	}

	setClauses := []string{"updated_at = CURRENT_TIMESTAMP"}
	args := make([]any, 0)
	if name := strings.TrimSpace(in.Name); name != "" {
		setClauses = append(setClauses, "name = ?")
		args = append(args, name)
	}
	if ruleType := strings.TrimSpace(in.Type); ruleType != "" {
		if !validCustomRuleType(ruleType) {
			return nil, badRequest("invalid custom rule type")
		}
		setClauses = append(setClauses, "type = ?")
		args = append(args, ruleType)
	}
	if mode := strings.TrimSpace(in.Mode); mode != "" {
		if !validCustomRuleMode(mode) {
			return nil, badRequest("invalid custom rule mode")
		}
		setClauses = append(setClauses, "mode = ?")
		args = append(args, mode)
	}
	if in.Content != "" {
		setClauses = append(setClauses, "content = ?")
		args = append(args, in.Content)
	}
	if in.Enabled != nil {
		setClauses = append(setClauses, "enabled = ?")
		args = append(args, boolToInt(in.Enabled))
	}
	args = append(args, in.ID)

	q := `UPDATE custom_rules SET ` + strings.Join(setClauses, ", ") + ` WHERE id = ?`
	if _, err := s.Store.DB.ExecContext(ctx, q, args...); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, rpc.NewStatusError(409, map[string]any{"error": "custom rule already exists"})
		}
		return nil, internalError(err)
	}
	return map[string]any{"id": in.ID, "success": true}, nil
}

func (s *Service) insertCustomRule(req *rpc.Request, in customRuleInput) (any, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, badRequest("name is required")
	}
	ruleType := strings.TrimSpace(in.Type)
	if ruleType == "" {
		ruleType = "rules"
	}
	if !validCustomRuleType(ruleType) {
		return nil, badRequest("invalid custom rule type")
	}
	mode := strings.TrimSpace(in.Mode)
	if mode == "" {
		mode = "append"
	}
	if !validCustomRuleMode(mode) {
		return nil, badRequest("invalid custom rule mode")
	}
	enabled := boolToIntDefault(in.Enabled, true)

	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO custom_rules (name, type, mode, content, enabled, created_by)
		VALUES (?, ?, ?, ?, ?, ?)`,
		name, ruleType, mode, in.Content, enabled, req.Session.Username,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, rpc.NewStatusError(409, map[string]any{"error": "custom rule already exists"})
		}
		return nil, internalError(err)
	}
	id, _ := res.LastInsertId()
	return rpc.Created(map[string]any{
		"id":      id,
		"name":    name,
		"type":    ruleType,
		"mode":    mode,
		"enabled": enabled != 0,
		"success": true,
	}), nil
}

func (s *Service) handleToggleCustomRule(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	var in struct {
		ID      int64 `json:"id"`
		Enabled *bool `json:"enabled"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if id <= 0 {
		id = in.ID
	}
	if id <= 0 {
		return nil, badRequest("custom rule id is required")
	}

	ctx := reqContext(req)
	var owner string
	var current int
	err := s.Store.DB.QueryRowContext(ctx, `SELECT created_by, enabled FROM custom_rules WHERE id = ?`, id).Scan(&owner, &current)
	if err == sql.ErrNoRows {
		return nil, notFound("custom rule not found")
	}
	if err != nil {
		return nil, internalError(err)
	}
	if !strings.EqualFold(req.Session.Role, "admin") && owner != req.Session.Username {
		return nil, rpc.NewStatusError(403, map[string]any{"error": "forbidden"})
	}

	next := 1
	if in.Enabled != nil {
		if !*in.Enabled {
			next = 0
		}
	} else if current != 0 {
		next = 0
	}

	if _, err := s.Store.DB.ExecContext(ctx,
		`UPDATE custom_rules SET enabled = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, next, id); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"id": id, "enabled": next != 0, "success": true}, nil
}

func (s *Service) handleDeleteCustomRule(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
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
		return nil, badRequest("custom rule id is required")
	}

	ctx := reqContext(req)
	var res sql.Result
	var err error
	if strings.EqualFold(req.Session.Role, "admin") {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM custom_rules WHERE id = ?`, id)
	} else {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM custom_rules WHERE id = ? AND created_by = ?`, id, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, notFound("custom rule not found")
	}
	return map[string]any{"id": id, "deleted": true, "success": true}, nil
}
