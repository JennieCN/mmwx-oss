package ops

import (
	"context"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func setupForwardAdminLongtailTestEnv(t *testing.T) (*auth.Session, *auth.Session, *auth.Session, *rpc.Registry, *Service) {
	t.Helper()
	store, reg, svc := setupTestEnv(t)
	RegisterForwardAdminLongtail(svc, reg)

	ctx := context.Background()
	hash, err := auth.HashPassword("user123")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	for _, uname := range []string{"alice", "bob"} {
		if _, err := store.DB.ExecContext(ctx,
			`INSERT INTO users (username, password_hash, role, is_active) VALUES (?, ?, 'user', 1)`, uname, hash); err != nil {
			t.Fatalf("seed user %s: %v", uname, err)
		}
	}

	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO remote_servers (id, name, token, status, ip_address, warp_installed) VALUES
		 (101, 'hk-entry', 'tok-101', 'connected', '10.0.0.1', 1),
		 (102, 'tw-relay', 'tok-102', 'connected', '10.0.0.2', 0)`); err != nil {
		t.Fatalf("seed remote_servers: %v", err)
	}

	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO forward_groups (id, name, balance_strategy) VALUES (1, 'grp-1', 'round_robin')`); err != nil {
		t.Fatalf("seed forward_groups: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO forward_group_members (group_id, server_id, weight, seq, dns_line) VALUES (1, 101, 1, 0, 'ct')`); err != nil {
		t.Fatalf("seed forward_group_members: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO forward_chains (id, name, engine) VALUES (10, 'chain-10', 'gost'), (11, 'chain-11', 'gost')`); err != nil {
		t.Fatalf("seed forward_chains: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO forward_chain_hops (chain_id, seq, group_id) VALUES (10, 0, 1)`); err != nil {
		t.Fatalf("seed forward_chain_hops: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO forward_chain_server_addrs (chain_id, server_id, manual_addr) VALUES (11, 101, '1.2.3.4')`); err != nil {
		t.Fatalf("seed forward_chain_server_addrs: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO forward_matrix_runs (id, chain_id, result) VALUES (5, 10, '{"ok":true}')`); err != nil {
		t.Fatalf("seed forward_matrix_runs: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO certificates (domain, email, status, remote_server_id) VALUES ('fwd.example.com', 'a@example.com', 'valid', 101)`); err != nil {
		t.Fatalf("seed certificates: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO packages (id, name, traffic_limit_bytes, cycle_days) VALUES (1, 'Starter', 10737418240, 30)`); err != nil {
		t.Fatalf("seed packages: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO share_packages (id, name) VALUES (1, 'ShareA')`); err != nil {
		t.Fatalf("seed share_packages: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO share_package_assignments (id, package_id, label, token_hash, expires_at) VALUES (1, 1, 'orig', 'hash-1', '2026-12-31 00:00:00')`); err != nil {
		t.Fatalf("seed share_package_assignments: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO templates (name, category, created_by) VALUES ('GlobalTpl', 'clash', ''), ('AliceTpl', 'clash', 'alice'), ('BobTpl', 'clash', 'bob')`); err != nil {
		t.Fatalf("seed templates: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO nodes (username, raw_url, node_name, protocol, parsed_config, clash_config, tag) VALUES
		 ('alice', 'vless://alice', 'AliceNode', 'vless', '{}', '{}', 'import'),
		 ('bob', 'vless://bob', 'BobNode', 'vless', '{}', '{}', 'import')`); err != nil {
		t.Fatalf("seed nodes: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO rule_providers (id, name, display_name) VALUES (1, 'prov-1', 'Provider 1')`); err != nil {
		t.Fatalf("seed rule_providers: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO rule_versions (filename, version, content, created_by) VALUES ('custom.yaml', 1, 'rules: []', 'admin')`); err != nil {
		t.Fatalf("seed rule_versions: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO security_events (ip, kind, path, username) VALUES ('1.1.1.1', 'login_fail', '/login', 'alice')`); err != nil {
		t.Fatalf("seed security_events: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO task_runs (task_name, started_at, duration_ms, status) VALUES ('sync_nodes', CURRENT_TIMESTAMP, 12, 'ok')`); err != nil {
		t.Fatalf("seed task_runs: %v", err)
	}

	adminSess := &auth.Session{Token: "adm-tok", Username: "admin", Role: "admin"}
	aliceSess := &auth.Session{Token: "alice-tok", Username: "alice", Role: "user"}
	bobSess := &auth.Session{Token: "bob-tok", Username: "bob", Role: "user"}
	return adminSess, aliceSess, bobSess, reg, svc
}

func TestForwardAdminLongtailAll62Ops(t *testing.T) {
	adminSess, aliceSess, bobSess, reg, _ := setupForwardAdminLongtailTestEnv(t)

	// Verify ScopeUser ownership checks
	if _, err := callRPC(t, reg, rpc.ScopeUser, "3d2b63b7c353adac", bobSess, nil, "username=alice"); err == nil {
		t.Fatalf("expected 403 when bob queries alice's imported nodes")
	}
	aliceNodesOut, err := callRPC(t, reg, rpc.ScopeUser, "3d2b63b7c353adac", aliceSess, nil, "username=alice")
	if err != nil {
		t.Fatalf("alice imported nodes: %v", err)
	}
	if len(aliceNodesOut.(map[string]any)["items"].([]map[string]any)) != 1 {
		t.Fatalf("expected 1 node for alice, got %#v", aliceNodesOut)
	}

	tplOut, err := callRPC(t, reg, rpc.ScopeUser, "73747135716746eb", aliceSess, nil, nil)
	if err != nil {
		t.Fatalf("alice templates v3 list: %v", err)
	}
	if len(tplOut.(map[string]any)["templates"].([]map[string]any)) != 2 {
		t.Fatalf("expected 2 templates visible to alice (Global + Alice), got %#v", tplOut)
	}

	// Verify ScopeAdmin rejects non-admin
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "73067872622e0cbb", aliceSess, nil, nil); err == nil {
		t.Fatalf("expected 403 for non-admin calling admin op")
	}

	// Table-driven smoke & behavior verification across all 60 ScopeAdmin ops
	cases := []struct {
		opcode string
		body   any
		query  any
		check  func(t *testing.T, out any)
	}{
		// forward.chains._chainId (10)
		{opcode: "58a348ccd9c846c7", query: "chain_id=10", check: func(t *testing.T, out any) {
			if len(out.(map[string]any)["runs"].([]map[string]any)) != 1 {
				t.Fatalf("expected 1 matrix run")
			}
		}},
		{opcode: "6380f040db084a91", body: []any{10}},
		{opcode: "64ee9eaa37b744fd", body: []any{10}, check: func(t *testing.T, out any) {
			if out.(map[string]any)["report"] == nil {
				t.Fatalf("expected report")
			}
		}},
		{opcode: "7ff1a1873b1db53e", body: []any{10}},
		{opcode: "8aac315b43979818", body: []any{5}},
		{opcode: "97e59a6874916f59", body: map[string]any{"chain_id": 10, "port": 5201, "proto": "tcp", "direction": "up", "duration": 5}},
		{opcode: "b28f9a3d3486a49d", body: []any{10}},
		{opcode: "cd409af4a354c32c", body: map[string]any{"params": []any{10}, "timeout": 5}},
		{opcode: "e5231db96bf8ae7e", body: []any{5}},
		{opcode: "f76dc4af750408b2", body: []any{10}},

		// forward.canvas._chainId (8)
		{opcode: "1de00be7860608f1", body: map[string]any{"params": []any{10}, "from_chain_id": 11, "count": 5}, check: func(t *testing.T, out any) {
			if out.(map[string]any)["applied"].(int) != 1 {
				t.Fatalf("expected 1 applied, got %#v", out)
			}
		}},
		{opcode: "2fcd8ddf53f34a01", body: map[string]any{"params": []any{10}, "timeout": 3}},
		{opcode: "6f48ddc3b9945ec6", body: map[string]any{"id": 10, "phase": 1, "running": true}, check: func(t *testing.T, out any) {
			if out.(map[string]any)["job_id"] == "" {
				t.Fatalf("expected job_id")
			}
		}},
		{opcode: "306b2d7269551651", body: []any{"canvas-10"}},
		{opcode: "47336ab7dab06cfc", check: func(t *testing.T, out any) {
			if len(out.(map[string]any)["history"].([]map[string]any)) == 0 {
				t.Fatalf("expected iperf history from earlier op")
			}
		}},
		{opcode: "50ea8f2de6b5423d", check: func(t *testing.T, out any) {
			if len(out.(map[string]any)["domains"].([]string)) != 1 {
				t.Fatalf("expected 1 valid cert domain")
			}
		}},
		{opcode: "77f8acb798912ca6", body: map[string]any{"proto": "tcp", "samples": 3, "from": 101, "to": 102}},
		{opcode: "aaa5b5862a2aa961", body: map[string]any{"id": 999}},

		// forward.index (2)
		{opcode: "9ba6cfaa56985381", body: []any{1}},
		{opcode: "ec849d2097f08793", body: []any{1}},

		// forward-line-endpoints & line-endpoints-dialog (5)
		{opcode: "daf9e932b485410b", body: map[string]any{"server_id": 101, "name": "ep-1", "peer_src_ips": "1.1.1.1"}},
		{opcode: "ca2617168401209e", check: func(t *testing.T, out any) {
			if len(out.(map[string]any)["endpoints"].([]map[string]any)) != 1 {
				t.Fatalf("expected 1 endpoint")
			}
		}},
		{opcode: "86095800f9ba68b4", body: map[string]any{"params": []any{1}, "server_id": 101, "name": "ep-1-upd", "peer_src_ips": "2.2.2.2"}},
		{opcode: "41338a4bfa22dd2e", body: map[string]any{"params": []any{1}, "timeout": 3}},
		{opcode: "74e082d99d5c3a1c", body: []any{1}},

		// entry-schedule-dialog (2)
		{opcode: "cedc8396e4e99dd2", body: map[string]any{"params": []any{1}, "enabled": true, "members": []any{map[string]any{"server_id": 101}}}},
		{opcode: "efb66dffa4322410", body: []any{1}, check: func(t *testing.T, out any) {
			if out.(map[string]any)["enabled"] != true {
				t.Fatalf("expected enabled=true")
			}
		}},

		// users-B1V0wZNr (8 admin)
		{opcode: "095f23e8d931fa2e", body: map[string]any{"username": "alice", "remark": "vip"}},
		{opcode: "1f8aded3fb76bef9", query: "username=alice"},
		{opcode: "45e0773557963838", body: map[string]any{"username": "alice", "speed_limit_override": 50.0}},
		{opcode: "86aba06d757388c5", body: map[string]any{"username": "alice", "package_id": 1}},
		{opcode: "bfc88dc53d6730d9", query: "username=alice"},
		{opcode: "d6cae0f480f81682", body: map[string]any{"username": "alice", "traffic_limit_override_gb": 100}},
		{opcode: "e846289bfd422635", check: func(t *testing.T, out any) {
			if len(out.(map[string]any)["items"].([]map[string]any)) != 1 {
				t.Fatalf("expected 1 user with package in cycle repair")
			}
		}},
		{opcode: "f162d2482da47841", body: map[string]any{"username": "alice", "text": "hello", "email": "alice@example.com"}},

		// packages.index (4 admin)
		{opcode: "1906d5ec33cd975b", body: map[string]any{"id": 1, "days": 7}},
		{opcode: "2359b66df9393df6", query: "id=1"},
		{opcode: "d5205672068f15be", body: map[string]any{"id": 1, "label": "renamed"}},
		{opcode: "c6a25877eaa0cf80", body: map[string]any{"package_id": 1}, check: func(t *testing.T, out any) {
			if out.(map[string]any)["id"].(int64) <= 1 {
				t.Fatalf("expected cloned package id > 1")
			}
		}},

		// logs (8)
		{opcode: "63e0fca1a282c077", query: "kind=login_fail", check: func(t *testing.T, out any) {
			if out.(map[string]any)["total"].(int) != 1 {
				t.Fatalf("expected 1 security event")
			}
		}},
		{opcode: "6875a9cf6d951709", query: "chain_id=10"},
		{opcode: "69b05a7b8e357225"},
		{opcode: "69b1c17cb76b2b26"},
		{opcode: "73067872622e0cbb", check: func(t *testing.T, out any) {
			if out.(map[string]any)["success"] != true {
				t.Fatalf("expected success:true")
			}
		}},
		{opcode: "7a16d77d344d977b", check: func(t *testing.T, out any) {
			if len(out.(map[string]any)["types"].([]string)) != 1 {
				t.Fatalf("expected 1 task type")
			}
		}},
		{opcode: "8fb8d5b575bd7b8a"},
		{opcode: "b0ad01d8bb726ee7", query: "task_name=sync_nodes"},

		// rule-providers & rules-BR4GEUjc (8)
		{opcode: "020cd943665820b7", body: []any{1}},
		{opcode: "267bcdca59903411", body: map[string]any{"config": map[string]any{"url": "http://127.0.0.1:7890"}}},
		{opcode: "deccbea99d764dbf", body: map[string]any{"server": "http://127.0.0.1:7890"}},
		{opcode: "6f980a31cbf7dbb8", check: func(t *testing.T, out any) {
			if out.(map[string]any)["server"] != "http://127.0.0.1:7890" {
				t.Fatalf("expected saved proxy server, got %#v", out)
			}
		}},
		{opcode: "9ce7a21548693a4e", body: map[string]any{"params": []any{1}, "display_name": "Updated Prov"}},
		{opcode: "b72f08b997bd0ce3", body: []any{1}},
		{opcode: "395f72284189970e"},
		{opcode: "d2643fb408ebb29a", body: []any{"custom.yaml"}, check: func(t *testing.T, out any) {
			if len(out.(map[string]any)["versions"].([]map[string]any)) != 1 {
				t.Fatalf("expected 1 rule version")
			}
		}},

		// nginx-security, uri-manager-dialog, wireguard-transit-modal (5)
		{opcode: "091f65a1fb993b4a", body: map[string]any{"server_ids": []int64{101}}},
		{opcode: "79ee55ca1b7a7fa2"},
		{opcode: "d4e382ae37f538a6", check: func(t *testing.T, out any) {
			if len(out.(map[string]any)["servers"].([]map[string]any)) != 2 {
				t.Fatalf("expected 2 servers")
			}
		}},
		{opcode: "3a15c0d628cd87f1", check: func(t *testing.T, out any) {
			if len(out.(map[string]any)["items"].([]map[string]any)) != 2 {
				t.Fatalf("expected 2 node uris")
			}
		}},
		{opcode: "25f87ca809139d43", query: "server_id=101", check: func(t *testing.T, out any) {
			if out.(map[string]any)["warp_installed"] != true {
				t.Fatalf("expected warp_installed=true")
			}
		}},
	}

	for _, tc := range cases {
		t.Run(tc.opcode, func(t *testing.T) {
			out, err := callRPC(t, reg, rpc.ScopeAdmin, tc.opcode, adminSess, tc.body, tc.query)
			if err != nil {
				t.Fatalf("op %s failed: %v", tc.opcode, err)
			}
			if tc.check != nil {
				tc.check(t, out)
			}
		})
	}
}
