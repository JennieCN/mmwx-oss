package ops

import (
	"errors"
	"strings"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func assertStatusErr(t *testing.T, err error, wantStatus int, context string) {
	t.Helper()
	var se *rpc.StatusError
	if !errors.As(err, &se) || se.Status != wantStatus {
		t.Fatalf("%s: expected status %d, got %v", context, wantStatus, err)
	}
}

func TestSecurityRegistrationAndAuthBoundaries(t *testing.T) {
	_, reg, _ := setupTestEnv(t)
	usr := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-user"}

	userOps := []string{
		"376d9739d7595232", "8a0b8a2364615757", "b84ba3e4b0060cbb",
		"4a4c2d9905013380", "a80fedb976e53deb",
		"37a9b590baad6b06", "5c6340345dc786d2",
		"1cc7ac4376e76a9a", "396d292370cef1d5",
	}
	for _, op := range userOps {
		if _, ok := reg.Lookup(rpc.ScopeUser, op); !ok {
			t.Fatalf("user op %s not registered", op)
		}
		_, err := callRPC(t, reg, rpc.ScopeUser, op, nil, nil, nil)
		assertStatusErr(t, err, 401, "anonymous user op "+op)
	}

	adminOps := []string{
		"11f2f40a135ff53d", "401c6fc8baf6a4cb",
		"69b1c17cb6b2b26", "02e7277fdfc64e55", "bba220683158926a", "731c972d30ee76ee",
		"86370649f9a86360", "4102c0faed84dfd3",
		"92d2d484a00526a4", "a684e2c9849f29d8", "6fba54ff034f4f46",
	}
	for _, op := range adminOps {
		if _, ok := reg.Lookup(rpc.ScopeAdmin, op); !ok {
			t.Fatalf("admin op %s not registered", op)
		}
		_, err := callRPC(t, reg, rpc.ScopeAdmin, op, usr, nil, nil)
		assertStatusErr(t, err, 403, "non-admin on admin op "+op)
	}
}

func TestSecurityAPITokensHashedAndCRUD(t *testing.T) {
	store, reg, _ := setupTestEnv(t)
	usr := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-user"}

	// Create API token
	res, err := callRPC(t, reg, rpc.ScopeUser, "8a0b8a2364615757", usr, map[string]any{
		"name": "cli-token",
	}, nil)
	if err != nil {
		t.Fatalf("create api token: %v", err)
	}
	resp, ok := res.(rpc.Response)
	if !ok || resp.Status != 201 {
		t.Fatalf("expected 201 rpc.Response, got %#v", res)
	}
	body := resp.Body.(map[string]any)
	plainToken, _ := body["token"].(string)
	if !strings.HasPrefix(plainToken, "mmwx_") {
		t.Fatalf("expected mmwx_ prefixed token, got %q", plainToken)
	}

	// Verify plaintext is NOT stored in DB; SHA-256 hash IS stored.
	var storedHash string
	if err := store.DB.QueryRow(`SELECT token_hash FROM user_api_tokens WHERE username = 'alice'`).Scan(&storedHash); err != nil {
		t.Fatalf("query user_api_tokens: %v", err)
	}
	if storedHash == plainToken {
		t.Fatalf("token_hash must not equal plaintext token")
	}
	if storedHash != hashTokenSHA256(plainToken) {
		t.Fatalf("stored hash mismatch: got %s, want %s", storedHash, hashTokenSHA256(plainToken))
	}

	// List API tokens (must not leak token_hash or plaintext)
	listRes, err := callRPC(t, reg, rpc.ScopeUser, "376d9739d7595232", usr, nil, nil)
	if err != nil {
		t.Fatalf("list api tokens: %v", err)
	}
	tokens := listRes.(map[string]any)["tokens"].([]map[string]any)
	if len(tokens) != 1 || tokens[0]["name"] != "cli-token" {
		t.Fatalf("unexpected tokens list: %#v", tokens)
	}
	if _, exists := tokens[0]["token_hash"]; exists {
		t.Fatalf("token_hash should not be exposed in list response")
	}

	// Delete by plaintext token
	if _, err := callRPC(t, reg, rpc.ScopeUser, "b84ba3e4b0060cbb", usr, []any{plainToken}, nil); err != nil {
		t.Fatalf("delete api token: %v", err)
	}
	listRes2, err := callRPC(t, reg, rpc.ScopeUser, "376d9739d7595232", usr, nil, nil)
	if err != nil {
		t.Fatalf("list api tokens after delete: %v", err)
	}
	if got := len(listRes2.(map[string]any)["tokens"].([]map[string]any)); got != 0 {
		t.Fatalf("expected 0 tokens after delete, got %d", got)
	}
}

func TestSecurityUserTokenBansLocksAndFirewall(t *testing.T) {
	store, reg, _ := setupTestEnv(t)
	adm := adminSession()
	usr := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-user"}

	// user-token GET & PUT
	utRes, err := callRPC(t, reg, rpc.ScopeUser, "4a4c2d9905013380", usr, nil, nil)
	if err != nil {
		t.Fatalf("get user-token: %v", err)
	}
	if utRes.(map[string]any)["token"] == "" {
		t.Fatalf("expected non-empty user token")
	}
	utPut, err := callRPC(t, reg, rpc.ScopeUser, "a80fedb976e53deb", usr, map[string]any{
		"custom_user_short_code": "alice-sub",
	}, nil)
	if err != nil {
		t.Fatalf("put user-token: %v", err)
	}
	if utPut.(map[string]any)["custom_user_short_code"] != "alice-sub" {
		t.Fatalf("unexpected custom_user_short_code: %#v", utPut)
	}

	// security-settings GET & PUT
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "401c6fc8baf6a4cb", adm, map[string]any{
		"id":                  1,
		"brute_force_enabled": true,
	}, nil); err != nil {
		t.Fatalf("put security-settings: %v", err)
	}
	secGet, err := callRPC(t, reg, rpc.ScopeAdmin, "11f2f40a135ff53d", adm, nil, nil)
	if err != nil {
		t.Fatalf("get security-settings: %v", err)
	}
	if secGet.(map[string]any)["brute_force_enabled"] != true {
		t.Fatalf("expected brute_force_enabled=true, got %#v", secGet)
	}

	// admin-security-bans POST, GET, PUT whitelist, DELETE
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "02e7277fdfc64e55", adm, map[string]any{
		"ip":        "203.0.113.9",
		"reason":    "brute force",
		"permanent": true,
	}, nil); err != nil {
		t.Fatalf("create ban: %v", err)
	}
	bansRes, err := callRPC(t, reg, rpc.ScopeAdmin, "69b1c17cb6b2b26", adm, nil, nil)
	if err != nil {
		t.Fatalf("list bans: %v", err)
	}
	if len(bansRes.(map[string]any)["bans"].([]map[string]any)) != 1 {
		t.Fatalf("expected 1 ban, got %#v", bansRes)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "731c972d30ee76ee", adm, map[string]any{
		"manual_entries":               []string{"1.2.3.4"},
		"auto_include_managed_servers": true,
	}, nil); err != nil {
		t.Fatalf("save ban whitelist: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "bba220683158926a", adm, []any{"203.0.113.9"}, nil); err != nil {
		t.Fatalf("delete ban: %v", err)
	}

	// admin-security-login-locks GET & DELETE
	if _, err := store.DB.Exec(`INSERT INTO security_events (ip, kind, username, detail) VALUES ('198.51.100.2', 'login_lock', 'bob', 'too many attempts')`); err != nil {
		t.Fatalf("seed security_event: %v", err)
	}
	locksRes, err := callRPC(t, reg, rpc.ScopeAdmin, "86370649f9a86360", adm, nil, nil)
	if err != nil {
		t.Fatalf("list login locks: %v", err)
	}
	if len(locksRes.(map[string]any)["events"].([]map[string]any)) != 1 {
		t.Fatalf("expected 1 login lock event, got %#v", locksRes)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "4102c0faed84dfd3", adm, []any{"user", "bob"}, nil); err != nil {
		t.Fatalf("delete login lock: %v", err)
	}

	// firewall-token GET & rotate
	ft1, err := callRPC(t, reg, rpc.ScopeUser, "37a9b590baad6b06", usr, nil, nil)
	if err != nil {
		t.Fatalf("get firewall-token: %v", err)
	}
	ft2, err := callRPC(t, reg, rpc.ScopeUser, "5c6340345dc786d2", usr, nil, nil)
	if err != nil {
		t.Fatalf("rotate firewall-token: %v", err)
	}
	if ft1.(map[string]any)["token"] == ft2.(map[string]any)["token"] {
		t.Fatalf("expected rotated firewall token to differ")
	}

	// firewall-whitelist-mine POST & DELETE, plus admin firewall-whitelist GET/PUT/DELETE
	if _, err := callRPC(t, reg, rpc.ScopeUser, "1cc7ac4376e76a9a", usr, map[string]any{
		"ip":        "192.0.2.55",
		"server_id": 1,
		"note":      "home",
	}, nil); err != nil {
		t.Fatalf("add my firewall whitelist: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "a684e2c9849f29d8", adm, map[string]any{
		"quota":      5,
		"ttl_days":   7,
		"server_ids": []int64{1},
	}, nil); err != nil {
		t.Fatalf("put firewall-whitelist config: %v", err)
	}
	fwGet, err := callRPC(t, reg, rpc.ScopeAdmin, "92d2d484a00526a4", adm, nil, nil)
	if err != nil {
		t.Fatalf("get firewall-whitelist: %v", err)
	}
	if len(fwGet.(map[string]any)["entries"].([]map[string]any)) != 1 {
		t.Fatalf("expected 1 whitelist entry, got %#v", fwGet)
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "396d292370cef1d5", usr, nil, map[string]any{"ip": "192.0.2.55"}); err != nil {
		t.Fatalf("delete my firewall whitelist: %v", err)
	}
	// Seed another entry and delete via admin op
	if _, err := callRPC(t, reg, rpc.ScopeUser, "1cc7ac4376e76a9a", usr, map[string]any{
		"ip":        "192.0.2.56",
		"server_id": 2,
	}, nil); err != nil {
		t.Fatalf("add second whitelist entry: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "6fba54ff034f4f46", adm, nil, map[string]any{
		"server_id": 2,
		"ip":        "192.0.2.56",
	}); err != nil {
		t.Fatalf("admin delete firewall whitelist: %v", err)
	}
}
