package ops

import (
	"context"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestUserProfileExt(t *testing.T) {
	store, reg, _ := setupTestEnv(t)
	ctx := context.Background()

	adminSess := &auth.Session{Username: "admin", Role: "admin"}
	userSess := &auth.Session{Username: "alice", Role: "user"}

	if _, err := store.DB.ExecContext(ctx, `INSERT INTO users (username, password_hash, role, is_active) VALUES ('alice', 'h', 'user', 1)`); err != nil {
		t.Fatalf("seed user: %v", err)
	}

	adminOps := []string{
		"0f937b0bef3ee0a0", "250a0b5b20dc0177", "259813bb8e61c3fd",
		"4b852fc9cbc060d6", "ccc3999bea39911d",
		"7955c4ce5c24bfae", "73ec489164f3453a", "afbfd9e7b28a02fa",
		"62119ddb0ce815aa", "b81b7c5adc209605", "aad6a1fcf1f6fe3f",
	}
	for _, op := range adminOps {
		if _, ok := reg.Lookup(rpc.ScopeAdmin, op); !ok {
			t.Fatalf("admin op %s not registered", op)
		}
		if _, err := callRPC(t, reg, rpc.ScopeAdmin, op, userSess, nil, nil); err == nil {
			t.Fatalf("expected 403 on admin op %s", op)
		}
	}

	userOps := []string{
		"06a0ff91267b1b38", "b6f619b8fe943ce2", "f117a9285233f9a6",
		"4e318111786ea323", "ec03f0c77b76bbb8",
		"8da7193b7bd1998f", "cd9ee14775a0b076",
	}
	for _, op := range userOps {
		if _, ok := reg.Lookup(rpc.ScopeUser, op); !ok {
			t.Fatalf("user op %s not registered", op)
		}
		if _, err := callRPC(t, reg, rpc.ScopeUser, op, nil, nil, nil); err == nil {
			t.Fatalf("expected 401 on user op %s", op)
		}
	}

	// Profile update & read roundtrip.
	if _, err := callRPC(t, reg, rpc.ScopeUser, "cd9ee14775a0b076", userSess, map[string]any{"nickname": "Alice N"}, nil); err != nil {
		t.Fatalf("put profile: %v", err)
	}
	// Password change via post-profile must require current_password.
	if _, err := callRPC(t, reg, rpc.ScopeUser, "8da7193b7bd1998f", userSess, map[string]any{"new_password": "newpass123!"}, nil); err == nil {
		t.Fatal("expected passwordless post-profile password update to fail")
	}

	// Renewal request roundtrip.
	if _, err := callRPC(t, reg, rpc.ScopeUser, "4e318111786ea323", userSess, map[string]any{"package_id": 1, "renew_days": 30, "passphrase": "secret"}, nil); err != nil {
		t.Fatalf("create renewal request: %v", err)
	}
	rrList, err := callRPC(t, reg, rpc.ScopeUser, "ec03f0c77b76bbb8", userSess, nil, nil)
	if err != nil {
		t.Fatalf("list renewal requests: %v", err)
	}
	if len(rrList.(map[string]any)["items"].([]map[string]any)) != 1 {
		t.Fatalf("expected 1 renewal request, got %v", rrList)
	}

	// Permissions config roundtrip.
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "b81b7c5adc209605", adminSess, map[string]any{"quota_routed_outbound": "5"}, nil); err != nil {
		t.Fatalf("put permissions config: %v", err)
	}
	permRes, err := callRPC(t, reg, rpc.ScopeAdmin, "62119ddb0ce815aa", adminSess, nil, nil)
	if err != nil {
		t.Fatalf("get permissions config: %v", err)
	}
	if permRes.(map[string]any)["quota_routed_outbound"] != "5" {
		t.Fatalf("expected quota 5, got %v", permRes)
	}
}
