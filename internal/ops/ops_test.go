package ops

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/config"
	"mmwx-oss/internal/rpc"
	"mmwx-oss/internal/storage"
)

func setupTestEnv(t *testing.T) (*storage.Store, *rpc.Registry, *Service) {
	t.Helper()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "ops_test.db")
	store, err := storage.Open(ctx, config.DatabaseConfig{
		Driver: "sqlite",
		Path:   dbPath,
	})
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	if _, err := store.Migrate(ctx); err != nil {
		t.Fatalf("store.Migrate: %v", err)
	}

	// Seed initial admin user (simulating Phase 1-A1 setup).
	hash, err := auth.HashPassword("admin123")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO users (username, password_hash, role, is_active) VALUES ('admin', ?, 'admin', 1)`, hash); err != nil {
		t.Fatalf("seed admin: %v", err)
	}

	reg := rpc.NewRegistry()
	svc := RegisterAllWithStore(store, reg, Options{
		SubscribesDir: filepath.Join(t.TempDir(), "subscribes"),
		AuthMgr:       auth.NewManager(store.DB),
	})
	return store, reg, svc
}

func callRPC(t *testing.T, reg *rpc.Registry, scope rpc.Scope, opcode string, session *auth.Session, body any, query any) (any, error) {
	t.Helper()
	h, ok := reg.Lookup(scope, opcode)
	if !ok {
		t.Fatalf("opcode %s (scope=%d) not registered", opcode, scope)
	}
	var rawParams, rawQuery json.RawMessage
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rawParams = b
	}
	if query != nil {
		q, err := json.Marshal(query)
		if err != nil {
			t.Fatalf("marshal query: %v", err)
		}
		rawQuery = q
	}
	return h(&rpc.Request{
		Scope:   scope,
		Opcode:  opcode,
		Params:  rawParams,
		Query:   rawQuery,
		Session: session,
		Context: context.Background(),
	})
}

func adminSession() *auth.Session {
	return &auth.Session{UserID: 1, Username: "admin", Role: "admin", Token: "tok-admin"}
}

func TestUsersCRUDAndRejectExtraAdmin(t *testing.T) {
	_, reg, _ := setupTestEnv(t)
	adm := adminSession()

	// Reject creating second admin after initialization.
	_, err := callRPC(t, reg, rpc.ScopeAdmin, "5bae3dc265c27a1c", adm, map[string]any{
		"username": "admin2",
		"password": "secret",
		"role":     "admin",
	}, nil)
	var se *rpc.StatusError
	if !errors.As(err, &se) || se.Status != 403 {
		t.Fatalf("expected 403 rejecting extra admin, got %v", err)
	}

	// Create normal user.
	res, err := callRPC(t, reg, rpc.ScopeAdmin, "5bae3dc265c27a1c", adm, map[string]any{
		"username": "alice",
		"password": "alice-password",
		"email":    "alice@example.com",
		"nickname": "Alice",
	}, nil)
	if err != nil {
		t.Fatalf("create user alice: %v", err)
	}
	if _, ok := res.(rpc.Response); !ok {
		t.Fatalf("expected rpc.Response(201), got %T", res)
	}

	// Reject promoting alice to admin after initialization.
	_, err = callRPC(t, reg, rpc.ScopeAdmin, "f6593aac184fe4b2", adm, map[string]any{
		"username": "alice",
		"role":     "admin",
	}, nil)
	if !errors.As(err, &se) || se.Status != 403 {
		t.Fatalf("expected 403 rejecting admin promotion, got %v", err)
	}

	// Update nickname, password, traffic limit, reorder, list, delete.
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "f6593aac184fe4b2", adm, map[string]any{
		"username": "alice",
		"nickname": "Alice Updated",
	}, nil); err != nil {
		t.Fatalf("update user: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "ffd222f88dc9bdf6", adm, map[string]any{
		"username":     "alice",
		"new_password": "new-password-123",
	}, nil); err != nil {
		t.Fatalf("update password: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "5f3b38c43e7d48fe", adm, map[string]any{
		"username":                "alice",
		"traffic_limit_override_gb": 100,
	}, nil); err != nil {
		t.Fatalf("update traffic limit: %v", err)
	}

	listRes, err := callRPC(t, reg, rpc.ScopeAdmin, "cfc61a9a14a7cbf8", adm, nil, nil)
	if err != nil {
		t.Fatalf("list users: %v", err)
	}
	users := listRes.(map[string]any)["users"].([]map[string]any)
	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}

	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "f9e137bedba0cd3d", adm, map[string]any{
		"username": "alice",
	}, nil); err != nil {
		t.Fatalf("delete user: %v", err)
	}
}

func TestPackagesNodesAssignmentsAndSubscribeFilesRPC(t *testing.T) {
	_, reg, _ := setupTestEnv(t)
	adm := adminSession()

	// Create user bob.
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "5bae3dc265c27a1c", adm, map[string]any{
		"username": "bob",
		"password": "bob-password",
	}, nil); err != nil {
		t.Fatalf("create bob: %v", err)
	}

	// Create 2 nodes with identical name to test dedup via subscribe_files render.
	nodeRes, err := callRPC(t, reg, rpc.ScopeUser, "08092ac93da97626", adm, map[string]any{
		"nodes": []map[string]any{
			{
				"username":     "bob",
				"node_name":    "SG-Node",
				"protocol":     "vmess",
				"raw_url":      "vmess://1",
				"parsed_config": map[string]any{"server": "1.1.1.1", "server_port": 443},
				"clash_config":  map[string]any{"name": "SG-Node", "type": "vmess", "server": "1.1.1.1", "port": 443},
			},
			{
				"username":     "bob",
				"node_name":    "SG-Node",
				"protocol":     "vmess",
				"raw_url":      "vmess://2",
				"parsed_config": map[string]any{"server": "2.2.2.2", "server_port": 443},
				"clash_config":  map[string]any{"name": "SG-Node", "type": "vmess", "server": "2.2.2.2", "port": 443},
			},
		},
	}, nil)
	if err != nil {
		t.Fatalf("create nodes: %v", err)
	}
	nodeIDs := nodeRes.(rpc.Response).Body.(map[string]any)["ids"].([]int64)
	if len(nodeIDs) != 2 {
		t.Fatalf("expected 2 node IDs, got %d", len(nodeIDs))
	}

	// Create package referencing nodeIDs.
	pkgRes, err := callRPC(t, reg, rpc.ScopeAdmin, "43fefbe6737f2b43", adm, map[string]any{
		"name":                "Pro",
		"traffic_limit_bytes": 107374182400,
		"cycle_days":          30,
		"nodes":               nodeIDs,
	}, nil)
	if err != nil {
		t.Fatalf("create package: %v", err)
	}
	pkgID := pkgRes.(rpc.Response).Body.(map[string]any)["id"].(int64)

	// Assign package to bob.
	assignRes, err := callRPC(t, reg, rpc.ScopeAdmin, "057f10d97c00c4bc", adm, map[string]any{
		"username":   "bob",
		"package_id": pkgID,
		"is_primary": true,
	}, nil)
	if err != nil {
		t.Fatalf("assign package: %v", err)
	}
	assignID := assignRes.(rpc.Response).Body.(map[string]any)["id"].(int64)

	// List assignments for bob.
	listAssign, err := callRPC(t, reg, rpc.ScopeAdmin, "93aaa530540bdee8", adm, nil, "username=bob")
	if err != nil {
		t.Fatalf("list assignments: %v", err)
	}
	if len(listAssign.(map[string]any)["assignments"].([]map[string]any)) != 1 {
		t.Fatalf("expected 1 assignment")
	}

	// Create subscribe_file for bob.
	sfRes, err := callRPC(t, reg, rpc.ScopeUser, "e5144641175465ab", adm, map[string]any{
		"name":              "bob-sub",
		"type":              "create",
		"filename":          "bob.yaml",
		"selected_node_ids": nodeIDs,
	}, nil)
	if err != nil {
		t.Fatalf("create subscribe_file: %v", err)
	}
	sfID := sfRes.(rpc.Response).Body.(map[string]any)["id"].(int64)

	// Render Clash YAML and save to subscribes/.
	renderClash, err := callRPC(t, reg, rpc.ScopeUser, "f79ef9dedfb31372", adm, []any{sfID}, "t=clash&save=1")
	if err != nil {
		t.Fatalf("render clash: %v", err)
	}
	clashMap := renderClash.(map[string]any)
	if !strings.Contains(clashMap["content"].(string), `"SG-Node (2)"`) {
		t.Fatalf("expected deduplicated SG-Node (2) in clash output:\n%s", clashMap["content"])
	}
	if clashMap["saved_path"] == "" {
		t.Fatalf("expected saved_path when save=1")
	}

	// Render sing-box JSON (duplicate tag skipped).
	renderSB, err := callRPC(t, reg, rpc.ScopeUser, "f79ef9dedfb31372", adm, []any{sfID}, "t=sing-box")
	if err != nil {
		t.Fatalf("render sing-box: %v", err)
	}
	var sbDoc map[string]any
	if err := json.Unmarshal([]byte(renderSB.(map[string]any)["content"].(string)), &sbDoc); err != nil {
		t.Fatalf("invalid singbox json: %v", err)
	}
	// selector + 1 SG-Node + direct + block = 4
	if obs := sbDoc["outbounds"].([]any); len(obs) != 4 {
		t.Fatalf("expected 4 sing-box outbounds (duplicate skipped), got %d", len(obs))
	}

	// Unassign package & delete subscribe_file.
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "5607942d8219cf5f", adm, map[string]any{
		"assignment_id": assignID,
	}, nil); err != nil {
		t.Fatalf("unassign package: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "0987742b14e8209f", adm, []any{sfID}, nil); err != nil {
		t.Fatalf("delete subscribe_file: %v", err)
	}
}

func TestUpsertNodeTrafficBatchAndCompensation(t *testing.T) {
	store, reg, svc := setupTestEnv(t)
	ctx := context.Background()

	// Seed a remote_server (required by FK on node_traffic and traffic_daily_nodes).
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO remote_servers (id, name, token, status) VALUES (1, 'edge-1', 'tok-edge-1', 'connected')`); err != nil {
		t.Fatalf("seed remote_server: %v", err)
	}

	fixedTime := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)

	// 1. Zero-traffic new node is skipped; non-zero node is inserted.
	err := svc.UpsertNodeTrafficBatch(ctx, 1, []NodeTrafficItem{
		{Tag: "idle-node", Type: "inbound", Uplink: 0, Downlink: 0},
		{Tag: "hk-in", Type: "inbound", Uplink: 1000, Downlink: 2000},
	}, fixedTime)
	if err != nil {
		t.Fatalf("batch 1: %v", err)
	}

	var count int
	_ = store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM node_traffic WHERE tag = 'idle-node'`).Scan(&count)
	if count != 0 {
		t.Fatalf("expected idle-node to be skipped, got count=%d", count)
	}

	// 2. Normal increment: 1000->1500 (+500), 2000->3500 (+1500).
	err = svc.UpsertNodeTrafficBatch(ctx, 1, []NodeTrafficItem{
		{Tag: "hk-in", Type: "inbound", Uplink: 1500, Downlink: 3500},
	}, fixedTime)
	if err != nil {
		t.Fatalf("batch 2: %v", err)
	}

	// 3. Xray restart / counter reset: new < last (300 < 1500, 400 < 3500).
	// Negative delta must be clamped to 0, while last_uplink/last_downlink reset to 300/400.
	err = svc.UpsertNodeTrafficBatch(ctx, 1, []NodeTrafficItem{
		{Tag: "hk-in", Type: "inbound", Uplink: 300, Downlink: 400},
	}, fixedTime)
	if err != nil {
		t.Fatalf("batch 3 (restart): %v", err)
	}

	var up, down, lastUp, lastDown int64
	if err := store.DB.QueryRowContext(ctx,
		`SELECT uplink, downlink, last_uplink, last_downlink FROM node_traffic WHERE server_id = 1 AND tag = 'hk-in'`).
		Scan(&up, &down, &lastUp, &lastDown); err != nil {
		t.Fatalf("query node_traffic: %v", err)
	}
	if up != 1500 || down != 3500 || lastUp != 300 || lastDown != 400 {
		t.Fatalf("unexpected node_traffic after restart: up=%d down=%d lastUp=%d lastDown=%d", up, down, lastUp, lastDown)
	}

	// 4. Post-restart increment: 300->500 (+200), 400->900 (+500).
	err = svc.UpsertNodeTrafficBatch(ctx, 1, []NodeTrafficItem{
		{Tag: "hk-in", Type: "inbound", Uplink: 500, Downlink: 900},
	}, fixedTime)
	if err != nil {
		t.Fatalf("batch 4: %v", err)
	}

	var dailyUp, dailyDown int64
	if err := store.DB.QueryRowContext(ctx,
		`SELECT uplink, downlink FROM traffic_daily_nodes WHERE server_id = 1 AND tag = 'hk-in' AND date = '2026-12-09'`).
		Scan(&dailyUp, &dailyDown); err != nil {
		t.Fatalf("query traffic_daily_nodes: %v", err)
	}
	if dailyUp != 1700 || dailyDown != 4000 {
		t.Fatalf("unexpected daily traffic: up=%d (want 1700), down=%d (want 4000)", dailyUp, dailyDown)
	}

	// 5. Daily backfill MAX(cur - snap - daily, 0).
	cases := []struct {
		cur, snap, daily, want int64
	}{
		{cur: 5000, snap: 1000, daily: 2500, want: 1500},
		{cur: 2000, snap: 1000, daily: 1500, want: 0},
		{cur: 500, snap: 1000, daily: 0, want: 0},
	}
	for _, tc := range cases {
		if got := ComputeDailyBackfillDelta(tc.cur, tc.snap, tc.daily); got != tc.want {
			t.Fatalf("ComputeDailyBackfillDelta(%d,%d,%d) = %d, want %d", tc.cur, tc.snap, tc.daily, got, tc.want)
		}
	}

	if err := svc.BackfillDailyNodeTraffic(ctx, 1, "hk-in", "inbound", "2026-12-09", 3000, 6000, 500, 1000); err != nil {
		t.Fatalf("BackfillDailyNodeTraffic: %v", err)
	}
	if err := store.DB.QueryRowContext(ctx,
		`SELECT uplink, downlink FROM traffic_daily_nodes WHERE server_id = 1 AND tag = 'hk-in' AND date = '2026-12-09'`).
		Scan(&dailyUp, &dailyDown); err != nil {
		t.Fatalf("query traffic_daily_nodes after backfill: %v", err)
	}
	// addUp = max(3000-500-1700,0)=800 -> 2500; addDown = max(6000-1000-4000,0)=1000 -> 5000
	if dailyUp != 2500 || dailyDown != 5000 {
		t.Fatalf("unexpected backfilled daily traffic: up=%d (want 2500), down=%d (want 5000)", dailyUp, dailyDown)
	}

	// 6. Query traffic overview via RPC.
	ov, err := callRPC(t, reg, rpc.ScopeAdmin, "f77d3daba209f03d", adminSession(), nil, nil)
	if err != nil {
		t.Fatalf("traffic overview RPC: %v", err)
	}
	if ov.(map[string]any)["total_bytes"].(int64) != 7500 {
		t.Fatalf("expected total_bytes=7500, got %v", ov)
	}
}
