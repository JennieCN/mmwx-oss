package ops

import (
	"errors"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestRemoteServersRegistrationAndAuthBoundary(t *testing.T) {
	_, reg, _ := setupTestEnv(t)
	userSess := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-user"}

	adminOps := []string{
		"541e4e4bd3455498",
		"2fe76ca97401d4f9",
		"b404c0c274763ac4",
		"b5d78f0b88bc1394",
		"b77e068735dae538",
		"f16ab7378292e389",
		"11dee3943caab78f",
		"29fe39ff60cbcf00",
		"74034e2d7a49a064",
		"8c019da729fa99a1",
		"a809bbb17af94ee3",
		"e121a97376c6063e",
		"fb166d65a87ef2b8",
		"346f38df6f9e8235",
		"abbb8019e9a4d16e",
		"02ff77e350260c74",
		"068e5b5711253a01",
		"c741e9abd8b844aa",
		"cf720f050e230fc9",
		"37c9a93e0c45e751",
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

func TestRemoteServersCRUDAndList(t *testing.T) {
	store, reg, _ := setupTestEnv(t)
	adm := adminSession()

	// Seed a remote_servers row directly.
	res, err := store.DB.Exec(`
		INSERT INTO remote_servers (name, token, status, ip_address, region)
		VALUES ('sg-edge-1', 'tok-sg-1', 'connected', '1.2.3.4', 'SG')`)
	if err != nil {
		t.Fatalf("seed remote_servers: %v", err)
	}
	srvID, _ := res.LastInsertId()

	// List via remote-servers-list (346f38df6f9e8235).
	listRes, err := callRPC(t, reg, rpc.ScopeAdmin, "346f38df6f9e8235", adm, nil, nil)
	if err != nil {
		t.Fatalf("list remote servers: %v", err)
	}
	listMap := listRes.(map[string]any)
	servers := listMap["servers"].([]map[string]any)
	if len(servers) != 1 || servers[0]["name"] != "sg-edge-1" {
		t.Fatalf("unexpected servers list: %+v", servers)
	}

	// Update remote server (b77e068735dae538).
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "b77e068735dae538", adm, map[string]any{
		"id":     srvID,
		"name":   "sg-edge-updated",
		"region": "SGP",
		"remark": "primary",
	}, nil); err != nil {
		t.Fatalf("update remote server: %v", err)
	}

	var gotName, gotRemark string
	if err := store.DB.QueryRow(`SELECT name, remark FROM remote_servers WHERE id = ?`, srvID).Scan(&gotName, &gotRemark); err != nil {
		t.Fatalf("query updated server: %v", err)
	}
	if gotName != "sg-edge-updated" || gotRemark != "primary" {
		t.Fatalf("unexpected updated server: name=%q remark=%q", gotName, gotRemark)
	}

	// Delete remote server (a809bbb17af94ee3).
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "a809bbb17af94ee3", adm, map[string]any{
		"id":           srvID,
		"delete_nodes": true,
	}, nil); err != nil {
		t.Fatalf("delete remote server: %v", err)
	}

	var count int
	if err := store.DB.QueryRow(`SELECT COUNT(*) FROM remote_servers WHERE id = ?`, srvID).Scan(&count); err != nil {
		t.Fatalf("count after delete: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected server deleted, count=%d", count)
	}
}
