package ops

import (
	"errors"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestNodesExtraRegistrationAndAuthBoundary(t *testing.T) {
	_, reg, _ := setupTestEnv(t)
	userSess := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-user"}

	adminOps := []string{
		"1d8395eedcf6c94b",
		"284ddc8e560f4297",
		"8f1ad025cde18347",
		"17dfbfde11abe0e4",
		"f0db20ccf2774bb1",
		"e5c135d5b247210c",
		"3218ece2ff783172",
		"89000998755ce48c",
	}
	for _, op := range adminOps {
		if _, ok := reg.Lookup(rpc.ScopeAdmin, op); !ok {
			t.Fatalf("expected admin op %s registered in ScopeAdmin", op)
		}
		if _, ok := reg.Lookup(rpc.ScopeUser, op); ok {
			t.Fatalf("expected admin op %s NOT registered in ScopeUser", op)
		}
		_, err := callRPC(t, reg, rpc.ScopeAdmin, op, userSess, nil, nil)
		var se *rpc.StatusError
		if !errors.As(err, &se) || se.Status != 403 {
			t.Fatalf("expected 403 for user calling admin op %s, got %v", op, err)
		}
	}

	userOps := []string{
		"be7f051cf4c85ebe",
		"88f9f1a33527490e",
		"0485a48de083d3cd",
		"22f6de69bb41dab2",
		"23997349962c9265",
		"51468306ee6d94f7",
		"676281497bf82e0a",
		"75abbde36e6838c2",
		"86953e79f90c7b68",
		"96fdd93dc169c2d1",
		"b0c67b1a89ba5d25",
		"b3fc86b4e46b6d00",
		"d6409d82c1230d85",
		"33cc91aeb7de6077",
		"17bd19c67a24a308",
	}
	for _, op := range userOps {
		if _, ok := reg.Lookup(rpc.ScopeUser, op); !ok {
			t.Fatalf("expected user op %s registered in ScopeUser", op)
		}
	}
}

func TestNodesExtraCRUDAndRename(t *testing.T) {
	store, reg, _ := setupTestEnv(t)
	adm := adminSession()

	// Create a node first via existing nodes op.
	res, err := callRPC(t, reg, rpc.ScopeUser, "08092ac93da97626", adm, map[string]any{
		"node_name": "hk-node-1",
		"protocol":  "vless",
		"raw_url":   "vless://uuid@1.2.3.4:443#hk-node-1",
	}, nil)
	if err != nil {
		t.Fatalf("create node: %v", err)
	}
	resp := res.(rpc.Response).Body.(map[string]any)
	ids := resp["ids"].([]int64)
	nodeID := ids[0]

	// Admin rename node (e5c135d5b247210c).
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "e5c135d5b247210c", adm, map[string]any{
		"id":        nodeID,
		"node_name": "hk-node-renamed",
	}, nil); err != nil {
		t.Fatalf("admin rename node: %v", err)
	}

	var gotName string
	if err := store.DB.QueryRow(`SELECT node_name FROM nodes WHERE id = ?`, nodeID).Scan(&gotName); err != nil {
		t.Fatalf("query renamed node: %v", err)
	}
	if gotName != "hk-node-renamed" {
		t.Fatalf("expected node_name=hk-node-renamed, got %q", gotName)
	}

	// Batch rename (51468306ee6d94f7).
	if _, err := callRPC(t, reg, rpc.ScopeUser, "51468306ee6d94f7", adm, map[string]any{
		"updates": []map[string]any{{"node_id": nodeID, "new_name": "hk-node-v2"}},
	}, nil); err != nil {
		t.Fatalf("batch rename: %v", err)
	}
	if err := store.DB.QueryRow(`SELECT node_name FROM nodes WHERE id = ?`, nodeID).Scan(&gotName); err != nil {
		t.Fatalf("query batch renamed node: %v", err)
	}
	if gotName != "hk-node-v2" {
		t.Fatalf("expected node_name=hk-node-v2, got %q", gotName)
	}

	// List nodes + templates (88f9f1a33527490e).
	listRes, err := callRPC(t, reg, rpc.ScopeUser, "88f9f1a33527490e", adm, nil, nil)
	if err != nil {
		t.Fatalf("list nodes and templates: %v", err)
	}
	listMap := listRes.(map[string]any)
	if _, ok := listMap["nodes"]; !ok {
		t.Fatalf("expected nodes key in response")
	}
	if _, ok := listMap["templates"]; !ok {
		t.Fatalf("expected templates key in response")
	}
}

func TestHandleNodeActionStubOwnership(t *testing.T) {
	_, reg, _ := setupTestEnv(t)
	adm := adminSession()
	alice := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-alice"}
	bob := &auth.Session{UserID: 3, Username: "bob", Role: "user", Token: "tok-bob"}

	// Alice creates a node.
	res, err := callRPC(t, reg, rpc.ScopeUser, "08092ac93da97626", alice, map[string]any{
		"node_name": "alice-node",
		"protocol":  "vless",
		"raw_url":   "vless://uuid@1.2.3.4:443#alice-node",
	}, nil)
	if err != nil {
		t.Fatalf("create node: %v", err)
	}
	nodeID := res.(rpc.Response).Body.(map[string]any)["ids"].([]int64)[0]

	for _, op := range []string{"23997349962c9265", "86953e79f90c7b68"} {
		// Missing / invalid nodeID -> 400.
		_, err := callRPC(t, reg, rpc.ScopeUser, op, alice, nil, nil)
		var se *rpc.StatusError
		if !errors.As(err, &se) || se.Status != 400 {
			t.Fatalf("op %s missing id: expected 400, got %v", op, err)
		}

		// Non-existent nodeID -> 404.
		_, err = callRPC(t, reg, rpc.ScopeUser, op, alice, []any{999999}, nil)
		if !errors.As(err, &se) || se.Status != 404 {
			t.Fatalf("op %s non-existent id: expected 404, got %v", op, err)
		}

		// Bob (non-owner) -> 403.
		_, err = callRPC(t, reg, rpc.ScopeUser, op, bob, []any{nodeID}, nil)
		if !errors.As(err, &se) || se.Status != 403 {
			t.Fatalf("op %s non-owner: expected 403, got %v", op, err)
		}

		// Alice (owner) -> success.
		okRes, err := callRPC(t, reg, rpc.ScopeUser, op, alice, []any{nodeID}, nil)
		if err != nil {
			t.Fatalf("op %s owner call failed: %v", op, err)
		}
		m, ok := okRes.(map[string]any)
		if !ok || m["success"] != true || m["id"] != nodeID {
			t.Fatalf("op %s owner unexpected response: %#v", op, okRes)
		}

		// Admin -> success on alice's node.
		admRes, err := callRPC(t, reg, rpc.ScopeUser, op, adm, nil, map[string]any{"id": nodeID})
		if err != nil {
			t.Fatalf("op %s admin call failed: %v", op, err)
		}
		am, ok := admRes.(map[string]any)
		if !ok || am["success"] != true || am["id"] != nodeID {
			t.Fatalf("op %s admin unexpected response: %#v", op, admRes)
		}
	}
}
