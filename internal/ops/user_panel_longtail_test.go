package ops

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"strings"
	"testing"
	"time"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func testTOTPNow(secret string) string {
	norm := strings.ToUpper(strings.TrimRight(secret, "="))
	if pad := len(norm) % 8; pad != 0 {
		norm += strings.Repeat("=", 8-pad)
	}
	key, _ := base32.StdEncoding.DecodeString(norm)
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(time.Now().Unix()/30))
	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	bin := (int(sum[off]&0x7f) << 24) |
		(int(sum[off+1]&0xff) << 16) |
		(int(sum[off+2]&0xff) << 8) |
		int(sum[off+3]&0xff)
	return fmt.Sprintf("%06d", bin%1000000)
}

func TestUserPanelLongtail(t *testing.T) {
	store, reg, svc := setupTestEnv(t)
	ctx := context.Background()

	adminSess := &auth.Session{Username: "admin", Role: "admin"}
	aliceSess := &auth.Session{Username: "alice", Role: "user"}

	aliceHash, err := auth.HashPassword("oldpass123!")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `INSERT INTO users (username, password_hash, role, is_active) VALUES ('alice', ?, 'user', 1)`, aliceHash); err != nil {
		t.Fatalf("seed alice: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `INSERT INTO users (username, password_hash, role, is_active) VALUES ('bob', 'h', 'user', 1)`); err != nil {
		t.Fatalf("seed bob: %v", err)
	}

	publicOps := []string{
		"af27c2a2aa96215b", "d3667e1b9632610e", "e267e7b0d144409f", "e84a3c1a795d55be",
		"178178240b76b6b5", "1cc154aa90bce5bd", "1e9a7bc3bbac9b61", "8d636507a61793fa",
	}
	for _, op := range publicOps {
		if _, ok := reg.Lookup(rpc.ScopeUser, op); !ok {
			t.Fatalf("public op %s not registered", op)
		}
	}

	userAuthOps := []string{
		"86be0d12e03bac6e", "0b7605838a2c30df", "e2995d541a002ebb", "f7177b055561206a",
		"b5932f25937da06e", "941c184d98d3fec8", "33eec771d7c4427d", "66a47b707255a848",
		"6ada6023847d95c0", "6b0856c86aeafb3a", "6d580fac13a02792", "8c9ec059c6f590c3",
		"d5d72fdc8d0da145", "d7f51baec9b35af1", "dcc0406805094624", "e7272ed525d2f403",
		"ff1f6d7f55aa12dd", "fff31ea559d3d650", "61ad2af61d577b98", "8721157cbbb3e22f",
		"d3df32eef05d2933", "e8b35fbb6be26e4a",
	}
	for _, op := range userAuthOps {
		if _, ok := reg.Lookup(rpc.ScopeUser, op); !ok {
			t.Fatalf("user op %s not registered", op)
		}
		if _, err := callRPC(t, reg, rpc.ScopeUser, op, nil, nil, nil); err == nil {
			t.Fatalf("expected 401 on user op %s", op)
		}
	}

	adminOps := []string{
		"112411b24469f99d", "209398eb23b1daa9", "986e93a0bad87fcd",
		"4060477b9b89a267", "49622c4eb2df888f", "60714435d2954a69", "7cca98762df7607a",
		"140074508658afce", "28d6d37f9eb3e458", "375b1839c97b790f", "39b6dc29b0e71be7",
		"4e64659fd8bd9731", "4ea57993050010d1", "68fe1566533374c0", "6e2932329c3ec02d",
		"7d875b19e28b94a8", "b3213cfcb0ddf3c5",
	}
	for _, op := range adminOps {
		if _, ok := reg.Lookup(rpc.ScopeAdmin, op); !ok {
			t.Fatalf("admin op %s not registered", op)
		}
		if _, err := callRPC(t, reg, rpc.ScopeAdmin, op, aliceSess, nil, nil); err == nil {
			t.Fatalf("expected 403 on admin op %s", op)
		}
		if _, err := callRPC(t, reg, rpc.ScopeAdmin, op, adminSess, nil, nil); err != nil {
			t.Fatalf("admin op %s failed: %v", op, err)
		}
	}

	// Public config & domain check
	if res, err := callRPC(t, reg, rpc.ScopeUser, "af27c2a2aa96215b", nil, map[string]any{"domain": "example.com"}, nil); err != nil {
		t.Fatalf("domain check: %v", err)
	} else if res.(map[string]any)["valid"] != true {
		t.Fatalf("expected valid domain, got %v", res)
	}
	for _, op := range []string{"e84a3c1a795d55be", "178178240b76b6b5", "1cc154aa90bce5bd", "1e9a7bc3bbac9b61", "8d636507a61793fa"} {
		if _, err := callRPC(t, reg, rpc.ScopeUser, op, nil, nil, nil); err != nil {
			t.Fatalf("public GET op %s failed: %v", op, err)
		}
	}

	// 2FA setup -> enable -> public TOTP login -> public recovery login -> disable
	setupRes, err := callRPC(t, reg, rpc.ScopeUser, "0b7605838a2c30df", aliceSess, map[string]any{}, nil)
	if err != nil {
		t.Fatalf("2fa setup: %v", err)
	}
	secret := setupRes.(map[string]any)["secret"].(string)
	if secret == "" {
		t.Fatal("expected non-empty totp secret")
	}
	totpCode := testTOTPNow(secret)
	enableRes, err := callRPC(t, reg, rpc.ScopeUser, "e2995d541a002ebb", aliceSess, map[string]any{"code": totpCode}, nil)
	if err != nil {
		t.Fatalf("2fa enable: %v", err)
	}
	recCodes := enableRes.(map[string]any)["recovery_codes"].([]string)
	if len(recCodes) == 0 {
		t.Fatal("expected recovery codes")
	}

	statusRes, err := callRPC(t, reg, rpc.ScopeUser, "86be0d12e03bac6e", aliceSess, nil, nil)
	if err != nil || statusRes.(map[string]any)["enabled"] != true {
		t.Fatalf("expected 2fa enabled, got %v err=%v", statusRes, err)
	}

	// Invalid / unresolved 2FA token must be rejected (401), never silently verified
	if _, err := callRPC(t, reg, rpc.ScopeUser, "e267e7b0d144409f", nil, map[string]any{"two_factor_token": "forged-unknown-token", "code": totpCode}, nil); err == nil {
		t.Fatal("expected unknown 2fa token to fail")
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "d3667e1b9632610e", nil, map[string]any{"two_factor_token": "forged-unknown-token", "recovery_code": recCodes[0]}, nil); err == nil {
		t.Fatal("expected unknown 2fa token on recovery login to fail")
	}

	_ = svc.setSystemSetting(ctx, "2fa_pending:tok-alice-code", "alice")
	if _, err := callRPC(t, reg, rpc.ScopeUser, "e267e7b0d144409f", nil, map[string]any{"two_factor_token": "tok-alice-code", "code": "000000"}, nil); err == nil {
		t.Fatal("expected invalid 2fa code to fail")
	}
	codeLoginRes, err := callRPC(t, reg, rpc.ScopeUser, "e267e7b0d144409f", nil, map[string]any{"two_factor_token": "tok-alice-code", "code": totpCode}, nil)
	if err != nil {
		t.Fatalf("valid 2fa code login failed: %v", err)
	}
	if tok, _ := codeLoginRes.(map[string]any)["token"].(string); len(tok) < 32 {
		t.Fatalf("expected valid session token from 2fa code login, got %#v", codeLoginRes)
	}
	// Pending token must be single-use
	if _, err := callRPC(t, reg, rpc.ScopeUser, "e267e7b0d144409f", nil, map[string]any{"two_factor_token": "tok-alice-code", "code": totpCode}, nil); err == nil {
		t.Fatal("expected replayed single-use 2fa pending token to fail")
	}

	_ = svc.setSystemSetting(ctx, "2fa_pending:tok-alice-rec", "alice")
	if _, err := callRPC(t, reg, rpc.ScopeUser, "d3667e1b9632610e", nil, map[string]any{"two_factor_token": "tok-alice-rec", "recovery_code": "WRONG"}, nil); err == nil {
		t.Fatal("expected invalid recovery code to fail")
	}
	recLoginRes, err := callRPC(t, reg, rpc.ScopeUser, "d3667e1b9632610e", nil, map[string]any{"two_factor_token": "tok-alice-rec", "recovery_code": recCodes[0]}, nil)
	if err != nil {
		t.Fatalf("valid recovery code login failed: %v", err)
	}
	if tok, _ := recLoginRes.(map[string]any)["token"].(string); len(tok) < 32 {
		t.Fatalf("expected valid session token from 2fa recovery login, got %#v", recLoginRes)
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "f7177b055561206a", aliceSess, map[string]any{"password": "wrong"}, nil); err == nil {
		t.Fatal("expected disable 2fa with wrong password to fail")
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "f7177b055561206a", aliceSess, map[string]any{"password": "oldpass123!"}, nil); err != nil {
		t.Fatalf("disable 2fa failed: %v", err)
	}

	// Password change
	if _, err := callRPC(t, reg, rpc.ScopeUser, "b5932f25937da06e", aliceSess, map[string]any{"current_password": "wrong", "new_password": "newpass123!"}, nil); err == nil {
		t.Fatal("expected wrong current_password to fail")
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "b5932f25937da06e", aliceSess, map[string]any{"current_password": "oldpass123!", "new_password": "newpass123!"}, nil); err != nil {
		t.Fatalf("change password failed: %v", err)
	}

	// Package assignment ownership check
	if _, err := store.DB.ExecContext(ctx, `INSERT INTO packages (id, name) VALUES (1, 'Starter')`); err != nil {
		t.Fatalf("seed package: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `INSERT INTO user_package_assignments (id, username, package_id, short_code) VALUES (10, 'alice', 1, 'sc_a'), (11, 'bob', 1, 'sc_b')`); err != nil {
		t.Fatalf("seed assignments: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "d3df32eef05d2933", aliceSess, map[string]any{"assignment_id": 11}, nil); err == nil {
		t.Fatal("expected 403 when updating bob's assignment")
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "d3df32eef05d2933", aliceSess, map[string]any{"assignment_id": 10}, nil); err != nil {
		t.Fatalf("update own assignment failed: %v", err)
	}

	// Remaining user ops smoke check
	userSmoke := []struct {
		op   string
		body map[string]any
	}{
		{"941c184d98d3fec8", map[string]any{"node_id": 1, "healthy": true, "label": "ok"}},
		{"33eec771d7c4427d", nil},
		{"66a47b707255a848", nil},
		{"6ada6023847d95c0", nil},
		{"6b0856c86aeafb3a", map[string]any{"params": []any{"ping"}}},
		{"6d580fac13a02792", nil},
		{"8c9ec059c6f590c3", nil},
		{"d5d72fdc8d0da145", nil},
		{"d7f51baec9b35af1", map[string]any{"state": map[string]any{"tab": "nodes"}}},
		{"dcc0406805094624", map[string]any{"id": 1}},
		{"e7272ed525d2f403", map[string]any{"remember_me": true}},
		{"ff1f6d7f55aa12dd", nil},
		{"fff31ea559d3d650", map[string]any{"session": "s1", "name": "default"}},
		{"61ad2af61d577b98", nil},
		{"8721157cbbb3e22f", nil},
		{"e8b35fbb6be26e4a", nil},
	}
	for _, tc := range userSmoke {
		if _, err := callRPC(t, reg, rpc.ScopeUser, tc.op, aliceSess, tc.body, nil); err != nil {
			t.Fatalf("user op %s failed: %v", tc.op, err)
		}
	}
}
