package ops

import (
	"database/sql"
	"encoding/json"
	"strings"

	"mmwx-oss/internal/rpc"
)

func (s *Service) registerNodeOps(reg *rpc.Registry) {
	reg.Register(rpc.ScopeUser, "8f8d888d1bdccacd", s.handleListNodes)
	reg.Register(rpc.ScopeUser, "08092ac93da97626", s.handleCreateNodes)
	reg.Register(rpc.ScopeUser, "261312c62e0ccc55", s.handleUpdateNode)
	reg.Register(rpc.ScopeUser, "eff3c4143a440336", s.handleDeleteNode)
	reg.Register(rpc.ScopeUser, "5685c33c4a970bbe", s.handleDeleteNode)
	reg.Register(rpc.ScopeUser, "1a84bbb937aedd40", s.handleBatchHideNodes)
	reg.Register(rpc.ScopeUser, "448d36c77bfa59e2", s.handleBatchDeleteNodes)
}

func (s *Service) handleListNodes(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	isAdmin := strings.EqualFold(req.Session.Role, "admin")
	targetUser := strings.TrimSpace(extractQueryValue(req, "username"))

	var rows *sql.Rows
	var err error
	if isAdmin && targetUser == "" {
		rows, err = s.Store.DB.QueryContext(ctx, `
			SELECT id, username, raw_url, node_name, protocol, parsed_config, clash_config,
			       enabled, hidden, tag, tags, node_type, COALESCE(server_id, 0), created_at, updated_at
			FROM nodes ORDER BY id ASC`)
	} else {
		if !isAdmin || targetUser == "" {
			targetUser = req.Session.Username
		}
		rows, err = s.Store.DB.QueryContext(ctx, `
			SELECT id, username, raw_url, node_name, protocol, parsed_config, clash_config,
			       enabled, hidden, tag, tags, node_type, COALESCE(server_id, 0), created_at, updated_at
			FROM nodes WHERE username = ? ORDER BY id ASC`, targetUser)
	}
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	nodes := make([]map[string]any, 0)
	for rows.Next() {
		var id, serverID int64
		var username, rawURL, nodeName, protocol, parsedCfg, clashCfg, tag, tags, nodeType, createdAt, updatedAt string
		var enabled, hidden int
		if err := rows.Scan(&id, &username, &rawURL, &nodeName, &protocol, &parsedCfg, &clashCfg,
			&enabled, &hidden, &tag, &tags, &nodeType, &serverID, &createdAt, &updatedAt); err != nil {
			return nil, internalError(err)
		}
		var tagList []string
		_ = json.Unmarshal([]byte(tags), &tagList)
		if tagList == nil {
			tagList = []string{}
		}
		nodes = append(nodes, map[string]any{
			"id":            id,
			"username":      username,
			"raw_url":       rawURL,
			"node_name":     nodeName,
			"protocol":      protocol,
			"parsed_config": parsedCfg,
			"clash_config":  clashCfg,
			"enabled":       enabled != 0,
			"hidden":        hidden != 0,
			"tag":           tag,
			"tags":          tagList,
			"node_type":     nodeType,
			"server_id":     serverID,
			"created_at":    createdAt,
			"updated_at":    updatedAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"nodes": nodes}, nil
}

type nodeItemInput struct {
	Username     string          `json:"username"`
	RawURL       string          `json:"raw_url"`
	NodeName     string          `json:"node_name"`
	Protocol     string          `json:"protocol"`
	ParsedConfig json.RawMessage `json:"parsed_config"`
	ClashConfig  json.RawMessage `json:"clash_config"`
	Enabled      *bool           `json:"enabled"`
	Hidden       *bool           `json:"hidden"`
	Tag          string          `json:"tag"`
	Tags         json.RawMessage `json:"tags"`
	ServerID     *int64          `json:"server_id"`
}

type createNodesInput struct {
	nodeItemInput
	Nodes []nodeItemInput `json:"nodes"`
}

func (s *Service) handleCreateNodes(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in createNodesInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}

	items := in.Nodes
	if len(items) == 0 && (strings.TrimSpace(in.NodeName) != "" || strings.TrimSpace(in.RawURL) != "") {
		items = []nodeItemInput{in.nodeItemInput}
	}
	if len(items) == 0 {
		return nil, badRequest("at least one node is required")
	}

	ctx := reqContext(req)
	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, internalError(err)
	}
	defer func() { _ = tx.Rollback() }()

	createdIDs := make([]int64, 0, len(items))
	for _, item := range items {
		uname := req.Session.Username
		if strings.EqualFold(req.Session.Role, "admin") && strings.TrimSpace(item.Username) != "" {
			uname = strings.TrimSpace(item.Username)
		}
		name := strings.TrimSpace(item.NodeName)
		if name == "" {
			return nil, badRequest("node_name is required")
		}
		proto := strings.TrimSpace(item.Protocol)
		if proto == "" {
			proto = "vmess"
		}
		tag := strings.TrimSpace(item.Tag)
		if tag == "" {
			tag = "手动输入"
		}
		enabled := 1
		if item.Enabled != nil && !*item.Enabled {
			enabled = 0
		}
		hidden := 0
		if item.Hidden != nil && *item.Hidden {
			hidden = 1
		}
		parsedCfg := normalizeJSONObject(item.ParsedConfig)
		clashCfg := normalizeJSONObject(item.ClashConfig)
		tagsJSON := normalizeJSONArray(item.Tags)

		res, err := tx.ExecContext(ctx, `
			INSERT INTO nodes (username, raw_url, node_name, protocol, parsed_config, clash_config, enabled, hidden, tag, tags, server_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			uname, item.RawURL, name, proto, parsedCfg, clashCfg, enabled, hidden, tag, tagsJSON, item.ServerID,
		)
		if err != nil {
			return nil, internalError(err)
		}
		id, _ := res.LastInsertId()
		createdIDs = append(createdIDs, id)
	}
	if err := tx.Commit(); err != nil {
		return nil, internalError(err)
	}

	return rpc.Created(map[string]any{
		"ids":     createdIDs,
		"count":   len(createdIDs),
		"success": true,
	}), nil
}

func (s *Service) handleUpdateNode(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "id")
	var in nodeItemInput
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

	setClauses := []string{"updated_at = CURRENT_TIMESTAMP"}
	args := make([]any, 0)
	if strings.TrimSpace(in.NodeName) != "" {
		setClauses = append(setClauses, "node_name = ?")
		args = append(args, strings.TrimSpace(in.NodeName))
	}
	if strings.TrimSpace(in.RawURL) != "" {
		setClauses = append(setClauses, "raw_url = ?")
		args = append(args, in.RawURL)
	}
	if strings.TrimSpace(in.Protocol) != "" {
		setClauses = append(setClauses, "protocol = ?")
		args = append(args, strings.TrimSpace(in.Protocol))
	}
	if len(in.ParsedConfig) > 0 {
		setClauses = append(setClauses, "parsed_config = ?")
		args = append(args, normalizeJSONObject(in.ParsedConfig))
	}
	if len(in.ClashConfig) > 0 {
		setClauses = append(setClauses, "clash_config = ?")
		args = append(args, normalizeJSONObject(in.ClashConfig))
	}
	if in.Enabled != nil {
		setClauses = append(setClauses, "enabled = ?")
		args = append(args, boolToInt(in.Enabled))
	}
	if in.Hidden != nil {
		setClauses = append(setClauses, "hidden = ?")
		args = append(args, boolToInt(in.Hidden))
	}
	if strings.TrimSpace(in.Tag) != "" {
		setClauses = append(setClauses, "tag = ?")
		args = append(args, strings.TrimSpace(in.Tag))
	}
	if len(in.Tags) > 0 {
		setClauses = append(setClauses, "tags = ?")
		args = append(args, normalizeJSONArray(in.Tags))
	}
	args = append(args, nodeID)

	q := `UPDATE nodes SET ` + strings.Join(setClauses, ", ") + ` WHERE id = ?`
	if _, err := s.Store.DB.ExecContext(ctx, q, args...); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"id": nodeID, "success": true}, nil
}

func (s *Service) handleDeleteNode(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "id")
	if nodeID <= 0 {
		var body struct {
			ID     int64 `json:"id"`
			NodeID int64 `json:"node_id"`
		}
		if err := decodeBody(req, &body); err != nil {
			return nil, err
		}
		if body.ID > 0 {
			nodeID = body.ID
		} else {
			nodeID = body.NodeID
		}
	}
	if nodeID <= 0 {
		return nil, badRequest("node id is required")
	}

	ctx := reqContext(req)
	var res sql.Result
	var err error
	if strings.EqualFold(req.Session.Role, "admin") {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM nodes WHERE id = ?`, nodeID)
	} else {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM nodes WHERE id = ? AND username = ?`, nodeID, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, notFound("node not found")
	}
	return map[string]any{"id": nodeID, "deleted": true}, nil
}

func (s *Service) handleBatchHideNodes(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		IDs    []int64 `json:"ids"`
		Hidden bool    `json:"hidden"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if len(in.IDs) == 0 {
		return map[string]any{"updated": 0}, nil
	}
	hiddenVal := 0
	if in.Hidden {
		hiddenVal = 1
	}
	ctx := reqContext(req)
	isAdmin := strings.EqualFold(req.Session.Role, "admin")
	var updated int64
	for _, id := range in.IDs {
		var res sql.Result
		var err error
		if isAdmin {
			res, err = s.Store.DB.ExecContext(ctx, `UPDATE nodes SET hidden = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, hiddenVal, id)
		} else {
			res, err = s.Store.DB.ExecContext(ctx, `UPDATE nodes SET hidden = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND username = ?`, hiddenVal, id, req.Session.Username)
		}
		if err != nil {
			return nil, internalError(err)
		}
		n, _ := res.RowsAffected()
		updated += n
	}
	return map[string]any{"updated": updated, "success": true}, nil
}

func (s *Service) handleBatchDeleteNodes(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		NodeIDs []int64 `json:"node_ids"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if len(in.NodeIDs) == 0 {
		return map[string]any{"deleted": 0}, nil
	}
	ctx := reqContext(req)
	isAdmin := strings.EqualFold(req.Session.Role, "admin")
	var deleted int64
	for _, id := range in.NodeIDs {
		var res sql.Result
		var err error
		if isAdmin {
			res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM nodes WHERE id = ?`, id)
		} else {
			res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM nodes WHERE id = ? AND username = ?`, id, req.Session.Username)
		}
		if err != nil {
			return nil, internalError(err)
		}
		n, _ := res.RowsAffected()
		deleted += n
	}
	return map[string]any{"deleted": deleted, "success": true}, nil
}
