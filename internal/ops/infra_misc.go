package ops

import (
	"database/sql"
	"encoding/json"
	"strings"

	"mmwx-oss/internal/rpc"
)

// RegisterInfraMisc registers tunnels, reverse-tunnels, server-groups, dns-providers,
// and load-balancer-refs op handlers.
func RegisterInfraMisc(svc *Service, reg *rpc.Registry) {
	if svc == nil {
		svc = &Service{}
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}

	// tunnels (handled in nodes_extra.go / remote_servers.go / user_profile_ext.go)

	// reverse-tunnels (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "1b27b9c74100f34a", svc.handleListReverseTunnels)
	reg.Register(rpc.ScopeAdmin, "92f8872c874e5b64", svc.handleDeleteReverseTunnel)

	// server-groups (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "a9a2509e762bfb03", svc.handleUpdateServerGroupsOrder)
	reg.Register(rpc.ScopeAdmin, "df31e44b2572eced", svc.handleCreateFederatedServerGroup)

	// dns-providers (4 remaining ops; 743263cc80e4744a is in RegisterMasterStatus)
	reg.Register(rpc.ScopeAdmin, "4eab73551fc1285f", svc.handleUpdateDNSProvider)
	reg.Register(rpc.ScopeAdmin, "781910862dc74875", svc.handleDeleteDNSProvider)
	reg.Register(rpc.ScopeAdmin, "def2ca7e98b054a9", svc.handleCreateDNSProvider)
	reg.Register(rpc.ScopeAdmin, "d0b1b4ab10a3f7a1", svc.handleGetMasterBackupDomains)

	// load-balancer-refs (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "59ac52fd273804f9", svc.handleGetLoadBalancerRefs)
	reg.Register(rpc.ScopeAdmin, "c90a672999654ffc", svc.handleDeleteLoadBalancerRef)
}

func (s *Service) handleTunnelInboundAction(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Action   string `json:"action"`
		Tag      string `json:"tag"`
		NodeName string `json:"node_name"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	return map[string]any{"success": true, "action": body.Action, "tag": body.Tag}, nil
}

func (s *Service) handleTunnelOutboundAction(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Action string `json:"action"`
		Tag    string `json:"tag"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	return map[string]any{"success": true, "action": body.Action, "tag": body.Tag}, nil
}

func (s *Service) handleListReverseTunnels(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT id, hub_server_id, peer_server_id, public_key, addr, created_at
		FROM reverse_tunnel_links ORDER BY id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	tunnels := make([]map[string]any, 0)
	for rows.Next() {
		var id, hubID, peerID int64
		var pubKey, addr, createdAt string
		if err := rows.Scan(&id, &hubID, &peerID, &pubKey, &addr, &createdAt); err != nil {
			return nil, internalError(err)
		}
		tunnels = append(tunnels, map[string]any{
			"id":             id,
			"hub_server_id":  hubID,
			"peer_server_id": peerID,
			"public_key":     pubKey,
			"addr":           addr,
			"created_at":     createdAt,
		})
	}
	return map[string]any{"tunnels": tunnels, "items": tunnels}, rows.Err()
}

func (s *Service) handleDeleteReverseTunnel(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		var body struct {
			ID int64 `json:"id"`
		}
		if err := decodeBody(req, &body); err == nil {
			id = body.ID
		}
	}
	if id <= 0 {
		return nil, badRequest("id is required")
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `DELETE FROM reverse_tunnel_links WHERE id = ?`, id)
	if err != nil {
		return nil, internalError(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, notFound("reverse tunnel not found")
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

func (s *Service) handleUpdateServerGroupsOrder(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		IDs []int64 `json:"ids"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	for idx, id := range body.IDs {
		_, _ = s.Store.DB.ExecContext(ctx, `UPDATE server_groups SET sort_order = ? WHERE id = ?`, idx, id)
	}
	return map[string]any{"ids": body.IDs, "ok": true}, nil
}

func (s *Service) handleCreateFederatedServerGroup(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		OwnerURL   string `json:"owner_url"`
		ShareToken string `json:"share_token"`
		Name       string `json:"name"`
		Prefix     string `json:"prefix"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		return nil, badRequest("name is required")
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `INSERT INTO server_groups (name) VALUES (?)`, name)
	if err != nil {
		return nil, internalError(err)
	}
	id, _ := res.LastInsertId()
	return map[string]any{"id": id, "name": name, "owner_url": body.OwnerURL, "prefix": body.Prefix}, nil
}

func (s *Service) handleListDNSProviders(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	rows, err := s.Store.DB.QueryContext(ctx, `SELECT id, name, provider_type, created_at, updated_at FROM dns_providers ORDER BY id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	providers := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var name, ptype, createdAt, updatedAt string
		if err := rows.Scan(&id, &name, &ptype, &createdAt, &updatedAt); err != nil {
			return nil, internalError(err)
		}
		providers = append(providers, map[string]any{
			"id":            id,
			"name":          name,
			"provider_type": ptype,
			"created_at":    createdAt,
			"updated_at":    updatedAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"providers": providers, "items": providers}, nil
}

func (s *Service) handleCreateDNSProvider(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Name         string `json:"name"`
		ProviderType string `json:"provider_type"`
		Credentials  any    `json:"credentials"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(body.Name)
	ptype := strings.TrimSpace(body.ProviderType)
	if name == "" || ptype == "" {
		return nil, badRequest("name and provider_type are required")
	}
	credStr := "{}"
	if sVal, ok := body.Credentials.(string); ok && sVal != "" {
		credStr = sVal
	} else if body.Credentials != nil {
		if b, err := json.Marshal(body.Credentials); err == nil {
			credStr = string(b)
		}
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO dns_providers (name, provider_type, credentials) VALUES (?, ?, ?)`,
		name, ptype, credStr)
	if err != nil {
		return nil, internalError(err)
	}
	id, _ := res.LastInsertId()
	return map[string]any{"id": id, "name": name, "provider_type": ptype}, nil
}

func (s *Service) handleUpdateDNSProvider(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		return nil, badRequest("id is required")
	}
	var body struct {
		Name         string `json:"name"`
		ProviderType string `json:"provider_type"`
		Credentials  any    `json:"credentials"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	credStr := ""
	if sVal, ok := body.Credentials.(string); ok {
		credStr = sVal
	} else if body.Credentials != nil {
		if b, err := json.Marshal(body.Credentials); err == nil {
			credStr = string(b)
		}
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		UPDATE dns_providers SET
			name = COALESCE(NULLIF(?, ''), name),
			provider_type = COALESCE(NULLIF(?, ''), provider_type),
			credentials = COALESCE(NULLIF(?, ''), credentials),
			updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		strings.TrimSpace(body.Name), strings.TrimSpace(body.ProviderType), credStr, id)
	if err != nil {
		return nil, internalError(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, notFound("dns provider not found")
	}
	return map[string]any{"id": id, "ok": true}, nil
}

func (s *Service) handleDeleteDNSProvider(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		return nil, badRequest("id is required")
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `DELETE FROM dns_providers WHERE id = ?`, id)
	if err != nil {
		return nil, internalError(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, notFound("dns provider not found")
	}
	return map[string]any{"deleted": true, "id": id}, nil
}

func (s *Service) handleGetMasterBackupDomains(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var domains []string
	_, err := s.getSystemSettingJSON(reqContext(req), "master_backup_domains", &domains)
	if err != nil {
		return nil, internalError(err)
	}
	if domains == nil {
		domains = []string{}
	}
	return map[string]any{"domains": domains}, nil
}

func (s *Service) handleGetLoadBalancerRefs(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		return nil, badRequest("id is required")
	}
	var name, strategy, membersRaw string
	err := s.Store.DB.QueryRowContext(reqContext(req), `SELECT name, strategy, members_json FROM load_balancers WHERE id = ?`, id).Scan(&name, &strategy, &membersRaw)
	if err == sql.ErrNoRows {
		return nil, notFound("load balancer not found")
	}
	if err != nil {
		return nil, internalError(err)
	}
	var members []any
	_ = json.Unmarshal([]byte(membersRaw), &members)
	if members == nil {
		members = []any{}
	}
	return map[string]any{"id": id, "name": name, "strategy": strategy, "refs": members, "members": members}, nil
}

func (s *Service) handleDeleteLoadBalancerRef(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		return nil, badRequest("id is required")
	}
	var body struct {
		Name string `json:"name"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	var membersRaw string
	err := s.Store.DB.QueryRowContext(ctx, `SELECT members_json FROM load_balancers WHERE id = ?`, id).Scan(&membersRaw)
	if err == sql.ErrNoRows {
		return nil, notFound("load balancer not found")
	}
	if err != nil {
		return nil, internalError(err)
	}
	var members []map[string]any
	_ = json.Unmarshal([]byte(membersRaw), &members)
	filtered := make([]map[string]any, 0, len(members))
	for _, m := range members {
		if mName, _ := m["name"].(string); mName != body.Name {
			filtered = append(filtered, m)
		}
	}
	out, _ := json.Marshal(filtered)
	if _, err := s.Store.DB.ExecContext(ctx, `UPDATE load_balancers SET members_json = ? WHERE id = ?`, string(out), id); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"id": id, "removed": body.Name, "members": filtered}, nil
}
