package ops

import (
	"context"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func setupForwardChainTestEnv(t *testing.T) (*auth.Session, *auth.Session, *rpc.Registry, *Service) {
	t.Helper()
	store, reg, svc := setupTestEnv(t)
	RegisterForwardChains(svc, reg)

	ctx := context.Background()
	hash, err := auth.HashPassword("user123")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO users (username, password_hash, role, is_active) VALUES ('alice', ?, 'user', 1)`, hash); err != nil {
		t.Fatalf("seed user alice: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO remote_servers (id, name, token, status, ip_address) VALUES
		 (101, 'hk-entry', 'tok-101', 'connected', '10.0.0.1'),
		 (102, 'tw-relay', 'tok-102', 'connected', '10.0.0.2')`); err != nil {
		t.Fatalf("seed remote_servers: %v", err)
	}

	adminSess := &auth.Session{Token: "adm-tok", Username: "admin", Role: "admin"}
	userSess := &auth.Session{Token: "usr-tok", Username: "alice", Role: "user"}
	return adminSess, userSess, reg, svc
}

func TestForwardChainsTableDrivenCRUD(t *testing.T) {
	adminSess, userSess, reg, svc := setupForwardChainTestEnv(t)
	ctx := context.Background()

	// 1. Create forward group with members (cffff55c6a0cc6ad)
	res, err := callRPC(t, reg, rpc.ScopeAdmin, "cffff55c6a0cc6ad", adminSess, map[string]any{
		"name":                 "hk-entry-group",
		"balance_strategy":     "round_robin",
		"failover_enabled":     true,
		"offline_ms_threshold": 3000,
		"traffic_multiplier":   1.5,
		"members": []map[string]any{
			{"server_id": 101, "weight": 2, "seq": 0, "dns_line": "ct"},
			{"server_id": 102, "weight": 1, "seq": 1, "dns_line": "cu"},
		},
	}, nil)
	if err != nil {
		t.Fatalf("create forward group: %v", err)
	}
	createdResp, ok := res.(rpc.Response)
	if !ok || createdResp.Status != 201 {
		t.Fatalf("expected 201 Created, got %#v", res)
	}
	groupID := createdResp.Body.(map[string]any)["id"].(int64)

	// 2. List forward groups (c8afa1cffd159c9c)
	listGrpRes, err := callRPC(t, reg, rpc.ScopeAdmin, "c8afa1cffd159c9c", adminSess, nil, nil)
	if err != nil {
		t.Fatalf("list forward groups: %v", err)
	}
	groups := listGrpRes.(map[string]any)["groups"].([]map[string]any)
	if len(groups) != 1 || len(groups[0]["members"].([]map[string]any)) != 2 {
		t.Fatalf("unexpected groups payload: %#v", groups)
	}

	// 3. Create forward chain with hops and paths (584350a0440a48b7)
	chRes, err := callRPC(t, reg, rpc.ScopeAdmin, "584350a0440a48b7", adminSess, map[string]any{
		"name":                  "hk-tw-chain",
		"port_range_start":      20000,
		"port_range_end":        20010,
		"engine":                "gost",
		"client_ip_passthrough": true,
		"sticky":                true,
		"hops": []map[string]any{
			{"seq": 0, "group_id": groupID},
		},
		"paths": []map[string]any{
			{"hop_seq": 0, "path_idx": 0, "seq": 0, "via_group_id": groupID, "strategy": "direct", "weight": 1},
		},
	}, nil)
	if err != nil {
		t.Fatalf("create forward chain: %v", err)
	}
	chainID := chRes.(rpc.Response).Body.(map[string]any)["id"].(int64)

	// 4. Table-driven checks for chain updates, server addrs, port ranges, nodes, metrics, overview
	cases := []struct {
		name   string
		scope  rpc.Scope
		opcode string
		sess   *auth.Session
		body   any
		query  any
		check  func(t *testing.T, out any)
	}{
		{
			name:   "list chains and groups",
			scope:  rpc.ScopeAdmin,
			opcode: "1261bcc619c7c3d3",
			sess:   adminSess,
			check: func(t *testing.T, out any) {
				m := out.(map[string]any)
				if len(m["chains"].([]map[string]any)) != 1 {
					t.Fatalf("expected 1 chain, got %#v", m["chains"])
				}
			},
		},
		{
			name:   "upsert server addr",
			scope:  rpc.ScopeAdmin,
			opcode: "bbb049d5b8803d50",
			sess:   adminSess,
			body: map[string]any{
				"params":      []any{chainID, 101},
				"manual_addr": "1.2.3.4",
				"family":      "ipv4",
				"entry_mode":  "manual",
			},
			check: func(t *testing.T, out any) {
				m := out.(map[string]any)
				if m["manual_addr"] != "1.2.3.4" {
					t.Fatalf("unexpected addr: %#v", m)
				}
			},
		},
		{
			name:   "get server addr",
			scope:  rpc.ScopeAdmin,
			opcode: "9669928b2dcb71e8",
			sess:   adminSess,
			body:   []any{chainID, 101},
			check: func(t *testing.T, out any) {
				m := out.(map[string]any)
				if m["manual_addr"] != "1.2.3.4" {
					t.Fatalf("expected 1.2.3.4, got %#v", m)
				}
			},
		},
		{
			name:   "upsert port range",
			scope:  rpc.ScopeAdmin,
			opcode: "8e43ed45aca4f867",
			sess:   adminSess,
			body: map[string]any{
				"params":   []any{chainID, 101},
				"port_min": 20001,
				"port_max": 20005,
			},
			check: func(t *testing.T, out any) {
				m := out.(map[string]any)
				if m["port_min"].(int64) != 20001 || m["port_max"].(int64) != 20005 {
					t.Fatalf("unexpected port range: %#v", m)
				}
			},
		},
		{
			name:   "create forward chain node and hop port",
			scope:  rpc.ScopeAdmin,
			opcode: "96b96f2d3090d402",
			sess:   adminSess,
			body: map[string]any{
				"chain_id":              chainID,
				"port":                  20000,
				"protocol":              "tcp+udp",
				"terminus_addr":         "9.9.9.9:443",
				"pinned_exit_server_id": 102,
				"owner_username":        "alice",
				"server_id":             101,
				"listen_port":           30000,
			},
			check: func(t *testing.T, out any) {
				resp := out.(rpc.Response)
				if resp.Status != 201 {
					t.Fatalf("expected 201, got %d", resp.Status)
				}
			},
		},
		{
			name:   "get chain detail",
			scope:  rpc.ScopeAdmin,
			opcode: "f99bbed41c6642d4",
			sess:   adminSess,
			body:   []any{chainID},
			check: func(t *testing.T, out any) {
				m := out.(map[string]any)
				if len(m["hops"].([]map[string]any)) != 1 ||
					len(m["paths"].([]map[string]any)) != 1 ||
					len(m["nodes"].([]map[string]any)) != 1 ||
					len(m["server_addrs"].([]map[string]any)) != 1 ||
					len(m["port_ranges"].([]map[string]any)) != 1 ||
					len(m["hop_ports"].([]map[string]any)) != 1 {
					t.Fatalf("incomplete chain detail: %#v", m)
				}
			},
		},
		{
			name:   "update canvas layout",
			scope:  rpc.ScopeAdmin,
			opcode: "2b7e680cb5d11afc",
			sess:   adminSess,
			body:   map[string]any{"params": []any{chainID}, "viewport": map[string]any{"zoom": 1.2}},
			check: func(t *testing.T, out any) {
				if out.(map[string]any)["saved"] != true {
					t.Fatalf("expected saved=true")
				}
			},
		},
		{
			name:   "user suggest port skips 20000",
			scope:  rpc.ScopeUser,
			opcode: "d44be62f926c28e9",
			sess:   userSess,
			query:  map[string]any{"chain_id": chainID},
			check: func(t *testing.T, out any) {
				if out.(map[string]any)["port"].(int64) != 20001 {
					t.Fatalf("expected suggested port 20001, got %#v", out)
				}
			},
		},
		{
			name:   "user forward overview",
			scope:  rpc.ScopeUser,
			opcode: "5c2c23b2cbb726e2",
			sess:   userSess,
			check: func(t *testing.T, out any) {
				nodes := out.(map[string]any)["nodes"].([]map[string]any)
				if len(nodes) != 1 {
					t.Fatalf("expected 1 user node, got %d", len(nodes))
				}
			},
		},
		{
			name:   "apply forward chain collects server ids",
			scope:  rpc.ScopeAdmin,
			opcode: "c2580649e0b25889",
			sess:   adminSess,
			body:   []any{chainID},
			check: func(t *testing.T, out any) {
				sids := out.(map[string]any)["server_ids"].([]int64)
				if len(sids) != 2 || sids[0] != 101 || sids[1] != 102 {
					t.Fatalf("expected server_ids [101 102], got %#v", sids)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := callRPC(t, reg, tc.scope, tc.opcode, tc.sess, tc.body, tc.query)
			if err != nil {
				t.Fatalf("callRPC %s: %v", tc.opcode, err)
			}
			tc.check(t, out)
		})
	}

	// Seed a forward_hop_metrics row and check path status (bcee7bddbf90932d)
	if _, err := svc.Store.DB.ExecContext(ctx, `
		INSERT INTO forward_hop_metrics (server_id, rule_id, upstream_addr, healthy, rtt_ms)
		VALUES (101, 'r1', '10.0.0.2:30000', 1, 18)`); err != nil {
		t.Fatalf("seed hop metric: %v", err)
	}
	pathRes, err := callRPC(t, reg, rpc.ScopeAdmin, "bcee7bddbf90932d", adminSess, []any{chainID}, nil)
	if err != nil {
		t.Fatalf("get path status: %v", err)
	}
	if len(pathRes.(map[string]any)["hop_metrics"].([]map[string]any)) != 1 {
		t.Fatalf("expected 1 hop metric, got %#v", pathRes)
	}

	// Non-admin cannot call admin op
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "1261bcc619c7c3d3", userSess, nil, nil); err == nil {
		t.Fatalf("expected 403 for non-admin on admin op")
	}

	// Delete chain (c03d3c9a682536dd) and verify cascade cleanup
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "c03d3c9a682536dd", adminSess, []any{chainID}, nil); err != nil {
		t.Fatalf("delete forward chain: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "f99bbed41c6642d4", adminSess, []any{chainID}, nil); err == nil {
		t.Fatalf("expected 404 after delete")
	}
}
