package ops

import (
	"database/sql"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"mmwx-oss/internal/rpc"
)

var ruleTemplateHTTPClient = &http.Client{Timeout: 15 * time.Second}

// RegisterRuleTemplates registers the 5 rule-templates op handlers (ScopeUser).
func RegisterRuleTemplates(svc *Service, reg *rpc.Registry) {
	if svc == nil {
		svc = &Service{}
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}
	reg.Register(rpc.ScopeUser, "4edd01bbd3a063ad", svc.handleListRuleTemplates)
	reg.Register(rpc.ScopeUser, "6b71e1c62e3ef15d", svc.handleDeleteRuleTemplate)
	reg.Register(rpc.ScopeUser, "7350c569b58ac1b6", svc.handleUpdateRuleTemplate)
	reg.Register(rpc.ScopeUser, "7d4e282af52ca583", svc.handleRenameRuleTemplate)
	reg.Register(rpc.ScopeUser, "722b1ef523a3d485", svc.handleSyncRuleTemplateFromURL)
}

func validateSafeTemplateName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if unescaped, err := url.PathUnescape(name); err == nil && unescaped != "" {
		name = strings.TrimSpace(unescaped)
	}
	if name == "" || name == "." || name == ".." || strings.Contains(name, "/") || strings.Contains(name, "\\") {
		return "", badRequest("invalid template name")
	}
	return name, nil
}

func (s *Service) handleListRuleTemplates(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	isAdmin := strings.EqualFold(req.Session.Role, "admin")

	var rows *sql.Rows
	var err error
	if isAdmin {
		rows, err = s.Store.DB.QueryContext(ctx, `
			SELECT id, name, category, template_url, rule_source, use_proxy, enable_include_all,
			       created_by, created_at, updated_at
			FROM templates ORDER BY id ASC`)
	} else {
		rows, err = s.Store.DB.QueryContext(ctx, `
			SELECT id, name, category, template_url, rule_source, use_proxy, enable_include_all,
			       created_by, created_at, updated_at
			FROM templates WHERE created_by = ? OR created_by = '' ORDER BY id ASC`,
			req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var name, category, tplURL, ruleSource, createdBy, createdAt, updatedAt string
		var useProxy, includeAll int
		if err := rows.Scan(&id, &name, &category, &tplURL, &ruleSource, &useProxy, &includeAll, &createdBy, &createdAt, &updatedAt); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"id":                 id,
			"name":               name,
			"category":           category,
			"template_url":       tplURL,
			"rule_source":        ruleSource,
			"content":            ruleSource,
			"use_proxy":          useProxy != 0,
			"enable_include_all": includeAll != 0,
			"created_by":         createdBy,
			"created_at":         createdAt,
			"updated_at":         updatedAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"templates": items}, nil
}

func (s *Service) handleUpdateRuleTemplate(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	name, err := validateSafeTemplateName(extractParamString(req, 0))
	if err != nil {
		return nil, err
	}
	var in struct {
		Content string `json:"content"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}

	ctx := reqContext(req)
	var owner string
	err = s.Store.DB.QueryRowContext(ctx, `SELECT created_by FROM templates WHERE name = ?`, name).Scan(&owner)
	switch {
	case err == sql.ErrNoRows:
		if _, err := s.Store.DB.ExecContext(ctx, `
			INSERT INTO templates (name, category, rule_source, created_by)
			VALUES (?, 'clash', ?, ?)`,
			name, in.Content, req.Session.Username,
		); err != nil {
			return nil, internalError(err)
		}
		return rpc.Created(map[string]any{"name": name, "success": true}), nil
	case err != nil:
		return nil, internalError(err)
	default:
		if !strings.EqualFold(req.Session.Role, "admin") && owner != "" && owner != req.Session.Username {
			return nil, rpc.NewStatusError(403, map[string]any{"error": "forbidden"})
		}
		if _, err := s.Store.DB.ExecContext(ctx,
			`UPDATE templates SET rule_source = ?, updated_at = CURRENT_TIMESTAMP WHERE name = ?`,
			in.Content, name); err != nil {
			return nil, internalError(err)
		}
		return map[string]any{"name": name, "success": true}, nil
	}
}

func (s *Service) handleRenameRuleTemplate(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		OldName string `json:"old_name"`
		NewName string `json:"new_name"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	oldName, err := validateSafeTemplateName(in.OldName)
	if err != nil {
		return nil, badRequest("old_name is required and must be valid")
	}
	newName, err := validateSafeTemplateName(in.NewName)
	if err != nil {
		return nil, badRequest("new_name is required and must be valid")
	}

	ctx := reqContext(req)
	var owner string
	err = s.Store.DB.QueryRowContext(ctx, `SELECT created_by FROM templates WHERE name = ?`, oldName).Scan(&owner)
	if err == sql.ErrNoRows {
		return nil, notFound("rule template not found")
	}
	if err != nil {
		return nil, internalError(err)
	}
	if !strings.EqualFold(req.Session.Role, "admin") && owner != "" && owner != req.Session.Username {
		return nil, rpc.NewStatusError(403, map[string]any{"error": "forbidden"})
	}

	if _, err := s.Store.DB.ExecContext(ctx,
		`UPDATE templates SET name = ?, updated_at = CURRENT_TIMESTAMP WHERE name = ?`,
		newName, oldName); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, rpc.NewStatusError(409, map[string]any{"error": "target template name already exists"})
		}
		return nil, internalError(err)
	}
	return map[string]any{"old_name": oldName, "new_name": newName, "success": true}, nil
}

func (s *Service) handleDeleteRuleTemplate(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	name, err := validateSafeTemplateName(extractParamString(req, 0))
	if err != nil {
		return nil, err
	}

	ctx := reqContext(req)
	var res sql.Result
	if strings.EqualFold(req.Session.Role, "admin") {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM templates WHERE name = ?`, name)
	} else {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM templates WHERE name = ? AND created_by = ?`, name, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, notFound("rule template not found")
	}
	return map[string]any{"name": name, "deleted": true, "success": true}, nil
}

func (s *Service) handleSyncRuleTemplateFromURL(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	name, err := validateSafeTemplateName(in.Name)
	if err != nil {
		return nil, badRequest("name is required and must be valid")
	}
	rawURL := strings.TrimSpace(in.URL)
	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, badRequest("valid http/https url is required")
	}

	ctx := reqContext(req)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, badRequest("invalid url: " + err.Error())
	}
	resp, err := ruleTemplateHTTPClient.Do(httpReq)
	if err != nil {
		return nil, rpc.NewStatusError(502, map[string]any{"error": "fetch template failed: " + err.Error()})
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, rpc.NewStatusError(502, map[string]any{"error": "fetch template returned status " + resp.Status})
	}
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return nil, rpc.NewStatusError(502, map[string]any{"error": "read template body failed: " + err.Error()})
	}
	content := string(bodyBytes)

	var owner string
	err = s.Store.DB.QueryRowContext(ctx, `SELECT created_by FROM templates WHERE name = ?`, name).Scan(&owner)
	switch {
	case err == sql.ErrNoRows:
		if _, err := s.Store.DB.ExecContext(ctx, `
			INSERT INTO templates (name, category, template_url, rule_source, created_by)
			VALUES (?, 'clash', ?, ?, ?)`,
			name, rawURL, content, req.Session.Username,
		); err != nil {
			return nil, internalError(err)
		}
	case err != nil:
		return nil, internalError(err)
	default:
		if !strings.EqualFold(req.Session.Role, "admin") && owner != "" && owner != req.Session.Username {
			return nil, rpc.NewStatusError(403, map[string]any{"error": "forbidden"})
		}
		if _, err := s.Store.DB.ExecContext(ctx,
			`UPDATE templates SET template_url = ?, rule_source = ?, updated_at = CURRENT_TIMESTAMP WHERE name = ?`,
			rawURL, content, name); err != nil {
			return nil, internalError(err)
		}
	}

	return map[string]any{
		"name":    name,
		"url":     rawURL,
		"content": content,
		"message": "已从链接更新「" + name + "」",
		"success": true,
	}, nil
}
