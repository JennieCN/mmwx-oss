package ops

import (
	"context"
	"errors"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestCustomRulesRegistrationAndCRUD(t *testing.T) {
	store, reg, svc := setupTestEnv(t)
	RegisterCustomRules(svc, reg)

	// Verify all 5 op-codes are registered in ScopeUser.
	for _, op := range []string{
		"1f91d1c83e58015e",
		"286718f255be55c6",
		"a621982d83aa6daf",
		"ac44c508b8fd7f73",
		"b53ba4c6b6bb8067",
	} {
		if _, ok := reg.Lookup(rpc.ScopeUser, op); !ok {
			t.Fatalf("expected opcode %s to be registered in ScopeUser", op)
		}
	}

	ctx := context.Background()
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO users (username, password_hash, role, is_active) VALUES ('alice', 'hash', 'user', 1), ('bob', 'hash', 'user', 1)`); err != nil {
		t.Fatalf("seed users: %v", err)
	}
	alice := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-alice"}
	bob := &auth.Session{UserID: 3, Username: "bob", Role: "user", Token: "tok-bob"}

	// Unauthenticated request rejected with 401.
	_, err := callRPC(t, reg, rpc.ScopeUser, "b53ba4c6b6bb8067", nil, nil, nil)
	var se *rpc.StatusError
	if !errors.As(err, &se) || se.Status != 401 {
		t.Fatalf("expected 401 for nil session, got %v", err)
	}

	// Create custom rule (1f91d1c83e58015e).
	res, err := callRPC(t, reg, rpc.ScopeUser, "1f91d1c83e58015e", alice, map[string]any{
		"name":    "direct-cn",
		"type":    "rules",
		"mode":    "prepend",
		"content": "DOMAIN-SUFFIX,cn,DIRECT",
	}, nil)
	if err != nil {
		t.Fatalf("create custom rule: %v", err)
	}
	created := res.(rpc.Response)
	if created.Status != 201 {
		t.Fatalf("expected 201 Created, got %d", created.Status)
	}
	id1 := created.Body.(map[string]any)["id"].(int64)

	// Save/create second rule via a621982d83aa6daf without id, then update with id.
	res, err = callRPC(t, reg, rpc.ScopeUser, "a621982d83aa6daf", alice, map[string]any{
		"name":    "my-provider",
		"type":    "rule-providers",
		"mode":    "append",
		"content": "reject:\n  type: http\n  behavior: domain",
	}, nil)
	if err != nil {
		t.Fatalf("save/create custom rule: %v", err)
	}
	id2 := res.(rpc.Response).Body.(map[string]any)["id"].(int64)

	_, err = callRPC(t, reg, rpc.ScopeUser, "a621982d83aa6daf", alice, map[string]any{
		"id":      id1,
		"content": "DOMAIN-SUFFIX,cn,DIRECT\nGEOIP,CN,DIRECT",
	}, nil)
	if err != nil {
		t.Fatalf("save/update custom rule: %v", err)
	}

	// Cross-user isolation: bob cannot toggle or delete alice's rule.
	_, err = callRPC(t, reg, rpc.ScopeUser, "ac44c508b8fd7f73", bob, map[string]any{
		"params":  []any{id1},
		"enabled": false,
	}, nil)
	if !errors.As(err, &se) || se.Status != 403 {
		t.Fatalf("expected 403 for cross-user toggle, got %v", err)
	}

	// Toggle enabled (ac44c508b8fd7f73) by alice.
	res, err = callRPC(t, reg, rpc.ScopeUser, "ac44c508b8fd7f73", alice, map[string]any{
		"params":  []any{id1},
		"enabled": false,
	}, nil)
	if err != nil {
		t.Fatalf("toggle custom rule: %v", err)
	}
	if res.(map[string]any)["enabled"] != false {
		t.Fatalf("expected enabled=false, got %#v", res)
	}

	// List (b53ba4c6b6bb8067): alice sees 2, bob sees 0.
	res, err = callRPC(t, reg, rpc.ScopeUser, "b53ba4c6b6bb8067", alice, nil, nil)
	if err != nil {
		t.Fatalf("list custom rules alice: %v", err)
	}
	listAlice := res.(map[string]any)["custom_rules"].([]map[string]any)
	if len(listAlice) != 2 {
		t.Fatalf("expected 2 rules for alice, got %d", len(listAlice))
	}
	res, err = callRPC(t, reg, rpc.ScopeUser, "b53ba4c6b6bb8067", bob, nil, nil)
	if err != nil {
		t.Fatalf("list custom rules bob: %v", err)
	}
	listBob := res.(map[string]any)["custom_rules"].([]map[string]any)
	if len(listBob) != 0 {
		t.Fatalf("expected 0 rules for bob, got %d", len(listBob))
	}

	// Delete (286718f255be55c6).
	res, err = callRPC(t, reg, rpc.ScopeUser, "286718f255be55c6", alice, []any{id2}, nil)
	if err != nil {
		t.Fatalf("delete custom rule: %v", err)
	}
	if res.(map[string]any)["deleted"] != true {
		t.Fatalf("expected deleted=true, got %#v", res)
	}
}
