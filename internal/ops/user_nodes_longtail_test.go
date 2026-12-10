package ops

import (
	"context"
	"errors"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestUserNodesLongtail_AuthAndRegistration(t *testing.T) {
	store, reg, _ := setupTestEnv(t)
	ctx := context.Background()

	if _, err := store.DB.ExecContext(ctx, `INSERT INTO users (username, password_hash, role, is_active) VALUES ('alice', 'h', 'user', 1)`); err != nil {
		t.Fatalf("seed alice: %v", err)
	}
	userSess := &auth.Session{UserID: 2, Username: "alice", Role: "user"}

	adminOps := []string{
		"0258346643d9dac7", "180835ca5ea70981", "236217d89a199872", "25db47e7f41525e0",
		"2bd980f4af8e0b9b", "41b379b70e695360", "447fcf6dc71393fd", "4621ae3cd6d2144b",
		"4cd50a3a57c8e00c", "670b5435fb128782", "6783793c4b427fb5", "67ade5c522f8f1fe",
		"6c9d44f130b57ff9", "6e3df54cca30201a", "6fe9b9dc6838042e", "7e9c4fdcd59d57e0",
		"84bf1841d6e60624", "8a6cb0182b858605", "9174eb2c65afdf59", "97152ae240c08e30",
		"9d486c79419e59d7", "a060e278ac2a0d2b", "a60afa657dbd81df", "b38d1a48ef2d2229",
		"c70a98f379b9bae3", "c957492ad5d40dac", "ca08120c7a1d1949", "de39f48e7c5ef504",
		"decb65c362cf2a85", "e412ae28922fb702", "e48a5a0a84d08e52", "e9c391f52c3ac91d",
		"ec3d707b459150ba", "ee64ebaa01156e66", "f4a5b4ab3369335c", "f8dc5dd7655a1021",
		"fde0f828e82acbee",
	}
	if len(adminOps) != 37 {
		t.Fatalf("expected 37 admin ops, got %d", len(adminOps))
	}
	for _, op := range adminOps {
		if _, ok := reg.Lookup(rpc.ScopeAdmin, op); !ok {
			t.Fatalf("admin op %s not registered", op)
		}
		if _, err := callRPC(t, reg, rpc.ScopeAdmin, op, nil, nil, nil); err == nil {
			t.Fatalf("expected 401 on admin op %s", op)
		}
		var se *rpc.StatusError
		if _, err := callRPC(t, reg, rpc.ScopeAdmin, op, userSess, nil, nil); !errors.As(err, &se) || se.Status != 403 {
			t.Fatalf("expected 403 on admin op %s for normal user, got %v", op, err)
		}
	}

	userOps := []string{
		"158cdc3147230275", "1ff408debcbd3788", "2c340634e16fcb44", "2ce447e8003bcb38",
		"2f340475b5f37795", "2f46233711109c4c", "318273f5e606716b", "3c663bea0f6486c1",
		"3e33aa3fa1d07865", "4a24a56756611ff3", "5262578c5f1d9da2", "5325183afcfb0830",
		"59fc1790c701a0a8", "64741f24029f12df", "665fee7d526279d8", "6a108523b44cae82",
		"73c35fb81e8de4f7", "78b3c27333acca70", "8cdc25b1c7da925b", "9485f71ec3fda7e2",
		"9b6c316304e8bcfc", "a1e95811ec98d4e4", "a9cfc9865117504d", "af570229eb9f7cce",
		"af7f3120dba36079", "b180d98e9f2a9c67", "b24e81c613181999", "b55c085edb0dfa85",
		"c590c295e82011f0", "d37c962a9c279396", "d93a38e961595ed1", "db837f63f4498e0c",
		"dfe4e95dc890b3e7", "e2d17fe584a06f4a", "ef39d4fe0324b2e7", "f30ee91a922de075",
		"f8b7f3909cac2988",
	}
	if len(userOps) != 37 {
		t.Fatalf("expected 37 user ops, got %d", len(userOps))
	}
	for _, op := range userOps {
		if _, ok := reg.Lookup(rpc.ScopeUser, op); !ok {
			t.Fatalf("user op %s not registered", op)
		}
		if _, err := callRPC(t, reg, rpc.ScopeUser, op, nil, nil, nil); err == nil {
			t.Fatalf("expected 401 on user op %s", op)
		}
	}
}

func TestUserNodesLongtail_AdminFlows(t *testing.T) {
	store, reg, _ := setupTestEnv(t)
	ctx := context.Background()
	adm := adminSession()

	if _, err := store.DB.ExecContext(ctx, `INSERT INTO remote_servers (id, name, token, status, domain) VALUES (1, 'srv1', 'tok1', 'connected', 's1.example.com')`); err != nil {
		t.Fatalf("seed server: %v", err)
	}

	// REALITY x25519 keypair
	kpRes, err := callRPC(t, reg, rpc.ScopeAdmin, "84bf1841d6e60624", adm, nil, nil)
	if err != nil {
		t.Fatalf("reality keypair: %v", err)
	}
	kp := kpRes.(map[string]any)
	if kp["privateKey"] == "" || kp["publicKey"] == "" {
		t.Fatalf("expected non-empty keypair, got %v", kp)
	}

	// Self-signed cert SNI + nginx servers list
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "2bd980f4af8e0b9b", adm, map[string]any{"server_id": 1, "domain": "sni.example.com"}, nil); err != nil {
		t.Fatalf("self-signed cert: %v", err)
	}
	nginxRes, err := callRPC(t, reg, rpc.ScopeAdmin, "180835ca5ea70981", adm, nil, "server_id=1")
	if err != nil {
		t.Fatalf("nginx servers list: %v", err)
	}
	if len(nginxRes.(map[string]any)["domains"].([]string)) != 1 {
		t.Fatalf("expected 1 domain, got %v", nginxRes)
	}

	// Server update + free ports + services status
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "4cd50a3a57c8e00c", adm, map[string]any{"id": 1, "name": "srv1-upd", "domain": "s1-new.example.com", "traffic_limit": 1000, "traffic_reset_day": 1}, nil); err != nil {
		t.Fatalf("update wizard server: %v", err)
	}
	portsRes, err := callRPC(t, reg, rpc.ScopeAdmin, "c70a98f379b9bae3", adm, nil, "server_id=1&count=8")
	if err != nil {
		t.Fatalf("free ports: %v", err)
	}
	if len(portsRes.(map[string]any)["ports"].([]int)) != 8 {
		t.Fatalf("expected 8 free ports, got %v", portsRes)
	}

	// Admin routed outbound label validation & create
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "e412ae28922fb702", adm, map[string]any{"label": "bad label!"}, nil); err == nil {
		t.Fatalf("expected error on invalid label")
	}
	roRes, err := callRPC(t, reg, rpc.ScopeAdmin, "e412ae28922fb702", adm, map[string]any{"parent_node_id": 0, "label": "hk-out-1", "outbound": "proxy"}, nil)
	if err != nil {
		t.Fatalf("create routed outbound: %v", err)
	}
	roID := roRes.(map[string]any)["id"].(int64)
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "447fcf6dc71393fd", adm, map[string]any{"node_id": roID, "name": "hk-out-renamed"}, nil); err != nil {
		t.Fatalf("rename node: %v", err)
	}
}

func TestUserNodesLongtail_UserOwnershipAndFlows(t *testing.T) {
	store, reg, _ := setupTestEnv(t)
	ctx := context.Background()

	if _, err := store.DB.ExecContext(ctx, `INSERT INTO users (username, password_hash, role, is_active) VALUES ('alice', 'h', 'user', 1), ('bob', 'h', 'user', 1)`); err != nil {
		t.Fatalf("seed users: %v", err)
	}
	alice := &auth.Session{UserID: 2, Username: "alice", Role: "user"}
	bob := &auth.Session{UserID: 3, Username: "bob", Role: "user"}

	// Country flag
	flagRes, err := callRPC(t, reg, rpc.ScopeUser, "5262578c5f1d9da2", alice, nil, "host=hk.example.com")
	if err != nil {
		t.Fatalf("country flag: %v", err)
	}
	if flagRes.(map[string]any)["country"] != "HK" {
		t.Fatalf("expected HK, got %v", flagRes)
	}

	// Import nodes content (local parse, no network)
	impRes, err := callRPC(t, reg, rpc.ScopeUser, "59fc1790c701a0a8", alice, map[string]any{
		"content": "vless://11111111-1111-1111-1111-111111111111@1.2.3.4:443#HK-Node\ntrojan://pass@5.6.7.8:443#JP-Node",
	}, nil)
	if err != nil {
		t.Fatalf("import content: %v", err)
	}
	if impRes.(map[string]any)["count"].(int) != 2 {
		t.Fatalf("expected 2 parsed nodes, got %v", impRes)
	}

	// Create node for alice, verify bob cannot read/update/delete it (403)
	nodeRes, err := callRPC(t, reg, rpc.ScopeUser, "9485f71ec3fda7e2", alice, map[string]any{
		"raw_url": "vless://uuid@1.2.3.4:443#AliceNode",
	}, nil)
	if err != nil {
		t.Fatalf("create node: %v", err)
	}
	nodeID := nodeRes.(map[string]any)["id"].(int64)

	var se *rpc.StatusError
	if _, err := callRPC(t, reg, rpc.ScopeUser, "2c340634e16fcb44", bob, []any{nodeID}, nil); !errors.As(err, &se) || se.Status != 403 {
		t.Fatalf("expected 403 when bob reads alice node URI, got %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "a1e95811ec98d4e4", bob, map[string]any{"clash_config": map[string]any{"name": "hijack"}}, map[string]any{"id": nodeID}); !errors.As(err, &se) || se.Status != 403 {
		t.Fatalf("expected 403 when bob updates alice node, got %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "b24e81c613181999", bob, []any{nodeID}, nil); !errors.As(err, &se) || se.Status != 403 {
		t.Fatalf("expected 403 when bob deletes alice node, got %v", err)
	}

	// Alice reads URI, creates relay, updates route-map, deletes
	uriRes, err := callRPC(t, reg, rpc.ScopeUser, "2c340634e16fcb44", alice, []any{nodeID}, nil)
	if err != nil || uriRes.(map[string]any)["uri"] == "" {
		t.Fatalf("alice get uri failed: %v %v", uriRes, err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "5325183afcfb0830", alice, map[string]any{"relay_server": "relay.example.com", "relay_port": 8443, "name_suffix": "-r"}, map[string]any{"id": nodeID}); err != nil {
		t.Fatalf("alice create relay: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "b55c085edb0dfa85", alice, []any{nodeID}, nil); err != nil {
		t.Fatalf("alice get route map: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "b24e81c613181999", alice, []any{nodeID}, nil); err != nil {
		t.Fatalf("alice delete node: %v", err)
	}

	// Subscription & template flows
	if _, err := store.DB.ExecContext(ctx, `INSERT INTO external_subscriptions (id, username, name, url) VALUES (10, 'alice', 'sub1', 'https://example.com/s')`); err != nil {
		t.Fatalf("seed ext sub: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "158cdc3147230275", bob, map[string]any{"external_subscription_id": 10, "name": "p1"}, nil); !errors.As(err, &se) || se.Status != 403 {
		t.Fatalf("expected 403 when bob uses alice external subscription, got %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "158cdc3147230275", alice, map[string]any{"external_subscription_id": 10, "name": "p1"}, nil); err != nil {
		t.Fatalf("alice create proxy provider: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "c590c295e82011f0", alice, map[string]any{"subscription_id": 10, "filter": "[invalid"}, nil); err == nil {
		t.Fatalf("expected 400 on invalid regex filter")
	}
	if _, err := callRPC(t, reg, rpc.ScopeUser, "d37c962a9c279396", alice, map[string]any{"default_template_filename": "clash.yaml"}, nil); err != nil {
		t.Fatalf("set default template: %v", err)
	}
	v3Res, err := callRPC(t, reg, rpc.ScopeUser, "4a24a56756611ff3", alice, map[string]any{"content": "Proxy:\nRule:\n"}, nil)
	if err != nil || v3Res.(map[string]any)["content"] == "" {
		t.Fatalf("template v2 to v3 failed: %v %v", v3Res, err)
	}
}
