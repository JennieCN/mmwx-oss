package ops

import (
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestSystemMisc(t *testing.T) {
	store, reg, _ := setupTestEnv(t)

	adminSess := &auth.Session{Username: "admin", Role: "admin"}
	userSess := &auth.Session{Username: "alice", Role: "user"}

	adminOps := []string{
		"17b1e7a0c13f96ab", "65a0c05f7eee4ce7", "a45956f12348fcae",
		"1d9d918780b0dbbf", "2ca3ca7d8496f8c3",
		"2ae8907176036fd3", "39a34973690b022f", "f91e0e17e55c52f7",
		"4998ebc3a4685077", "8348105d7adc23c9", "8db8744ebca6d5da",
		"1e3e0271db010440", "adf2cd07545a1709", "ca7d4cdf409011cb",
		"8b8ed0a09263c11a", "a438f7826ba0a585",
		"9181389ca5bc7c9c", "c805d60fe0ee7426",
		"04d5adbb99d68658", "d4b47609fbfc0fd8",
		"41d0e2e7372eadd3", "5db7e726f6350e68",
		"00af8853980f07b3", "00f217bee7e901ac",
		"74bd7c485e538bcf", "d1a9aabf4db99337", "faf7760a89c63eda",
		"d0b9457c5c3abee9", "8068687f07aa7545",
		"50a2e3c46172e7dd", "7910be08f5d03b83",
		"0d51a6ec35d92f34", "127232e11a6ac070",
		"29aaa289635eb91c", "ae98a07bba7014cb", "4609ae7f35b02953",
	}
	for _, op := range adminOps {
		if _, ok := reg.Lookup(rpc.ScopeAdmin, op); !ok {
			t.Fatalf("admin op %s not registered", op)
		}
		if _, err := callRPC(t, reg, rpc.ScopeAdmin, op, userSess, nil, nil); err == nil {
			t.Fatalf("expected 403 on admin op %s", op)
		}
	}

	// Roundtrip: forward-settings.
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "5db7e726f6350e68", adminSess, map[string]any{"hide_exit_nodes": true}, nil); err != nil {
		t.Fatalf("put forward settings: %v", err)
	}
	fwdRes, err := callRPC(t, reg, rpc.ScopeAdmin, "41d0e2e7372eadd3", adminSess, nil, nil)
	if err != nil {
		t.Fatalf("get forward settings: %v", err)
	}
	if fwdRes.(map[string]any)["hide_exit_nodes"] != true {
		t.Fatalf("expected hide_exit_nodes=true, got %v", fwdRes)
	}

	// Roundtrip: probe-disguise-settings.
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "4609ae7f35b02953", adminSess, map[string]any{"probe_disguise_enabled": true, "probe_disguise_title": "Status"}, nil); err != nil {
		t.Fatalf("put probe disguise: %v", err)
	}
	pdRes, err := callRPC(t, reg, rpc.ScopeAdmin, "29aaa289635eb91c", adminSess, nil, nil)
	if err != nil {
		t.Fatalf("get probe disguise: %v", err)
	}
	if pdRes.(map[string]any)["settings"].(map[string]any)["probe_disguise_title"] != "Status" {
		t.Fatalf("unexpected probe disguise settings: %v", pdRes)
	}

	// Roundtrip: admin-log-files.
	if _, err := store.DB.Exec(`INSERT INTO task_runs (task_name, started_at, duration_ms, status, detail) VALUES ('sync_nodes', '2026-12-10T00:00:00Z', 42, 'ok', 'done')`); err != nil {
		t.Fatalf("seed task_runs: %v", err)
	}
	logRes, err := callRPC(t, reg, rpc.ScopeAdmin, "50a2e3c46172e7dd", adminSess, nil, nil)
	if err != nil {
		t.Fatalf("get admin log files: %v", err)
	}
	items := logRes.(map[string]any)["items"].([]map[string]any)
	if len(items) != 1 || items[0]["task_name"] != "sync_nodes" || items[0]["duration_ms"] != int64(42) || items[0]["detail"] != "done" {
		t.Fatalf("unexpected admin log files: %v", logRes)
	}
}
