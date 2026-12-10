package ops

import (
	"errors"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestXrayServersLongtailRegistrationAndAuthBoundary(t *testing.T) {
	_, reg, _ := setupTestEnv(t)
	userSess := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-user"}

	adminOps := []string{
		"05c8ee0937fb711e",
		"0692acf1fc24bf7c",
		"09ca9da17952dbc1",
		"0b45119b7880910f",
		"102f6ac839bef51a",
		"106428e7331e01c5",
		"16daca521b7f193f",
		"1815c64409ce6003",
		"1b1746e8619cf2c7",
		"1dc0df35fa05a429",
		"21494838841fd443",
		"258c33e9527e20b1",
		"281a27e3ee30efc0",
		"2944a338abdb0611",
		"50209b1e30f5c6fe",
		"53f298821189239d",
		"54a4ef99a0b072a9",
		"56ada07c8388fb23",
		"5717728f4b27cec4",
		"5b62d6d8a9917a0a",
		"60941c7071f2390d",
		"61716b74943e27af",
		"64db883910e1cbfd",
		"655b10ea368b8b00",
		"66eab29fa2351d1c",
		"70c2844d726a0cbf",
		"71ae191c7b61ecc5",
		"722bb2ac2e60bc4c",
		"7255b4387574accb",
		"759b9a5c5786a8a8",
		"77b5a7f1ab810bf8",
		"791c2edefef6d997",
		"83fee8305aac12a4",
		"8833a752cc72e11b",
		"8f885bf85ffea8eb",
		"8fc4d71614dc93f7",
		"920c86af23f6e9e9",
		"9f2eaa813ccb65ba",
		"ace85382eb7aaec0",
		"ae6289d0fbcc0dc3",
		"aed7912d86823211",
		"b5d32d94cfca734b",
		"b9f4eeab75c4b31b",
		"ba2fcfb8829596a8",
		"bb4ff302a61e0250",
		"bcdc9314ee8bea40",
		"bf8a33a5a17985a7",
		"c7791c5cf3228944",
		"d4f0de52e38cbb70",
		"dbc0d783f06f9c1c",
		"e61aeb56acc84bd1",
		"ebdb47e2f06a4ab5",
		"f27df54bbf0fa582",
		"f66b56a53481b1d1",
	}
	if len(adminOps) != 54 {
		t.Fatalf("expected 54 ops, got %d", len(adminOps))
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
}

func TestXrayServersLongtailKeypairAndLoadBalancers(t *testing.T) {
	store, reg, _ := setupTestEnv(t)
	adm := adminSession()

	// Keypair generation (1b1746e8619cf2c7).
	kpRes, err := callRPC(t, reg, rpc.ScopeAdmin, "1b1746e8619cf2c7", adm, nil, nil)
	if err != nil {
		t.Fatalf("generate keypair: %v", err)
	}
	kpMap := kpRes.(map[string]any)
	if kpMap["publicKey"] == "" || kpMap["privateKey"] == "" {
		t.Fatalf("expected non-empty keypair, got %+v", kpMap)
	}

	// Seed a server.
	res, err := store.DB.Exec(`INSERT INTO remote_servers (name, token, status) VALUES ('edge-1', 'tok-1', 'connected')`)
	if err != nil {
		t.Fatalf("seed remote_servers: %v", err)
	}
	srvID, _ := res.LastInsertId()

	// Create load balancer (281a27e3ee30efc0).
	lbRes, err := callRPC(t, reg, rpc.ScopeAdmin, "281a27e3ee30efc0", adm, map[string]any{
		"name":     "lb-hk",
		"strategy": "leastPing",
		"members":  []string{"out-1", "out-2"},
	}, nil)
	if err != nil {
		t.Fatalf("create load balancer: %v", err)
	}
	lbID := lbRes.(map[string]any)["id"].(int64)

	// Update load balancer (64db883910e1cbfd).
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "64db883910e1cbfd", adm, []any{lbID, map[string]any{"name": "lb-hk-v2"}}, nil); err != nil {
		t.Fatalf("update load balancer: %v", err)
	}

	// Deploy to server (759b9a5c5786a8a8).
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "759b9a5c5786a8a8", adm, map[string]any{
		"id":        lbID,
		"server_id": srvID,
		"tag":       "balancer-hk",
	}, nil); err != nil {
		t.Fatalf("deploy load balancer: %v", err)
	}

	// Scan (09ca9da17952dbc1) and List (2944a338abdb0611).
	scanRes, err := callRPC(t, reg, rpc.ScopeAdmin, "09ca9da17952dbc1", adm, nil, nil)
	if err != nil {
		t.Fatalf("scan load balancers: %v", err)
	}
	if len(scanRes.(map[string]any)["deployments"].([]map[string]any)) != 1 {
		t.Fatalf("expected 1 deployment, got %+v", scanRes)
	}

	// Undeploy (ba2fcfb8829596a8) and Delete (102f6ac839bef51a).
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "ba2fcfb8829596a8", adm, map[string]any{"id": lbID, "server_id": srvID}, nil); err != nil {
		t.Fatalf("undeploy load balancer: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "102f6ac839bef51a", adm, []any{lbID}, nil); err != nil {
		t.Fatalf("delete load balancer: %v", err)
	}
}

func TestXrayServersLongtailPresetsConfigSharesAndFederation(t *testing.T) {
	store, reg, _ := setupTestEnv(t)
	adm := adminSession()

	// Routing rule presets: create (21494838841fd443), list (258c33e9527e20b1), delete (8f885bf85ffea8eb).
	pRes, err := callRPC(t, reg, rpc.ScopeAdmin, "21494838841fd443", adm, map[string]any{
		"name": "direct-cn",
		"rule": map[string]any{"domain": []string{"geosite:cn"}, "outboundTag": "direct"},
	}, nil)
	if err != nil {
		t.Fatalf("create preset: %v", err)
	}
	pID := pRes.(map[string]any)["id"].(int64)
	listPresets, err := callRPC(t, reg, rpc.ScopeAdmin, "258c33e9527e20b1", adm, nil, nil)
	if err != nil {
		t.Fatalf("list presets: %v", err)
	}
	if len(listPresets.(map[string]any)["presets"].([]map[string]any)) != 1 {
		t.Fatalf("expected 1 preset")
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "8f885bf85ffea8eb", adm, map[string]any{"id": pID}, nil); err != nil {
		t.Fatalf("delete preset: %v", err)
	}

	// Seed server.
	res, err := store.DB.Exec(`INSERT INTO remote_servers (name, token, status) VALUES ('jp-1', 'tok-jp-1', 'connected')`)
	if err != nil {
		t.Fatalf("seed remote_servers: %v", err)
	}
	srvID, _ := res.LastInsertId()

	// Save config (722bb2ac2e60bc4c), Get config (60941c7071f2390d), Observatory (bb4ff302a61e0250), Routing rules (53f298821189239d).
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "722bb2ac2e60bc4c", adm, map[string]any{
		"server_id": srvID,
		"config":    map[string]any{"observatory": map[string]any{"probeInterval": "1m"}, "routing": map[string]any{"rules": []any{}}},
	}, nil); err != nil {
		t.Fatalf("save xray config: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "53f298821189239d", adm, map[string]any{
		"action": "add",
		"rule":   map[string]any{"outboundTag": "proxy"},
	}, map[string]any{"server_id": srvID}); err != nil {
		t.Fatalf("add routing rule: %v", err)
	}
	obsRes, err := callRPC(t, reg, rpc.ScopeAdmin, "bb4ff302a61e0250", adm, nil, map[string]any{"server_id": srvID})
	if err != nil {
		t.Fatalf("get observatory: %v", err)
	}
	if obsRes.(map[string]any)["hash"] == "" {
		t.Fatalf("expected non-empty config hash")
	}

	// Server share lifecycle: create (61716b74943e27af), list (bf8a33a5a17985a7), update (16daca521b7f193f), reset (54a4ef99a0b072a9).
	shRes, err := callRPC(t, reg, rpc.ScopeAdmin, "61716b74943e27af", adm, map[string]any{
		"server_id": srvID,
		"label":     "partner-a",
	}, nil)
	if err != nil {
		t.Fatalf("create share: %v", err)
	}
	shID := shRes.(map[string]any)["id"].(int64)
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "16daca521b7f193f", adm, map[string]any{
		"id":          shID,
		"label":       "partner-a-updated",
		"reset_usage": true,
	}, nil); err != nil {
		t.Fatalf("update share: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "54a4ef99a0b072a9", adm, map[string]any{"id": shID, "delete_inbounds": true}, nil); err != nil {
		t.Fatalf("reset share token: %v", err)
	}

	// Federation preview (0692acf1fc24bf7c) & import (1dc0df35fa05a429).
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "0692acf1fc24bf7c", adm, map[string]any{
		"owner_url":   "https://owner.example.com",
		"share_token": "tok-abc",
	}, nil); err != nil {
		t.Fatalf("preview federation: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "1dc0df35fa05a429", adm, map[string]any{
		"owner_url":    "https://owner.example.com",
		"share_token":  "tok-abc",
		"prefix":       "fed-jp",
		"create_group": true,
	}, nil); err != nil {
		t.Fatalf("import federation: %v", err)
	}

	// Pair token (920c86af23f6e9e9) & Monitor-only toggle (ae6289d0fbcc0dc3).
	pairRes, err := callRPC(t, reg, rpc.ScopeAdmin, "920c86af23f6e9e9", adm, nil, map[string]any{"server_id": srvID})
	if err != nil {
		t.Fatalf("get pair token: %v", err)
	}
	if pairRes.(map[string]any)["master_public_key"] == "" {
		t.Fatalf("expected non-empty master_public_key")
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "ae6289d0fbcc0dc3", adm, map[string]any{"id": srvID, "monitor_only": true}, nil); err != nil {
		t.Fatalf("toggle monitor_only: %v", err)
	}
}
