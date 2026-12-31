package ops

import (
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestMasterStatusAuthAndRoundTrip(t *testing.T) {
	_, reg, _ := setupTestEnv(t)
	adm := adminSession()
	usr := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-user"}

	adminOps := []string{
		"8d2555c4a19495ee", "16446f2850b7dc51", "9b471b65b1e37715",
		"743263cc80e4744a", "2b4a14fd81b303f1", "93a2aa4ba4a332c1",
		"134e1d71011eb2d2", "0286224930af2b52",
		"5ff027958dad90c5", "30cbcdf39e2e7870",
		"8fecb49039d10a00", "0675681e1d9164a8",
		"890d2b627575e902", "c0f2a1094de704cb",
		"214ba9687f121b29", "8396e301da00840f",
		"ed3d3efadc94014c", "bdf9573c8d84db16",
		"56902d2eb08b45d4", "8e98d2d40fca3105",
		"1d13e2fef713ef21", "4d101eff17bf5c59",
	}
	for _, op := range adminOps {
		if _, ok := reg.Lookup(rpc.ScopeAdmin, op); !ok {
			t.Fatalf("master status op %s not registered", op)
		}
		_, err := callRPC(t, reg, rpc.ScopeAdmin, op, usr, nil, nil)
		assertStatusErr(t, err, 403, "non-admin on master status op "+op)
	}

	// setup-status is public on ScopeUser
	for _, op := range []string{"6aef8420eb880008", "af571db73f44f298"} {
		_, ok, isPublic := reg.LookupEntry(rpc.ScopeUser, op)
		if !ok || !isPublic {
			t.Fatalf("setup-status op %s must be registered public on ScopeUser (ok=%v public=%v)", op, ok, isPublic)
		}
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "6aef8420eb880008", nil, nil, nil); err != nil {
		t.Fatalf("public setup-status GET: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "af571db73f44f298", nil, map[string]any{
		"domain": "panel.example.com",
		"driver": "sqlite",
	}, nil); err != nil {
		t.Fatalf("initial setup-status POST: %v", err)
	}
	// Once initialized, non-admin POST must be rejected
	_, err := callRPC(t, reg, rpc.ScopeUser, "af571db73f44f298", usr, map[string]any{"domain": "evil.com"}, nil)
	assertStatusErr(t, err, 403, "post-init setup-status by non-admin")

	// master-domain-leftover upsert, get, remove
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "9b471b65b1e37715", adm, map[string]any{
		"domain": "old.example.com",
		"status": "nginx_configured",
	}, nil); err != nil {
		t.Fatalf("upsert leftover domain: %v", err)
	}
	loGet, err := callRPC(t, reg, rpc.ScopeAdmin, "8d2555c4a19495ee", adm, nil, nil)
	if err != nil {
		t.Fatalf("get leftover domains: %v", err)
	}
	if loGet.(map[string]any)["domains"].(map[string]string)["old.example.com"] != "nginx_configured" {
		t.Fatalf("unexpected leftover domains: %#v", loGet)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "16446f2850b7dc51", adm, map[string]any{
		"domain": "old.example.com",
	}, nil); err != nil {
		t.Fatalf("remove leftover domain: %v", err)
	}

	// master-cert-status check, sync, get (including dns_providers list)
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "def2ca7e98b054a9", adm, map[string]any{
		"name":          "cf-test",
		"provider_type": "cloudflare",
		"credentials":   map[string]any{"api_token": "secret"},
	}, nil); err != nil {
		t.Fatalf("create dns provider: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "2b4a14fd81b303f1", adm, nil, nil); err != nil {
		t.Fatalf("check master cert status: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "93a2aa4ba4a332c1", adm, nil, nil); err != nil {
		t.Fatalf("sync master cert status: %v", err)
	}
	mcGet, err := callRPC(t, reg, rpc.ScopeAdmin, "743263cc80e4744a", adm, nil, nil)
	if err != nil {
		t.Fatalf("get master cert status: %v", err)
	}
	if mcGet.(map[string]any)["status"] != "synced" {
		t.Fatalf("expected status=synced, got %#v", mcGet)
	}
	if provs, ok := mcGet.(map[string]any)["providers"].([]map[string]any); !ok || len(provs) != 1 || provs[0]["name"] != "cf-test" {
		t.Fatalf("expected 1 dns provider in master-cert-status, got %#v", mcGet.(map[string]any)["providers"])
	}

	// master-url PUT & GET
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "0286224930af2b52", adm, map[string]any{
		"master_url":       "https://master.example.com",
		"subscription_url": "https://sub.example.com",
	}, nil); err != nil {
		t.Fatalf("put master-url: %v", err)
	}
	muGet, err := callRPC(t, reg, rpc.ScopeAdmin, "134e1d71011eb2d2", adm, nil, nil)
	if err != nil {
		t.Fatalf("get master-url: %v", err)
	}
	if muGet.(map[string]any)["master_url"] != "https://master.example.com" {
		t.Fatalf("unexpected master_url: %#v", muGet)
	}

	// Boolean toggle settings
	toggleCases := []struct {
		getOp string
		putOp string
		body  map[string]any
		key   string
	}{
		{"5ff027958dad90c5", "30cbcdf39e2e7870", map[string]any{"external_https": true}, "external_https"},
		{"8fecb49039d10a00", "0675681e1d9164a8", map[string]any{"require_encryption": true}, "require_encryption"},
		{"890d2b627575e902", "c0f2a1094de704cb", map[string]any{"silent_mode": true}, "silent_mode"},
		{"214ba9687f121b29", "8396e301da00840f", map[string]any{"enabled": true}, "enabled"},
		{"ed3d3efadc94014c", "bdf9573c8d84db16", map[string]any{"enable_short_link": true}, "enable_short_link"},
	}
	for _, tc := range toggleCases {
		if _, err := callRPC(t, reg, rpc.ScopeAdmin, tc.putOp, adm, tc.body, nil); err != nil {
			t.Fatalf("put %s: %v", tc.key, err)
		}
		res, err := callRPC(t, reg, rpc.ScopeAdmin, tc.getOp, adm, nil, nil)
		if err != nil {
			t.Fatalf("get %s: %v", tc.key, err)
		}
		if res.(map[string]any)[tc.key] != true {
			t.Fatalf("expected %s=true, got %#v", tc.key, res)
		}
	}

	// ddns-status POST & GET
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "8e98d2d40fca3105", adm, []any{7}, nil); err != nil {
		t.Fatalf("sync ddns-status: %v", err)
	}
	ddnsGet, err := callRPC(t, reg, rpc.ScopeAdmin, "56902d2eb08b45d4", adm, []any{7}, nil)
	if err != nil {
		t.Fatalf("get ddns-status: %v", err)
	}
	if ddnsGet.(map[string]any)["status"] != "syncing" {
		t.Fatalf("unexpected ddns-status: %#v", ddnsGet)
	}

	// geoip-status POST & GET
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "4d101eff17bf5c59", adm, map[string]any{"family": "ipv6"}, nil); err != nil {
		t.Fatalf("post geoip-status: %v", err)
	}
	geoGet, err := callRPC(t, reg, rpc.ScopeAdmin, "1d13e2fef713ef21", adm, nil, nil)
	if err != nil {
		t.Fatalf("get geoip-status: %v", err)
	}
	if geoGet.(map[string]any)["family"] != "ipv6" {
		t.Fatalf("unexpected geoip-status: %#v", geoGet)
	}
}
