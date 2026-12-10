package ops

import (
	"context"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestInfraMisc(t *testing.T) {
	store, reg, _ := setupTestEnv(t)
	ctx := context.Background()

	adminSess := &auth.Session{Username: "admin", Role: "admin"}
	userSess := &auth.Session{Username: "alice", Role: "user"}

	adminOps := []string{
		"1b27b9c74100f34a", "92f8872c874e5b64",
		"a9a2509e762bfb03", "df31e44b2572eced",
		"4eab73551fc1285f", "781910862dc74875", "def2ca7e98b054a9", "d0b1b4ab10a3f7a1",
		"59ac52fd273804f9", "c90a672999654ffc",
	}
	for _, op := range adminOps {
		if _, ok := reg.Lookup(rpc.ScopeAdmin, op); !ok {
			t.Fatalf("admin op %s not registered", op)
		}
		if _, err := callRPC(t, reg, rpc.ScopeAdmin, op, userSess, nil, nil); err == nil {
			t.Fatalf("expected 403 on admin op %s", op)
		}
	}

	// DNS providers CRUD roundtrip.
	dnsRes, err := callRPC(t, reg, rpc.ScopeAdmin, "def2ca7e98b054a9", adminSess, map[string]any{"name": "cf-main", "provider_type": "cloudflare"}, nil)
	if err != nil {
		t.Fatalf("create dns provider: %v", err)
	}
	dnsID := dnsRes.(map[string]any)["id"].(int64)
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "4eab73551fc1285f", adminSess, map[string]any{"name": "cf-upd", "provider_type": "cloudflare"}, map[string]any{"id": dnsID}); err != nil {
		t.Fatalf("update dns provider: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "781910862dc74875", adminSess, nil, map[string]any{"id": dnsID}); err != nil {
		t.Fatalf("delete dns provider: %v", err)
	}

	// Load balancer refs roundtrip.
	if _, err := store.DB.ExecContext(ctx, `INSERT INTO load_balancers (id, name, members_json) VALUES (1, 'lb1', '[{"name":"n1"},{"name":"n2"}]')`); err != nil {
		t.Fatalf("seed lb: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "c90a672999654ffc", adminSess, map[string]any{"name": "n1"}, map[string]any{"id": 1}); err != nil {
		t.Fatalf("delete lb ref: %v", err)
	}
	lbRes, err := callRPC(t, reg, rpc.ScopeAdmin, "59ac52fd273804f9", adminSess, nil, map[string]any{"id": 1})
	if err != nil {
		t.Fatalf("get lb refs: %v", err)
	}
	if len(lbRes.(map[string]any)["refs"].([]any)) != 1 {
		t.Fatalf("expected 1 remaining lb ref, got %v", lbRes)
	}
}
