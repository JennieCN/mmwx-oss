package ops

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"strings"

	"mmwx-oss/internal/rpc"
)

// RegisterAgentSystem registers Agent WS system-domain RPC ops:
// speed-testers, miu-all-clients, admin-agent-log-files, node-probe,
// forward-engine-status, forward-chain-entry-realtime, xray-snapshots,
// xray-recovery-status, agent-auto-upgrade-enabled, and agent-log-enabled.
func RegisterAgentSystem(svc *Service, reg *rpc.Registry) {
	if svc == nil || reg == nil {
		return
	}

	// speed-testers (ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "a48f7152321c0b86", svc.handleListSpeedTestersWithNodes)
	reg.Register(rpc.ScopeAdmin, "bbadf6173ac7ebc2", svc.handleListSpeedTesters)
	reg.Register(rpc.ScopeAdmin, "8c6355509ea3c460", svc.handleCreateSpeedTester)
	reg.Register(rpc.ScopeAdmin, "764df4515062b368", svc.handleRenameSpeedTester)
	reg.Register(rpc.ScopeAdmin, "3d2049897edb3f76", svc.handleDeleteSpeedTester)

	// miu-all-clients (ScopeAdmin + ScopeUser)
	reg.Register(rpc.ScopeAdmin, "deca0ba2490f4ebd", svc.handleAdminGetMiuAllClients)
	reg.Register(rpc.ScopeAdmin, "fd70927340c90649", svc.handleAdminSetMiuAllClients)
	reg.Register(rpc.ScopeUser, "95a4d5581a050954", svc.handleUserGetMiuAllClients)
	reg.Register(rpc.ScopeUser, "09c9dbb0eeba2003", svc.handleUserSetMiuAllClients)

	// admin-agent-log-files (ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "f21d6f1fd0fcb7d7", svc.handleAdminListAgentLogFiles)
	reg.Register(rpc.ScopeAdmin, "b40111d952888ce8", svc.handleAdminDeleteAgentLogFiles)

	// node-probe (ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "47999aab04c04bd2", svc.handleGetNodeProbeStatus)
	reg.Register(rpc.ScopeAdmin, "44135851a24bc3cb", svc.handleUpdateNodeProbeConfig)
	reg.Register(rpc.ScopeAdmin, "b58e9c39c047b32f", svc.handleTriggerNodeProbe)

	// forward-engine-status (ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "9312d66e7aa1f7bc", svc.handleGetForwardEngineStatus)
	reg.Register(rpc.ScopeAdmin, "2443196dd85532c5", svc.handleRotateForwardEngineKey)
	reg.Register(rpc.ScopeAdmin, "27dc43af345ef2bc", svc.handleToggleForwardEngineNode)

	// forward-chain-entry-realtime (ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "88660617071986f3", svc.handleGetForwardChainEntryRealtime)
	reg.Register(rpc.ScopeAdmin, "0595f6a436a92d65", svc.handleActionForwardChainEntryRealtime)

	// xray-snapshots (ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "d246e16f67c7ff3f", svc.handleListXraySnapshots)
	reg.Register(rpc.ScopeAdmin, "88403d1d0b4ff104", svc.handleApplyXraySnapshot)

	// xray-recovery-status (ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "f3c360ac1516917f", svc.handleXrayRecoveryApplyMaster)
	reg.Register(rpc.ScopeAdmin, "fcf56c5ee7b76f06", svc.handleXrayRecoveryAcceptAgent)

	// agent-auto-upgrade-enabled (ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "a379784e66926e59", svc.handleGetAgentAutoUpgradeEnabled)
	reg.Register(rpc.ScopeAdmin, "f42d98dfe86035a6", svc.handleSetAgentAutoUpgradeEnabled)

	// agent-log-enabled (ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "21fa70cb45003930", svc.handleGetAgentLogEnabled)
	reg.Register(rpc.ScopeAdmin, "bc5915383a07ed7d", svc.handleSetAgentLogEnabled)
}

func (s *Service) getAgentSetting(req *rpc.Request, key, defVal string) (string, error) {
	val, found, err := s.getSystemSetting(reqContext(req), key)
	if err != nil {
		return "", internalError(err)
	}
	if !found {
		return defVal, nil
	}
	return val, nil
}

func (s *Service) setAgentSetting(req *rpc.Request, key, val string) error {
	if err := s.setSystemSetting(reqContext(req), key, val); err != nil {
		return internalError(err)
	}
	return nil
}

func (s *Service) listSpeedTesterRows(req *rpc.Request) ([]map[string]any, error) {
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT id, name, created_by, COALESCE(last_seen, ''), created_at, caps, version
		FROM speed_testers ORDER BY id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	out := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var name, createdBy, lastSeen, createdAt, caps, version string
		if err := rows.Scan(&id, &name, &createdBy, &lastSeen, &createdAt, &caps, &version); err != nil {
			return nil, internalError(err)
		}
		out = append(out, map[string]any{
			"id":         id,
			"name":       name,
			"created_by": createdBy,
			"last_seen":  lastSeen,
			"created_at": createdAt,
			"caps":       caps,
			"version":    version,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return out, nil
}

func (s *Service) handleListSpeedTestersWithNodes(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	testers, err := s.listSpeedTesterRows(req)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"speed_testers": testers,
		"items":         testers,
		"success":       true,
	}, nil
}

func (s *Service) handleListSpeedTesters(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	testers, err := s.listSpeedTesterRows(req)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"speed_testers": testers,
		"items":         testers,
		"success":       true,
	}, nil
}

func (s *Service) handleCreateSpeedTester(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		Name  string `json:"name"`
		Token string `json:"token"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	tok := strings.TrimSpace(in.Token)
	if name == "" || tok == "" {
		return nil, badRequest("name and token are required")
	}
	sum := sha256.Sum256([]byte(tok))
	tokHash := hex.EncodeToString(sum[:])

	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO speed_testers (name, token_hash, created_by)
		VALUES (?, ?, ?)`,
		name, tokHash, req.Session.Username)
	if err != nil {
		return nil, internalError(err)
	}
	id, _ := res.LastInsertId()
	return rpc.Created(map[string]any{
		"id":      id,
		"name":    name,
		"success": true,
	}), nil
}

func (s *Service) handleRenameSpeedTester(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ID <= 0 || strings.TrimSpace(in.Name) == "" {
		return nil, badRequest("id and name are required")
	}
	res, err := s.Store.DB.ExecContext(reqContext(req),
		`UPDATE speed_testers SET name = ? WHERE id = ?`,
		strings.TrimSpace(in.Name), in.ID)
	if err != nil {
		return nil, internalError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, notFound("speed tester not found")
	}
	return map[string]any{"success": true, "id": in.ID, "name": strings.TrimSpace(in.Name)}, nil
}

func (s *Service) handleDeleteSpeedTester(req *rpc.Request) (any, error) {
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
		return nil, badRequest("id is required")
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `DELETE FROM speed_testers WHERE id = ?`, in.ID)
	if err != nil {
		return nil, internalError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, notFound("speed tester not found")
	}
	return map[string]any{"success": true, "id": in.ID, "deleted": true}, nil
}

func (s *Service) handleAdminGetMiuAllClients(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	val, err := s.getAgentSetting(req, "miu_all_clients_filter", "")
	if err != nil {
		return nil, err
	}
	return map[string]any{"filter": val, "success": true}, nil
}

func (s *Service) handleAdminSetMiuAllClients(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		Filter string `json:"filter"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if err := s.setAgentSetting(req, "miu_all_clients_filter", in.Filter); err != nil {
		return nil, err
	}
	return map[string]any{"filter": in.Filter, "success": true}, nil
}

func (s *Service) handleUserGetMiuAllClients(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	val, err := s.getAgentSetting(req, "miu_all_clients_user:"+req.Session.Username, "false")
	if err != nil {
		return nil, err
	}
	return map[string]any{"enabled": val == "true", "success": true}, nil
}

func (s *Service) handleUserSetMiuAllClients(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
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
	if err := s.setAgentSetting(req, "miu_all_clients_user:"+req.Session.Username, val); err != nil {
		return nil, err
	}
	return map[string]any{"enabled": in.Enabled, "success": true}, nil
}

func (s *Service) handleAdminListAgentLogFiles(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	return map[string]any{
		"server_id": serverID,
		"files":     []any{},
		"success":   true,
	}, nil
}

func (s *Service) handleAdminDeleteAgentLogFiles(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ServerID int64 `json:"server_id"`
		Disabled bool  `json:"disabled"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{
		"server_id": in.ServerID,
		"disabled":  in.Disabled,
		"deleted":   0,
		"success":   true,
	}, nil
}

func (s *Service) handleGetNodeProbeStatus(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT nr.node_id, COALESCE(n.node_name, ''), nr.reachable, nr.consecutive_fail, nr.since, nr.announced_blocked
		FROM node_reachability nr
		LEFT JOIN nodes n ON n.id = nr.node_id
		ORDER BY nr.node_id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var nodeID int64
		var nodeName, since string
		var reachable, consecutiveFail, announcedBlocked int
		if err := rows.Scan(&nodeID, &nodeName, &reachable, &consecutiveFail, &since, &announcedBlocked); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"node_id":           nodeID,
			"node_name":         nodeName,
			"reachable":         reachable != 0,
			"consecutive_fail":  consecutiveFail,
			"since":             since,
			"announced_blocked": announcedBlocked != 0,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	enabledVal, err := s.getAgentSetting(req, "node_probe_enabled", "false")
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"items":   items,
		"enabled": enabledVal == "true",
		"success": true,
	}, nil
}

func (s *Service) handleUpdateNodeProbeConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		Enabled *bool `json:"enabled"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.Enabled != nil {
		val := "false"
		if *in.Enabled {
			val = "true"
		}
		if err := s.setAgentSetting(req, "node_probe_enabled", val); err != nil {
			return nil, err
		}
	}
	return map[string]any{"success": true}, nil
}

func (s *Service) handleTriggerNodeProbe(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	return map[string]any{"success": true, "probed": 0}, nil
}

func (s *Service) handleGetForwardEngineStatus(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	servers, err := s.listRemoteServerRows(req)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"chain_id":   chainID,
		"servers":    servers,
		"client_ip":  "",
		"pp_auth":    map[string]any{},
		"landing_pp": map[string]any{},
		"success":    true,
	}, nil
}

func (s *Service) handleRotateForwardEngineKey(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	return map[string]any{"success": true, "chain_id": chainID, "rotated": true}, nil
}

func (s *Service) handleToggleForwardEngineNode(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	var in struct {
		NodeID  int64 `json:"node_id"`
		Enabled bool  `json:"enabled"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{
		"success":  true,
		"chain_id": chainID,
		"node_id":  in.NodeID,
		"enabled":  in.Enabled,
	}, nil
}

func (s *Service) handleGetForwardChainEntryRealtime(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT server_id, paused_at
		FROM forward_chain_entry_pause
		WHERE chain_id = ? ORDER BY server_id ASC`, chainID)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	paused := make([]map[string]any, 0)
	for rows.Next() {
		var sid, pausedAt int64
		if err := rows.Scan(&sid, &pausedAt); err != nil {
			return nil, internalError(err)
		}
		paused = append(paused, map[string]any{
			"server_id": sid,
			"paused_at": pausedAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"chain_id": chainID,
		"entries":  []any{},
		"paused":   paused,
		"success":  true,
	}, nil
}

func (s *Service) handleActionForwardChainEntryRealtime(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	var in struct {
		Action   string `json:"action"`
		ServerID int64  `json:"server_id"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{
		"success":   true,
		"chain_id":  chainID,
		"server_id": in.ServerID,
		"action":    strings.TrimSpace(in.Action),
	}, nil
}

func (s *Service) handleListXraySnapshots(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	withCfg := strings.EqualFold(extractQueryValue(req, "with_config"), "true") || extractQueryValue(req, "with_config") == "1"

	var rows *sql.Rows
	var err error
	if serverID > 0 {
		rows, err = s.Store.DB.QueryContext(reqContext(req), `
			SELECT id, server_id, config_json, config_hash, source, status, created_at
			FROM server_xray_config_snapshots
			WHERE server_id = ?
			ORDER BY created_at DESC, id DESC`, serverID)
	} else {
		rows, err = s.Store.DB.QueryContext(reqContext(req), `
			SELECT id, server_id, config_json, config_hash, source, status, created_at
			FROM server_xray_config_snapshots
			ORDER BY created_at DESC, id DESC`)
	}
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, sid int64
		var cfgJSON, cfgHash, source, status, createdAt string
		if err := rows.Scan(&id, &sid, &cfgJSON, &cfgHash, &source, &status, &createdAt); err != nil {
			return nil, internalError(err)
		}
		item := map[string]any{
			"id":          id,
			"server_id":   sid,
			"config_hash": cfgHash,
			"source":      source,
			"status":      status,
			"created_at":  createdAt,
		}
		if withCfg {
			item["config_json"] = json.RawMessage(cfgJSON)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"items": items, "success": true}, nil
}

func (s *Service) handleApplyXraySnapshot(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	snapshotID := extractParamInt64(req, 0, "snapshot_id")
	if snapshotID <= 0 {
		return nil, badRequest("snapshot_id is required")
	}
	res, err := s.Store.DB.ExecContext(reqContext(req),
		`UPDATE server_xray_config_snapshots SET status = 'applied' WHERE id = ?`, snapshotID)
	if err != nil {
		return nil, internalError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, notFound("xray snapshot not found")
	}
	return map[string]any{"success": true, "snapshot_id": snapshotID}, nil
}

func (s *Service) handleXrayRecoveryApplyMaster(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	return map[string]any{"success": true, "server_id": serverID, "action": "apply_master"}, nil
}

func (s *Service) handleXrayRecoveryAcceptAgent(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	return map[string]any{"success": true, "server_id": serverID, "action": "accept_agent"}, nil
}

func (s *Service) handleGetAgentAutoUpgradeEnabled(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	val, err := s.getAgentSetting(req, "agent_auto_upgrade_enabled", "false")
	if err != nil {
		return nil, err
	}
	return map[string]any{"enabled": val == "true", "success": true}, nil
}

func (s *Service) handleSetAgentAutoUpgradeEnabled(req *rpc.Request) (any, error) {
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
	if err := s.setAgentSetting(req, "agent_auto_upgrade_enabled", val); err != nil {
		return nil, err
	}
	return map[string]any{"enabled": in.Enabled, "success": true}, nil
}

func (s *Service) handleGetAgentLogEnabled(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	val, err := s.getAgentSetting(req, "agent_log_enabled", "false")
	if err != nil {
		return nil, err
	}
	return map[string]any{"agent_log_enabled": val == "true", "success": true}, nil
}

func (s *Service) handleSetAgentLogEnabled(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		AgentLogEnabled bool `json:"agent_log_enabled"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	val := "false"
	if in.AgentLogEnabled {
		val = "true"
	}
	if err := s.setAgentSetting(req, "agent_log_enabled", val); err != nil {
		return nil, err
	}
	return map[string]any{"agent_log_enabled": in.AgentLogEnabled, "success": true}, nil
}
