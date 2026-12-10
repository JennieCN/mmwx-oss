package ops

import (
	"context"
	"database/sql"
	"encoding/base64"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"mmwx-oss/internal/rpc"
)

var externalSubHTTPClient = &http.Client{Timeout: 15 * time.Second}

// RegisterExternalSubscriptions registers the 6 external-subscriptions op handlers (ScopeUser).
func RegisterExternalSubscriptions(svc *Service, reg *rpc.Registry) {
	if svc == nil {
		svc = &Service{}
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}
	reg.Register(rpc.ScopeUser, "4bfacee840124ace", svc.handleCreateExternalSubscription)
	reg.Register(rpc.ScopeUser, "7cfa87d8ffe6510c", svc.handleSyncAllExternalSubscriptions)
	reg.Register(rpc.ScopeUser, "50136e5d82b9c73c", svc.handleDeleteExternalSubscription)
	reg.Register(rpc.ScopeUser, "5705e52d5a1940e8", svc.handleListExternalSubscriptions)
	reg.Register(rpc.ScopeUser, "6007543462e36ec9", svc.handleSyncExternalSubscription)
	reg.Register(rpc.ScopeUser, "9f1dc3ce1a48ff9a", svc.handleUpdateExternalSubscription)
}

func validateHTTPURL(raw string) (string, error) {
	u := strings.TrimSpace(raw)
	parsed, err := url.Parse(u)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", badRequest("valid http/https url is required")
	}
	return u, nil
}

func validTrafficMode(mode string) bool {
	switch mode {
	case "both", "upload", "download", "none":
		return true
	default:
		return false
	}
}

func (s *Service) handleListExternalSubscriptions(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	isAdmin := strings.EqualFold(req.Session.Role, "admin")

	var rows *sql.Rows
	var err error
	if isAdmin {
		rows, err = s.Store.DB.QueryContext(ctx, `
			SELECT id, username, name, url, node_count, COALESCE(last_sync_at, ''),
			       upload, download, total, COALESCE(expire, ''), user_agent, traffic_mode,
			       created_at, updated_at
			FROM external_subscriptions ORDER BY id ASC`)
	} else {
		rows, err = s.Store.DB.QueryContext(ctx, `
			SELECT id, username, name, url, node_count, COALESCE(last_sync_at, ''),
			       upload, download, total, COALESCE(expire, ''), user_agent, traffic_mode,
			       created_at, updated_at
			FROM external_subscriptions WHERE username = ? ORDER BY id ASC`,
			req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, nodeCount, upload, download, total int64
		var username, name, rawURL, lastSync, expire, userAgent, trafficMode, createdAt, updatedAt string
		if err := rows.Scan(
			&id, &username, &name, &rawURL, &nodeCount, &lastSync,
			&upload, &download, &total, &expire, &userAgent, &trafficMode,
			&createdAt, &updatedAt,
		); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"id":           id,
			"username":     username,
			"name":         name,
			"url":          rawURL,
			"node_count":   nodeCount,
			"last_sync_at": lastSync,
			"upload":       upload,
			"download":     download,
			"total":        total,
			"expire":       expire,
			"user_agent":   userAgent,
			"traffic_mode": trafficMode,
			"created_at":   createdAt,
			"updated_at":   updatedAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"external_subscriptions": items}, nil
}

func (s *Service) handleCreateExternalSubscription(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		Name      string `json:"name"`
		URL       string `json:"url"`
		UserAgent string `json:"user_agent"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, badRequest("name is required")
	}
	rawURL, err := validateHTTPURL(in.URL)
	if err != nil {
		return nil, err
	}
	ua := strings.TrimSpace(in.UserAgent)
	if ua == "" {
		ua = "clash-meta/2.4.0"
	}

	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO external_subscriptions (username, name, url, user_agent)
		VALUES (?, ?, ?, ?)`,
		req.Session.Username, name, rawURL, ua,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, rpc.NewStatusError(409, map[string]any{"error": "external subscription url already exists"})
		}
		return nil, internalError(err)
	}
	id, _ := res.LastInsertId()
	return rpc.Created(map[string]any{
		"id":         id,
		"name":       name,
		"url":        rawURL,
		"user_agent": ua,
		"success":    true,
	}), nil
}

func (s *Service) handleUpdateExternalSubscription(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	var in struct {
		ID          int64  `json:"id"`
		Name        string `json:"name"`
		URL         string `json:"url"`
		UserAgent   string `json:"user_agent"`
		TrafficMode string `json:"traffic_mode"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if id <= 0 {
		id = in.ID
	}
	if id <= 0 {
		return nil, badRequest("external subscription id is required")
	}

	ctx := reqContext(req)
	var owner string
	err := s.Store.DB.QueryRowContext(ctx, `SELECT username FROM external_subscriptions WHERE id = ?`, id).Scan(&owner)
	if err == sql.ErrNoRows {
		return nil, notFound("external subscription not found")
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
	if strings.TrimSpace(in.URL) != "" {
		rawURL, err := validateHTTPURL(in.URL)
		if err != nil {
			return nil, err
		}
		setClauses = append(setClauses, "url = ?")
		args = append(args, rawURL)
	}
	if ua := strings.TrimSpace(in.UserAgent); ua != "" {
		setClauses = append(setClauses, "user_agent = ?")
		args = append(args, ua)
	}
	if tm := strings.TrimSpace(in.TrafficMode); tm != "" {
		if !validTrafficMode(tm) {
			return nil, badRequest("invalid traffic_mode")
		}
		setClauses = append(setClauses, "traffic_mode = ?")
		args = append(args, tm)
	}
	args = append(args, id)

	q := `UPDATE external_subscriptions SET ` + strings.Join(setClauses, ", ") + ` WHERE id = ?`
	if _, err := s.Store.DB.ExecContext(ctx, q, args...); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, rpc.NewStatusError(409, map[string]any{"error": "external subscription url already exists"})
		}
		return nil, internalError(err)
	}
	return map[string]any{"id": id, "success": true}, nil
}

func (s *Service) handleDeleteExternalSubscription(req *rpc.Request) (any, error) {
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
		return nil, badRequest("external subscription id is required")
	}

	ctx := reqContext(req)
	var res sql.Result
	var err error
	if strings.EqualFold(req.Session.Role, "admin") {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM external_subscriptions WHERE id = ?`, id)
	} else {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM external_subscriptions WHERE id = ? AND username = ?`, id, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, notFound("external subscription not found")
	}
	return map[string]any{"id": id, "deleted": true, "success": true}, nil
}

func (s *Service) handleSyncExternalSubscription(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		return nil, badRequest("external subscription id is required")
	}
	selection := extractQueryValue(req, "selection") == "1" || strings.Contains(extractParamString(req, 0), "selection=1")

	ctx := reqContext(req)
	var owner, name, rawURL, ua string
	err := s.Store.DB.QueryRowContext(ctx,
		`SELECT username, name, url, user_agent FROM external_subscriptions WHERE id = ?`, id).
		Scan(&owner, &name, &rawURL, &ua)
	if err == sql.ErrNoRows {
		return nil, notFound("external subscription not found")
	}
	if err != nil {
		return nil, internalError(err)
	}
	if !strings.EqualFold(req.Session.Role, "admin") && owner != req.Session.Username {
		return nil, rpc.NewStatusError(403, map[string]any{"error": "forbidden"})
	}

	result, err := s.fetchAndUpdateExternalSub(ctx, id, rawURL, ua)
	if err != nil {
		return nil, err
	}
	result["id"] = id
	result["name"] = name
	result["selection"] = selection
	result["synced"] = true
	result["success"] = true
	return result, nil
}

func (s *Service) handleSyncAllExternalSubscriptions(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	selection := extractQueryValue(req, "selection") == "1" || strings.Contains(extractParamString(req, 0), "selection=1")

	ctx := reqContext(req)
	rows, err := s.Store.DB.QueryContext(ctx,
		`SELECT id, name, url, user_agent FROM external_subscriptions WHERE username = ? ORDER BY id ASC`,
		req.Session.Username)
	if err != nil {
		return nil, internalError(err)
	}
	type subTarget struct {
		id   int64
		name string
		url  string
		ua   string
	}
	var targets []subTarget
	for rows.Next() {
		var t subTarget
		if err := rows.Scan(&t.id, &t.name, &t.url, &t.ua); err != nil {
			rows.Close()
			return nil, internalError(err)
		}
		targets = append(targets, t)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, internalError(err)
	}
	rows.Close()

	synced := make([]map[string]any, 0, len(targets))
	totalNodes := 0
	for _, t := range targets {
		res, err := s.fetchAndUpdateExternalSub(ctx, t.id, t.url, t.ua)
		if err != nil {
			return nil, err
		}
		res["id"] = t.id
		res["name"] = t.name
		if n, ok := res["node_count"].(int); ok {
			totalNodes += n
		}
		synced = append(synced, res)
	}
	return map[string]any{
		"synced_count":  len(synced),
		"node_count":    totalNodes,
		"selection":     selection,
		"subscriptions": synced,
		"success":       true,
	}, nil
}

func (s *Service) fetchAndUpdateExternalSub(ctx context.Context, id int64, rawURL, ua string) (map[string]any, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, badRequest("invalid subscription url: " + err.Error())
	}
	if strings.TrimSpace(ua) != "" {
		httpReq.Header.Set("User-Agent", ua)
	}
	resp, err := externalSubHTTPClient.Do(httpReq)
	if err != nil {
		return nil, rpc.NewStatusError(502, map[string]any{"error": "fetch external subscription failed: " + err.Error()})
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, rpc.NewStatusError(502, map[string]any{"error": "external subscription returned status " + resp.Status})
	}
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return nil, rpc.NewStatusError(502, map[string]any{"error": "read external subscription failed: " + err.Error()})
	}

	upload, download, total, expireStr := parseSubscriptionUserinfo(resp.Header.Get("Subscription-Userinfo"))
	candidates := extractCandidateNodes(string(bodyBytes))
	nodeCount := len(candidates)

	var expireVal any
	if expireStr != "" {
		expireVal = expireStr
	}
	if _, err := s.Store.DB.ExecContext(ctx, `
		UPDATE external_subscriptions
		SET node_count = ?, last_sync_at = CURRENT_TIMESTAMP,
		    upload = ?, download = ?, total = ?, expire = COALESCE(?, expire),
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		nodeCount, upload, download, total, expireVal, id,
	); err != nil {
		return nil, internalError(err)
	}

	return map[string]any{
		"node_count": nodeCount,
		"upload":     upload,
		"download":   download,
		"total":      total,
		"expire":     expireStr,
		"candidates": candidates,
	}, nil
}

func parseSubscriptionUserinfo(header string) (upload, download, total int64, expire string) {
	if strings.TrimSpace(header) == "" {
		return 0, 0, 0, ""
	}
	for _, part := range strings.Split(header, ";") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(kv[0]))
		v, err := strconv.ParseInt(strings.TrimSpace(kv[1]), 10, 64)
		if err != nil {
			continue
		}
		switch k {
		case "upload":
			upload = v
		case "download":
			download = v
		case "total":
			total = v
		case "expire":
			if v > 0 {
				expire = time.Unix(v, 0).UTC().Format("2006-01-02 15:04:05")
			}
		}
	}
	return upload, download, total, expire
}

func extractCandidateNodes(body string) []string {
	trimmed := strings.TrimSpace(body)
	if trimmed == "" {
		return []string{}
	}
	// Clash YAML proxies section
	if strings.Contains(trimmed, "proxies:") {
		var names []string
		inProxies := false
		for _, line := range strings.Split(trimmed, "\n") {
			t := strings.TrimSpace(line)
			if t == "proxies:" {
				inProxies = true
				continue
			}
			if inProxies {
				if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") && !strings.HasPrefix(t, "-") && t != "" {
					break
				}
				if strings.HasPrefix(t, "- ") {
					if idx := strings.Index(t, "name:"); idx >= 0 {
						rest := strings.TrimSpace(t[idx+5:])
						if comma := strings.IndexAny(rest, ",}"); comma >= 0 {
							rest = rest[:comma]
						}
						rest = strings.Trim(strings.TrimSpace(rest), `"'`)
						if rest != "" {
							names = append(names, rest)
						}
					} else {
						names = append(names, strings.TrimSpace(strings.TrimPrefix(t, "- ")))
					}
				}
			}
		}
		if len(names) > 0 {
			return names
		}
	}

	// Plain or base64 URI list
	content := trimmed
	if !strings.Contains(content, "://") {
		if decoded, err := base64.StdEncoding.DecodeString(trimmed); err == nil {
			content = string(decoded)
		} else if decoded, err := base64.RawStdEncoding.DecodeString(trimmed); err == nil {
			content = string(decoded)
		}
	}
	var uris []string
	for _, line := range strings.Split(content, "\n") {
		l := strings.TrimSpace(line)
		if strings.Contains(l, "://") {
			uris = append(uris, l)
		}
	}
	if uris == nil {
		return []string{}
	}
	return uris
}
