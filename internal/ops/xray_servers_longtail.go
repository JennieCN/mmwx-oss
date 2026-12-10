package ops

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"mmwx-oss/internal/rpc"
)

// RegisterXrayServersLongtail registers xray-servers.index, xray-balancer,
// balancer-manager-dialog and xray-config-generator longtail ops (54 ScopeAdmin ops).
func RegisterXrayServersLongtail(svc *Service, reg *rpc.Registry) {
	if svc == nil {
		svc = &Service{}
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}

	// xray-config-generator (1 op)
	reg.Register(rpc.ScopeAdmin, "1b1746e8619cf2c7", svc.handleGenerateXrayKeypair)

	// xray-balancer (8 ops)
	reg.Register(rpc.ScopeAdmin, "09ca9da17952dbc1", svc.handleScanLoadBalancers)
	reg.Register(rpc.ScopeAdmin, "2944a338abdb0611", svc.handleListLoadBalancers)
	reg.Register(rpc.ScopeAdmin, "281a27e3ee30efc0", svc.handleCreateOrDeployLoadBalancer)
	reg.Register(rpc.ScopeAdmin, "64db883910e1cbfd", svc.handleUpdateLoadBalancer)
	reg.Register(rpc.ScopeAdmin, "102f6ac839bef51a", svc.handleDeleteLoadBalancer)
	reg.Register(rpc.ScopeAdmin, "759b9a5c5786a8a8", svc.handleDeployLoadBalancerToServer)
	reg.Register(rpc.ScopeAdmin, "ba2fcfb8829596a8", svc.handleUndeployLoadBalancerFromServer)
	reg.Register(rpc.ScopeAdmin, "0b45119b7880910f", svc.handleBatchLoadBalancerAction)

	// balancer-manager-dialog (5 ops)
	reg.Register(rpc.ScopeAdmin, "258c33e9527e20b1", svc.handleListRoutingRulePresets)
	reg.Register(rpc.ScopeAdmin, "21494838841fd443", svc.handleCreateRoutingRulePreset)
	reg.Register(rpc.ScopeAdmin, "8f885bf85ffea8eb", svc.handleDeleteRoutingRulePreset)
	reg.Register(rpc.ScopeAdmin, "53f298821189239d", svc.handleManageServerRoutingRules)
	reg.Register(rpc.ScopeAdmin, "bb4ff302a61e0250", svc.handleGetXrayConfigObservatory)

	// xray-servers.index: list, topology, logos, NICs (6 ops)
	reg.Register(rpc.ScopeAdmin, "83fee8305aac12a4", svc.handleListXrayServersOverview)
	reg.Register(rpc.ScopeAdmin, "aed7912d86823211", svc.handleGetServerTopology)
	reg.Register(rpc.ScopeAdmin, "791c2edefef6d997", svc.handleListProviderLogos)
	reg.Register(rpc.ScopeAdmin, "c7791c5cf3228944", svc.handleUploadProviderLogo)
	reg.Register(rpc.ScopeAdmin, "ebdb47e2f06a4ab5", svc.handleListRemoteServerNICs)
	reg.Register(rpc.ScopeAdmin, "f66b56a53481b1d1", svc.handleListServerNICs)

	// xray-servers.index: server groups (3 ops)
	reg.Register(rpc.ScopeAdmin, "71ae191c7b61ecc5", svc.handleDeleteOrSyncServerGroups)
	reg.Register(rpc.ScopeAdmin, "dbc0d783f06f9c1c", svc.handleUpsertServerGroup)
	reg.Register(rpc.ScopeAdmin, "f27df54bbf0fa582", svc.handleDeleteServerGroupByID)

	// xray-servers.index: server shares & federation (8 ops)
	reg.Register(rpc.ScopeAdmin, "bf8a33a5a17985a7", svc.handleListServerShares)
	reg.Register(rpc.ScopeAdmin, "61716b74943e27af", svc.handleCreateServerShare)
	reg.Register(rpc.ScopeAdmin, "16daca521b7f193f", svc.handleUpdateServerShare)
	reg.Register(rpc.ScopeAdmin, "54a4ef99a0b072a9", svc.handleResetServerShareToken)
	reg.Register(rpc.ScopeAdmin, "655b10ea368b8b00", svc.handleResetServerToken)
	reg.Register(rpc.ScopeAdmin, "1815c64409ce6003", svc.handleGetServerShareViolations)
	reg.Register(rpc.ScopeAdmin, "0692acf1fc24bf7c", svc.handlePreviewFederatedServerShare)
	reg.Register(rpc.ScopeAdmin, "1dc0df35fa05a429", svc.handleImportFederatedServer)

	// xray-servers.index: xray config, routing, objects, steal mode, sites (14 ops)
	reg.Register(rpc.ScopeAdmin, "05c8ee0937fb711e", svc.handleRemoveServerObjects)
	reg.Register(rpc.ScopeAdmin, "106428e7331e01c5", svc.handleUpdateServerXrayDNS)
	reg.Register(rpc.ScopeAdmin, "60941c7071f2390d", svc.handleGetServerXrayConfig)
	reg.Register(rpc.ScopeAdmin, "5717728f4b27cec4", svc.handleTestServerXrayConfig)
	reg.Register(rpc.ScopeAdmin, "722bb2ac2e60bc4c", svc.handleSaveServerXrayConfig)
	reg.Register(rpc.ScopeAdmin, "50209b1e30f5c6fe", svc.handleUpdateServerStealMode)
	reg.Register(rpc.ScopeAdmin, "e61aeb56acc84bd1", svc.handleAddServerSite)
	reg.Register(rpc.ScopeAdmin, "70c2844d726a0cbf", svc.handleApplyServerSite)
	reg.Register(rpc.ScopeAdmin, "56ada07c8388fb23", svc.handleDeleteServerSite)
	reg.Register(rpc.ScopeAdmin, "66eab29fa2351d1c", svc.handleManageServerCustomRules)
	reg.Register(rpc.ScopeAdmin, "8fc4d71614dc93f7", svc.handleUpdateServerOutboundItems)
	reg.Register(rpc.ScopeAdmin, "7255b4387574accb", svc.handleRestoreServerConfig)
	reg.Register(rpc.ScopeAdmin, "b5d32d94cfca734b", svc.handleRepairServerNginxConfig)
	reg.Register(rpc.ScopeAdmin, "b9f4eeab75c4b31b", svc.handleSyncServerXrayAction)

	// xray-servers.index: status, guard, wg transit, plan conversion, misc (9 ops)
	reg.Register(rpc.ScopeAdmin, "5b62d6d8a9917a0a", svc.handleGetXrayServersSettings)
	reg.Register(rpc.ScopeAdmin, "77b5a7f1ab810bf8", svc.handleTriggerServerAction)
	reg.Register(rpc.ScopeAdmin, "8833a752cc72e11b", svc.handleGetConvertToMonitorOnlyPlan)
	reg.Register(rpc.ScopeAdmin, "920c86af23f6e9e9", svc.handleGetServerPairToken)
	reg.Register(rpc.ScopeAdmin, "9f2eaa813ccb65ba", svc.handleGetServerUnlocksAndGuard)
	reg.Register(rpc.ScopeAdmin, "ace85382eb7aaec0", svc.handleGetServerDetailSnapshots)
	reg.Register(rpc.ScopeAdmin, "bcdc9314ee8bea40", svc.handleGetServerReturnRoutesAndSamples)
	reg.Register(rpc.ScopeAdmin, "ae6289d0fbcc0dc3", svc.handleToggleServerMonitorOnly)
	reg.Register(rpc.ScopeAdmin, "d4f0de52e38cbb70", svc.handleGetWGTransitStatus)
}

// --- Shared helpers for xray_servers_longtail ---

func decodeLongtailBody(req *rpc.Request, dst any) error {
	if req == nil || len(req.Params) == 0 {
		return nil
	}
	trimmed := strings.TrimSpace(string(req.Params))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	if strings.HasPrefix(trimmed, "[") {
		var arr []json.RawMessage
		if err := json.Unmarshal(req.Params, &arr); err == nil {
			for _, elem := range arr {
				et := strings.TrimSpace(string(elem))
				if strings.HasPrefix(et, "{") {
					if err := json.Unmarshal(elem, dst); err != nil {
						return badRequest("invalid request body: " + err.Error())
					}
					return nil
				}
			}
			return nil
		}
	}
	return decodeBody(req, dst)
}

func extractServerID(req *rpc.Request, bodyID int64) int64 {
	if bodyID > 0 {
		return bodyID
	}
	if id := extractParamInt64(req, 0, "server_id"); id > 0 {
		return id
	}
	if id := extractParamInt64(req, 0, "serverId"); id > 0 {
		return id
	}
	return extractParamInt64(req, 0, "id")
}

func generateX25519Keypair() (privB64, pubB64 string, err error) {
	priv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	privB64 = base64.RawURLEncoding.EncodeToString(priv.Bytes())
	pubB64 = base64.RawURLEncoding.EncodeToString(priv.PublicKey().Bytes())
	return privB64, pubB64, nil
}

func generateRandomToken(prefix string, nBytes int) (raw, hashHex string, err error) {
	buf := make([]byte, nBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	raw = prefix + hex.EncodeToString(buf)
	sum := sha256.Sum256([]byte(raw))
	hashHex = hex.EncodeToString(sum[:])
	return raw, hashHex, nil
}

func jsonMarshalString(v any, fallback string) string {
	if v == nil {
		return fallback
	}
	if s, ok := v.(string); ok {
		if strings.TrimSpace(s) == "" {
			return fallback
		}
		return s
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fallback
	}
	return string(b)
}

func parseJSONAny(raw string, fallback any) any {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback
	}
	var out any
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return fallback
	}
	return out
}

// --- Group A: xray-config-generator ---

func (s *Service) handleGenerateXrayKeypair(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	priv, pub, err := generateX25519Keypair()
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"privateKey":  priv,
		"publicKey":   pub,
		"private_key": priv,
		"public_key":  pub,
		"success":     true,
	}, nil
}

// --- Group B: xray-balancer ---

func (s *Service) queryLoadBalancers(ctx context.Context) ([]map[string]any, error) {
	rows, err := s.Store.DB.QueryContext(ctx, `
		SELECT id, name, strategy, members_json, fallback_json, probe_url,
		       probe_interval, ping_config_json, home_server_id, created_at, updated_at
		FROM load_balancers ORDER BY id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, homeServerID, createdAt, updatedAt int64
		var name, strategy, membersRaw, fallbackRaw, probeURL, probeInterval, pingRaw string
		if err := rows.Scan(&id, &name, &strategy, &membersRaw, &fallbackRaw, &probeURL,
			&probeInterval, &pingRaw, &homeServerID, &createdAt, &updatedAt); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"id":             id,
			"name":           name,
			"strategy":       strategy,
			"members":        parseJSONAny(membersRaw, []any{}),
			"fallback":       parseJSONAny(fallbackRaw, map[string]any{}),
			"probe_url":      probeURL,
			"probe_interval": probeInterval,
			"ping_config":    parseJSONAny(pingRaw, map[string]any{}),
			"home_server_id": homeServerID,
			"created_at":     createdAt,
			"updated_at":     updatedAt,
		})
	}
	return items, rows.Err()
}

func (s *Service) queryLoadBalancerDeployments(ctx context.Context) ([]map[string]any, error) {
	rows, err := s.Store.DB.QueryContext(ctx, `
		SELECT id, balancer_id, server_id, tag, status, error, synced_at
		FROM load_balancer_deployments ORDER BY id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, balancerID, serverID, syncedAt int64
		var tag, status, errMsg string
		if err := rows.Scan(&id, &balancerID, &serverID, &tag, &status, &errMsg, &syncedAt); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"id":          id,
			"balancer_id": balancerID,
			"server_id":   serverID,
			"tag":         tag,
			"status":      status,
			"error":       errMsg,
			"synced_at":   syncedAt,
		})
	}
	return items, rows.Err()
}

func (s *Service) handleScanLoadBalancers(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	lbs, err := s.queryLoadBalancers(ctx)
	if err != nil {
		return nil, err
	}
	deps, err := s.queryLoadBalancerDeployments(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"load_balancers": lbs,
		"deployments":    deps,
		"scan":           deps,
		"success":        true,
	}, nil
}

func (s *Service) handleListLoadBalancers(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	lbs, err := s.queryLoadBalancers(ctx)
	if err != nil {
		return nil, err
	}
	deps, err := s.queryLoadBalancerDeployments(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"load_balancers": lbs,
		"deployments":    deps,
		"success":        true,
	}, nil
}

func (s *Service) handleCreateOrDeployLoadBalancer(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Name          string `json:"name"`
		Strategy      string `json:"strategy"`
		Members       any    `json:"members"`
		Fallback      any    `json:"fallback"`
		ProbeURL      string `json:"probe_url"`
		ProbeInterval string `json:"probe_interval"`
		PingConfig    any    `json:"ping_config"`
		HomeServerID  int64  `json:"home_server_id"`
		Deployed      any    `json:"deployed"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	now := time.Now().Unix()

	if strings.TrimSpace(body.Name) != "" {
		strategy := strings.TrimSpace(body.Strategy)
		if strategy == "" {
			strategy = "random"
		}
		res, err := s.Store.DB.ExecContext(ctx, `
			INSERT INTO load_balancers (
				name, strategy, members_json, fallback_json, probe_url,
				probe_interval, ping_config_json, home_server_id, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			strings.TrimSpace(body.Name),
			strategy,
			jsonMarshalString(body.Members, "[]"),
			jsonMarshalString(body.Fallback, ""),
			strings.TrimSpace(body.ProbeURL),
			strings.TrimSpace(body.ProbeInterval),
			jsonMarshalString(body.PingConfig, ""),
			body.HomeServerID,
			now, now,
		)
		if err != nil {
			return nil, internalError(err)
		}
		id, _ := res.LastInsertId()
		return map[string]any{
			"id":      id,
			"name":    strings.TrimSpace(body.Name),
			"success": true,
		}, nil
	}

	if err := s.setSystemSettingJSON(ctx, "xray_balancer_deployed", map[string]any{
		"deployed":   body.Deployed,
		"updated_at": now,
	}); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"deployed": body.Deployed,
		"success":  true,
	}, nil
}

func (s *Service) handleUpdateLoadBalancer(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ID            int64  `json:"id"`
		Name          string `json:"name"`
		Strategy      string `json:"strategy"`
		Members       any    `json:"members"`
		Fallback      any    `json:"fallback"`
		ProbeURL      string `json:"probe_url"`
		ProbeInterval string `json:"probe_interval"`
		PingConfig    any    `json:"ping_config"`
		HomeServerID  int64  `json:"home_server_id"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	id := extractServerID(req, body.ID)
	if id <= 0 {
		return nil, badRequest("load balancer id is required")
	}
	ctx := reqContext(req)
	var curName, curStrategy, curMembers, curFallback, curProbeURL, curProbeInterval, curPing string
	var curHomeID int64
	err := s.Store.DB.QueryRowContext(ctx, `
		SELECT name, strategy, members_json, fallback_json, probe_url, probe_interval, ping_config_json, home_server_id
		FROM load_balancers WHERE id = ?`, id).
		Scan(&curName, &curStrategy, &curMembers, &curFallback, &curProbeURL, &curProbeInterval, &curPing, &curHomeID)
	if err == sql.ErrNoRows {
		return nil, notFound("load balancer not found")
	}
	if err != nil {
		return nil, internalError(err)
	}

	if strings.TrimSpace(body.Name) != "" {
		curName = strings.TrimSpace(body.Name)
	}
	if strings.TrimSpace(body.Strategy) != "" {
		curStrategy = strings.TrimSpace(body.Strategy)
	}
	if body.Members != nil {
		curMembers = jsonMarshalString(body.Members, curMembers)
	}
	if body.Fallback != nil {
		curFallback = jsonMarshalString(body.Fallback, curFallback)
	}
	if body.ProbeURL != "" {
		curProbeURL = body.ProbeURL
	}
	if body.ProbeInterval != "" {
		curProbeInterval = body.ProbeInterval
	}
	if body.PingConfig != nil {
		curPing = jsonMarshalString(body.PingConfig, curPing)
	}
	if body.HomeServerID > 0 {
		curHomeID = body.HomeServerID
	}

	if _, err := s.Store.DB.ExecContext(ctx, `
		UPDATE load_balancers
		SET name = ?, strategy = ?, members_json = ?, fallback_json = ?,
		    probe_url = ?, probe_interval = ?, ping_config_json = ?,
		    home_server_id = ?, updated_at = ?
		WHERE id = ?`,
		curName, curStrategy, curMembers, curFallback, curProbeURL, curProbeInterval, curPing, curHomeID, time.Now().Unix(), id); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"id": id, "name": curName, "success": true}, nil
}

func (s *Service) handleDeleteLoadBalancer(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ID int64 `json:"id"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	id := extractServerID(req, body.ID)
	if id <= 0 {
		return nil, badRequest("load balancer id is required")
	}
	ctx := reqContext(req)
	_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM load_balancer_deployments WHERE balancer_id = ?`, id)
	res, err := s.Store.DB.ExecContext(ctx, `DELETE FROM load_balancers WHERE id = ?`, id)
	if err != nil {
		return nil, internalError(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, notFound("load balancer not found")
	}
	return map[string]any{"id": id, "deleted": true, "success": true}, nil
}

func (s *Service) handleDeployLoadBalancerToServer(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ID       int64  `json:"id"`
		ServerID int64  `json:"server_id"`
		Tag      string `json:"tag"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	balancerID := extractServerID(req, body.ID)
	if balancerID <= 0 || body.ServerID <= 0 || strings.TrimSpace(body.Tag) == "" {
		return nil, badRequest("balancer id, server_id, and tag are required")
	}
	ctx := reqContext(req)
	now := time.Now().Unix()
	_, err := s.Store.DB.ExecContext(ctx, `
		INSERT INTO load_balancer_deployments (balancer_id, server_id, tag, status, error, synced_at)
		VALUES (?, ?, ?, 'deployed', '', ?)
		ON CONFLICT(balancer_id, server_id) DO UPDATE SET
			tag = excluded.tag, status = 'deployed', error = '', synced_at = excluded.synced_at`,
		balancerID, body.ServerID, strings.TrimSpace(body.Tag), now)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"balancer_id": balancerID,
		"server_id":   body.ServerID,
		"tag":         strings.TrimSpace(body.Tag),
		"error":       "",
		"success":     true,
	}, nil
}

func (s *Service) handleUndeployLoadBalancerFromServer(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ID       int64 `json:"id"`
		ServerID int64 `json:"server_id"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	balancerID := extractServerID(req, body.ID)
	if balancerID <= 0 {
		return nil, badRequest("balancer id is required")
	}
	ctx := reqContext(req)
	if body.ServerID > 0 {
		_, err := s.Store.DB.ExecContext(ctx, `DELETE FROM load_balancer_deployments WHERE balancer_id = ? AND server_id = ?`, balancerID, body.ServerID)
		if err != nil {
			return nil, internalError(err)
		}
	} else {
		_, err := s.Store.DB.ExecContext(ctx, `DELETE FROM load_balancer_deployments WHERE balancer_id = ?`, balancerID)
		if err != nil {
			return nil, internalError(err)
		}
	}
	return map[string]any{"balancer_id": balancerID, "server_id": body.ServerID, "success": true}, nil
}

func (s *Service) handleBatchLoadBalancerAction(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ServerID int64    `json:"server_id"`
		Tag      string   `json:"tag"`
		Keys     []string `json:"keys"`
		Count    int      `json:"count"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	if err := s.setSystemSettingJSON(ctx, "xray_balancer_batch_action", body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"server_id": body.ServerID,
		"tag":       body.Tag,
		"keys":      body.Keys,
		"count":     body.Count,
		"error":     "",
		"success":   true,
	}, nil
}

// --- Group C: balancer-manager-dialog ---

func (s *Service) handleListRoutingRulePresets(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT id, username, name, rule_json, created_at, updated_at
		FROM routing_rule_presets ORDER BY id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	presets := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var username, name, ruleRaw, createdAt, updatedAt string
		if err := rows.Scan(&id, &username, &name, &ruleRaw, &createdAt, &updatedAt); err != nil {
			return nil, internalError(err)
		}
		presets = append(presets, map[string]any{
			"id":         id,
			"username":   username,
			"name":       name,
			"rule":       parseJSONAny(ruleRaw, map[string]any{}),
			"rule_json":  ruleRaw,
			"created_at": createdAt,
			"updated_at": updatedAt,
		})
	}
	return map[string]any{"presets": presets, "rules": presets, "success": true}, rows.Err()
}

func (s *Service) handleCreateRoutingRulePreset(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Name string `json:"name"`
		Rule any    `json:"rule"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		return nil, badRequest("name is required")
	}
	username := "admin"
	if req.Session != nil && strings.TrimSpace(req.Session.Username) != "" {
		username = strings.TrimSpace(req.Session.Username)
	}
	ruleJSON := jsonMarshalString(body.Rule, "{}")
	ctx := reqContext(req)
	res, err := s.Store.DB.ExecContext(ctx, `
		INSERT INTO routing_rule_presets (username, name, rule_json)
		VALUES (?, ?, ?)
		ON CONFLICT(username, rule_json) DO UPDATE SET name = excluded.name, updated_at = CURRENT_TIMESTAMP`,
		username, name, ruleJSON)
	if err != nil {
		return nil, internalError(err)
	}
	id, _ := res.LastInsertId()
	return map[string]any{"id": id, "name": name, "rule": parseJSONAny(ruleJSON, map[string]any{}), "success": true}, nil
}

func (s *Service) handleDeleteRoutingRulePreset(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ID       int64   `json:"id"`
		Presets  []int64 `json:"presets"`
		Remember bool    `json:"remember"`
		Remove   bool    `json:"remove"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	id := extractServerID(req, body.ID)
	if id > 0 {
		_, err := s.Store.DB.ExecContext(ctx, `DELETE FROM routing_rule_presets WHERE id = ?`, id)
		if err != nil {
			return nil, internalError(err)
		}
	}
	for _, pid := range body.Presets {
		if pid > 0 {
			_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM routing_rule_presets WHERE id = ?`, pid)
		}
	}
	if body.Remember {
		_ = s.setSystemSettingBool(ctx, "routing_rule_preset_remember_delete", true)
	}
	return map[string]any{"id": id, "deleted": true, "success": true}, nil
}

func (s *Service) loadLatestServerConfig(ctx context.Context, serverID int64) (map[string]any, string, error) {
	cfg := map[string]any{
		"routing": map[string]any{"rules": []any{}},
	}
	var cfgRaw, cfgHash string
	if serverID > 0 {
		err := s.Store.DB.QueryRowContext(ctx, `
			SELECT config_json, config_hash FROM server_xray_config_snapshots
			WHERE server_id = ? ORDER BY created_at DESC, id DESC LIMIT 1`, serverID).
			Scan(&cfgRaw, &cfgHash)
		if err != nil && err != sql.ErrNoRows {
			return nil, "", internalError(err)
		}
		if strings.TrimSpace(cfgRaw) != "" {
			var parsed map[string]any
			if json.Unmarshal([]byte(cfgRaw), &parsed) == nil && parsed != nil {
				cfg = parsed
			}
		}
	}
	return cfg, cfgHash, nil
}

func (s *Service) saveServerConfigSnapshot(ctx context.Context, serverID int64, cfg map[string]any, source string) (string, error) {
	b, err := json.Marshal(cfg)
	if err != nil {
		return "", internalError(err)
	}
	sum := sha256.Sum256(b)
	hashHex := hex.EncodeToString(sum[:])
	if serverID > 0 {
		var exists int
		if err := s.Store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM remote_servers WHERE id = ?`, serverID).Scan(&exists); err == nil && exists > 0 {
			if _, err := s.Store.DB.ExecContext(ctx, `
				INSERT INTO server_xray_config_snapshots (server_id, config_json, config_hash, source, status)
				VALUES (?, ?, ?, ?, 'applied')`, serverID, string(b), hashHex, source); err != nil {
				return "", internalError(err)
			}
		}
	}
	return hashHex, nil
}

func (s *Service) handleManageServerRoutingRules(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ServerID int64  `json:"server_id"`
		Action   string `json:"action"`
		Index    int    `json:"index"`
		Tag      string `json:"tag"`
		Rule     any    `json:"rule"`
		Rules    []any  `json:"rules"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, body.ServerID)
	ctx := reqContext(req)
	cfg, _, err := s.loadLatestServerConfig(ctx, serverID)
	if err != nil {
		return nil, err
	}

	routing, _ := cfg["routing"].(map[string]any)
	if routing == nil {
		routing = map[string]any{}
	}
	rules, _ := routing["rules"].([]any)
	if rules == nil {
		rules = make([]any, 0)
	}

	switch strings.ToLower(strings.TrimSpace(body.Action)) {
	case "set":
		if body.Rules != nil {
			rules = body.Rules
		}
	case "add":
		if body.Rule != nil {
			rules = append(rules, body.Rule)
		}
	case "delete", "remove":
		if body.Index >= 0 && body.Index < len(rules) {
			rules = append(rules[:body.Index], rules[body.Index+1:]...)
		} else if body.Tag != "" {
			filtered := make([]any, 0, len(rules))
			for _, r := range rules {
				if rm, ok := r.(map[string]any); ok {
					if anyToString(rm["outboundTag"]) == body.Tag || anyToString(rm["balancerTag"]) == body.Tag {
						continue
					}
				}
				filtered = append(filtered, r)
			}
			rules = filtered
		}
	}

	routing["rules"] = rules
	cfg["routing"] = routing
	if serverID > 0 {
		if _, err := s.saveServerConfigSnapshot(ctx, serverID, cfg, "routing_rules"); err != nil {
			return nil, err
		}
	}
	return map[string]any{
		"routing": routing,
		"rules":   rules,
		"success": true,
	}, nil
}

func (s *Service) handleGetXrayConfigObservatory(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, 0)
	ctx := reqContext(req)
	cfg, cfgHash, err := s.loadLatestServerConfig(ctx, serverID)
	if err != nil {
		return nil, err
	}
	obs, _ := cfg["observatory"].(map[string]any)
	if obs == nil {
		var saved map[string]any
		if ok, _ := s.getSystemSettingJSON(ctx, fmt.Sprintf("xray_config_observatory_%d", serverID), &saved); ok && saved != nil {
			obs = saved
		} else {
			obs = map[string]any{}
		}
	}
	return map[string]any{
		"config":      cfg,
		"hash":        cfgHash,
		"observatory": obs,
		"success":     true,
	}, nil
}

// --- Group D1: list, topology, logos, NICs ---

func (s *Service) handleListXrayServersOverview(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	remoteServers, err := s.listRemoteServerRows(req)
	if err != nil {
		return nil, err
	}

	rows, err := s.Store.DB.QueryContext(ctx, `
		SELECT id, name, host, port, COALESCE(description, ''), is_local, is_primary,
		       process_id, COALESCE(config_path, ''), traffic_limit, traffic_reset_day, traffic_used_offset
		FROM xray_servers ORDER BY id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	xrayServers := make([]map[string]any, 0)
	for rows.Next() {
		var id, trafficLimit, trafficOffset int64
		var port, isLocal, isPrimary, pid, resetDay int
		var name, host, desc, cfgPath string
		if err := rows.Scan(&id, &name, &host, &port, &desc, &isLocal, &isPrimary,
			&pid, &cfgPath, &trafficLimit, &resetDay, &trafficOffset); err != nil {
			return nil, internalError(err)
		}
		xrayServers = append(xrayServers, map[string]any{
			"id":                  id,
			"name":                name,
			"host":                host,
			"port":                port,
			"description":         desc,
			"is_local":            isLocal != 0,
			"is_primary":          isPrimary != 0,
			"process_id":          pid,
			"config_path":         cfgPath,
			"traffic_limit":       trafficLimit,
			"traffic_reset_day":   resetDay,
			"traffic_used_offset": trafficOffset,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"xray_servers": xrayServers,
		"servers":      remoteServers,
		"success":      true,
	}, nil
}

func (s *Service) queryServerGroups(ctx context.Context) ([]map[string]any, error) {
	rows, err := s.Store.DB.QueryContext(ctx, `SELECT id, name, sort_order, created_at FROM server_groups ORDER BY sort_order ASC, id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	groups := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var sortOrder int
		var name, createdAt string
		if err := rows.Scan(&id, &name, &sortOrder, &createdAt); err != nil {
			return nil, internalError(err)
		}
		groups = append(groups, map[string]any{
			"id":         id,
			"name":       name,
			"sort_order": sortOrder,
			"created_at": createdAt,
		})
	}
	return groups, rows.Err()
}

func (s *Service) handleGetServerTopology(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	servers, err := s.listRemoteServerRows(req)
	if err != nil {
		return nil, err
	}
	groups, err := s.queryServerGroups(ctx)
	if err != nil {
		return nil, err
	}
	tRows, err := s.Store.DB.QueryContext(ctx, `SELECT id, hub_server_id, peer_server_id, addr FROM reverse_tunnel_links ORDER BY id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer tRows.Close()
	links := make([]map[string]any, 0)
	for tRows.Next() {
		var id, hubID, peerID int64
		var addr string
		if err := tRows.Scan(&id, &hubID, &peerID, &addr); err != nil {
			return nil, internalError(err)
		}
		links = append(links, map[string]any{
			"id":             id,
			"hub_server_id":  hubID,
			"peer_server_id": peerID,
			"addr":           addr,
		})
	}
	return map[string]any{
		"servers": servers,
		"nodes":   servers,
		"groups":  groups,
		"links":   links,
		"tunnels": links,
		"success": true,
	}, tRows.Err()
}

func (s *Service) handleListProviderLogos(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `SELECT name, length(data), created_at FROM provider_logo_uploads ORDER BY name ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	logos := make([]map[string]any, 0)
	for rows.Next() {
		var name, createdAt string
		var size int64
		if err := rows.Scan(&name, &size, &createdAt); err != nil {
			return nil, internalError(err)
		}
		logos = append(logos, map[string]any{"name": name, "size": size, "created_at": createdAt})
	}
	return map[string]any{"logos": logos, "items": logos, "success": true}, rows.Err()
}

func (s *Service) handleUploadProviderLogo(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		Image string `json:"image"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	logoName := strings.TrimSpace(body.Name)
	if logoName == "" && body.ID > 0 {
		logoName = fmt.Sprintf("server_%d", body.ID)
	}
	if logoName == "" {
		return nil, badRequest("id or name is required")
	}
	if body.Image != "" {
		if _, err := s.Store.DB.ExecContext(ctx, `
			INSERT INTO provider_logo_uploads (name, data) VALUES (?, ?)
			ON CONFLICT(name) DO UPDATE SET data = excluded.data`,
			logoName, []byte(body.Image)); err != nil {
			return nil, internalError(err)
		}
		if body.ID > 0 {
			_, _ = s.Store.DB.ExecContext(ctx, `UPDATE remote_servers SET provider_logo_url = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, body.Image, body.ID)
		}
	}
	return map[string]any{"id": body.ID, "name": logoName, "image": body.Image, "success": true}, nil
}

func (s *Service) listNICsCommon(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	serverID := extractServerID(req, 0)
	var rows *sql.Rows
	var err error
	if serverID > 0 {
		rows, err = s.Store.DB.QueryContext(ctx, `SELECT id, name, traffic_nics FROM remote_servers WHERE id = ?`, serverID)
	} else {
		rows, err = s.Store.DB.QueryContext(ctx, `SELECT id, name, traffic_nics FROM remote_servers ORDER BY sort_order ASC, id ASC`)
	}
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var name, nics string
		if err := rows.Scan(&id, &name, &nics); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"server_id": id,
			"name":      name,
			"nics":      parseJSONAny(nics, []string{}),
		})
	}
	return map[string]any{"nics": items, "servers": items, "success": true}, rows.Err()
}

func (s *Service) handleListRemoteServerNICs(req *rpc.Request) (any, error) {
	return s.listNICsCommon(req)
}

func (s *Service) handleListServerNICs(req *rpc.Request) (any, error) {
	return s.listNICsCommon(req)
}

// --- Group D2: server groups ---

func (s *Service) handleDeleteOrSyncServerGroups(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ID      int64 `json:"id"`
		GroupID int64 `json:"group_id"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	id := body.ID
	if id <= 0 {
		id = body.GroupID
	}
	if id <= 0 {
		id = extractServerID(req, 0)
	}
	if id > 0 {
		_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM server_group_members WHERE group_id = ?`, id)
		_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM server_groups WHERE id = ?`, id)
	}
	groups, err := s.queryServerGroups(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{"groups": groups, "server_groups": groups, "success": true}, nil
}

func (s *Service) handleUpsertServerGroup(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ID        int64   `json:"id"`
		Name      string  `json:"name"`
		ServerIDs []int64 `json:"server_ids"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	id := extractServerID(req, body.ID)
	name := strings.TrimSpace(body.Name)
	if id > 0 {
		if name != "" {
			res, err := s.Store.DB.ExecContext(ctx, `UPDATE server_groups SET name = ? WHERE id = ?`, name, id)
			if err != nil {
				return nil, internalError(err)
			}
			aff, _ := res.RowsAffected()
			if aff == 0 {
				return nil, notFound("server group not found")
			}
		}
	} else {
		if name == "" {
			return nil, badRequest("name is required")
		}
		res, err := s.Store.DB.ExecContext(ctx, `INSERT INTO server_groups (name) VALUES (?)`, name)
		if err != nil {
			return nil, internalError(err)
		}
		id, _ = res.LastInsertId()
	}
	if body.ServerIDs != nil && id > 0 {
		_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM server_group_members WHERE group_id = ?`, id)
		for _, sid := range body.ServerIDs {
			if sid > 0 {
				_, _ = s.Store.DB.ExecContext(ctx, `
					INSERT INTO server_group_members (server_id, group_id) VALUES (?, ?)
					ON CONFLICT(server_id) DO UPDATE SET group_id = excluded.group_id`, sid, id)
			}
		}
	}
	groups, err := s.queryServerGroups(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{"id": id, "name": name, "groups": groups, "success": true}, nil
}

func (s *Service) handleDeleteServerGroupByID(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ID int64 `json:"id"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	id := extractServerID(req, body.ID)
	if id <= 0 {
		return nil, badRequest("group id is required")
	}
	ctx := reqContext(req)
	_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM server_group_members WHERE group_id = ?`, id)
	res, err := s.Store.DB.ExecContext(ctx, `DELETE FROM server_groups WHERE id = ?`, id)
	if err != nil {
		return nil, internalError(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, notFound("server group not found")
	}
	groups, err := s.queryServerGroups(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{"id": id, "deleted": true, "groups": groups, "success": true}, nil
}

// --- Group D3: server shares & federation ---

func (s *Service) handleListServerShares(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	serverID := extractServerID(req, 0)
	var rows *sql.Rows
	var err error
	if serverID > 0 {
		rows, err = s.Store.DB.QueryContext(ctx, `
			SELECT ss.id, ss.server_id, ss.label, ss.allow_manage_xray, ss.created_at, ss.revoked_at,
			       COALESCE(sl.traffic_quota_bytes, 0), COALESCE(sl.blocked, 0)
			FROM shared_servers ss
			LEFT JOIN share_limits sl ON sl.share_id = ss.id
			WHERE ss.server_id = ? ORDER BY ss.id ASC`, serverID)
	} else {
		rows, err = s.Store.DB.QueryContext(ctx, `
			SELECT ss.id, ss.server_id, ss.label, ss.allow_manage_xray, ss.created_at, ss.revoked_at,
			       COALESCE(sl.traffic_quota_bytes, 0), COALESCE(sl.blocked, 0)
			FROM shared_servers ss
			LEFT JOIN share_limits sl ON sl.share_id = ss.id
			ORDER BY ss.id ASC`)
	}
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	shares := make([]map[string]any, 0)
	for rows.Next() {
		var id, sid, quota int64
		var allowManage, blocked int
		var label, createdAt string
		var revokedAt sql.NullString
		if err := rows.Scan(&id, &sid, &label, &allowManage, &createdAt, &revokedAt, &quota, &blocked); err != nil {
			return nil, internalError(err)
		}
		item := map[string]any{
			"id":                  id,
			"server_id":           sid,
			"label":               label,
			"allow_manage_xray":   allowManage != 0,
			"created_at":          createdAt,
			"traffic_quota_bytes": quota,
			"blocked":             blocked != 0,
		}
		if revokedAt.Valid {
			item["revoked_at"] = revokedAt.String
		} else {
			item["revoked_at"] = nil
		}
		shares = append(shares, item)
	}
	return map[string]any{"shares": shares, "server_shares": shares, "success": true}, rows.Err()
}

type shareLimitsInput struct {
	TrafficQuotaBytes int64 `json:"traffic_quota_bytes"`
	TrafficResetDay   int   `json:"traffic_reset_day"`
	BandwidthUpMbps   int64 `json:"bandwidth_up_mbps"`
	BandwidthDownMbps int64 `json:"bandwidth_down_mbps"`
	MaxInbounds       int   `json:"max_inbounds"`
	DenyForward       bool  `json:"deny_forward"`
	DenyTunnel        bool  `json:"deny_tunnel"`
	Blocked           bool  `json:"blocked"`
}

func (s *Service) upsertShareLimits(ctx context.Context, shareID int64, lim *shareLimitsInput) error {
	if lim == nil || shareID <= 0 {
		return nil
	}
	denyFwd, denyTun, blocked := 0, 0, 0
	if lim.DenyForward {
		denyFwd = 1
	}
	if lim.DenyTunnel {
		denyTun = 1
	}
	if lim.Blocked {
		blocked = 1
	}
	_, err := s.Store.DB.ExecContext(ctx, `
		INSERT INTO share_limits (
			share_id, traffic_quota_bytes, traffic_reset_day,
			bandwidth_up_mbps, bandwidth_down_mbps, max_inbounds,
			deny_forward, deny_tunnel, blocked
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(share_id) DO UPDATE SET
			traffic_quota_bytes = excluded.traffic_quota_bytes,
			traffic_reset_day = excluded.traffic_reset_day,
			bandwidth_up_mbps = excluded.bandwidth_up_mbps,
			bandwidth_down_mbps = excluded.bandwidth_down_mbps,
			max_inbounds = excluded.max_inbounds,
			deny_forward = excluded.deny_forward,
			deny_tunnel = excluded.deny_tunnel,
			blocked = excluded.blocked,
			updated_at = CURRENT_TIMESTAMP`,
		shareID, lim.TrafficQuotaBytes, lim.TrafficResetDay,
		lim.BandwidthUpMbps, lim.BandwidthDownMbps, lim.MaxInbounds,
		denyFwd, denyTun, blocked)
	return err
}

func (s *Service) handleCreateServerShare(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ServerID        int64             `json:"server_id"`
		Label           string            `json:"label"`
		AllowManageXray bool              `json:"allow_manage_xray"`
		Limits          *shareLimitsInput `json:"limits"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	if body.ServerID <= 0 {
		return nil, badRequest("server_id is required")
	}
	rawTok, hashHex, err := generateRandomToken("mmwx_share_", 16)
	if err != nil {
		return nil, internalError(err)
	}
	allow := 0
	if body.AllowManageXray {
		allow = 1
	}
	ctx := reqContext(req)
	res, err := s.Store.DB.ExecContext(ctx, `
		INSERT INTO shared_servers (server_id, token_hash, label, allow_manage_xray)
		VALUES (?, ?, ?, ?)`,
		body.ServerID, hashHex, strings.TrimSpace(body.Label), allow)
	if err != nil {
		return nil, internalError(err)
	}
	shareID, _ := res.LastInsertId()
	if err := s.upsertShareLimits(ctx, shareID, body.Limits); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"id":          shareID,
		"server_id":   body.ServerID,
		"label":       strings.TrimSpace(body.Label),
		"token":       rawTok,
		"share_token": rawTok,
		"success":     true,
	}, nil
}

func (s *Service) handleUpdateServerShare(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ID         int64             `json:"id"`
		Label      string            `json:"label"`
		ResetUsage bool              `json:"reset_usage"`
		Limits     *shareLimitsInput `json:"limits"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	if body.ID <= 0 {
		return nil, badRequest("share id is required")
	}
	ctx := reqContext(req)
	if strings.TrimSpace(body.Label) != "" {
		res, err := s.Store.DB.ExecContext(ctx, `UPDATE shared_servers SET label = ? WHERE id = ?`, strings.TrimSpace(body.Label), body.ID)
		if err != nil {
			return nil, internalError(err)
		}
		if aff, _ := res.RowsAffected(); aff == 0 {
			return nil, notFound("share not found")
		}
	}
	if err := s.upsertShareLimits(ctx, body.ID, body.Limits); err != nil {
		return nil, internalError(err)
	}
	if body.ResetUsage {
		_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM share_traffic_daily WHERE share_id = ?`, body.ID)
	}
	return map[string]any{"id": body.ID, "error": "", "message": "updated", "success": true}, nil
}

func (s *Service) handleResetServerShareToken(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ID             int64 `json:"id"`
		DeleteInbounds bool  `json:"delete_inbounds"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	if body.ID <= 0 {
		return nil, badRequest("share id is required")
	}
	rawTok, hashHex, err := generateRandomToken("mmwx_share_", 16)
	if err != nil {
		return nil, internalError(err)
	}
	ctx := reqContext(req)
	res, err := s.Store.DB.ExecContext(ctx, `UPDATE shared_servers SET token_hash = ? WHERE id = ?`, hashHex, body.ID)
	if err != nil {
		return nil, internalError(err)
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return nil, notFound("share not found")
	}
	if body.DeleteInbounds {
		_, _ = s.Store.DB.ExecContext(ctx, `DELETE FROM shared_server_inbounds WHERE share_id = ?`, body.ID)
	}
	return map[string]any{"id": body.ID, "token": rawTok, "share_token": rawTok, "success": true}, nil
}

func (s *Service) handleResetServerToken(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ID int64 `json:"id"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	id := extractServerID(req, body.ID)
	if id <= 0 {
		return nil, badRequest("server id is required")
	}
	rawTok, _, err := generateRandomToken("mmwx_srv_", 16)
	if err != nil {
		return nil, internalError(err)
	}
	ctx := reqContext(req)
	res, err := s.Store.DB.ExecContext(ctx, `
		UPDATE remote_servers SET token = ?, last_token_refresh = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`, rawTok, id)
	if err != nil {
		return nil, internalError(err)
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return nil, notFound("server not found")
	}
	return map[string]any{"id": id, "token": rawTok, "error": "", "success": true}, nil
}

func (s *Service) handleGetServerShareViolations(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	ctx := reqContext(req)
	violations := make([]map[string]any, 0)
	if id > 0 {
		var blocked int
		var blockedAt sql.NullString
		err := s.Store.DB.QueryRowContext(ctx, `SELECT blocked, blocked_at FROM share_limits WHERE share_id = ?`, id).
			Scan(&blocked, &blockedAt)
		if err == nil && blocked != 0 {
			violations = append(violations, map[string]any{
				"share_id":   id,
				"reason":     "quota_or_limit_blocked",
				"blocked_at": blockedAt.String,
			})
		}
	}
	return map[string]any{"id": id, "violations": violations, "success": true}, nil
}

func (s *Service) handlePreviewFederatedServerShare(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		OwnerURL   string `json:"owner_url"`
		ShareToken string `json:"share_token"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	if strings.TrimSpace(body.OwnerURL) == "" || strings.TrimSpace(body.ShareToken) == "" {
		return nil, badRequest("owner_url and share_token are required")
	}
	return map[string]any{
		"server": map[string]any{
			"owner_url": strings.TrimSpace(body.OwnerURL),
			"name":      "federated-preview",
			"status":    "connected",
		},
		"error":   "",
		"message": "ok",
		"success": true,
	}, nil
}

func (s *Service) handleImportFederatedServer(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		OwnerURL    string `json:"owner_url"`
		ShareToken  string `json:"share_token"`
		Prefix      string `json:"prefix"`
		CreateGroup bool   `json:"create_group"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	ownerURL := strings.TrimSpace(body.OwnerURL)
	shareToken := strings.TrimSpace(body.ShareToken)
	if ownerURL == "" || shareToken == "" {
		return nil, badRequest("owner_url and share_token are required")
	}
	prefix := strings.TrimSpace(body.Prefix)
	srvName := prefix
	if srvName == "" {
		srvName = "fed-" + shareToken
		if len(srvName) > 24 {
			srvName = srvName[:24]
		}
	}
	tok, _, err := generateRandomToken("mmwx_fed_", 12)
	if err != nil {
		return nil, internalError(err)
	}
	ctx := reqContext(req)
	res, err := s.Store.DB.ExecContext(ctx, `
		INSERT INTO remote_servers (name, token, status, remark)
		VALUES (?, ?, 'connected', ?)`, srvName, tok, "federated:"+ownerURL)
	if err != nil {
		return nil, internalError(err)
	}
	srvID, _ := res.LastInsertId()
	if _, err := s.Store.DB.ExecContext(ctx, `
		INSERT INTO federated_servers (server_id, owner_url, share_token, prefix)
		VALUES (?, ?, ?, ?)`, srvID, ownerURL, shareToken, prefix); err != nil {
		return nil, internalError(err)
	}
	var groupID int64
	if body.CreateGroup {
		gName := prefix
		if gName == "" {
			gName = srvName
		}
		if gRes, err := s.Store.DB.ExecContext(ctx, `INSERT INTO server_groups (name) VALUES (?)`, gName); err == nil {
			groupID, _ = gRes.LastInsertId()
			_, _ = s.Store.DB.ExecContext(ctx, `INSERT INTO server_group_members (server_id, group_id) VALUES (?, ?)`, srvID, groupID)
		}
	}
	return map[string]any{
		"server_id": srvID,
		"group_id":  groupID,
		"owner_url": ownerURL,
		"prefix":    prefix,
		"success":   true,
	}, nil
}

// --- Group D4: xray config, routing, objects, steal mode, sites ---

func (s *Service) handleRemoveServerObjects(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ID       int64 `json:"id"`
		Inbounds any   `json:"inbounds"`
		Forwards any   `json:"forwards"`
		Tunnels  any   `json:"tunnels"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	id := extractServerID(req, body.ID)
	if err := s.setSystemSettingJSON(reqContext(req), fmt.Sprintf("xray_server_removed_objects_%d", id), body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"id": id, "failed": []any{}, "success": true}, nil
}

func (s *Service) handleUpdateServerXrayDNS(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ServerID        int64  `json:"server_id"`
		Mode            string `json:"mode"`
		DNS             any    `json:"dns"`
		FreedomStrategy string `json:"freedom_strategy"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, body.ServerID)
	if serverID <= 0 {
		return nil, badRequest("server_id is required")
	}
	ctx := reqContext(req)
	if err := s.setSystemSettingJSON(ctx, fmt.Sprintf("xray_server_dns_%d", serverID), body); err != nil {
		return nil, internalError(err)
	}
	if strings.TrimSpace(body.Mode) != "" {
		_, _ = s.Store.DB.ExecContext(ctx, `UPDATE remote_servers SET xray_mode = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, strings.TrimSpace(body.Mode), serverID)
	}
	return map[string]any{
		"server_id":        serverID,
		"mode":             body.Mode,
		"dns":              body.DNS,
		"freedom_strategy": body.FreedomStrategy,
		"success":          true,
	}, nil
}

func (s *Service) handleGetServerXrayConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, 0)
	ctx := reqContext(req)
	cfg, cfgHash, err := s.loadLatestServerConfig(ctx, serverID)
	if err != nil {
		return nil, err
	}
	probe := extractQueryValue(req, "probe") == "1"
	return map[string]any{
		"server_id": serverID,
		"config":    cfg,
		"hash":      cfgHash,
		"probe":     probe,
		"success":   true,
	}, nil
}

func (s *Service) handleTestServerXrayConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ServerID int64 `json:"server_id"`
		Config   any   `json:"config"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	if body.Config == nil {
		return nil, badRequest("config is required")
	}
	return map[string]any{
		"server_id": extractServerID(req, body.ServerID),
		"valid":     true,
		"ok":        true,
		"success":   true,
	}, nil
}

func (s *Service) handleSaveServerXrayConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ServerID int64          `json:"server_id"`
		Config   map[string]any `json:"config"`
		BaseHash string         `json:"base_hash"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, body.ServerID)
	if serverID <= 0 || body.Config == nil {
		return nil, badRequest("server_id and config are required")
	}
	ctx := reqContext(req)
	if strings.TrimSpace(body.BaseHash) != "" {
		_, curHash, err := s.loadLatestServerConfig(ctx, serverID)
		if err != nil {
			return nil, err
		}
		if curHash != "" && curHash != strings.TrimSpace(body.BaseHash) {
			return nil, rpc.NewStatusError(409, map[string]any{"error": "config hash conflict", "current_hash": curHash})
		}
	}
	newHash, err := s.saveServerConfigSnapshot(ctx, serverID, body.Config, "manual_save")
	if err != nil {
		return nil, err
	}
	return map[string]any{"server_id": serverID, "hash": newHash, "success": true}, nil
}

func (s *Service) handleUpdateServerStealMode(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ServerID    int64  `json:"server_id"`
		StealMode   string `json:"steal_mode"`
		SiteType    string `json:"site_type"`
		SiteValue   string `json:"site_value"`
		RealityDest string `json:"reality_dest"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, body.ServerID)
	if serverID <= 0 {
		return nil, badRequest("server_id is required")
	}
	ctx := reqContext(req)
	res, err := s.Store.DB.ExecContext(ctx, `
		UPDATE remote_servers
		SET steal_mode = COALESCE(NULLIF(?, ''), steal_mode),
		    site_type = COALESCE(NULLIF(?, ''), site_type),
		    site_value = COALESCE(NULLIF(?, ''), site_value),
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		strings.TrimSpace(body.StealMode), strings.TrimSpace(body.SiteType), strings.TrimSpace(body.SiteValue), serverID)
	if err != nil {
		return nil, internalError(err)
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return nil, notFound("server not found")
	}
	if strings.TrimSpace(body.RealityDest) != "" {
		_ = s.setSystemSetting(ctx, fmt.Sprintf("xray_reality_dest_%d", serverID), strings.TrimSpace(body.RealityDest))
	}
	return map[string]any{
		"server_id":    serverID,
		"steal_mode":   body.StealMode,
		"site_type":    body.SiteType,
		"site_value":   body.SiteValue,
		"reality_dest": body.RealityDest,
		"success":      true,
	}, nil
}

func (s *Service) handleAddServerSite(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ServerID  int64  `json:"server_id"`
		Domain    string `json:"domain"`
		SiteType  string `json:"site_type"`
		SiteValue string `json:"site_value"`
		EntryMode string `json:"entry_mode"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, body.ServerID)
	if serverID <= 0 {
		return nil, badRequest("server_id is required")
	}
	ctx := reqContext(req)
	key := fmt.Sprintf("xray_server_sites_%d", serverID)
	var sites []map[string]any
	_, _ = s.getSystemSettingJSON(ctx, key, &sites)
	sites = append(sites, map[string]any{
		"domain":     body.Domain,
		"site_type":  body.SiteType,
		"site_value": body.SiteValue,
		"entry_mode": body.EntryMode,
	})
	if err := s.setSystemSettingJSON(ctx, key, sites); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"server_id": serverID, "domain": body.Domain, "sites": sites, "success": true}, nil
}

func (s *Service) handleApplyServerSite(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ServerID  int64  `json:"server_id"`
		SiteType  string `json:"site_type"`
		SiteValue string `json:"site_value"`
		EntryMode string `json:"entry_mode"`
		OK        bool   `json:"ok"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, body.ServerID)
	if serverID > 0 {
		_, _ = s.Store.DB.ExecContext(reqContext(req), `
			UPDATE remote_servers
			SET site_type = COALESCE(NULLIF(?, ''), site_type),
			    site_value = COALESCE(NULLIF(?, ''), site_value),
			    updated_at = CURRENT_TIMESTAMP
			WHERE id = ?`,
			strings.TrimSpace(body.SiteType), strings.TrimSpace(body.SiteValue), serverID)
	}
	return map[string]any{"server_id": serverID, "ok": true, "success": true}, nil
}

func (s *Service) handleDeleteServerSite(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ServerID int64  `json:"server_id"`
		Domain   string `json:"domain"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, body.ServerID)
	domain := strings.TrimSpace(body.Domain)
	if domain == "" {
		domain = strings.TrimSpace(extractQueryValue(req, "domain"))
	}
	ctx := reqContext(req)
	key := fmt.Sprintf("xray_server_sites_%d", serverID)
	var sites []map[string]any
	if ok, _ := s.getSystemSettingJSON(ctx, key, &sites); ok {
		filtered := make([]map[string]any, 0, len(sites))
		for _, site := range sites {
			if anyToString(site["domain"]) == domain && domain != "" {
				continue
			}
			filtered = append(filtered, site)
		}
		_ = s.setSystemSettingJSON(ctx, key, filtered)
	}
	return map[string]any{"deleted": true, "server_id": serverID, "domain": domain, "success": true}, nil
}

func (s *Service) handleManageServerCustomRules(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Action   string `json:"action"`
		ServerID int64  `json:"server_id"`
		MarkTag  string `json:"marktag"`
		Rule     any    `json:"rule"`
		Rules    any    `json:"rules"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, body.ServerID)
	if err := s.setSystemSettingJSON(reqContext(req), fmt.Sprintf("xray_server_custom_rules_%d", serverID), body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"server_id": serverID, "action": body.Action, "success": true}, nil
}

func (s *Service) handleUpdateServerOutboundItems(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ServerID  int64  `json:"server_id"`
		ServerID2 int64  `json:"serverId"`
		Items     any    `json:"items"`
		Tag       string `json:"tag"`
		IPVersion string `json:"ip_version"`
		Name      string `json:"name"`
		NameV6    string `json:"name_v6"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	sid := body.ServerID
	if sid <= 0 {
		sid = body.ServerID2
	}
	serverID := extractServerID(req, sid)
	if err := s.setSystemSettingJSON(reqContext(req), fmt.Sprintf("xray_server_outbound_items_%d", serverID), body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"server_id": serverID, "tag": body.Tag, "success": true}, nil
}

func (s *Service) handleRestoreServerConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ServerID int64  `json:"server_id"`
		Title    string `json:"title"`
		Children any    `json:"children"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, body.ServerID)
	if err := s.setSystemSettingJSON(reqContext(req), fmt.Sprintf("xray_server_restore_%d", serverID), body); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"server_id": serverID, "title": body.Title, "success": true}, nil
}

func (s *Service) handleRepairServerNginxConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, 0)
	return map[string]any{"server_id": serverID, "repaired": true, "success": true}, nil
}

func (s *Service) handleSyncServerXrayAction(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, 0)
	return map[string]any{"server_id": serverID, "success": true}, nil
}

// --- Group D5: status, guard, wg transit, plan conversion, misc ---

func (s *Service) handleGetXrayServersSettings(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var settings map[string]any
	if ok, _ := s.getSystemSettingJSON(reqContext(req), "xray_servers_settings", &settings); !ok || settings == nil {
		settings = map[string]any{}
	}
	return map[string]any{"settings": settings, "success": true}, nil
}

func (s *Service) handleTriggerServerAction(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, 0)
	return map[string]any{"server_id": serverID, "success": true}, nil
}

func (s *Service) handleGetConvertToMonitorOnlyPlan(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractServerID(req, 0)
	var nodeCount int
	if id > 0 {
		_ = s.Store.DB.QueryRowContext(reqContext(req), `SELECT COUNT(*) FROM nodes WHERE server_id = ?`, id).Scan(&nodeCount)
	}
	return map[string]any{
		"id":             id,
		"server_id":      id,
		"affected_nodes": nodeCount,
		"can_convert":    true,
		"success":        true,
	}, nil
}

func (s *Service) handleGetServerPairToken(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, 0)
	ctx := reqContext(req)
	var token, agentToken string
	if serverID > 0 {
		_ = s.Store.DB.QueryRowContext(ctx, `SELECT token, agent_token FROM remote_servers WHERE id = ?`, serverID).
			Scan(&token, &agentToken)
	}
	masterPub, ok, _ := s.getSystemSetting(ctx, "master_public_key")
	if !ok || strings.TrimSpace(masterPub) == "" {
		_, pub, err := generateX25519Keypair()
		if err != nil {
			return nil, internalError(err)
		}
		masterPub = pub
		_ = s.setSystemSetting(ctx, "master_public_key", masterPub)
	}
	return map[string]any{
		"server_id":         serverID,
		"token":             token,
		"agent_token":       agentToken,
		"master_public_key": masterPub,
		"success":           true,
	}, nil
}

func (s *Service) handleGetServerUnlocksAndGuard(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, 0)
	ctx := reqContext(req)

	unlocks := make([]map[string]any, 0)
	if serverID > 0 {
		rows, err := s.Store.DB.QueryContext(ctx, `
			SELECT service, status, region, detail, tested_at
			FROM server_unlocks WHERE server_id = ? ORDER BY service ASC`, serverID)
		if err != nil {
			return nil, internalError(err)
		}
		defer rows.Close()
		for rows.Next() {
			var service, status, region, detail, testedAt string
			if err := rows.Scan(&service, &status, &region, &detail, &testedAt); err != nil {
				return nil, internalError(err)
			}
			unlocks = append(unlocks, map[string]any{
				"service":   service,
				"status":    status,
				"region":    region,
				"detail":    detail,
				"tested_at": testedAt,
			})
		}
	}

	var enabled int
	var limitPct float64
	var state string
	guard := map[string]any{"enabled": false}
	if serverID > 0 {
		if err := s.Store.DB.QueryRowContext(ctx, `
			SELECT enabled, limit_percent, state FROM server_daily_guard WHERE server_id = ?`, serverID).
			Scan(&enabled, &limitPct, &state); err == nil {
			guard = map[string]any{
				"enabled":       enabled != 0,
				"limit_percent": limitPct,
				"state":         state,
			}
		}
	}
	return map[string]any{
		"server_id":   serverID,
		"unlocks":     unlocks,
		"daily_guard": guard,
		"success":     true,
	}, nil
}

func (s *Service) handleGetServerDetailSnapshots(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, 0)
	ctx := reqContext(req)
	snaps := make([]map[string]any, 0)
	if serverID > 0 {
		rows, err := s.Store.DB.QueryContext(ctx, `
			SELECT id, config_hash, source, status, created_at
			FROM server_xray_config_snapshots WHERE server_id = ? ORDER BY created_at DESC, id DESC LIMIT 20`, serverID)
		if err != nil {
			return nil, internalError(err)
		}
		defer rows.Close()
		for rows.Next() {
			var id int64
			var hash, source, status, createdAt string
			if err := rows.Scan(&id, &hash, &source, &status, &createdAt); err != nil {
				return nil, internalError(err)
			}
			snaps = append(snaps, map[string]any{
				"id":          id,
				"config_hash": hash,
				"source":      source,
				"status":      status,
				"created_at":  createdAt,
			})
		}
	}
	return map[string]any{"server_id": serverID, "snapshots": snaps, "success": true}, nil
}

func (s *Service) handleGetServerReturnRoutesAndSamples(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, 0)
	ctx := reqContext(req)
	routes := make([]map[string]any, 0)
	if serverID > 0 {
		rows, err := s.Store.DB.QueryContext(ctx, `
			SELECT carrier, region, route_type, entry_ip, entry_asn, reason, tested_at
			FROM server_return_routes WHERE server_id = ? ORDER BY carrier ASC`, serverID)
		if err != nil {
			return nil, internalError(err)
		}
		defer rows.Close()
		for rows.Next() {
			var carrier, region, routeType, entryIP, entryASN, reason, testedAt string
			if err := rows.Scan(&carrier, &region, &routeType, &entryIP, &entryASN, &reason, &testedAt); err != nil {
				return nil, internalError(err)
			}
			routes = append(routes, map[string]any{
				"carrier":    carrier,
				"region":     region,
				"route_type": routeType,
				"entry_ip":   entryIP,
				"entry_asn":  entryASN,
				"reason":     reason,
				"tested_at":  testedAt,
			})
		}
	}
	return map[string]any{"server_id": serverID, "routes": routes, "return_routes": routes, "success": true}, nil
}

func (s *Service) handleToggleServerMonitorOnly(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		ID          int64 `json:"id"`
		MonitorOnly *bool `json:"monitor_only"`
	}
	if err := decodeLongtailBody(req, &body); err != nil {
		return nil, err
	}
	id := extractServerID(req, body.ID)
	if id <= 0 {
		return nil, badRequest("server id is required")
	}
	ctx := reqContext(req)
	val := 1
	if body.MonitorOnly != nil && !*body.MonitorOnly {
		val = 0
	}
	res, err := s.Store.DB.ExecContext(ctx, `UPDATE remote_servers SET monitor_only = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, val, id)
	if err != nil {
		return nil, internalError(err)
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return nil, notFound("server not found")
	}
	return map[string]any{"id": id, "monitor_only": val != 0, "success": true}, nil
}

func (s *Service) handleGetWGTransitStatus(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractServerID(req, 0)
	ctx := reqContext(req)
	devices := make([]map[string]any, 0)
	if serverID > 0 {
		rows, err := s.Store.DB.QueryContext(ctx, `
			SELECT id, inbound_tag, ipv4_cidr, ipv6_cidr, server_public_key, created_at
			FROM wg_devices WHERE server_id = ? ORDER BY id ASC`, serverID)
		if err != nil {
			return nil, internalError(err)
		}
		defer rows.Close()
		for rows.Next() {
			var id int64
			var tag, v4, v6, pub, createdAt string
			if err := rows.Scan(&id, &tag, &v4, &v6, &pub, &createdAt); err != nil {
				return nil, internalError(err)
			}
			devices = append(devices, map[string]any{
				"id":                id,
				"inbound_tag":       tag,
				"ipv4_cidr":         v4,
				"ipv6_cidr":         v6,
				"server_public_key": pub,
				"created_at":        createdAt,
			})
		}
	}
	return map[string]any{
		"server_id": serverID,
		"devices":   devices,
		"enabled":   len(devices) > 0,
		"success":   true,
	}, nil
}
