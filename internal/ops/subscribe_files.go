package ops

import (
	"database/sql"
	"encoding/json"
	"strings"

	"mmwx-oss/internal/rpc"
	"mmwx-oss/internal/subscription"
)

func (s *Service) registerSubscribeFileOps(reg *rpc.Registry) {
	reg.Register(rpc.ScopeUser, "03d90896fe51a6bf", s.handleListSubscribeFiles)
	reg.Register(rpc.ScopeUser, "e5144641175465ab", s.handleCreateSubscribeFile)
	reg.Register(rpc.ScopeUser, "eb0a746458d1835f", s.handleUpdateSubscribeFile)
	reg.Register(rpc.ScopeUser, "253f576a460a6ced", s.handlePatchSubscribeFile)
	reg.Register(rpc.ScopeUser, "0987742b14e8209f", s.handleDeleteSubscribeFile)
	reg.Register(rpc.ScopeUser, "f79ef9dedfb31372", s.handleRenderSubscribeFile)
}

func (s *Service) handleListSubscribeFiles(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	isAdmin := strings.EqualFold(req.Session.Role, "admin")

	var rows *sql.Rows
	var err error
	if isAdmin {
		rows, err = s.Store.DB.QueryContext(ctx, `
			SELECT id, name, COALESCE(description, ''), url, type, filename,
			       file_short_code, custom_short_code, auto_sync_custom_rules,
			       selected_tags, selected_node_ids, sort_order, aggregate, raw_output,
			       created_by, created_at, updated_at
			FROM subscribe_files ORDER BY sort_order ASC, id ASC`)
	} else {
		rows, err = s.Store.DB.QueryContext(ctx, `
			SELECT id, name, COALESCE(description, ''), url, type, filename,
			       file_short_code, custom_short_code, auto_sync_custom_rules,
			       selected_tags, selected_node_ids, sort_order, aggregate, raw_output,
			       created_by, created_at, updated_at
			FROM subscribe_files WHERE created_by = ? OR created_by = '' ORDER BY sort_order ASC, id ASC`,
			req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var name, desc, rawURL, sfType, filename, fileShort, customShort, tagsStr, nodeIDsStr, createdBy, createdAt, updatedAt string
		var autoSync, sortOrder, agg, rawOut int
		if err := rows.Scan(
			&id, &name, &desc, &rawURL, &sfType, &filename,
			&fileShort, &customShort, &autoSync,
			&tagsStr, &nodeIDsStr, &sortOrder, &agg, &rawOut,
			&createdBy, &createdAt, &updatedAt,
		); err != nil {
			return nil, internalError(err)
		}
		var selectedTags []string
		var selectedNodeIDs []int64
		_ = json.Unmarshal([]byte(tagsStr), &selectedTags)
		_ = json.Unmarshal([]byte(nodeIDsStr), &selectedNodeIDs)
		if selectedTags == nil {
			selectedTags = []string{}
		}
		if selectedNodeIDs == nil {
			selectedNodeIDs = []int64{}
		}
		items = append(items, map[string]any{
			"id":                     id,
			"name":                   name,
			"description":            desc,
			"url":                    rawURL,
			"type":                   sfType,
			"filename":               filename,
			"file_short_code":        fileShort,
			"custom_short_code":      customShort,
			"auto_sync_custom_rules": autoSync != 0,
			"selected_tags":          selectedTags,
			"selected_node_ids":      selectedNodeIDs,
			"sort_order":             sortOrder,
			"aggregate":              agg != 0,
			"raw_output":             rawOut != 0,
			"created_by":             createdBy,
			"created_at":             createdAt,
			"updated_at":             updatedAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"subscribe_files": items}, nil
}

type subscribeFileInput struct {
	ID                   int64           `json:"id"`
	Name                 string          `json:"name"`
	Description          string          `json:"description"`
	URL                  string          `json:"url"`
	Type                 string          `json:"type"`
	Filename             string          `json:"filename"`
	FileShortCode        string          `json:"file_short_code"`
	CustomShortCode      string          `json:"custom_short_code"`
	AutoSyncCustomRules  *bool           `json:"auto_sync_custom_rules"`
	SelectedTags         json.RawMessage `json:"selected_tags"`
	SelectedNodeIDs      json.RawMessage `json:"selected_node_ids"`
	SortOrder            int             `json:"sort_order"`
	Aggregate            *bool           `json:"aggregate"`
	RawOutput            *bool           `json:"raw_output"`
}

func (s *Service) handleCreateSubscribeFile(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in subscribeFileInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	filename := strings.TrimSpace(in.Filename)
	if name == "" || filename == "" {
		return nil, badRequest("name and filename are required")
	}
	sfType := strings.TrimSpace(in.Type)
	if sfType == "" {
		sfType = "create"
	}
	switch sfType {
	case "create", "import", "upload", "package":
	default:
		return nil, badRequest("invalid subscribe_files type")
	}
	shortCode := strings.TrimSpace(in.FileShortCode)
	if shortCode == "" {
		shortCode = generateShortCode()
	}

	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO subscribe_files (
			name, description, url, type, filename, file_short_code, custom_short_code,
			auto_sync_custom_rules, selected_tags, selected_node_ids, sort_order,
			aggregate, raw_output, created_by
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		name, nullIfEmpty(in.Description), strings.TrimSpace(in.URL), sfType, filename,
		shortCode, strings.TrimSpace(in.CustomShortCode),
		boolToInt(in.AutoSyncCustomRules), normalizeJSONArray(in.SelectedTags), normalizeJSONArray(in.SelectedNodeIDs),
		in.SortOrder, boolToInt(in.Aggregate), boolToInt(in.RawOutput), req.Session.Username,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, rpc.NewStatusError(409, map[string]any{"error": "subscribe_file name already exists"})
		}
		return nil, internalError(err)
	}
	id, _ := res.LastInsertId()
	return rpc.Created(map[string]any{
		"id":              id,
		"name":            name,
		"filename":        filename,
		"file_short_code": shortCode,
		"success":         true,
	}), nil
}

func (s *Service) handleUpdateSubscribeFile(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in subscribeFileInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ID <= 0 {
		in.ID = extractParamInt64(req, 0, "id")
	}
	if in.ID <= 0 {
		return nil, badRequest("subscribe_file id is required")
	}

	ctx := reqContext(req)
	var owner string
	if err := s.Store.DB.QueryRowContext(ctx, `SELECT created_by FROM subscribe_files WHERE id = ?`, in.ID).Scan(&owner); err != nil {
		if err == sql.ErrNoRows {
			return nil, notFound("subscribe_file not found")
		}
		return nil, internalError(err)
	}
	if !strings.EqualFold(req.Session.Role, "admin") && owner != req.Session.Username {
		return nil, rpc.NewStatusError(403, map[string]any{"error": "forbidden"})
	}

	setClauses := []string{"updated_at = CURRENT_TIMESTAMP"}
	args := make([]any, 0)
	if strings.TrimSpace(in.Name) != "" {
		setClauses = append(setClauses, "name = ?")
		args = append(args, strings.TrimSpace(in.Name))
	}
	if in.Description != "" {
		setClauses = append(setClauses, "description = ?")
		args = append(args, in.Description)
	}
	if in.URL != "" {
		setClauses = append(setClauses, "url = ?")
		args = append(args, in.URL)
	}
	if strings.TrimSpace(in.Filename) != "" {
		setClauses = append(setClauses, "filename = ?")
		args = append(args, strings.TrimSpace(in.Filename))
	}
	if len(in.SelectedTags) > 0 {
		setClauses = append(setClauses, "selected_tags = ?")
		args = append(args, normalizeJSONArray(in.SelectedTags))
	}
	if len(in.SelectedNodeIDs) > 0 {
		setClauses = append(setClauses, "selected_node_ids = ?")
		args = append(args, normalizeJSONArray(in.SelectedNodeIDs))
	}
	if in.AutoSyncCustomRules != nil {
		setClauses = append(setClauses, "auto_sync_custom_rules = ?")
		args = append(args, boolToInt(in.AutoSyncCustomRules))
	}
	if in.Aggregate != nil {
		setClauses = append(setClauses, "aggregate = ?")
		args = append(args, boolToInt(in.Aggregate))
	}
	if in.RawOutput != nil {
		setClauses = append(setClauses, "raw_output = ?")
		args = append(args, boolToInt(in.RawOutput))
	}
	args = append(args, in.ID)

	q := `UPDATE subscribe_files SET ` + strings.Join(setClauses, ", ") + ` WHERE id = ?`
	if _, err := s.Store.DB.ExecContext(ctx, q, args...); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"id": in.ID, "success": true}, nil
}

func (s *Service) handlePatchSubscribeFile(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	var in struct {
		AutoSyncCustomRules *bool `json:"auto_sync_custom_rules"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if id <= 0 || in.AutoSyncCustomRules == nil {
		return nil, badRequest("id and auto_sync_custom_rules are required")
	}

	ctx := reqContext(req)
	var res sql.Result
	var err error
	if strings.EqualFold(req.Session.Role, "admin") {
		res, err = s.Store.DB.ExecContext(ctx,
			`UPDATE subscribe_files SET auto_sync_custom_rules = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			boolToInt(in.AutoSyncCustomRules), id)
	} else {
		res, err = s.Store.DB.ExecContext(ctx,
			`UPDATE subscribe_files SET auto_sync_custom_rules = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND created_by = ?`,
			boolToInt(in.AutoSyncCustomRules), id, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, notFound("subscribe_file not found")
	}
	return map[string]any{"id": id, "success": true}, nil
}

func (s *Service) handleDeleteSubscribeFile(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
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
		return nil, badRequest("subscribe_file id is required")
	}

	ctx := reqContext(req)
	var res sql.Result
	var err error
	if strings.EqualFold(req.Session.Role, "admin") {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM subscribe_files WHERE id = ?`, id)
	} else {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM subscribe_files WHERE id = ? AND created_by = ?`, id, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, notFound("subscribe_file not found")
	}
	return map[string]any{"id": id, "deleted": true}, nil
}

func (s *Service) handleRenderSubscribeFile(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		return nil, badRequest("subscribe_file id is required")
	}
	target := strings.ToLower(strings.TrimSpace(extractQueryValue(req, "t")))
	if target == "" {
		target = "clash"
	}
	save := extractQueryValue(req, "save") == "1"

	ctx := reqContext(req)
	assembled, err := s.Renderer.AssembleForSubscribeFile(ctx, id, req.Session.Username)
	if err != nil {
		return nil, internalError(err)
	}

	var rendered []byte
	var format string
	switch target {
	case "sing-box", "singbox":
		format = "sing-box"
		rendered, err = subscription.RenderSingboxJSON(assembled.SingboxOutbounds, subscription.RenderOptions{})
	default:
		format = "clash"
		rendered, err = s.Renderer.RenderClashYAMLForUser(ctx, assembled.Username, assembled.Proxies, subscription.RenderOptions{})
	}
	if err != nil {
		return nil, internalError(err)
	}

	resp := map[string]any{
		"id":       id,
		"format":   format,
		"filename": assembled.Filename,
		"content":  string(rendered),
	}
	if save {
		writtenPath, err := s.Renderer.WriteRenderedFile(assembled.Username, assembled.Filename, rendered)
		if err != nil {
			return nil, internalError(err)
		}
		resp["saved_path"] = writtenPath
	}
	return resp, nil
}
