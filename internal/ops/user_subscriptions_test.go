package ops

import (
	"context"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestUserSubscriptionsAndTemplates(t *testing.T) {
	store, reg, _ := setupTestEnv(t)
	ctx := context.Background()

	adminSess := &auth.Session{Username: "admin", Role: "admin"}
	userSess := &auth.Session{Username: "alice", Role: "user"}

	if _, err := store.DB.ExecContext(ctx, `INSERT INTO users (username, password_hash, role, is_active) VALUES ('alice', 'h', 'user', 1)`); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `INSERT INTO external_subscriptions (id, username, name, url) VALUES (1, 'alice', 'ext1', 'https://example.com/sub')`); err != nil {
		t.Fatalf("seed ext sub: %v", err)
	}

	// Admin ops reject user 403.
	adminOps := []string{
		"db5d95eba49d5d7e", "4c60fb5f3f09d887", "6ff8d21e81e5a975",
		"8a4475127b7e88a0", "a85a3ebde81eb460", "a88192563cab1608",
		"cfdc183d5f024acf", "e94ceb5050af344f",
		"04d8ef4d0c334bd7", "2f3b2f4d2d64adb0", "b6edc31ab61c3a06",
		"e5ae716c617f6048", "f20f13eabd123b5d",
	}
	for _, op := range adminOps {
		if _, ok := reg.Lookup(rpc.ScopeAdmin, op); !ok {
			t.Fatalf("admin op %s not registered", op)
		}
		if _, err := callRPC(t, reg, rpc.ScopeAdmin, op, userSess, nil, nil); err == nil {
			t.Fatalf("expected 403 on admin op %s", op)
		}
	}

	// User ops reject anonymous 401.
	userOps := []string{
		"57cae132ea8415aa", "6cc12cbfd467719f", "640519888aa2369f",
		"74fbc8e94f3bbc9f", "2e7a4e5456e5ee15",
		"0e5ac739d369dc2b", "4b04d6a4d054ba3e", "f858f60ebc18800c",
		"7884ebdf176b2af9", "489747ea5a2e3f87", "8a7762a677893f55",
		"198fc8c18961174d", "6fa465304ddfb1ba", "f0aaa0e23b1fc2bc",
		"ee3ebd4984f563e2", "3af6492e553c9d13", "9198b1cbca2ea8f0", "d085f3ce54ef9cb9",
	}
	for _, op := range userOps {
		if _, ok := reg.Lookup(rpc.ScopeUser, op); !ok {
			t.Fatalf("user op %s not registered", op)
		}
		if _, err := callRPC(t, reg, rpc.ScopeUser, op, nil, nil, nil); err == nil {
			t.Fatalf("expected 401 on user op %s", op)
		}
	}

	// Roundtrip: subscription_output_format.
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "6ff8d21e81e5a975", adminSess, map[string]any{"subscription_output_format": "sing-box"}, nil); err != nil {
		t.Fatalf("put output format: %v", err)
	}
	fmtRes, err := callRPC(t, reg, rpc.ScopeAdmin, "4c60fb5f3f09d887", adminSess, nil, nil)
	if err != nil {
		t.Fatalf("get output format: %v", err)
	}
	if fmtRes.(map[string]any)["subscription_output_format"] != "sing-box" {
		t.Fatalf("expected sing-box, got %v", fmtRes)
	}

	// Roundtrip: templates CRUD.
	tplRes, err := callRPC(t, reg, rpc.ScopeUser, "4b04d6a4d054ba3e", userSess, map[string]any{"name": "tpl1", "category": "clash"}, nil)
	if err != nil {
		t.Fatalf("create template: %v", err)
	}
	tplID := tplRes.(map[string]any)["id"].(int64)
	if _, err := callRPC(t, reg, rpc.ScopeUser, "0e5ac739d369dc2b", userSess, map[string]any{"name": "tpl1-upd", "category": "surge"}, map[string]any{"id": tplID}); err != nil {
		t.Fatalf("update template: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "f858f60ebc18800c", userSess, []any{tplID}, nil); err != nil {
		t.Fatalf("delete template: %v", err)
	}

	// Roundtrip: override_scripts CRUD.
	ovRes, err := callRPC(t, reg, rpc.ScopeUser, "198fc8c18961174d", userSess, map[string]any{"name": "ov1", "hook": "clash", "content": "x"}, nil)
	if err != nil {
		t.Fatalf("create override script: %v", err)
	}
	ovID := ovRes.(map[string]any)["id"].(int64)
	listRes, err := callRPC(t, reg, rpc.ScopeUser, "f0aaa0e23b1fc2bc", userSess, nil, nil)
	if err != nil {
		t.Fatalf("list override scripts: %v", err)
	}
	if len(listRes.(map[string]any)["items"].([]map[string]any)) != 1 {
		t.Fatalf("expected 1 override script, got %v", listRes)
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "6fa465304ddfb1ba", userSess, []any{ovID}, nil); err != nil {
		t.Fatalf("delete override script: %v", err)
	}

	// Roundtrip: proxy_provider_configs CRUD.
	ppcRes, err := callRPC(t, reg, rpc.ScopeUser, "d085f3ce54ef9cb9", userSess, map[string]any{"external_subscription_id": 1, "name": "ppc1"}, nil)
	if err != nil {
		t.Fatalf("create proxy provider config: %v", err)
	}
	ppcID := ppcRes.(map[string]any)["id"].(int64)
	if _, err := callRPC(t, reg, rpc.ScopeUser, "9198b1cbca2ea8f0", userSess, map[string]any{"process_mode": "server"}, map[string]any{"id": ppcID}); err != nil {
		t.Fatalf("update proxy provider config: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "3af6492e553c9d13", userSess, nil, map[string]any{"id": ppcID}); err != nil {
		t.Fatalf("delete proxy provider config: %v", err)
	}
}
