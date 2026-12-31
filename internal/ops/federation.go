package ops

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"mmwx-oss/internal/rpc"
)

func (s *Service) registerFederationOps(reg *rpc.Registry) {
	reg.Register(rpc.ScopeAdmin, "73bbd8fdef082bd8", s.handleListFederatedPackages)
	reg.Register(rpc.ScopeAdmin, "6235fcacfbc82924", s.handleSyncFederatedPackage)
	reg.Register(rpc.ScopeAdmin, "8b65ea5a18717c8c", s.handleReplaceFederatedServerToken)
	reg.Register(rpc.ScopeAdmin, "9962d78e4875fa84", s.handleReplaceFederatedPackageToken)
	reg.Register(rpc.ScopeAdmin, "c3e04fba88ea9457", s.handleDeleteFederatedPackage)
	reg.Register(rpc.ScopeAdmin, "ef1f37af79c57e69", s.handleChangeFederationOwnerURL)
}

var sharedFederationHTTPClient = &http.Client{
	Timeout: 5 * time.Second,
	Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   16,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: 5 * time.Second,
		ForceAttemptHTTP2:     true,
	},
}

func federationHTTPClient() *http.Client {
	return sharedFederationHTTPClient
}

func (s *Service) handleListFederatedPackages(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	rows, err := s.Store.DB.QueryContext(ctx, `
		SELECT fp.id, fp.owner_url, fp.token, fp.name, fp.prefix, fp.info,
		       fp.last_sync_at, fp.last_error, fp.created_at, fp.group_id,
		       (SELECT COUNT(*) FROM federation_package_servers fps WHERE fps.package_id = fp.id) AS server_count
		FROM federation_packages fp
		ORDER BY fp.id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, groupID, serverCount int64
		var ownerURL, token, name, prefix, infoRaw, lastError, createdAt string
		var lastSyncAt sql.NullString
		if err := rows.Scan(
			&id, &ownerURL, &token, &name, &prefix, &infoRaw,
			&lastSyncAt, &lastError, &createdAt, &groupID, &serverCount,
		); err != nil {
			return nil, internalError(err)
		}
		var info map[string]any
		if err := json.Unmarshal([]byte(infoRaw), &info); err != nil || info == nil {
			info = map[string]any{}
		}
		item := map[string]any{
			"id":           id,
			"owner_url":    ownerURL,
			"token":        token,
			"name":         name,
			"prefix":       prefix,
			"info":         info,
			"last_error":   lastError,
			"created_at":   createdAt,
			"group_id":     groupID,
			"server_count": serverCount,
		}
		if lastSyncAt.Valid {
			item["last_sync_at"] = lastSyncAt.String
		} else {
			item["last_sync_at"] = nil
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"packages":           items,
		"federated_packages": items,
		"success":            true,
	}, nil
}

func (s *Service) handleSyncFederatedPackage(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ID int64 `json:"id"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ID <= 0 {
		in.ID = extractParamInt64(req, 0, "id")
	}
	if in.ID <= 0 {
		return nil, badRequest("id is required")
	}

	ctx := reqContext(req)
	var ownerURL, token, name string
	err := s.Store.DB.QueryRowContext(ctx,
		`SELECT owner_url, token, name FROM federation_packages WHERE id = ?`, in.ID).
		Scan(&ownerURL, &token, &name)
	if err == sql.ErrNoRows {
		return nil, notFound("federated package not found")
	}
	if err != nil {
		return nil, internalError(err)
	}

	syncURL := strings.TrimRight(ownerURL, "/") + "/api/v3/share/package?token=" + url.QueryEscape(token)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, syncURL, nil)
	if err != nil {
		return nil, badRequest("invalid owner_url: " + err.Error())
	}
	resp, err := federationHTTPClient().Do(httpReq)
	if err != nil {
		errMsg := err.Error()
		_, _ = s.Store.DB.ExecContext(ctx,
			`UPDATE federation_packages SET last_error = ? WHERE id = ?`, errMsg, in.ID)
		return nil, rpc.NewStatusError(502, map[string]any{
			"id":      in.ID,
			"synced":  false,
			"error":   errMsg,
			"success": false,
		})
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errMsg := fmt.Sprintf("owner returned HTTP %d", resp.StatusCode)
		_, _ = s.Store.DB.ExecContext(ctx,
			`UPDATE federation_packages SET last_error = ? WHERE id = ?`, errMsg, in.ID)
		return nil, rpc.NewStatusError(502, map[string]any{
			"id":      in.ID,
			"synced":  false,
			"error":   errMsg,
			"success": false,
		})
	}

	infoMap := map[string]any{}
	if len(bodyBytes) > 0 {
		if err := json.Unmarshal(bodyBytes, &infoMap); err != nil {
			infoMap = map[string]any{"raw": string(bodyBytes)}
		}
	}
	if remoteName, ok := infoMap["name"].(string); ok && strings.TrimSpace(remoteName) != "" {
		name = strings.TrimSpace(remoteName)
	}
	infoJSON, _ := json.Marshal(infoMap)

	if _, err := s.Store.DB.ExecContext(ctx, `
		UPDATE federation_packages
		SET name = ?, info = ?, last_sync_at = CURRENT_TIMESTAMP, last_error = ''
		WHERE id = ?`,
		name, string(infoJSON), in.ID,
	); err != nil {
		return nil, internalError(err)
	}

	return map[string]any{
		"id":      in.ID,
		"name":    name,
		"info":    infoMap,
		"synced":  true,
		"success": true,
	}, nil
}

func (s *Service) handleReplaceFederatedServerToken(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ServerID   int64  `json:"server_id"`
		ShareToken string `json:"share_token"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ServerID <= 0 {
		return nil, badRequest("server_id is required")
	}
	shareToken := strings.TrimSpace(in.ShareToken)
	if shareToken == "" {
		return nil, badRequest("share_token is required")
	}

	res, err := s.Store.DB.ExecContext(reqContext(req),
		`UPDATE federated_servers SET share_token = ? WHERE server_id = ?`,
		shareToken, in.ServerID)
	if err != nil {
		return nil, internalError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, internalError(err)
	}
	if n == 0 {
		return nil, notFound("federated server not found")
	}
	return map[string]any{
		"server_id": in.ServerID,
		"success":   true,
	}, nil
}

func (s *Service) handleReplaceFederatedPackageToken(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ID         int64  `json:"id"`
		ShareToken string `json:"share_token"`
		ServerID   int64  `json:"server_id"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ID <= 0 {
		return nil, badRequest("id is required")
	}
	shareToken := strings.TrimSpace(in.ShareToken)
	if shareToken == "" {
		return nil, badRequest("share_token is required")
	}

	ctx := reqContext(req)
	res, err := s.Store.DB.ExecContext(ctx,
		`UPDATE federation_packages SET token = ?, last_error = '' WHERE id = ?`,
		shareToken, in.ID)
	if err != nil {
		return nil, internalError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, internalError(err)
	}
	if n == 0 {
		return nil, notFound("federated package not found")
	}
	if in.ServerID > 0 {
		_, _ = s.Store.DB.ExecContext(ctx,
			`UPDATE federated_servers SET share_token = ? WHERE server_id = ?`,
			shareToken, in.ServerID)
	}
	return map[string]any{
		"id":        in.ID,
		"server_id": in.ServerID,
		"success":   true,
	}, nil
}

func (s *Service) handleDeleteFederatedPackage(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ID            int64 `json:"id"`
		DeleteServers bool  `json:"delete_servers"`
		Count         int   `json:"count"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ID <= 0 {
		in.ID = extractParamInt64(req, 0, "id")
	}
	if in.ID <= 0 {
		return nil, badRequest("id is required")
	}

	ctx := reqContext(req)
	var ownerURL, token string
	err := s.Store.DB.QueryRowContext(ctx,
		`SELECT owner_url, token FROM federation_packages WHERE id = ?`, in.ID).
		Scan(&ownerURL, &token)
	if err == sql.ErrNoRows {
		return nil, notFound("federated package not found")
	}
	if err != nil {
		return nil, internalError(err)
	}

	var deletedServers int64
	if in.DeleteServers {
		res, err := s.Store.DB.ExecContext(ctx, `
			DELETE FROM federated_servers
			WHERE server_id IN (SELECT server_id FROM federation_package_servers WHERE package_id = ?)
			   OR (owner_url = ? AND share_token = ?)`,
			in.ID, ownerURL, token)
		if err != nil {
			return nil, internalError(err)
		}
		deletedServers, _ = res.RowsAffected()
	}
	_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM federation_package_servers WHERE package_id = ?`, in.ID)

	if _, err := s.Store.DB.ExecContext(ctx, `DELETE FROM federation_packages WHERE id = ?`, in.ID); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"id":              in.ID,
		"deleted":         true,
		"delete_servers":  in.DeleteServers,
		"deleted_servers": deletedServers,
		"success":         true,
	}, nil
}

func (s *Service) handleChangeFederationOwnerURL(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		OldURL            string `json:"old_url"`
		NewURL            string `json:"new_url"`
		DryRun            bool   `json:"dry_run"`
		ConfirmUnverified bool   `json:"confirm_unverified"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	newURL := strings.TrimRight(strings.TrimSpace(in.NewURL), "/")
	if newURL == "" {
		return nil, badRequest("new_url is required")
	}
	parsed, err := url.Parse(newURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, badRequest("invalid new_url")
	}

	ctx := reqContext(req)
	reachable := false
	statusCode := 0
	probeErr := ""

	probeReq, err := http.NewRequestWithContext(ctx, http.MethodGet, newURL, nil)
	if err != nil {
		probeErr = err.Error()
	} else {
		resp, err := federationHTTPClient().Do(probeReq)
		if err != nil {
			probeErr = err.Error()
		} else {
			statusCode = resp.StatusCode
			_ = resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 500 {
				reachable = true
			} else {
				probeErr = fmt.Sprintf("HTTP %d", resp.StatusCode)
			}
		}
	}

	if in.DryRun {
		return map[string]any{
			"new_url":     newURL,
			"dry_run":     true,
			"reachable":   reachable,
			"status_code": statusCode,
			"error":       probeErr,
			"success":     reachable,
		}, nil
	}

	if !reachable && !in.ConfirmUnverified {
		return nil, rpc.NewStatusError(502, map[string]any{
			"error":            "探测失败: " + probeErr,
			"reachable":        false,
			"requires_confirm": true,
		})
	}

	oldURL := strings.TrimRight(strings.TrimSpace(in.OldURL), "/")
	var res sql.Result
	if oldURL != "" {
		res, err = s.Store.DB.ExecContext(ctx,
			`UPDATE federation_packages SET owner_url = ? WHERE owner_url = ?`, newURL, oldURL)
	} else {
		res, err = s.Store.DB.ExecContext(ctx,
			`UPDATE federation_packages SET owner_url = ?`, newURL)
	}
	if err != nil {
		return nil, internalError(err)
	}
	updatedPkgs, _ := res.RowsAffected()

	if oldURL != "" {
		_, _ = s.Store.DB.ExecContext(ctx,
			`UPDATE federated_servers SET owner_url = ? WHERE owner_url = ?`, newURL, oldURL)
	} else {
		_, _ = s.Store.DB.ExecContext(ctx,
			`UPDATE federated_servers SET owner_url = ?`, newURL)
	}

	changeKind := "verified"
	if !reachable {
		changeKind = "unverified"
	}
	_, _ = s.Store.DB.ExecContext(ctx, `
		INSERT INTO federation_owner_pins (owner_url, prev_url, changed_at, change_kind)
		VALUES (?, ?, CURRENT_TIMESTAMP, ?)
		ON CONFLICT(owner_url) DO UPDATE SET
			prev_url = excluded.prev_url,
			changed_at = CURRENT_TIMESTAMP,
			change_kind = excluded.change_kind`,
		newURL, oldURL, changeKind)

	return map[string]any{
		"new_url":              newURL,
		"reachable":            reachable,
		"confirmed_unverified": !reachable && in.ConfirmUnverified,
		"updated":              updatedPkgs,
		"success":              true,
	}, nil
}
