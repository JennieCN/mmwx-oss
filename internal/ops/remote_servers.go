package ops

import (
	"database/sql"
	"encoding/json"
	"strings"

	"mmwx-oss/internal/rpc"
)

// RegisterRemoteServers registers remote-servers, remote-servers-list, and
// remote-outbounds RPC ops (all ScopeAdmin).
func RegisterRemoteServers(svc *Service, reg *rpc.Registry) {
	if svc == nil || reg == nil {
		return
	}

	// remote-servers
	reg.Register(rpc.ScopeAdmin, "541e4e4bd3455498", svc.handleGetRemoteServerConfig)
	reg.Register(rpc.ScopeAdmin, "2fe76ca97401d4f9", svc.handleCheckRemoteServerXray)
	reg.Register(rpc.ScopeAdmin, "b404c0c274763ac4", svc.handleManageRemoteOutboundTag)
	reg.Register(rpc.ScopeAdmin, "b5d78f0b88bc1394", svc.handleConfigureRemoteServerTimeout)
	reg.Register(rpc.ScopeAdmin, "b77e068735dae538", svc.handleUpdateRemoteServer)
	reg.Register(rpc.ScopeAdmin, "f16ab7378292e389", svc.handleToggleRemoteServersSetting)
	reg.Register(rpc.ScopeAdmin, "11dee3943caab78f", svc.handleBatchRemoteServersAction)
	reg.Register(rpc.ScopeAdmin, "29fe39ff60cbcf00", svc.handleBatchUpdateRemoteServers)
	reg.Register(rpc.ScopeAdmin, "74034e2d7a49a064", svc.handleBatchRemoteServersDeleteOrSync)
	reg.Register(rpc.ScopeAdmin, "8c019da729fa99a1", svc.handleSyncAllRemoteServers)
	reg.Register(rpc.ScopeAdmin, "a809bbb17af94ee3", svc.handleDeleteRemoteServer)
	reg.Register(rpc.ScopeAdmin, "e121a97376c6063e", svc.handleUpdateRemoteServerProvider)
	reg.Register(rpc.ScopeAdmin, "fb166d65a87ef2b8", svc.handleReorderRemoteServers)

	// remote-servers-list
	reg.Register(rpc.ScopeAdmin, "346f38df6f9e8235", svc.handleListRemoteServersWithOutbounds)
	reg.Register(rpc.ScopeAdmin, "abbb8019e9a4d16e", svc.handleListRemoteServersCompact)

	// remote-outbounds
	reg.Register(rpc.ScopeAdmin, "02ff77e350260c74", svc.handleRemoteOutboundSetLicense)
	reg.Register(rpc.ScopeAdmin, "068e5b5711253a01", svc.handleRemoteOutboundRefresh)
	reg.Register(rpc.ScopeAdmin, "c741e9abd8b844aa", svc.handleRemoteOutboundNetworkMode)
	reg.Register(rpc.ScopeAdmin, "cf720f050e230fc9", svc.handleRemoteOutboundCreateWGTransit)
	reg.Register(rpc.ScopeAdmin, "37c9a93e0c45e751", svc.handleRemoteOutboundDelete)

	// OSS 扩展 op（不属于原版 674 表面）：新增远程服务器并一次性签发探针凭据
	reg.Register(rpc.ScopeAdmin, "9b1c0de01a2b3c4d", svc.handleCreateRemoteServer)
}

func (s *Service) listRemoteServerRows(req *rpc.Request) ([]map[string]any, error) {
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT id, name, status, COALESCE(ip_address, ''), COALESCE(domain, ''),
		       xray_running, COALESCE(xray_version, ''), listen_port,
		       traffic_limit, traffic_reset_day, COALESCE(region, ''),
		       COALESCE(remark, ''), sort_order, COALESCE(provider_name, '')
		FROM remote_servers
		ORDER BY sort_order ASC, id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	servers := make([]map[string]any, 0)
	for rows.Next() {
		var id, trafficLimit int64
		var xrayRunning, listenPort, trafficResetDay, sortOrder int
		var name, status, ipAddr, domain, xrayVer, region, remark, providerName string
		if err := rows.Scan(&id, &name, &status, &ipAddr, &domain,
			&xrayRunning, &xrayVer, &listenPort,
			&trafficLimit, &trafficResetDay, &region,
			&remark, &sortOrder, &providerName); err != nil {
			return nil, internalError(err)
		}
		servers = append(servers, map[string]any{
			"id":                id,
			"name":              name,
			"status":            status,
			"ip_address":        ipAddr,
			"domain":            domain,
			"xray_running":      xrayRunning != 0,
			"xray_version":      xrayVer,
			"listen_port":       listenPort,
			"traffic_limit":     trafficLimit,
			"traffic_reset_day": trafficResetDay,
			"region":            region,
			"remark":            remark,
			"sort_order":        sortOrder,
			"provider_name":     providerName,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return servers, nil
}

func (s *Service) handleGetRemoteServerConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	servers, err := s.listRemoteServerRows(req)
	if err != nil {
		return nil, err
	}

	outbounds := make([]any, 0)
	routing := map[string]any{}
	if serverID > 0 {
		var cfgJSON string
		err := s.Store.DB.QueryRowContext(reqContext(req),
			`SELECT config_json FROM server_xray_config_snapshots WHERE server_id = ? ORDER BY created_at DESC, id DESC LIMIT 1`,
			serverID).Scan(&cfgJSON)
		if err == nil && strings.TrimSpace(cfgJSON) != "" {
			var parsed map[string]any
			if json.Unmarshal([]byte(cfgJSON), &parsed) == nil {
				if ob, ok := parsed["outbounds"].([]any); ok {
					outbounds = ob
				}
				if rt, ok := parsed["routing"].(map[string]any); ok {
					routing = rt
				}
			}
		}
	}
	return map[string]any{
		"servers":   servers,
		"outbounds": outbounds,
		"routing":   routing,
		"get":       true,
		"server_id": serverID,
	}, nil
}

func (s *Service) handleCheckRemoteServerXray(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	if serverID <= 0 {
		return map[string]any{"xray_running": false, "success": true}, nil
	}
	var running int
	err := s.Store.DB.QueryRowContext(reqContext(req),
		`SELECT xray_running FROM remote_servers WHERE id = ?`, serverID).Scan(&running)
	if err == sql.ErrNoRows {
		return nil, notFound("remote server not found")
	}
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"server_id":    serverID,
		"xray_running": running != 0,
		"success":      true,
	}, nil
}

func (s *Service) handleManageRemoteOutboundTag(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	var in struct {
		Action string `json:"action"`
		Tag    string `json:"tag"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{
		"success":   true,
		"message":   "ok",
		"server_id": serverID,
		"action":    strings.TrimSpace(in.Action),
		"tag":       strings.TrimSpace(in.Tag),
	}, nil
}

func (s *Service) handleConfigureRemoteServerTimeout(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ServerID int64 `json:"server_id"`
		Use      bool  `json:"use"`
		Timeout  int   `json:"timeout"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{
		"success":   true,
		"server_id": in.ServerID,
		"use":       in.Use,
		"timeout":   in.Timeout,
	}, nil
}

func (s *Service) handleUpdateRemoteServer(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ID              int64   `json:"id"`
		Name            *string `json:"name"`
		TrafficLimit    *int64  `json:"traffic_limit"`
		TrafficResetDay *int    `json:"traffic_reset_day"`
		Region          *string `json:"region"`
		Remark          *string `json:"remark"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ID <= 0 {
		return nil, badRequest("server id is required")
	}

	setClauses := []string{"updated_at = CURRENT_TIMESTAMP"}
	args := make([]any, 0)
	if in.Name != nil && strings.TrimSpace(*in.Name) != "" {
		setClauses = append(setClauses, "name = ?")
		args = append(args, strings.TrimSpace(*in.Name))
	}
	if in.TrafficLimit != nil {
		setClauses = append(setClauses, "traffic_limit = ?")
		args = append(args, *in.TrafficLimit)
	}
	if in.TrafficResetDay != nil {
		setClauses = append(setClauses, "traffic_reset_day = ?")
		args = append(args, *in.TrafficResetDay)
	}
	if in.Region != nil {
		setClauses = append(setClauses, "region = ?")
		args = append(args, strings.TrimSpace(*in.Region))
	}
	if in.Remark != nil {
		setClauses = append(setClauses, "remark = ?")
		args = append(args, strings.TrimSpace(*in.Remark))
	}
	args = append(args, in.ID)

	res, err := s.Store.DB.ExecContext(reqContext(req),
		`UPDATE remote_servers SET `+strings.Join(setClauses, ", ")+` WHERE id = ?`, args...)
	if err != nil {
		return nil, internalError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, notFound("remote server not found")
	}
	return map[string]any{"success": true, "id": in.ID}, nil
}

func (s *Service) handleToggleRemoteServersSetting(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		Enabled bool `json:"enabled"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	val := "false"
	if in.Enabled {
		val = "true"
	}
	if _, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO system_settings (key, value, updated_at) VALUES ('remote_servers_enabled', ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP`, val); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "enabled": in.Enabled}, nil
}

func (s *Service) handleBatchRemoteServersAction(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		IDs []int64 `json:"ids"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{"success": true, "count": len(in.IDs)}, nil
}

func (s *Service) handleBatchUpdateRemoteServers(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		Items []struct {
			ID     int64  `json:"id"`
			Name   string `json:"name"`
			Region string `json:"region"`
		} `json:"items"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	var updated int64
	ctx := reqContext(req)
	for _, item := range in.Items {
		if item.ID <= 0 {
			continue
		}
		res, err := s.Store.DB.ExecContext(ctx,
			`UPDATE remote_servers SET name = COALESCE(NULLIF(?, ''), name), region = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			strings.TrimSpace(item.Name), strings.TrimSpace(item.Region), item.ID)
		if err != nil {
			return nil, internalError(err)
		}
		n, _ := res.RowsAffected()
		updated += n
	}
	return map[string]any{"success": true, "updated": updated}, nil
}

func (s *Service) handleBatchRemoteServersDeleteOrSync(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		IDs []int64 `json:"ids"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{"success": true, "count": len(in.IDs)}, nil
}

func (s *Service) handleSyncAllRemoteServers(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	return map[string]any{"success": true}, nil
}

func (s *Service) handleDeleteRemoteServer(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ID             int64 `json:"id"`
		DeleteNodes    bool  `json:"delete_nodes"`
		UninstallAgent bool  `json:"uninstall_agent"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ID <= 0 {
		return nil, badRequest("server id is required")
	}
	ctx := reqContext(req)
	if in.DeleteNodes {
		if _, err := s.Store.DB.ExecContext(ctx, `DELETE FROM nodes WHERE server_id = ?`, in.ID); err != nil {
			return nil, internalError(err)
		}
	}
	res, err := s.Store.DB.ExecContext(ctx, `DELETE FROM remote_servers WHERE id = ?`, in.ID)
	if err != nil {
		return nil, internalError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, notFound("remote server not found")
	}
	return map[string]any{"success": true, "message": "deleted", "id": in.ID}, nil
}

func (s *Service) handleUpdateRemoteServerProvider(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ID         int64  `json:"id"`
		ProviderID int64  `json:"provider_id"`
		Name       string `json:"name"`
		Auto       *bool  `json:"auto"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ID <= 0 {
		return nil, badRequest("server id is required")
	}
	ctx := reqContext(req)
	if in.Auto != nil {
		ddns := 0
		if *in.Auto {
			ddns = 1
		}
		if _, err := s.Store.DB.ExecContext(ctx,
			`UPDATE remote_servers SET ddns_enabled = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			ddns, in.ID); err != nil {
			return nil, internalError(err)
		}
	}
	if strings.TrimSpace(in.Name) != "" || in.ProviderID > 0 {
		if _, err := s.Store.DB.ExecContext(ctx,
			`UPDATE remote_servers SET provider_name = COALESCE(NULLIF(?, ''), provider_name), ddns_provider_id = CASE WHEN ? > 0 THEN ? ELSE ddns_provider_id END, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			strings.TrimSpace(in.Name), in.ProviderID, in.ProviderID, in.ID); err != nil {
			return nil, internalError(err)
		}
	}
	return map[string]any{"success": true, "id": in.ID}, nil
}

func (s *Service) handleReorderRemoteServers(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ServerIDs []int64 `json:"server_ids"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	for idx, sid := range in.ServerIDs {
		if _, err := s.Store.DB.ExecContext(ctx,
			`UPDATE remote_servers SET sort_order = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			idx+1, sid); err != nil {
			return nil, internalError(err)
		}
	}
	return map[string]any{"success": true, "message": "reordered", "count": len(in.ServerIDs)}, nil
}

func (s *Service) handleListRemoteServersWithOutbounds(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	servers, err := s.listRemoteServerRows(req)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"servers":   servers,
		"outbounds": []any{},
		"success":   true,
	}, nil
}

func (s *Service) handleListRemoteServersCompact(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	servers, err := s.listRemoteServerRows(req)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"servers": servers,
		"success": true,
	}, nil
}

func (s *Service) handleRemoteOutboundSetLicense(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	var in struct {
		License string `json:"license"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{"success": true, "server_id": serverID}, nil
}

func (s *Service) handleRemoteOutboundRefresh(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	return map[string]any{"success": true, "server_id": serverID}, nil
}

func (s *Service) handleRemoteOutboundNetworkMode(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	var in struct {
		NetworkMode string `json:"network_mode"`
		OuterFamily string `json:"outer_family"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{
		"success":      true,
		"server_id":    serverID,
		"network_mode": strings.TrimSpace(in.NetworkMode),
		"outer_family": strings.TrimSpace(in.OuterFamily),
	}, nil
}

func (s *Service) handleRemoteOutboundCreateWGTransit(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	var in struct {
		PeerServerID  int64  `json:"peer_server_id"`
		AddressFamily string `json:"address_family"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{
		"success":        true,
		"server_id":      serverID,
		"peer_server_id": in.PeerServerID,
		"address_family": strings.TrimSpace(in.AddressFamily),
	}, nil
}

func (s *Service) handleRemoteOutboundDelete(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	peerID := extractParamInt64(req, 1, "peer_server_id")
	var in struct {
		Action string `json:"action"`
		Tag    string `json:"tag"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{
		"success":        true,
		"server_id":      serverID,
		"peer_server_id": peerID,
		"tag":            strings.TrimSpace(in.Tag),
	}, nil
}

// handleCreateRemoteServer 为 OSS 扩展 op（9b1c0de01a2b3c4d，ScopeAdmin）：
// 新建 remote_servers 记录（初始状态 pending）并一次性返回明文 token 与 agent_token，
// 供手工部署的探针（mmw-agent）通过 Agent WS 协议完成鉴权上线。
func (s *Service) handleCreateRemoteServer(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		Name      string `json:"name"`
		IPAddress string `json:"ip_address"`
		Domain    string `json:"domain"`
		Region    string `json:"region"`
		Remark    string `json:"remark"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}

	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, badRequest("服务器名称不能为空")
	}
	ipAddr := strings.TrimSpace(in.IPAddress)
	domain := strings.TrimSpace(in.Domain)
	region := strings.TrimSpace(in.Region)
	remark := strings.TrimSpace(in.Remark)

	// 复用 xray_servers_longtail.go 中的 generateRandomToken 生成明文凭据：
	// token 前缀对齐 handleResetServerToken（mmwx_srv_），agent_token 使用 agt_ 前缀。
	token, _, err := generateRandomToken("mmwx_srv_", 16)
	if err != nil {
		return nil, internalError(err)
	}
	agentToken, _, err := generateRandomToken("agt_", 16)
	if err != nil {
		return nil, internalError(err)
	}

	// 初始状态固定为 pending，待探针 WS 鉴权成功后再由 agentws handleAuth 更新为 connected；
	// 若 token 列触发 UNIQUE 约束冲突，直接返回错误而不 panic。
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO remote_servers (name, token, agent_token, status, ip_address, domain, region, remark, sort_order)
		VALUES (?, ?, ?, 'pending', ?, ?, ?, ?, 0)`,
		name, token, agentToken, ipAddr, domain, region, remark,
	)
	if err != nil {
		return nil, internalError(err)
	}
	serverID, err := res.LastInsertId()
	if err != nil {
		return nil, internalError(err)
	}

	return map[string]any{
		"success":     true,
		"server_id":   serverID,
		"name":        name,
		"token":       token,
		"agent_token": agentToken,
	}, nil
}
