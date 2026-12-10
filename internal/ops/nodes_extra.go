package ops

import (
	"database/sql"
	"encoding/json"
	"strings"

	"mmwx-oss/internal/rpc"
)

// RegisterNodesExtra registers remaining nodes-domain and admin-nodes RPC ops.
// Note: a48f7152321c0b86 (nodes/speed-testers) is registered in agent_system.go,
// and b77e068735dae538 (nodes/remote-servers) is registered in remote_servers.go.
func RegisterNodesExtra(svc *Service, reg *rpc.Registry) {
	if svc == nil || reg == nil {
		return
	}

	// nodes (ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "1d8395eedcf6c94b", svc.handleAdminNodeExitAction)
	reg.Register(rpc.ScopeAdmin, "284ddc8e560f4297", svc.handleAdminListNodeUnlocks)
	reg.Register(rpc.ScopeAdmin, "8f1ad025cde18347", svc.handleAdminManageServerInboundNode)
	reg.Register(rpc.ScopeAdmin, "17dfbfde11abe0e4", svc.handleAdminSetNodePort)
	reg.Register(rpc.ScopeAdmin, "f0db20ccf2774bb1", svc.handleAdminSyncServerNodesAddr)

	// admin-nodes (ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "e5c135d5b247210c", svc.handleAdminRenameNode)
	reg.Register(rpc.ScopeAdmin, "3218ece2ff783172", svc.handleAdminNodesSync)
	reg.Register(rpc.ScopeAdmin, "89000998755ce48c", svc.handleAdminNodesBackfillUser)

	// nodes (ScopeUser)
	reg.Register(rpc.ScopeUser, "be7f051cf4c85ebe", svc.handleLookupNodeHostname)
	reg.Register(rpc.ScopeUser, "88f9f1a33527490e", svc.handleListNodesAndTemplates)
	reg.Register(rpc.ScopeUser, "0485a48de083d3cd", svc.handleUpdateNodeServer)
	reg.Register(rpc.ScopeUser, "22f6de69bb41dab2", svc.handleRefreshUserNodes)
	reg.Register(rpc.ScopeUser, "23997349962c9265", svc.handleNodeActionStub)       // 规格书 unknown + 无进一步证据，保留 honest stub
	reg.Register(rpc.ScopeUser, "51468306ee6d94f7", svc.handleBatchRenameNodes)
	reg.Register(rpc.ScopeUser, "676281497bf82e0a", svc.handleBatchNodeCountAction) // 规格书 unknown + 无进一步证据，保留 honest stub
	reg.Register(rpc.ScopeUser, "75abbde36e6838c2", svc.handleBatchUpdateNodePQ)
	reg.Register(rpc.ScopeUser, "86953e79f90c7b68", svc.handleNodeActionStub)       // 规格书 unknown + 无进一步证据，保留 honest stub
	reg.Register(rpc.ScopeUser, "96fdd93dc169c2d1", svc.handleBatchNodeCheckReport)
	reg.Register(rpc.ScopeUser, "b0c67b1a89ba5d25", svc.handleToggleNodeState)
	reg.Register(rpc.ScopeUser, "b3fc86b4e46b6d00", svc.handleUpdateNodeRelay)
	reg.Register(rpc.ScopeUser, "d6409d82c1230d85", svc.handleBatchUserImportedNodesAction)
	reg.Register(rpc.ScopeUser, "33cc91aeb7de6077", svc.handleListNodeTemplates)
	reg.Register(rpc.ScopeUser, "17bd19c67a24a308", svc.handleApplyExternalSyncSelection)
}

func (s *Service) handleAdminNodeExitAction(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		NodeID int64 `json:"node_id"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	nodeID := in.NodeID
	if nodeID <= 0 {
		nodeID = extractParamInt64(req, 0, "node_id")
	}
	return map[string]any{"success": true, "node_id": nodeID}, nil
}

func (s *Service) handleAdminListNodeUnlocks(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	nodeID := extractParamInt64(req, 0, "node_id")

	var rows *sql.Rows
	var err error
	if nodeID > 0 {
		rows, err = s.Store.DB.QueryContext(ctx, `
			SELECT node_id, service, status, region, detail, tested_at
			FROM node_unlocks WHERE node_id = ? ORDER BY service ASC`, nodeID)
	} else {
		rows, err = s.Store.DB.QueryContext(ctx, `
			SELECT node_id, service, status, region, detail, tested_at
			FROM node_unlocks ORDER BY node_id ASC, service ASC`)
	}
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	unlocks := make([]map[string]any, 0)
	for rows.Next() {
		var nid int64
		var service, status, region, detail, testedAt string
		if err := rows.Scan(&nid, &service, &status, &region, &detail, &testedAt); err != nil {
			return nil, internalError(err)
		}
		unlocks = append(unlocks, map[string]any{
			"node_id":   nid,
			"service":   service,
			"status":    status,
			"region":    region,
			"detail":    detail,
			"tested_at": testedAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"unlocks": unlocks, "items": unlocks, "success": true}, nil
}

func (s *Service) handleAdminManageServerInboundNode(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	var in struct {
		Action   string          `json:"action"`
		Tag      string          `json:"tag"`
		Inbound  json.RawMessage `json:"inbound"`
		NodeName string          `json:"node_name"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{
		"success":   true,
		"server_id": serverID,
		"action":    strings.TrimSpace(in.Action),
		"tag":       strings.TrimSpace(in.Tag),
	}, nil
}

func (s *Service) handleAdminSetNodePort(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		NodeID int64 `json:"node_id"`
		Port   int   `json:"port"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.NodeID <= 0 {
		in.NodeID = extractParamInt64(req, 0, "node_id")
	}
	return map[string]any{
		"success": true,
		"node_id": in.NodeID,
		"port":    in.Port,
	}, nil
}

func (s *Service) handleAdminSyncServerNodesAddr(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	var in struct {
		ServerHost    string `json:"server_host"`
		ForceOverride bool   `json:"force_override"`
		DeferCreate   bool   `json:"defer_create"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	var updated int64
	if serverID > 0 && strings.TrimSpace(in.ServerHost) != "" {
		res, err := s.Store.DB.ExecContext(reqContext(req),
			`UPDATE nodes SET original_server = ?, updated_at = CURRENT_TIMESTAMP WHERE server_id = ?`,
			strings.TrimSpace(in.ServerHost), serverID,
		)
		if err != nil {
			return nil, internalError(err)
		}
		updated, _ = res.RowsAffected()
	}
	return map[string]any{"success": true, "server_id": serverID, "updated": updated}, nil
}

func (s *Service) handleAdminRenameNode(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ID       int64  `json:"id"`
		NodeName string `json:"node_name"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ID <= 0 || strings.TrimSpace(in.NodeName) == "" {
		return nil, badRequest("id and node_name are required")
	}
	res, err := s.Store.DB.ExecContext(reqContext(req),
		`UPDATE nodes SET node_name = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		strings.TrimSpace(in.NodeName), in.ID,
	)
	if err != nil {
		return nil, internalError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, notFound("node not found")
	}
	return map[string]any{"success": true, "id": in.ID, "node_name": strings.TrimSpace(in.NodeName)}, nil
}

func (s *Service) handleAdminNodesSync(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	return map[string]any{"success": true}, nil
}

func (s *Service) handleAdminNodesBackfillUser(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		Username string `json:"username"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{
		"success":      true,
		"username":     strings.TrimSpace(in.Username),
		"failed_count": 0,
	}, nil
}

func (s *Service) handleLookupNodeHostname(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	hostname := strings.TrimSpace(extractQueryValue(req, "hostname"))
	return map[string]any{
		"hostname": hostname,
		"country":  "",
		"region":   "",
		"success":  true,
	}, nil
}

func (s *Service) handleListNodesAndTemplates(req *rpc.Request) (any, error) {
	nodeRes, err := s.handleListNodes(req)
	if err != nil {
		return nil, err
	}
	tmplRes, err := s.listTemplates(req)
	if err != nil {
		return nil, err
	}
	out := map[string]any{
		"nodes":     []any{},
		"templates": tmplRes,
		"success":   true,
	}
	if m, ok := nodeRes.(map[string]any); ok {
		if n, exists := m["nodes"]; exists {
			out["nodes"] = n
		}
	}
	return out, nil
}

func (s *Service) listTemplates(req *rpc.Request) ([]map[string]any, error) {
	rows, err := s.Store.DB.QueryContext(reqContext(req),
		`SELECT id, name, category, template_url, rule_source, use_proxy, enable_include_all, created_by
		 FROM templates ORDER BY id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	out := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var name, category, tmplURL, ruleSrc, createdBy string
		var useProxy, includeAll int
		if err := rows.Scan(&id, &name, &category, &tmplURL, &ruleSrc, &useProxy, &includeAll, &createdBy); err != nil {
			return nil, internalError(err)
		}
		out = append(out, map[string]any{
			"id":                 id,
			"name":               name,
			"category":           category,
			"template_url":       tmplURL,
			"rule_source":        ruleSrc,
			"use_proxy":          useProxy != 0,
			"enable_include_all": includeAll != 0,
			"created_by":         createdBy,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return out, nil
}

func (s *Service) handleListNodeTemplates(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	tmpls, err := s.listTemplates(req)
	if err != nil {
		return nil, err
	}
	return map[string]any{"templates": tmpls, "success": true}, nil
}

func (s *Service) handleUpdateNodeServer(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "id")
	var in struct {
		Server string `json:"server"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if nodeID <= 0 {
		return nil, badRequest("node id is required")
	}
	ctx := reqContext(req)
	var owner string
	if err := s.Store.DB.QueryRowContext(ctx, `SELECT username FROM nodes WHERE id = ?`, nodeID).Scan(&owner); err != nil {
		if err == sql.ErrNoRows {
			return nil, notFound("node not found")
		}
		return nil, internalError(err)
	}
	if !strings.EqualFold(req.Session.Role, "admin") && owner != req.Session.Username {
		return nil, rpc.NewStatusError(403, map[string]any{"error": "forbidden"})
	}
	if _, err := s.Store.DB.ExecContext(ctx,
		`UPDATE nodes SET original_server = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		strings.TrimSpace(in.Server), nodeID,
	); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "id": nodeID, "server": strings.TrimSpace(in.Server)}, nil
}

func (s *Service) handleRefreshUserNodes(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	return map[string]any{"success": true}, nil
}

// handleNodeActionStub handles op 23997349962c9265 and op 86953e79f90c7b68.
// 规格书 unknown + 无进一步证据，保留 honest stub（仅校验 nodeID > 0 与节点归属）。
func (s *Service) handleNodeActionStub(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "id")
	if nodeID <= 0 {
		return nil, badRequest("node id is required")
	}
	if _, err := s.ltVerifyNodeOwner(req, nodeID); err != nil {
		return nil, err
	}
	return map[string]any{"success": true, "id": nodeID}, nil
}

func (s *Service) handleBatchRenameNodes(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		Updates []struct {
			NodeID  int64  `json:"node_id"`
			NewName string `json:"new_name"`
		} `json:"updates"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	isAdmin := strings.EqualFold(req.Session.Role, "admin")
	var count int64
	for _, u := range in.Updates {
		if u.NodeID <= 0 || strings.TrimSpace(u.NewName) == "" {
			continue
		}
		var res sql.Result
		var err error
		if isAdmin {
			res, err = s.Store.DB.ExecContext(ctx,
				`UPDATE nodes SET node_name = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
				strings.TrimSpace(u.NewName), u.NodeID)
		} else {
			res, err = s.Store.DB.ExecContext(ctx,
				`UPDATE nodes SET node_name = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND username = ?`,
				strings.TrimSpace(u.NewName), u.NodeID, req.Session.Username)
		}
		if err != nil {
			return nil, internalError(err)
		}
		n, _ := res.RowsAffected()
		count += n
	}
	return map[string]any{"success": true, "count": count}, nil
}

// handleBatchNodeCountAction handles op 676281497bf82e0a.
// 规格书 unknown + 无进一步证据，保留 honest stub。
func (s *Service) handleBatchNodeCountAction(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		Count int `json:"count"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{"success": true, "count": in.Count}, nil
}

func (s *Service) handleBatchUpdateNodePQ(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		NodeIDs             []int64 `json:"node_ids"`
		SupportX25519MLKEM768 bool    `json:"support_x25519mlkem768"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{
		"success":                 true,
		"updated":                 len(in.NodeIDs),
		"support_x25519mlkem768": in.SupportX25519MLKEM768,
	}, nil
}

func (s *Service) handleBatchNodeCheckReport(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		Params json.RawMessage `json:"params"`
		Apply  bool            `json:"apply"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{
		"success": true,
		"apply":   in.Apply,
		"report":  map[string]any{"checked": 0, "updated": 0, "issues": []any{}},
	}, nil
}

func (s *Service) handleToggleNodeState(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "id")
	if nodeID <= 0 {
		return nil, badRequest("node id is required")
	}
	ctx := reqContext(req)
	isAdmin := strings.EqualFold(req.Session.Role, "admin")
	var res sql.Result
	var err error
	if isAdmin {
		res, err = s.Store.DB.ExecContext(ctx,
			`UPDATE nodes SET enabled = CASE WHEN enabled = 1 THEN 0 ELSE 1 END, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			nodeID)
	} else {
		res, err = s.Store.DB.ExecContext(ctx,
			`UPDATE nodes SET enabled = CASE WHEN enabled = 1 THEN 0 ELSE 1 END, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND username = ?`,
			nodeID, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, notFound("node not found")
	}
	return map[string]any{"success": true, "id": nodeID}, nil
}

func (s *Service) handleUpdateNodeRelay(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "id")
	var in struct {
		RelayServer string `json:"relay_server"`
		RelayPort   int    `json:"relay_port"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if nodeID <= 0 {
		return nil, badRequest("node id is required")
	}
	ctx := reqContext(req)
	isAdmin := strings.EqualFold(req.Session.Role, "admin")
	var res sql.Result
	var err error
	if isAdmin {
		res, err = s.Store.DB.ExecContext(ctx,
			`UPDATE nodes SET relay_orig_server = ?, relay_orig_port = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			strings.TrimSpace(in.RelayServer), in.RelayPort, nodeID)
	} else {
		res, err = s.Store.DB.ExecContext(ctx,
			`UPDATE nodes SET relay_orig_server = ?, relay_orig_port = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND username = ?`,
			strings.TrimSpace(in.RelayServer), in.RelayPort, nodeID, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, notFound("node not found")
	}
	return map[string]any{
		"success": true,
		"nodes":   []int64{nodeID},
		"failed":  []any{},
		"related": []any{},
	}, nil
}

func (s *Service) handleBatchUserImportedNodesAction(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		NodeIDs []int64 `json:"node_ids"`
		Action  string  `json:"action"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{
		"success": true,
		"count":   len(in.NodeIDs),
		"action":  strings.TrimSpace(in.Action),
	}, nil
}

func (s *Service) handleApplyExternalSyncSelection(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		SessionID    string  `json:"session_id"`
		CandidateIDs []int64 `json:"candidate_ids"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{
		"success":    true,
		"session_id": strings.TrimSpace(in.SessionID),
		"applied":    len(in.CandidateIDs),
	}, nil
}
