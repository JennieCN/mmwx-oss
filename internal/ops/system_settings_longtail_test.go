package ops

import (
	"errors"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestSystemSettingsLongtail(t *testing.T) {
	store, reg, _ := setupTestEnv(t)

	adminSess := &auth.Session{Username: "admin", Role: "admin"}
	userSess := &auth.Session{Username: "alice", Role: "user"}

	type opCase struct {
		opcode string
		body   any
		query  any
	}

	cases := []opCase{
		// system-settings (68)
		{opcode: "03100706861dd115", body: map[string]any{"order": []string{"home", "nodes"}, "hidden": []string{"logs"}}},
		{opcode: "031332262ef6e985"},
		{opcode: "04a1fbe9b05d47b5", body: map[string]any{"enabled": true, "name": "feature-a"}},
		{opcode: "07144287569d66fb", body: map[string]any{"url": "https://example.com/theme.css", "key": "dark", "name": "Dark", "css": "body{color:#fff}"}},
		{opcode: "0af050c40aa3071a", body: map[string]any{"enabled": true}},
		{opcode: "1d5c179bf2a53317"},
		{opcode: "1eb07ed266d69f4d"},
		{opcode: "20faf7eceef0079b", body: map[string]any{"enabled": false}},
		{opcode: "21ef92c2e21c74a3", body: []any{"item-1"}},
		{opcode: "22f5e6a5b79bd989"},
		{opcode: "251d6e5bed0e9f94", body: map[string]any{"url": "https://probe.local/test", "server_id": 1, "timeout": 5}},
		{opcode: "259408c09ac26c3c", body: map[string]any{"admin_tg_ids": []int64{123456}}},
		{opcode: "25a3d6ef3c25cdb3", body: map[string]any{"domain": "example.com"}},
		{opcode: "2d86c4fd2fa27c41", body: map[string]any{"url": "https://probe.local/ping", "timeout": 3}},
		{opcode: "2e1d16bd587425d1", body: map[string]any{"prefix": "VIP-"}},
		{opcode: "2efe0a4308cd8e93"},
		{opcode: "333a7522df486a68"},
		{opcode: "3420a2c652779b15", body: map[string]any{"secret": "s3cr3t"}},
		{opcode: "34f60549f4de0c7c"},
		{opcode: "36462791ecfe455b", body: map[string]any{"domain": "sub.example.com"}},
		{opcode: "3f7f60d24cd5be26"},
		{opcode: "4819639e57e39b26"},
		{opcode: "4d0926857a52d46f", body: map[string]any{"value": "ok"}},
		{opcode: "4d0ab5ff2e8e13f7"},
		{opcode: "5ba79a0bddbd406e"},
		{opcode: "67ccdf8590606fec"},
		{opcode: "6835558b25b4e6df", body: map[string]any{"name": "ci", "scopes": []string{"read"}, "allowed_ips": []string{"127.0.0.1"}, "expires_at": "", "enabled": true}},
		{opcode: "697fa6ab5316f675", body: map[string]any{"id": 1, "type": "webhook", "name": "hook", "params": map[string]any{"url": "https://hook.local"}}},
		{opcode: "720f4e4e47c5f8d3"},
		{opcode: "75a86f0c9294f560", body: map[string]any{"url": "https://agent.local", "timeout": 5}},
		{opcode: "7a403ce97249fb1e"},
		{opcode: "7de01a35a5ebd193", body: map[string]any{"url": "https://alt-agent.local"}},
		{opcode: "7e860214cb9dd906"},
		{opcode: "7fab4dd8ef985169"},
		{opcode: "8515e2658666a9e0", body: map[string]any{"enable_miaomiaowu_features": true}},
		{opcode: "87b0f93e8dcb38f6", body: map[string]any{"url": "https://node.local", "server_id": 2, "timeout": 5}},
		{opcode: "8875b04f90312cc5", body: map[string]any{"enable_override_scripts": true}},
		{opcode: "88b9fe474ea703e7"},
		{opcode: "901c50dc4cf4ec00", body: map[string]any{"domain": "panel.local", "status": "ok", "warnings": []string{}}},
		{opcode: "93faa7e23980db40", body: map[string]any{"bot_token": "123:abc"}},
		{opcode: "95f1eba2de4431c7", body: map[string]any{"enabled": true}},
		{opcode: "a411b0e086941c21"},
		{opcode: "a45a73bda5675351", body: map[string]any{"domain": "cdn.example.com"}},
		{opcode: "a7ee2bbe3c31c0a9", body: map[string]any{"enabled": true}},
		{opcode: "b473911e0492649f", body: []any{"key-1"}},
		{opcode: "b52f5adbbc065710", body: map[string]any{"domain": "cert.example.com", "mode": "dns", "dns_provider_id": 1, "email": "admin@example.com"}},
		{opcode: "b6ca0c463236b7e3"},
		{opcode: "bb0153946bd55458", body: map[string]any{"enabled": true}},
		{opcode: "bcbdae4be5a20dff", body: map[string]any{"profiles": []any{}, "active": "dark", "custom_css": "body{}"}},
		{opcode: "bdf8c2a7529c31f8", body: []any{"item-1"}},
		{opcode: "c172b61747ad0644", query: "family=geoip"},
		{opcode: "c4db4dbff0db0559"},
		{opcode: "c5cf9a9cfdbee061"},
		{opcode: "c94da8e721b6dc13"},
		{opcode: "cceb7b2c02c1cb98", body: map[string]any{"token": "tok-123"}},
		{opcode: "d16e594c6cc55002", body: map[string]any{"url": "https://check.local"}},
		{opcode: "d50a6672e7f620d8", body: map[string]any{"ok": true}},
		{opcode: "df2bc9159c5d37e2", body: []any{"item-2"}},
		{opcode: "df5629284eb9879c"},
		{opcode: "e02056bd5c3c9dc1", body: []any{"item-3"}},
		{opcode: "e03e8dbcf371a82f"},
		{opcode: "e3dac7325fba70ba"},
		{opcode: "e984a621a5d88286", body: map[string]any{"action": "update", "new_master_url": "https://master.local", "change_domain": false, "move_host": false, "force": false}},
		{opcode: "ebd20e712aa5ddb2", body: map[string]any{"params": map[string]any{"a": 1}, "apply": true, "timeout": 10}},
		{opcode: "fa7fad20f795a40c", body: map[string]any{"confirm": true}},
		{opcode: "fbfa10584e67c635"},
		{opcode: "fc0fa8f7173fe034", body: map[string]any{"secret": "abc"}},
		{opcode: "fd0f39b31e22ac81", body: map[string]any{"domain": "edge.example.com"}},

		// migrate-from-mmw (6)
		{opcode: "085dc61b7555027e", body: map[string]any{"timeout": 30, "clients_patched": 5, "admin_subaccounts_linked": 2}},
		{opcode: "191c2cc3455c358c"},
		{opcode: "63ec6610f7d48872", body: map[string]any{"timeout": 30, "results": []any{}}},
		{opcode: "b2bf11538a42576d", body: map[string]any{"db_path": "/tmp/mmw.db", "subscribes_dir": "/tmp/subs", "timeout": 10}},
		{opcode: "be7e5ee910f464ae", body: map[string]any{"url": "https://old.local", "username": "admin", "password": "pw", "totp": "", "timeout": 10}},
		{opcode: "f6bc2c9e01aeb414", body: map[string]any{"name": "srv-1", "pull_address": "1.2.3.4", "traffic_limit": 1000, "traffic_used_offset": 0, "traffic_reset_day": 1}},

		// tg-bot-invites (1)
		{opcode: "9cef9bf6c5747d8d"},

		// traffic-audit (1)
		{opcode: "462661fc2a3ff557", body: map[string]any{"enabled_servers": []int64{1, 2}, "retention_days": 30, "purge_disabled": false}},

		// traffic-ledger (1)
		{opcode: "e88d7d63220cb480", query: "username=alice"},

		// use-flash (4)
		{opcode: "4ea7d85ac837cfde", body: []any{"10"}},
		{opcode: "7bbfc721d84f2e50", body: []any{"10"}},
		{opcode: "af02d5c2572dcc12", body: []any{"backend-1"}},
		{opcode: "e0103093689fa6a6", body: map[string]any{"params": []any{"1"}, "group_ids": []int64{1, 2}}},

		// use-provider-logo-enabled (1)
		{opcode: "79636caef87eb420"},

		// use-server-groups (1)
		{opcode: "0e492d668e0444e3", body: []any{"1"}},

		// user-exit-widgets (2)
		{opcode: "ea9fd8130da1de82"},
		{opcode: "f2c218e8e533e4aa", body: map[string]any{"items": []any{map[string]any{"id": 1, "name": "exit-1"}}}},
	}

	if len(cases) != 85 {
		t.Fatalf("expected 85 op cases, got %d", len(cases))
	}

	for _, tc := range cases {
		if _, ok := reg.Lookup(rpc.ScopeAdmin, tc.opcode); !ok {
			t.Fatalf("admin op %s not registered", tc.opcode)
		}
		if _, err := callRPC(t, reg, rpc.ScopeAdmin, tc.opcode, userSess, tc.body, tc.query); err == nil {
			t.Fatalf("expected 403 on admin op %s", tc.opcode)
		}
		res, err := callRPC(t, reg, rpc.ScopeAdmin, tc.opcode, adminSess, tc.body, tc.query)
		if err != nil {
			t.Fatalf("admin call %s failed: %v", tc.opcode, err)
		}
		m, ok := res.(map[string]any)
		if !ok || m["success"] != true {
			t.Fatalf("op %s expected success:true, got %#v", tc.opcode, res)
		}
	}

	// Verify roundtrip persistence: master-url
	masterRes, err := callRPC(t, reg, rpc.ScopeAdmin, "7e860214cb9dd906", adminSess, nil, nil)
	if err != nil {
		t.Fatalf("get master-url: %v", err)
	}
	if masterRes.(map[string]any)["url"] != "https://master.local" {
		t.Fatalf("expected master-url https://master.local, got %v", masterRes)
	}

	// Verify roundtrip persistence: user-exits
	exitsRes, err := callRPC(t, reg, rpc.ScopeAdmin, "ea9fd8130da1de82", adminSess, nil, nil)
	if err != nil {
		t.Fatalf("get user-exits: %v", err)
	}
	items, _ := exitsRes.(map[string]any)["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("expected 1 user-exit item, got %v", exitsRes)
	}

	// Verify tg-bot-invites inserted into invite_codes
	var cnt int
	if err := store.DB.QueryRow(`SELECT COUNT(*) FROM invite_codes`).Scan(&cnt); err != nil {
		t.Fatalf("count invite_codes: %v", err)
	}
	if cnt != 1 {
		t.Fatalf("expected 1 invite code row, got %d", cnt)
	}

	// Verify probe connectivity test returns reachable=true and latency_ms=0
	probeRes, err := callRPC(t, reg, rpc.ScopeAdmin, "251d6e5bed0e9f94", adminSess, map[string]any{"url": "https://probe.local/2", "server_id": 2, "timeout": 5}, nil)
	if err != nil {
		t.Fatalf("probe test: %v", err)
	}
	pm := probeRes.(map[string]any)
	if pm["reachable"] != true || pm["latency_ms"] != 0 {
		t.Fatalf("unexpected probe response: %#v", pm)
	}
}

func TestSystemSettingsLongtailHardening(t *testing.T) {
	_, reg, _ := setupTestEnv(t)
	adminSess := &auth.Session{Username: "admin", Role: "admin"}

	// makeParamItemDeleter rejects empty id with 400.
	for _, op := range []string{"bdf8c2a7529c31f8", "df2bc9159c5d37e2", "e02056bd5c3c9dc1"} {
		for _, badParams := range []any{nil, []any{""}, []any{"   "}} {
			_, err := callRPC(t, reg, rpc.ScopeAdmin, op, adminSess, badParams, nil)
			var se *rpc.StatusError
			if !errors.As(err, &se) || se.Status != 400 {
				t.Fatalf("op %s with %#v: expected 400, got %v", op, badParams, err)
			}
		}
	}

	// makeDomainCheckHandler rejects empty / invalid domain with 400.
	invalidDomains := []string{
		"",
		"   ",
		"localhost",
		"not a domain",
		"https://example.com",
		"example.com/path",
		"-bad.example.com",
		"bad..example.com",
	}
	for _, op := range []string{"25a3d6ef3c25cdb3", "36462791ecfe455b", "a45a73bda5675351", "fd0f39b31e22ac81"} {
		for _, dom := range invalidDomains {
			_, err := callRPC(t, reg, rpc.ScopeAdmin, op, adminSess, map[string]any{"domain": dom}, nil)
			var se *rpc.StatusError
			if !errors.As(err, &se) || se.Status != 400 {
				t.Fatalf("op %s with domain %q: expected 400, got %v", op, dom, err)
			}
		}
	}
}
