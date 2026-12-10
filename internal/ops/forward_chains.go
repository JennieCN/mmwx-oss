package ops

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sort"
	"strconv"
	"strings"

	"mmwx-oss/internal/rpc"
)

// ForwardSyncFunc is an optional callback wired by the application to push
// forward chain rules to child agents (e.g. scheduler.ForwardSyncer.SyncServersForwarding).
type ForwardSyncFunc func(ctx context.Context, serverIDs []int64, chainIDs ...int64) (any, error)

// RegisterForwardChains registers all forward-chain and forward-group RPC ops
// into reg (defaulting to rpc.DefaultRegistry when nil).
//
// Integration point for cmd/mmwx-oss/main.go or ops.RegisterAllWithStore:
//
//	ops.RegisterForwardChains(svc, reg)
func RegisterForwardChains(svc *Service, reg *rpc.Registry, syncFn ...ForwardSyncFunc) {
	if svc == nil {
		return
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}
	var hook ForwardSyncFunc
	if len(syncFn) > 0 {
		hook = syncFn[0]
	}
	fc := &forwardChainService{
		Service:  svc,
		syncHook: hook,
	}
	fc.register(reg)
}

// registerForwardChains is a package-level convenience entrypoint matching
// RegisterAllWithStore conventions when called with *Service alone.
func registerForwardChains(svc *Service) {
	RegisterForwardChains(svc, rpc.DefaultRegistry)
}

type forwardChainService struct {
	*Service
	syncHook ForwardSyncFunc
}

func (s *forwardChainService) register(reg *rpc.Registry) {
	// Admin scope (§) — forward_chains, hops, paths, nodes, server_addrs, port_ranges, groups, metrics
	reg.Register(rpc.ScopeAdmin, "1261bcc619c7c3d3", s.handleListForwardChainsAndGroups)
	reg.Register(rpc.ScopeAdmin, "13c9cec20282c043", s.handleForwardOverview)
	reg.Register(rpc.ScopeAdmin, "7136cbbb31980929", s.handleForwardCanvasList)
	reg.Register(rpc.ScopeAdmin, "f99bbed41c6642d4", s.handleGetForwardChainDetail)
	reg.Register(rpc.ScopeAdmin, "9599c58daf339373", s.handleGetForwardChainOverview)
	reg.Register(rpc.ScopeAdmin, "584350a0440a48b7", s.handleCreateForwardChain)
	reg.Register(rpc.ScopeAdmin, "93b3e94708edfef0", s.handleCreateForwardChainFromGroups)
	reg.Register(rpc.ScopeAdmin, "916249d8f3441232", s.handleUpdateForwardChain)
	reg.Register(rpc.ScopeAdmin, "52b228386a4feee5", s.handleSaveForwardChainConfig)
	reg.Register(rpc.ScopeAdmin, "bdf7a39ab9221dfa", s.handleUpdateForwardChainGroups)
	reg.Register(rpc.ScopeAdmin, "2b7e680cb5d11afc", s.handleUpdateForwardChainCanvas)
	reg.Register(rpc.ScopeAdmin, "8ac59fe6254c9a4f", s.handleReorderForwardChains)
	reg.Register(rpc.ScopeAdmin, "c03d3c9a682536dd", s.handleDeleteForwardChain)
	reg.Register(rpc.ScopeAdmin, "96b96f2d3090d402", s.handleCreateForwardChainNode)
	reg.Register(rpc.ScopeAdmin, "b6ee52ee6b2650fc", s.handleListForwardServerAddrs)
	reg.Register(rpc.ScopeAdmin, "9669928b2dcb71e8", s.handleGetForwardServerAddr)
	reg.Register(rpc.ScopeAdmin, "bbb049d5b8803d50", s.handleUpsertForwardServerAddr)
	reg.Register(rpc.ScopeAdmin, "866accf54cc7c25c", s.handleListForwardPortRanges)
	reg.Register(rpc.ScopeAdmin, "8e43ed45aca4f867", s.handleUpsertForwardPortRange)
	reg.Register(rpc.ScopeAdmin, "bcee7bddbf90932d", s.handleGetForwardPathStatus)
	reg.Register(rpc.ScopeAdmin, "c8afa1cffd159c9c", s.handleListForwardGroups)
	reg.Register(rpc.ScopeAdmin, "cffff55c6a0cc6ad", s.handleCreateForwardGroup)
	reg.Register(rpc.ScopeAdmin, "c2580649e0b25889", s.handleApplyForwardChain)

	// User scope (¤) — user forward nodes & port suggestion
	reg.Register(rpc.ScopeUser, "5c2c23b2cbb726e2", s.handleUserForwardOverview)
	reg.Register(rpc.ScopeUser, "ba87cd460fa19b1b", s.handleUserForwardDetail)
	reg.Register(rpc.ScopeUser, "7146596dfe4b4581", s.handleUserCreateForward)
	reg.Register(rpc.ScopeUser, "7b4d373b447f51bf", s.handleUserDeleteForward)
	reg.Register(rpc.ScopeUser, "d44be62f926c28e9", s.handleUserSuggestForwardPort)
}

type forwardHopInput struct {
	Seq     int64 `json:"seq"`
	GroupID int64 `json:"group_id"`
}

type forwardPathInput struct {
	HopSeq     int64  `json:"hop_seq"`
	PathIdx    int64  `json:"path_idx"`
	Seq        int64  `json:"seq"`
	ViaGroupID int64  `json:"via_group_id"`
	Strategy   string `json:"strategy"`
	Weight     int64  `json:"weight"`
}

type forwardChainInput struct {
	ID                  int64              `json:"id"`
	Name                string             `json:"name"`
	PortRangeStart      int64              `json:"port_range_start"`
	PortRangeEnd        int64              `json:"port_range_end"`
	DNSDomain           string             `json:"dns_domain"`
	DNSDomainV6         string             `json:"dns_domain_v6"`
	DNSProviderID       int64              `json:"dns_provider_id"`
	Engine              string             `json:"engine"`
	ClientIPPassthrough *bool              `json:"client_ip_passthrough"`
	Sticky              *bool              `json:"sticky"`
	CanvasLayout        json.RawMessage    `json:"canvas_layout"`
	SortOrder           *int64             `json:"sort_order"`
	Hops                []forwardHopInput  `json:"hops"`
	GroupIDs            []int64            `json:"group_ids"`
	Paths               []forwardPathInput `json:"paths"`
}

func (s *forwardChainService) handleListForwardChainsAndGroups(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	chains, err := s.queryForwardChains(ctx)
	if err != nil {
		return nil, internalError(err)
	}
	groups, err := s.queryForwardGroups(ctx)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"chains": chains,
		"groups": groups,
	}, nil
}

func (s *forwardChainService) handleForwardOverview(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	chains, err := s.queryForwardChains(ctx)
	if err != nil {
		return nil, internalError(err)
	}
	for i, ch := range chains {
		cid, _ := ch["id"].(int64)
		hops, _ := s.queryChainHops(ctx, cid)
		nodes, _ := s.queryChainNodes(ctx, cid)
		ch["hops"] = hops
		ch["nodes"] = nodes
		chains[i] = ch
	}
	return map[string]any{"chains": chains}, nil
}

func (s *forwardChainService) handleForwardCanvasList(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	chainID := extractParamInt64(req, 0, "chain_id")
	groups, err := s.queryForwardGroups(ctx)
	if err != nil {
		return nil, internalError(err)
	}
	if chainID > 0 {
		detail, err := s.buildChainDetail(ctx, chainID)
		if err != nil {
			return nil, err
		}
		detail["groups"] = groups
		return detail, nil
	}
	chains, err := s.queryForwardChains(ctx)
	if err != nil {
		return nil, internalError(err)
	}
	var firstChain any
	if len(chains) > 0 {
		firstChain = chains[0]
	}
	return map[string]any{
		"chain":  firstChain,
		"chains": chains,
		"groups": groups,
	}, nil
}

func (s *forwardChainService) handleGetForwardChainDetail(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	if chainID <= 0 {
		return nil, badRequest("chain_id is required")
	}
	ctx := reqContext(req)
	detail, err := s.buildChainDetail(ctx, chainID)
	if err != nil {
		return nil, err
	}
	groups, err := s.queryForwardGroups(ctx)
	if err != nil {
		return nil, internalError(err)
	}
	detail["groups"] = groups
	return detail, nil
}

func (s *forwardChainService) handleGetForwardChainOverview(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	if chainID <= 0 {
		return nil, badRequest("chain_id is required")
	}
	ctx := reqContext(req)
	detail, err := s.buildChainDetail(ctx, chainID)
	if err != nil {
		return nil, err
	}
	metrics, err := s.queryChainHopMetrics(ctx, chainID)
	if err != nil {
		return nil, internalError(err)
	}
	detail["hop_metrics"] = metrics
	return detail, nil
}

func (s *forwardChainService) handleCreateForwardChain(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in forwardChainInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, badRequest("name is required")
	}
	if err := validatePortRange(in.PortRangeStart, in.PortRangeEnd); err != nil {
		return nil, err
	}

	ctx := reqContext(req)
	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, internalError(err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
		INSERT INTO forward_chains (
			name, port_range_start, port_range_end, dns_domain, dns_domain_v6,
			dns_provider_id, engine, client_ip_passthrough, sticky, canvas_layout, sort_order
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		name, in.PortRangeStart, in.PortRangeEnd, strings.TrimSpace(in.DNSDomain), strings.TrimSpace(in.DNSDomainV6),
		in.DNSProviderID, strings.TrimSpace(in.Engine), boolToInt(in.ClientIPPassthrough),
		boolToInt(in.Sticky), rawJSONOrEmpty(in.CanvasLayout), ptrInt64(in.SortOrder, 0),
	)
	if err != nil {
		return nil, internalError(err)
	}
	chainID, _ := res.LastInsertId()

	if err := replaceChainHopsTx(ctx, tx, chainID, in.Hops, in.GroupIDs); err != nil {
		return nil, internalError(err)
	}
	if err := replaceChainPathsTx(ctx, tx, chainID, in.Paths); err != nil {
		return nil, internalError(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, internalError(err)
	}
	return rpc.Created(map[string]any{"id": chainID, "name": name}), nil
}

type createChainFromGroupsInput struct {
	Name        string         `json:"name"`
	GroupIDs    []int64        `json:"group_ids"`
	ServerAddrs map[string]any `json:"server_addrs"`
}

func (s *forwardChainService) handleCreateForwardChainFromGroups(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in createChainFromGroupsInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, badRequest("name is required")
	}

	ctx := reqContext(req)
	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, internalError(err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `INSERT INTO forward_chains (name) VALUES (?)`, name)
	if err != nil {
		return nil, internalError(err)
	}
	chainID, _ := res.LastInsertId()

	if err := replaceChainHopsTx(ctx, tx, chainID, nil, in.GroupIDs); err != nil {
		return nil, internalError(err)
	}
	for sidStr, rawAddr := range in.ServerAddrs {
		sid, err := strconv.ParseInt(strings.TrimSpace(sidStr), 10, 64)
		if err != nil || sid <= 0 {
			continue
		}
		addrStr := strings.TrimSpace(anyToString(rawAddr))
		if addrStr == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO forward_chain_server_addrs (chain_id, server_id, manual_addr, updated_at)
			VALUES (?, ?, ?, CURRENT_TIMESTAMP)
			ON CONFLICT(chain_id, server_id) DO UPDATE SET
				manual_addr = excluded.manual_addr,
				updated_at = CURRENT_TIMESTAMP`,
			chainID, sid, addrStr,
		); err != nil {
			return nil, internalError(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, internalError(err)
	}
	return rpc.Created(map[string]any{"id": chainID, "name": name}), nil
}

func (s *forwardChainService) handleUpdateForwardChain(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in forwardChainInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	if chainID <= 0 {
		chainID = in.ID
	}
	if chainID <= 0 {
		return nil, badRequest("chain_id is required")
	}
	if err := validatePortRange(in.PortRangeStart, in.PortRangeEnd); err != nil {
		return nil, err
	}

	ctx := reqContext(req)
	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, internalError(err)
	}
	defer func() { _ = tx.Rollback() }()

	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT 1 FROM forward_chains WHERE id = ?`, chainID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("forward chain not found")
		}
		return nil, internalError(err)
	}

	if strings.TrimSpace(in.Name) != "" {
		if _, err := tx.ExecContext(ctx, `UPDATE forward_chains SET name = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			strings.TrimSpace(in.Name), chainID); err != nil {
			return nil, internalError(err)
		}
	}
	if in.PortRangeStart > 0 || in.PortRangeEnd > 0 {
		if _, err := tx.ExecContext(ctx, `UPDATE forward_chains SET port_range_start = ?, port_range_end = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			in.PortRangeStart, in.PortRangeEnd, chainID); err != nil {
			return nil, internalError(err)
		}
	}
	if in.DNSDomain != "" || in.DNSDomainV6 != "" || in.DNSProviderID > 0 {
		if _, err := tx.ExecContext(ctx, `UPDATE forward_chains SET dns_domain = ?, dns_domain_v6 = ?, dns_provider_id = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			strings.TrimSpace(in.DNSDomain), strings.TrimSpace(in.DNSDomainV6), in.DNSProviderID, chainID); err != nil {
			return nil, internalError(err)
		}
	}
	if strings.TrimSpace(in.Engine) != "" {
		if _, err := tx.ExecContext(ctx, `UPDATE forward_chains SET engine = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			strings.TrimSpace(in.Engine), chainID); err != nil {
			return nil, internalError(err)
		}
	}
	if in.ClientIPPassthrough != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE forward_chains SET client_ip_passthrough = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			boolToInt(in.ClientIPPassthrough), chainID); err != nil {
			return nil, internalError(err)
		}
	}
	if in.Sticky != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE forward_chains SET sticky = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			boolToInt(in.Sticky), chainID); err != nil {
			return nil, internalError(err)
		}
	}
	if len(in.Hops) > 0 || len(in.GroupIDs) > 0 {
		if err := replaceChainHopsTx(ctx, tx, chainID, in.Hops, in.GroupIDs); err != nil {
			return nil, internalError(err)
		}
	}
	if len(in.Paths) > 0 {
		if err := replaceChainPathsTx(ctx, tx, chainID, in.Paths); err != nil {
			return nil, internalError(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"id": chainID, "updated": true}, nil
}

func (s *forwardChainService) handleSaveForwardChainConfig(req *rpc.Request) (any, error) {
	return s.handleUpdateForwardChain(req)
}

func (s *forwardChainService) handleUpdateForwardChainGroups(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	if chainID <= 0 {
		return nil, badRequest("chain_id is required")
	}
	var in struct {
		Name     string  `json:"name"`
		GroupIDs []int64 `json:"group_ids"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}

	ctx := reqContext(req)
	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, internalError(err)
	}
	defer func() { _ = tx.Rollback() }()

	if strings.TrimSpace(in.Name) != "" {
		res, err := tx.ExecContext(ctx, `UPDATE forward_chains SET name = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			strings.TrimSpace(in.Name), chainID)
		if err != nil {
			return nil, internalError(err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil, notFound("forward chain not found")
		}
	}
	if err := replaceChainHopsTx(ctx, tx, chainID, nil, in.GroupIDs); err != nil {
		return nil, internalError(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"id": chainID, "warnings": []string{}}, nil
}

func (s *forwardChainService) handleUpdateForwardChainCanvas(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	if chainID <= 0 {
		return nil, badRequest("chain_id is required")
	}
	var payload json.RawMessage
	if req != nil && len(req.Params) > 0 {
		payload = req.Params
	} else {
		payload = json.RawMessage(`{}`)
	}

	ctx := reqContext(req)
	res, err := s.Store.DB.ExecContext(ctx, `
		UPDATE forward_chains SET canvas_layout = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		string(payload), chainID,
	)
	if err != nil {
		return nil, internalError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, notFound("forward chain not found")
	}
	return map[string]any{"id": chainID, "saved": true}, nil
}

func (s *forwardChainService) handleReorderForwardChains(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		IDs []int64 `json:"ids"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, internalError(err)
	}
	defer func() { _ = tx.Rollback() }()

	for i, id := range in.IDs {
		if _, err := tx.ExecContext(ctx, `UPDATE forward_chains SET sort_order = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, i, id); err != nil {
			return nil, internalError(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"reordered": len(in.IDs)}, nil
}

func (s *forwardChainService) handleDeleteForwardChain(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	if chainID <= 0 {
		var in struct {
			ID int64 `json:"id"`
		}
		if err := decodeBody(req, &in); err == nil && in.ID > 0 {
			chainID = in.ID
		}
	}
	if chainID <= 0 {
		return nil, badRequest("chain_id is required")
	}

	ctx := reqContext(req)
	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, internalError(err)
	}
	defer func() { _ = tx.Rollback() }()

	childDeletes := []string{
		`DELETE FROM forward_chain_hops WHERE chain_id = ?`,
		`DELETE FROM forward_chain_paths WHERE chain_id = ?`,
		`DELETE FROM forward_chain_nodes WHERE chain_id = ?`,
		`DELETE FROM forward_chain_server_addrs WHERE chain_id = ?`,
		`DELETE FROM forward_chain_port_ranges WHERE chain_id = ?`,
		`DELETE FROM forward_hop_ports WHERE chain_id = ?`,
	}
	for _, stmt := range childDeletes {
		if _, err := tx.ExecContext(ctx, stmt, chainID); err != nil {
			return nil, internalError(err)
		}
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM forward_chains WHERE id = ?`, chainID)
	if err != nil {
		return nil, internalError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, notFound("forward chain not found")
	}
	if err := tx.Commit(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"deleted": true, "id": chainID}, nil
}

func (s *forwardChainService) handleCreateForwardChainNode(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	var in struct {
		ChainID            int64   `json:"chain_id"`
		NodeID             int64   `json:"node_id"`
		ExistingNodeID     int64   `json:"existing_node_id"`
		Port               int64   `json:"port"`
		Protocol           string  `json:"protocol"`
		RelayProtocol      string  `json:"relay_protocol"`
		TerminusAddr       string  `json:"terminus_addr"`
		PinnedExitServerID int64   `json:"pinned_exit_server_id"`
		RateLimitMbps      float64 `json:"rate_limit_mbps"`
		ConnLimit          int64   `json:"conn_limit"`
		IPLimit            int64   `json:"ip_limit"`
		OwnerUsername      string  `json:"owner_username"`
		BillingAssignID    int64   `json:"billing_assignment_id"`
		QuotaAssignID      int64   `json:"quota_assignment_id"`
		ServerID           int64   `json:"server_id"`
		ListenPort         int64   `json:"listen_port"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if chainID <= 0 {
		chainID = in.ChainID
	}
	if chainID <= 0 {
		return nil, badRequest("chain_id is required")
	}
	nodeID := in.NodeID
	if nodeID <= 0 {
		nodeID = in.ExistingNodeID
	}
	if in.Port <= 0 || in.Port > 65535 {
		return nil, badRequest("port must be between 1 and 65535")
	}
	proto := strings.TrimSpace(in.Protocol)
	if proto == "" {
		proto = strings.TrimSpace(in.RelayProtocol)
	}
	if proto == "" {
		proto = "tcp"
	}

	ctx := reqContext(req)
	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, internalError(err)
	}
	defer func() { _ = tx.Rollback() }()

	if nodeID > 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO forward_chain_nodes (
				node_id, chain_id, port, terminus_addr, protocol, pinned_exit_server_id,
				rate_limit_mbps, conn_limit, ip_limit, owner_username, billing_assignment_id, quota_assignment_id
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(node_id) DO UPDATE SET
				chain_id = excluded.chain_id,
				port = excluded.port,
				terminus_addr = excluded.terminus_addr,
				protocol = excluded.protocol,
				pinned_exit_server_id = excluded.pinned_exit_server_id,
				rate_limit_mbps = excluded.rate_limit_mbps,
				conn_limit = excluded.conn_limit,
				ip_limit = excluded.ip_limit,
				owner_username = excluded.owner_username,
				billing_assignment_id = excluded.billing_assignment_id,
				quota_assignment_id = excluded.quota_assignment_id`,
			nodeID, chainID, in.Port, strings.TrimSpace(in.TerminusAddr), proto, in.PinnedExitServerID,
			in.RateLimitMbps, in.ConnLimit, in.IPLimit, strings.TrimSpace(in.OwnerUsername),
			in.BillingAssignID, in.QuotaAssignID,
		); err != nil {
			return nil, internalError(err)
		}
	} else {
		res, err := tx.ExecContext(ctx, `
			INSERT INTO forward_chain_nodes (
				chain_id, port, terminus_addr, protocol, pinned_exit_server_id,
				rate_limit_mbps, conn_limit, ip_limit, owner_username, billing_assignment_id, quota_assignment_id
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			chainID, in.Port, strings.TrimSpace(in.TerminusAddr), proto, in.PinnedExitServerID,
			in.RateLimitMbps, in.ConnLimit, in.IPLimit, strings.TrimSpace(in.OwnerUsername),
			in.BillingAssignID, in.QuotaAssignID,
		)
		if err != nil {
			return nil, internalError(err)
		}
		nodeID, _ = res.LastInsertId()
	}

	if in.ServerID > 0 && in.ListenPort > 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO forward_hop_ports (chain_id, entry_port, server_id, listen_port, created_unix)
			VALUES (?, ?, ?, ?, strftime('%s','now'))
			ON CONFLICT(chain_id, entry_port, server_id) DO UPDATE SET
				listen_port = excluded.listen_port`,
			chainID, in.Port, in.ServerID, in.ListenPort,
		); err != nil {
			return nil, internalError(err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, internalError(err)
	}
	return rpc.Created(map[string]any{
		"node": map[string]any{
			"node_id":  nodeID,
			"chain_id": chainID,
			"port":     in.Port,
			"protocol": proto,
		},
		"count":    1,
		"warnings": []string{},
	}), nil
}

func (s *forwardChainService) handleListForwardServerAddrs(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	if chainID <= 0 {
		return nil, badRequest("chain_id is required")
	}
	ctx := reqContext(req)
	addrs, err := s.queryChainServerAddrs(ctx, chainID)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"servers": addrs}, nil
}

func (s *forwardChainService) handleGetForwardServerAddr(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	serverID := extractParamInt64(req, 1, "server_id")
	if chainID <= 0 || serverID <= 0 {
		return nil, badRequest("chain_id and server_id are required")
	}
	ctx := reqContext(req)
	row := s.Store.DB.QueryRowContext(ctx, `
		SELECT chain_id, server_id, manual_addr, probes, updated_at, family, bind_addr, entry_mode, entry_addr
		FROM forward_chain_server_addrs
		WHERE chain_id = ? AND server_id = ?`, chainID, serverID)
	var cid, sid int64
	var manualAddr, probes, updatedAt, family, bindAddr, entryMode, entryAddr string
	if err := row.Scan(&cid, &sid, &manualAddr, &probes, &updatedAt, &family, &bindAddr, &entryMode, &entryAddr); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return map[string]any{
				"chain_id":  chainID,
				"server_id": serverID,
				"warning":   "",
			}, nil
		}
		return nil, internalError(err)
	}
	return map[string]any{
		"chain_id":    cid,
		"server_id":   sid,
		"manual_addr": manualAddr,
		"probes":      probes,
		"updated_at":  updatedAt,
		"family":      family,
		"bind_addr":   bindAddr,
		"entry_mode":  entryMode,
		"entry_addr":  entryAddr,
		"warning":     "",
	}, nil
}

func (s *forwardChainService) handleUpsertForwardServerAddr(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	serverID := extractParamInt64(req, 1, "server_id")
	var in struct {
		ChainID    int64  `json:"chain_id"`
		ServerID   int64  `json:"server_id"`
		ManualAddr string `json:"manual_addr"`
		Probes     string `json:"probes"`
		Family     string `json:"family"`
		BindAddr   string `json:"bind_addr"`
		EntryMode  string `json:"entry_mode"`
		EntryAddr  string `json:"entry_addr"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if chainID <= 0 {
		chainID = in.ChainID
	}
	if serverID <= 0 {
		serverID = in.ServerID
	}
	if chainID <= 0 || serverID <= 0 {
		return nil, badRequest("chain_id and server_id are required")
	}
	ctx := reqContext(req)
	if _, err := s.Store.DB.ExecContext(ctx, `
		INSERT INTO forward_chain_server_addrs (
			chain_id, server_id, manual_addr, probes, updated_at, family, bind_addr, entry_mode, entry_addr
		) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, ?, ?, ?, ?)
		ON CONFLICT(chain_id, server_id) DO UPDATE SET
			manual_addr = excluded.manual_addr,
			probes = excluded.probes,
			updated_at = CURRENT_TIMESTAMP,
			family = excluded.family,
			bind_addr = excluded.bind_addr,
			entry_mode = excluded.entry_mode,
			entry_addr = excluded.entry_addr`,
		chainID, serverID, strings.TrimSpace(in.ManualAddr), strings.TrimSpace(in.Probes),
		strings.TrimSpace(in.Family), strings.TrimSpace(in.BindAddr),
		strings.TrimSpace(in.EntryMode), strings.TrimSpace(in.EntryAddr),
	); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"chain_id":    chainID,
		"server_id":   serverID,
		"manual_addr": strings.TrimSpace(in.ManualAddr),
		"warning":     "",
		"moved_nodes": 0,
	}, nil
}

func (s *forwardChainService) handleListForwardPortRanges(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	if chainID <= 0 {
		return nil, badRequest("chain_id is required")
	}
	ctx := reqContext(req)
	ranges, err := s.queryChainPortRanges(ctx, chainID)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"servers": ranges}, nil
}

func (s *forwardChainService) handleUpsertForwardPortRange(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	serverID := extractParamInt64(req, 1, "server_id")
	var in struct {
		ChainID  int64 `json:"chain_id"`
		ServerID int64 `json:"server_id"`
		PortMin  int64 `json:"port_min"`
		PortMax  int64 `json:"port_max"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if chainID <= 0 {
		chainID = in.ChainID
	}
	if serverID <= 0 {
		serverID = in.ServerID
	}
	if chainID <= 0 || serverID <= 0 {
		return nil, badRequest("chain_id and server_id are required")
	}
	if err := validatePortRange(in.PortMin, in.PortMax); err != nil {
		return nil, err
	}

	ctx := reqContext(req)
	if _, err := s.Store.DB.ExecContext(ctx, `
		INSERT INTO forward_chain_port_ranges (chain_id, server_id, port_min, port_max)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(chain_id, server_id) DO UPDATE SET
			port_min = excluded.port_min,
			port_max = excluded.port_max`,
		chainID, serverID, in.PortMin, in.PortMax,
	); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"chain_id":  chainID,
		"server_id": serverID,
		"port_min":  in.PortMin,
		"port_max":  in.PortMax,
		"warning":   "",
	}, nil
}

func (s *forwardChainService) handleGetForwardPathStatus(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	if chainID <= 0 {
		return nil, badRequest("chain_id is required")
	}
	ctx := reqContext(req)
	paths, err := s.queryChainPaths(ctx, chainID)
	if err != nil {
		return nil, internalError(err)
	}
	metrics, err := s.queryChainHopMetrics(ctx, chainID)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"decisions":   paths,
		"hop_metrics": metrics,
	}, nil
}

func (s *forwardChainService) handleListForwardGroups(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	groups, err := s.queryForwardGroups(ctx)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"groups":         groups,
		"forward_groups": groups,
	}, nil
}

type groupMemberInput struct {
	ServerID int64  `json:"server_id"`
	Weight   int64  `json:"weight"`
	Seq      int64  `json:"seq"`
	DNSLine  string `json:"dns_line"`
}

func (s *forwardChainService) handleCreateForwardGroup(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		Name               string             `json:"name"`
		BalanceStrategy    string             `json:"balance_strategy"`
		DNSDomain          string             `json:"dns_domain"`
		DNSProviderID      int64              `json:"dns_provider_id"`
		FailoverEnabled    *bool              `json:"failover_enabled"`
		OfflineMsThreshold int64              `json:"offline_ms_threshold"`
		TrafficMultiplier  float64            `json:"traffic_multiplier"`
		Members            []groupMemberInput `json:"members"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, badRequest("name is required")
	}
	strategy := strings.TrimSpace(in.BalanceStrategy)
	if strategy == "" {
		strategy = "round_robin"
	}
	mult := in.TrafficMultiplier
	if mult == 0 {
		mult = 1
	}

	ctx := reqContext(req)
	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, internalError(err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
		INSERT INTO forward_groups (
			name, balance_strategy, dns_domain, dns_provider_id,
			failover_enabled, offline_ms_threshold, traffic_multiplier
		) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		name, strategy, strings.TrimSpace(in.DNSDomain), in.DNSProviderID,
		boolToIntDefault(in.FailoverEnabled, true), in.OfflineMsThreshold, mult,
	)
	if err != nil {
		return nil, internalError(err)
	}
	groupID, _ := res.LastInsertId()

	for i, m := range in.Members {
		if m.ServerID <= 0 {
			continue
		}
		weight := m.Weight
		if weight <= 0 {
			weight = 1
		}
		seq := m.Seq
		if seq == 0 {
			seq = int64(i)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO forward_group_members (group_id, server_id, weight, seq, dns_line)
			VALUES (?, ?, ?, ?, ?)
			ON CONFLICT(group_id, server_id) DO UPDATE SET
				weight = excluded.weight,
				seq = excluded.seq,
				dns_line = excluded.dns_line`,
			groupID, m.ServerID, weight, seq, strings.TrimSpace(m.DNSLine),
		); err != nil {
			return nil, internalError(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, internalError(err)
	}
	return rpc.Created(map[string]any{"id": groupID, "name": name}), nil
}

func (s *forwardChainService) handleApplyForwardChain(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	if chainID <= 0 {
		return nil, badRequest("chain_id is required")
	}
	ctx := reqContext(req)
	serverIDs, err := s.collectChainServerIDs(ctx, chainID)
	if err != nil {
		return nil, internalError(err)
	}
	if s.syncHook != nil {
		res, syncErr := s.syncHook(ctx, serverIDs, chainID)
		if syncErr != nil {
			return map[string]any{
				"chain_id":   chainID,
				"server_ids": serverIDs,
				"results":    res,
				"error":      syncErr.Error(),
			}, nil
		}
		return map[string]any{
			"chain_id":   chainID,
			"server_ids": serverIDs,
			"results":    res,
		}, nil
	}
	results := make([]map[string]any, 0, len(serverIDs))
	for _, sid := range serverIDs {
		results = append(results, map[string]any{
			"server_id": sid,
			"status":    "queued",
		})
	}
	return map[string]any{
		"chain_id":   chainID,
		"server_ids": serverIDs,
		"results":    results,
	}, nil
}

// --- User scope handlers (¤) ---

func (s *forwardChainService) handleUserForwardOverview(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	chains, err := s.queryForwardChains(ctx)
	if err != nil {
		return nil, internalError(err)
	}
	rows, err := s.Store.DB.QueryContext(ctx, `
		SELECT node_id, chain_id, port, created_at, terminus_addr, protocol,
		       pinned_exit_server_id, rate_limit_mbps, conn_limit, ip_limit, owner_username
		FROM forward_chain_nodes
		WHERE owner_username = ?
		ORDER BY node_id ASC`, req.Session.Username)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	nodes := make([]map[string]any, 0)
	for rows.Next() {
		var nodeID, chainID, port, pinnedExit, connLimit, ipLimit int64
		var createdAt, terminusAddr, proto, owner string
		var rateLimit float64
		if err := rows.Scan(&nodeID, &chainID, &port, &createdAt, &terminusAddr, &proto,
			&pinnedExit, &rateLimit, &connLimit, &ipLimit, &owner); err != nil {
			return nil, internalError(err)
		}
		nodes = append(nodes, map[string]any{
			"node_id":               nodeID,
			"chain_id":              chainID,
			"port":                  port,
			"created_at":            createdAt,
			"terminus_addr":         terminusAddr,
			"protocol":              proto,
			"pinned_exit_server_id": pinnedExit,
			"rate_limit_mbps":       rateLimit,
			"conn_limit":            connLimit,
			"ip_limit":              ipLimit,
			"owner_username":        owner,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"chains": chains,
		"nodes":  nodes,
	}, nil
}

func (s *forwardChainService) handleUserForwardDetail(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "node_id")
	if nodeID <= 0 {
		return nil, badRequest("node_id is required")
	}
	ctx := reqContext(req)
	var cid, port, pinnedExit, connLimit, ipLimit int64
	var createdAt, terminusAddr, proto, owner string
	var rateLimit float64
	err := s.Store.DB.QueryRowContext(ctx, `
		SELECT chain_id, port, created_at, terminus_addr, protocol,
		       pinned_exit_server_id, rate_limit_mbps, conn_limit, ip_limit, owner_username
		FROM forward_chain_nodes WHERE node_id = ?`, nodeID).
		Scan(&cid, &port, &createdAt, &terminusAddr, &proto, &pinnedExit, &rateLimit, &connLimit, &ipLimit, &owner)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("forward node not found")
		}
		return nil, internalError(err)
	}
	if !strings.EqualFold(req.Session.Role, "admin") && owner != req.Session.Username {
		return nil, rpc.NewStatusError(403, map[string]any{"error": "forbidden"})
	}
	return map[string]any{
		"node_id":               nodeID,
		"chain_id":              cid,
		"port":                  port,
		"created_at":            createdAt,
		"terminus_addr":         terminusAddr,
		"protocol":              proto,
		"pinned_exit_server_id": pinnedExit,
		"rate_limit_mbps":       rateLimit,
		"conn_limit":            connLimit,
		"ip_limit":              ipLimit,
		"owner_username":        owner,
	}, nil
}

func (s *forwardChainService) handleUserCreateForward(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		ChainID      int64  `json:"chain_id"`
		NodeID       int64  `json:"node_id"`
		TerminusAddr string `json:"terminus_addr"`
		Name         string `json:"name"`
		Protocol     string `json:"protocol"`
		Port         int64  `json:"port"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ChainID <= 0 {
		return nil, badRequest("chain_id is required")
	}
	if in.Port <= 0 || in.Port > 65535 {
		return nil, badRequest("port must be between 1 and 65535")
	}
	proto := strings.TrimSpace(in.Protocol)
	if proto == "" {
		proto = "tcp"
	}

	ctx := reqContext(req)
	var exists int
	if err := s.Store.DB.QueryRowContext(ctx, `SELECT 1 FROM forward_chains WHERE id = ?`, in.ChainID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("forward chain not found")
		}
		return nil, internalError(err)
	}

	var nodeID int64
	if in.NodeID > 0 {
		if _, err := s.Store.DB.ExecContext(ctx, `
			INSERT INTO forward_chain_nodes (node_id, chain_id, port, terminus_addr, protocol, owner_username)
			VALUES (?, ?, ?, ?, ?, ?)`,
			in.NodeID, in.ChainID, in.Port, strings.TrimSpace(in.TerminusAddr), proto, req.Session.Username,
		); err != nil {
			return nil, internalError(err)
		}
		nodeID = in.NodeID
	} else {
		res, err := s.Store.DB.ExecContext(ctx, `
			INSERT INTO forward_chain_nodes (chain_id, port, terminus_addr, protocol, owner_username)
			VALUES (?, ?, ?, ?, ?)`,
			in.ChainID, in.Port, strings.TrimSpace(in.TerminusAddr), proto, req.Session.Username,
		)
		if err != nil {
			return nil, internalError(err)
		}
		nodeID, _ = res.LastInsertId()
	}
	return rpc.Created(map[string]any{
		"node_id":  nodeID,
		"chain_id": in.ChainID,
		"port":     in.Port,
		"protocol": proto,
	}), nil
}

func (s *forwardChainService) handleUserDeleteForward(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "node_id")
	if nodeID <= 0 {
		return nil, badRequest("node_id is required")
	}
	ctx := reqContext(req)
	var res sql.Result
	var err error
	if strings.EqualFold(req.Session.Role, "admin") {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM forward_chain_nodes WHERE node_id = ?`, nodeID)
	} else {
		res, err = s.Store.DB.ExecContext(ctx, `DELETE FROM forward_chain_nodes WHERE node_id = ? AND owner_username = ?`,
			nodeID, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, notFound("forward node not found")
	}
	return map[string]any{"deleted": true, "node_id": nodeID}, nil
}

func (s *forwardChainService) handleUserSuggestForwardPort(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	chainID := extractParamInt64(req, 0, "chain_id")
	if chainID <= 0 {
		return nil, badRequest("chain_id is required")
	}
	ctx := reqContext(req)
	var startPort, endPort int64
	err := s.Store.DB.QueryRowContext(ctx, `SELECT port_range_start, port_range_end FROM forward_chains WHERE id = ?`, chainID).
		Scan(&startPort, &endPort)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("forward chain not found")
		}
		return nil, internalError(err)
	}
	if startPort <= 0 {
		startPort = 10000
	}
	if endPort < startPort {
		endPort = 60000
	}

	rows, err := s.Store.DB.QueryContext(ctx, `SELECT port FROM forward_chain_nodes WHERE chain_id = ?`, chainID)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	used := make(map[int64]bool)
	for rows.Next() {
		var p int64
		if err := rows.Scan(&p); err == nil {
			used[p] = true
		}
	}
	for p := startPort; p <= endPort; p++ {
		if !used[p] {
			return map[string]any{"port": p, "chain_id": chainID}, nil
		}
	}
	return nil, rpc.NewStatusError(409, map[string]any{"error": "no available port in range"})
}

// --- Internal query helpers ---

func (s *forwardChainService) queryForwardChains(ctx context.Context) ([]map[string]any, error) {
	rows, err := s.Store.DB.QueryContext(ctx, `
		SELECT id, name, created_at, updated_at, port_range_start, port_range_end,
		       dns_domain, dns_domain_v6, dns_provider_id, engine,
		       client_ip_passthrough, sticky, canvas_layout, sort_order
		FROM forward_chains
		ORDER BY sort_order ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]map[string]any, 0)
	for rows.Next() {
		var id, prStart, prEnd, dnsProv, passthrough, sticky, sortOrder int64
		var name, createdAt, updatedAt, dnsDom, dnsDomV6, engine, layout string
		if err := rows.Scan(&id, &name, &createdAt, &updatedAt, &prStart, &prEnd,
			&dnsDom, &dnsDomV6, &dnsProv, &engine, &passthrough, &sticky, &layout, &sortOrder); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{
			"id":                    id,
			"name":                  name,
			"created_at":            createdAt,
			"updated_at":            updatedAt,
			"port_range_start":      prStart,
			"port_range_end":        prEnd,
			"dns_domain":            dnsDom,
			"dns_domain_v6":         dnsDomV6,
			"dns_provider_id":       dnsProv,
			"engine":                engine,
			"client_ip_passthrough": passthrough != 0,
			"sticky":                sticky != 0,
			"canvas_layout":         layout,
			"sort_order":            sortOrder,
		})
	}
	return out, rows.Err()
}

func (s *forwardChainService) buildChainDetail(ctx context.Context, chainID int64) (map[string]any, error) {
	row := s.Store.DB.QueryRowContext(ctx, `
		SELECT id, name, created_at, updated_at, port_range_start, port_range_end,
		       dns_domain, dns_domain_v6, dns_provider_id, engine,
		       client_ip_passthrough, sticky, canvas_layout, sort_order
		FROM forward_chains WHERE id = ?`, chainID)
	var id, prStart, prEnd, dnsProv, passthrough, sticky, sortOrder int64
	var name, createdAt, updatedAt, dnsDom, dnsDomV6, engine, layout string
	if err := row.Scan(&id, &name, &createdAt, &updatedAt, &prStart, &prEnd,
		&dnsDom, &dnsDomV6, &dnsProv, &engine, &passthrough, &sticky, &layout, &sortOrder); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("forward chain not found")
		}
		return nil, internalError(err)
	}
	hops, err := s.queryChainHops(ctx, chainID)
	if err != nil {
		return nil, internalError(err)
	}
	paths, err := s.queryChainPaths(ctx, chainID)
	if err != nil {
		return nil, internalError(err)
	}
	nodes, err := s.queryChainNodes(ctx, chainID)
	if err != nil {
		return nil, internalError(err)
	}
	addrs, err := s.queryChainServerAddrs(ctx, chainID)
	if err != nil {
		return nil, internalError(err)
	}
	ranges, err := s.queryChainPortRanges(ctx, chainID)
	if err != nil {
		return nil, internalError(err)
	}
	hopPorts, err := s.queryChainHopPorts(ctx, chainID)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"chain": map[string]any{
			"id":                    id,
			"name":                  name,
			"created_at":            createdAt,
			"updated_at":            updatedAt,
			"port_range_start":      prStart,
			"port_range_end":        prEnd,
			"dns_domain":            dnsDom,
			"dns_domain_v6":         dnsDomV6,
			"dns_provider_id":       dnsProv,
			"engine":                engine,
			"client_ip_passthrough": passthrough != 0,
			"sticky":                sticky != 0,
			"canvas_layout":         layout,
			"sort_order":            sortOrder,
		},
		"hops":         hops,
		"paths":        paths,
		"nodes":        nodes,
		"server_addrs": addrs,
		"port_ranges":  ranges,
		"hop_ports":    hopPorts,
	}, nil
}

func (s *forwardChainService) queryChainHops(ctx context.Context, chainID int64) ([]map[string]any, error) {
	rows, err := s.Store.DB.QueryContext(ctx, `
		SELECT chain_id, seq, group_id FROM forward_chain_hops WHERE chain_id = ? ORDER BY seq ASC`, chainID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	for rows.Next() {
		var cid, seq, gid int64
		if err := rows.Scan(&cid, &seq, &gid); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"chain_id": cid, "seq": seq, "group_id": gid})
	}
	return out, rows.Err()
}

func (s *forwardChainService) queryChainPaths(ctx context.Context, chainID int64) ([]map[string]any, error) {
	rows, err := s.Store.DB.QueryContext(ctx, `
		SELECT chain_id, hop_seq, path_idx, seq, via_group_id, strategy, weight
		FROM forward_chain_paths WHERE chain_id = ? ORDER BY hop_seq ASC, path_idx ASC, seq ASC`, chainID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	for rows.Next() {
		var cid, hopSeq, pathIdx, seq, viaGID, weight int64
		var strategy string
		if err := rows.Scan(&cid, &hopSeq, &pathIdx, &seq, &viaGID, &strategy, &weight); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{
			"chain_id":     cid,
			"hop_seq":      hopSeq,
			"path_idx":     pathIdx,
			"seq":          seq,
			"via_group_id": viaGID,
			"strategy":     strategy,
			"weight":       weight,
		})
	}
	return out, rows.Err()
}

func (s *forwardChainService) queryChainNodes(ctx context.Context, chainID int64) ([]map[string]any, error) {
	rows, err := s.Store.DB.QueryContext(ctx, `
		SELECT node_id, chain_id, port, created_at, terminus_addr, protocol,
		       pinned_exit_server_id, rate_limit_mbps, conn_limit, ip_limit,
		       owner_username, billing_assignment_id, quota_assignment_id
		FROM forward_chain_nodes WHERE chain_id = ? ORDER BY node_id ASC`, chainID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	for rows.Next() {
		var nodeID, cid, port, pinnedExit, connLimit, ipLimit, billID, quotaID int64
		var createdAt, terminusAddr, proto, owner string
		var rateLimit float64
		if err := rows.Scan(&nodeID, &cid, &port, &createdAt, &terminusAddr, &proto,
			&pinnedExit, &rateLimit, &connLimit, &ipLimit, &owner, &billID, &quotaID); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{
			"node_id":               nodeID,
			"chain_id":              cid,
			"port":                  port,
			"created_at":            createdAt,
			"terminus_addr":         terminusAddr,
			"protocol":              proto,
			"pinned_exit_server_id": pinnedExit,
			"rate_limit_mbps":       rateLimit,
			"conn_limit":            connLimit,
			"ip_limit":              ipLimit,
			"owner_username":        owner,
			"billing_assignment_id": billID,
			"quota_assignment_id":   quotaID,
		})
	}
	return out, rows.Err()
}

func (s *forwardChainService) queryChainServerAddrs(ctx context.Context, chainID int64) ([]map[string]any, error) {
	rows, err := s.Store.DB.QueryContext(ctx, `
		SELECT chain_id, server_id, manual_addr, probes, updated_at, family, bind_addr, entry_mode, entry_addr
		FROM forward_chain_server_addrs WHERE chain_id = ? ORDER BY server_id ASC`, chainID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	for rows.Next() {
		var cid, sid int64
		var manualAddr, probes, updatedAt, family, bindAddr, entryMode, entryAddr string
		if err := rows.Scan(&cid, &sid, &manualAddr, &probes, &updatedAt, &family, &bindAddr, &entryMode, &entryAddr); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{
			"chain_id":    cid,
			"server_id":   sid,
			"manual_addr": manualAddr,
			"probes":      probes,
			"updated_at":  updatedAt,
			"family":      family,
			"bind_addr":   bindAddr,
			"entry_mode":  entryMode,
			"entry_addr":  entryAddr,
		})
	}
	return out, rows.Err()
}

func (s *forwardChainService) queryChainPortRanges(ctx context.Context, chainID int64) ([]map[string]any, error) {
	rows, err := s.Store.DB.QueryContext(ctx, `
		SELECT chain_id, server_id, port_min, port_max
		FROM forward_chain_port_ranges WHERE chain_id = ? ORDER BY server_id ASC`, chainID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	for rows.Next() {
		var cid, sid, pMin, pMax int64
		if err := rows.Scan(&cid, &sid, &pMin, &pMax); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{
			"chain_id":  cid,
			"server_id": sid,
			"port_min":  pMin,
			"port_max":  pMax,
		})
	}
	return out, rows.Err()
}

func (s *forwardChainService) queryChainHopPorts(ctx context.Context, chainID int64) ([]map[string]any, error) {
	rows, err := s.Store.DB.QueryContext(ctx, `
		SELECT chain_id, entry_port, server_id, listen_port, created_unix
		FROM forward_hop_ports WHERE chain_id = ? ORDER BY entry_port ASC, server_id ASC`, chainID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	for rows.Next() {
		var cid, entryPort, sid, listenPort, createdUnix int64
		if err := rows.Scan(&cid, &entryPort, &sid, &listenPort, &createdUnix); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{
			"chain_id":     cid,
			"entry_port":   entryPort,
			"server_id":    sid,
			"listen_port":  listenPort,
			"created_unix": createdUnix,
		})
	}
	return out, rows.Err()
}

func (s *forwardChainService) queryChainHopMetrics(ctx context.Context, chainID int64) ([]map[string]any, error) {
	serverIDs, err := s.collectChainServerIDs(ctx, chainID)
	if err != nil {
		return nil, err
	}
	if len(serverIDs) == 0 {
		return []map[string]any{}, nil
	}
	placeholders := strings.Repeat("?,", len(serverIDs))
	placeholders = strings.TrimSuffix(placeholders, ",")
	args := make([]any, 0, len(serverIDs))
	for _, sid := range serverIDs {
		args = append(args, sid)
	}
	rows, err := s.Store.DB.QueryContext(ctx, `
		SELECT id, server_id, rule_id, upstream_addr, healthy, rtt_ms, loss_permille, jitter_ms, bytes_up, bytes_down, at
		FROM forward_hop_metrics
		WHERE server_id IN (`+placeholders+`)
		ORDER BY id DESC LIMIT 200`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	for rows.Next() {
		var id, sid, healthy, rttMs, loss, jitter, bytesUp, bytesDown int64
		var ruleID, upstream, at string
		if err := rows.Scan(&id, &sid, &ruleID, &upstream, &healthy, &rttMs, &loss, &jitter, &bytesUp, &bytesDown, &at); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{
			"id":            id,
			"server_id":     sid,
			"rule_id":       ruleID,
			"upstream_addr": upstream,
			"healthy":       healthy != 0,
			"rtt_ms":        rttMs,
			"loss_permille": loss,
			"jitter_ms":     jitter,
			"bytes_up":      bytesUp,
			"bytes_down":    bytesDown,
			"at":            at,
		})
	}
	return out, rows.Err()
}

func (s *forwardChainService) queryForwardGroups(ctx context.Context) ([]map[string]any, error) {
	rows, err := s.Store.DB.QueryContext(ctx, `
		SELECT id, name, balance_strategy, dns_domain, dns_provider_id,
		       failover_enabled, offline_ms_threshold, created_at, updated_at, traffic_multiplier
		FROM forward_groups ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := make([]map[string]any, 0)
	for rows.Next() {
		var id, dnsProv, failover, offlineMs int64
		var name, strategy, dnsDom, createdAt, updatedAt string
		var mult float64
		if err := rows.Scan(&id, &name, &strategy, &dnsDom, &dnsProv, &failover, &offlineMs, &createdAt, &updatedAt, &mult); err != nil {
			return nil, err
		}
		groups = append(groups, map[string]any{
			"id":                   id,
			"name":                 name,
			"balance_strategy":     strategy,
			"dns_domain":           dnsDom,
			"dns_provider_id":      dnsProv,
			"failover_enabled":     failover != 0,
			"offline_ms_threshold": offlineMs,
			"created_at":           createdAt,
			"updated_at":           updatedAt,
			"traffic_multiplier":   mult,
			"members":              []map[string]any{},
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	mRows, err := s.Store.DB.QueryContext(ctx, `
		SELECT group_id, server_id, weight, seq, dns_line
		FROM forward_group_members ORDER BY group_id ASC, seq ASC, server_id ASC`)
	if err != nil {
		return nil, err
	}
	defer mRows.Close()
	byGroup := make(map[int64][]map[string]any)
	for mRows.Next() {
		var gid, sid, weight, seq int64
		var dnsLine string
		if err := mRows.Scan(&gid, &sid, &weight, &seq, &dnsLine); err != nil {
			return nil, err
		}
		byGroup[gid] = append(byGroup[gid], map[string]any{
			"group_id":  gid,
			"server_id": sid,
			"weight":    weight,
			"seq":       seq,
			"dns_line":  dnsLine,
		})
	}
	if err := mRows.Err(); err != nil {
		return nil, err
	}
	for i, g := range groups {
		gid, _ := g["id"].(int64)
		if members, ok := byGroup[gid]; ok {
			g["members"] = members
			groups[i] = g
		}
	}
	return groups, nil
}

func (s *forwardChainService) collectChainServerIDs(ctx context.Context, chainID int64) ([]int64, error) {
	seen := make(map[int64]bool)
	queries := []string{
		`SELECT m.server_id FROM forward_chain_hops h JOIN forward_group_members m ON m.group_id = h.group_id WHERE h.chain_id = ?`,
		`SELECT pinned_exit_server_id FROM forward_chain_nodes WHERE chain_id = ? AND pinned_exit_server_id > 0`,
		`SELECT server_id FROM forward_chain_server_addrs WHERE chain_id = ?`,
		`SELECT server_id FROM forward_hop_ports WHERE chain_id = ?`,
	}
	for _, q := range queries {
		rows, err := s.Store.DB.QueryContext(ctx, q, chainID)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var sid int64
			if err := rows.Scan(&sid); err == nil && sid > 0 {
				seen[sid] = true
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		_ = rows.Close()
	}
	out := make([]int64, 0, len(seen))
	for sid := range seen {
		out = append(out, sid)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, nil
}

func replaceChainHopsTx(ctx context.Context, tx *sql.Tx, chainID int64, hops []forwardHopInput, groupIDs []int64) error {
	if len(hops) == 0 && len(groupIDs) == 0 {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM forward_chain_hops WHERE chain_id = ?`, chainID); err != nil {
		return err
	}
	if len(hops) > 0 {
		for i, h := range hops {
			seq := h.Seq
			if seq == 0 {
				seq = int64(i)
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO forward_chain_hops (chain_id, seq, group_id) VALUES (?, ?, ?)`,
				chainID, seq, h.GroupID); err != nil {
				return err
			}
		}
		return nil
	}
	for i, gid := range groupIDs {
		if _, err := tx.ExecContext(ctx, `INSERT INTO forward_chain_hops (chain_id, seq, group_id) VALUES (?, ?, ?)`,
			chainID, int64(i), gid); err != nil {
			return err
		}
	}
	return nil
}

func replaceChainPathsTx(ctx context.Context, tx *sql.Tx, chainID int64, paths []forwardPathInput) error {
	if len(paths) == 0 {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM forward_chain_paths WHERE chain_id = ?`, chainID); err != nil {
		return err
	}
	for _, p := range paths {
		w := p.Weight
		if w <= 0 {
			w = 1
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO forward_chain_paths (chain_id, hop_seq, path_idx, seq, via_group_id, strategy, weight)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			chainID, p.HopSeq, p.PathIdx, p.Seq, p.ViaGroupID, strings.TrimSpace(p.Strategy), w,
		); err != nil {
			return err
		}
	}
	return nil
}

func validatePortRange(start, end int64) error {
	if start == 0 && end == 0 {
		return nil
	}
	if start < 0 || end < 0 || start > 65535 || end > 65535 || (end > 0 && start > end) {
		return badRequest("invalid port range")
	}
	return nil
}

func rawJSONOrEmpty(raw json.RawMessage) string {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return ""
	}
	return s
}

func boolToIntDefault(p *bool, def bool) int {
	if p == nil {
		if def {
			return 1
		}
		return 0
	}
	if *p {
		return 1
	}
	return 0
}

func ptrInt64(p *int64, def int64) int64 {
	if p == nil {
		return def
	}
	return *p
}
