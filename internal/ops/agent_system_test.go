package ops

import (
	"errors"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestAgentSystemRegistrationAndAuthBoundary(t *testing.T) {
	_, reg, _ := setupTestEnv(t)
	userSess := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-user"}

	adminOps := []string{
		"a48f7152321c0b86",
		"bbadf6173ac7ebc2",
		"8c6355509ea3c460",
		"764df4515062b368",
		"3d2049897edb3f76",
		"deca0ba2490f4ebd",
		"fd70927340c90649",
		"f21d6f1fd0fcb7d7",
		"b40111d952888ce8",
		"47999aab04c04bd2",
		"44135851a24bc3cb",
		"b58e9c39c047b32f",
		"9312d66e7aa1f7bc",
		"2443196dd85532c5",
		"27dc43af345ef2bc",
		"88660617071986f3",
		"0595f6a436a92d65",
		"d246e16f67c7ff3f",
		"88403d1d0b4ff104",
		"f3c360ac1516917f",
		"fcf56c5ee7b76f06",
		"a379784e66926e59",
		"f42d98dfe86035a6",
		"21fa70cb45003930",
		"bc5915383a07ed7d",
	}
	for _, op := range adminOps {
		if _, ok := reg.Lookup(rpc.ScopeAdmin, op); !ok {
			t.Fatalf("expected opcode %s registered in ScopeAdmin", op)
		}
		if _, ok := reg.Lookup(rpc.ScopeUser, op); ok {
			t.Fatalf("expected opcode %s NOT registered in ScopeUser", op)
		}
		_, err := callRPC(t, reg, rpc.ScopeAdmin, op, userSess, nil, nil)
		var se *rpc.StatusError
		if !errors.As(err, &se) || se.Status != 403 {
			t.Fatalf("expected 403 for user calling %s, got %v", op, err)
		}
	}

	userOps := []string{
		"95a4d5581a050954",
		"09c9dbb0eeba2003",
	}
	for _, op := range userOps {
		if _, ok := reg.Lookup(rpc.ScopeUser, op); !ok {
			t.Fatalf("expected opcode %s registered in ScopeUser", op)
		}
	}
}

func TestAgentSystemSpeedTestersAndSettingsCRUD(t *testing.T) {
	store, reg, _ := setupTestEnv(t)
	adm := adminSession()
	userSess := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-user"}

	// Create speed tester (8c6355509ea3c460).
	cRes, err := callRPC(t, reg, rpc.ScopeAdmin, "8c6355509ea3c460", adm, map[string]any{
		"name":  "hk-speed-1",
		"token": "secret-speed-tok",
	}, nil)
	if err != nil {
		t.Fatalf("create speed tester: %v", err)
	}
	cBody := cRes.(rpc.Response).Body.(map[string]any)
	testerID := cBody["id"].(int64)

	// Rename speed tester (764df4515062b368).
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "764df4515062b368", adm, map[string]any{
		"id":   testerID,
		"name": "hk-speed-v2",
	}, nil); err != nil {
		t.Fatalf("rename speed tester: %v", err)
	}

	// List speed testers (bbadf6173ac7ebc2).
	lRes, err := callRPC(t, reg, rpc.ScopeAdmin, "bbadf6173ac7ebc2", adm, nil, nil)
	if err != nil {
		t.Fatalf("list speed testers: %v", err)
	}
	items := lRes.(map[string]any)["speed_testers"].([]map[string]any)
	if len(items) != 1 || items[0]["name"] != "hk-speed-v2" {
		t.Fatalf("unexpected speed_testers: %+v", items)
	}

	// Delete speed tester (3d2049897edb3f76).
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "3d2049897edb3f76", adm, map[string]any{
		"id": testerID,
	}, nil); err != nil {
		t.Fatalf("delete speed tester: %v", err)
	}

	// Toggle agent-log-enabled (bc5915383a07ed7d -> 21fa70cb45003930).
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "bc5915383a07ed7d", adm, map[string]any{
		"agent_log_enabled": true,
	}, nil); err != nil {
		t.Fatalf("set agent_log_enabled: %v", err)
	}
	logRes, err := callRPC(t, reg, rpc.ScopeAdmin, "21fa70cb45003930", adm, nil, nil)
	if err != nil {
		t.Fatalf("get agent_log_enabled: %v", err)
	}
	if logRes.(map[string]any)["agent_log_enabled"] != true {
		t.Fatalf("expected agent_log_enabled=true, got %+v", logRes)
	}

	// User miu-all-clients toggle (09c9dbb0eeba2003 -> 95a4d5581a050954).
	if _, err := callRPC(t, reg, rpc.ScopeUser, "09c9dbb0eeba2003", userSess, map[string]any{
		"enabled": true,
	}, nil); err != nil {
		t.Fatalf("set user miu-all-clients: %v", err)
	}
	miuRes, err := callRPC(t, reg, rpc.ScopeUser, "95a4d5581a050954", userSess, nil, nil)
	if err != nil {
		t.Fatalf("get user miu-all-clients: %v", err)
	}
	if miuRes.(map[string]any)["enabled"] != true {
		t.Fatalf("expected user miu-all-clients enabled=true, got %+v", miuRes)
	}

	// Query node-probe & xray-snapshots empty states safely.
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "47999aab04c04bd2", adm, nil, nil); err != nil {
		t.Fatalf("get node-probe: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "d246e16f67c7ff3f", adm, nil, map[string]any{"server_id": 1}); err != nil {
		t.Fatalf("list xray-snapshots: %v", err)
	}
	_ = store
}
