package ops

import (
	"context"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestTrafficLedgerAndAudit(t *testing.T) {
	store, reg, _ := setupTestEnv(t)
	ctx := context.Background()

	adminSess := &auth.Session{Username: "admin", Role: "admin"}
	userSess := &auth.Session{Username: "alice", Role: "user"}

	// Seed a remote_server and traffic rows.
	if _, err := store.DB.ExecContext(ctx, `INSERT INTO remote_servers (id, name, token) VALUES (1, 's1', 'tok-1')`); err != nil {
		t.Fatalf("seed remote_server: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `INSERT INTO traffic_daily_system_servers (server_id, date, uplink, downlink) VALUES (1, '2026-12-09', 100, 200)`); err != nil {
		t.Fatalf("seed daily server: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `INSERT INTO traffic_audit_hourly (server_id, hour, username, inbound_tag, outbound_tag, host, is_ip, category, node_id, day, hod, visits, uplink, downlink) VALUES (1, 100, 'alice', 'in1', 'out1', 'example.com', 0, 'web', 1, '2026-12-09', 12, 3, 50, 150)`); err != nil {
		t.Fatalf("seed audit hourly: %v", err)
	}

	adminOps := []string{
		"2609cecc3a4133f0", "2b503193ca2622ee", "3504c21794deb8e2",
		"51c86e1bf8ca6dbb", "c1c76e89d3cd02df", "e64cf20db3fff173",
		"e0705a5fb8105eae", "3cb1642f8b9f3d4d", "6a83eebc501a5852",
		"a526ce27d2d5b536", "a76d5782a91b051f", "bbe5f6e86ed427bd",
		"3a1873ac470977b5", "79817c79a124f7bb",
	}
	for _, op := range adminOps {
		if _, ok := reg.Lookup(rpc.ScopeAdmin, op); !ok {
			t.Fatalf("admin op %s not registered", op)
		}
		if _, err := callRPC(t, reg, rpc.ScopeAdmin, op, userSess, nil, nil); err == nil {
			t.Fatalf("expected 403 for user on admin op %s", op)
		}
	}

	// Audit enable/config roundtrip.
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "e0705a5fb8105eae", adminSess, map[string]any{"enabled": true}, nil); err != nil {
		t.Fatalf("enable traffic audit: %v", err)
	}
	cfgRes, err := callRPC(t, reg, rpc.ScopeAdmin, "bbe5f6e86ed427bd", adminSess, nil, nil)
	if err != nil {
		t.Fatalf("get audit config: %v", err)
	}
	if cfgMap := cfgRes.(map[string]any); cfgMap["enabled"] != true {
		t.Fatalf("expected enabled=true, got %v", cfgMap["enabled"])
	}

	// Audit overview & users.
	ovRes, err := callRPC(t, reg, rpc.ScopeAdmin, "a76d5782a91b051f", adminSess, nil, nil)
	if err != nil {
		t.Fatalf("audit overview: %v", err)
	}
	if ov := ovRes.(map[string]any); ov["total_visits"].(int64) != 3 {
		t.Fatalf("expected 3 visits, got %v", ov["total_visits"])
	}

	// Server period totals.
	ptRes, err := callRPC(t, reg, rpc.ScopeAdmin, "3a1873ac470977b5", adminSess, nil, "date=2026-12-09")
	if err != nil {
		t.Fatalf("server period totals: %v", err)
	}
	if items := ptRes.(map[string]any)["items"].([]map[string]any); len(items) != 1 || items[0]["total"].(int64) != 300 {
		t.Fatalf("unexpected period totals: %+v", items)
	}

	// Subscribe-files-traffic (ScopeUser).
	if _, err := callRPC(t, reg, rpc.ScopeUser, "9dc2c80c18df0b9d", nil, nil, nil); err == nil {
		t.Fatal("expected 401 for anonymous on subscribe-files-traffic")
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "e754421ea5082fa7", userSess, map[string]any{"ids": []int64{1}}, nil); err != nil {
		t.Fatalf("put subscribe-files-traffic: %v", err)
	}
}
