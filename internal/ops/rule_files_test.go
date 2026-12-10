package ops

import (
	"errors"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestRuleFilesRegistrationCRUDAndAuthBoundary(t *testing.T) {
	_, reg, svc := setupTestEnv(t)
	RegisterRuleFiles(svc, reg)

	if _, ok := reg.Lookup(rpc.ScopeAdmin, "274d9658e990bccd"); !ok {
		t.Fatal("expected 274d9658e990bccd in ScopeAdmin")
	}
	if _, ok := reg.Lookup(rpc.ScopeAdmin, "7ffeeda0fd6b967a"); !ok {
		t.Fatal("expected 7ffeeda0fd6b967a in ScopeAdmin")
	}
	if _, ok := reg.Lookup(rpc.ScopeUser, "667c772dc4d0f8e0"); !ok {
		t.Fatal("expected 667c772dc4d0f8e0 in ScopeUser")
	}
	// Admin op must NOT be registered in ScopeUser.
	if _, ok := reg.Lookup(rpc.ScopeUser, "274d9658e990bccd"); ok {
		t.Fatal("admin op 274d9658e990bccd must not be in ScopeUser")
	}
	if _, ok := reg.Lookup(rpc.ScopeUser, "7ffeeda0fd6b967a"); ok {
		t.Fatal("admin op 7ffeeda0fd6b967a must not be in ScopeUser")
	}

	adm := adminSession()
	alice := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-alice"}

	// Auth boundary: non-admin session calling admin handler directly is rejected with 403.
	var se *rpc.StatusError
	_, err := callRPC(t, reg, rpc.ScopeAdmin, "274d9658e990bccd", alice, []any{"global.yaml"}, nil)
	if !errors.As(err, &se) || se.Status != 403 {
		t.Fatalf("expected 403 for user calling admin GET rule-file, got %v", err)
	}
	_, err = callRPC(t, reg, rpc.ScopeAdmin, "7ffeeda0fd6b967a", alice, map[string]any{
		"params":  []any{"global.yaml"},
		"content": "hacked",
	}, nil)
	if !errors.As(err, &se) || se.Status != 403 {
		t.Fatalf("expected 403 for user calling admin PUT rule-file, got %v", err)
	}

	// Admin PUT + GET roundtrip.
	_, err = callRPC(t, reg, rpc.ScopeAdmin, "7ffeeda0fd6b967a", adm, map[string]any{
		"params":  []any{"global.yaml"},
		"content": "rules:\n  - MATCH,DIRECT\n",
	}, nil)
	if err != nil {
		t.Fatalf("admin put rule-file: %v", err)
	}
	res, err := callRPC(t, reg, rpc.ScopeAdmin, "274d9658e990bccd", adm, []any{"global.yaml"}, nil)
	if err != nil {
		t.Fatalf("admin get rule-file: %v", err)
	}
	if res.(map[string]any)["content"] != "rules:\n  - MATCH,DIRECT\n" {
		t.Fatalf("unexpected content: %#v", res)
	}

	// Path traversal rejected.
	_, err = callRPC(t, reg, rpc.ScopeAdmin, "274d9658e990bccd", adm, []any{"../secret.yaml"}, nil)
	if !errors.As(err, &se) || se.Status != 400 {
		t.Fatalf("expected 400 for path traversal, got %v", err)
	}

	// User PUT rule file (667c772dc4d0f8e0).
	res, err = callRPC(t, reg, rpc.ScopeUser, "667c772dc4d0f8e0", alice, map[string]any{
		"params":  []any{"my-rules.yaml"},
		"content": "rules:\n  - DOMAIN,example.com,PROXY\n",
	}, nil)
	if err != nil {
		t.Fatalf("user put rule-file: %v", err)
	}
	if res.(map[string]any)["success"] != true {
		t.Fatalf("expected success=true, got %#v", res)
	}
}
