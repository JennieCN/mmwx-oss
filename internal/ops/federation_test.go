package ops

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestFederatedPackagesOps(t *testing.T) {
	store, reg, _ := setupTestEnv(t)
	adm := adminSession()
	usr := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-user"}

	// Auth boundary: non-admin rejected on all federation ops.
	for _, op := range []string{
		"73bbd8fdef082bd8", "6235fcacfbc82924", "8b65ea5a18717c8c",
		"9962d78e4875fa84", "c3e04fba88ea9457", "ef1f37af79c57e69",
	} {
		_, err := callRPC(t, reg, rpc.ScopeAdmin, op, usr, nil, nil)
		var se *rpc.StatusError
		if !errors.As(err, &se) || se.Status != 403 {
			t.Fatalf("op %s expected 403 for user role, got %v", op, err)
		}
	}

	// Mock owner server.
	ownerSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name":    "Synced-HK-Fed",
			"servers": []int{1, 2},
		})
	}))
	defer ownerSrv.Close()

	ctx := context.Background()
	res, err := store.DB.ExecContext(ctx, `
		INSERT INTO federation_packages (owner_url, token, name, prefix)
		VALUES (?, 'tok-1', 'Initial-Fed', 'HK-')`, ownerSrv.URL)
	if err != nil {
		t.Fatalf("seed federation_packages: %v", err)
	}
	pkgID, _ := res.LastInsertId()

	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO federated_servers (server_id, owner_url, share_token, prefix)
		VALUES (101, ?, 'tok-1', 'HK-')`, ownerSrv.URL); err != nil {
		t.Fatalf("seed federated_servers: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO federation_package_servers (package_id, server_id, owner_server_id)
		VALUES (?, 101, 1)`, pkgID); err != nil {
		t.Fatalf("seed federation_package_servers: %v", err)
	}

	// 1. List federated packages.
	listRes, err := callRPC(t, reg, rpc.ScopeAdmin, "73bbd8fdef082bd8", adm, nil, nil)
	if err != nil {
		t.Fatalf("list federated packages: %v", err)
	}
	pkgs := listRes.(map[string]any)["packages"].([]map[string]any)
	if len(pkgs) != 1 || pkgs[0]["name"] != "Initial-Fed" {
		t.Fatalf("unexpected federated packages: %#v", pkgs)
	}

	// 2. Sync federated package via httptest.Server.
	syncRes, err := callRPC(t, reg, rpc.ScopeAdmin, "6235fcacfbc82924", adm, map[string]any{"id": pkgID}, nil)
	if err != nil {
		t.Fatalf("sync federated package: %v", err)
	}
	if syncRes.(map[string]any)["name"] != "Synced-HK-Fed" {
		t.Fatalf("expected synced name, got %#v", syncRes)
	}

	// 3. Replace federated server token.
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "8b65ea5a18717c8c", adm, map[string]any{
		"server_id":   101,
		"share_token": "tok-2",
	}, nil); err != nil {
		t.Fatalf("replace server token: %v", err)
	}

	// 4. Replace federated package token.
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "9962d78e4875fa84", adm, map[string]any{
		"id":          pkgID,
		"share_token": "tok-3",
		"server_id":   101,
	}, nil); err != nil {
		t.Fatalf("replace package token: %v", err)
	}

	// 5. Change owner URL (dry_run + actual).
	newOwner := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer newOwner.Close()

	dryRes, err := callRPC(t, reg, rpc.ScopeAdmin, "ef1f37af79c57e69", adm, map[string]any{
		"new_url": newOwner.URL,
		"dry_run": true,
	}, nil)
	if err != nil {
		t.Fatalf("dry_run owner url change: %v", err)
	}
	if dryRes.(map[string]any)["reachable"] != true {
		t.Fatalf("expected reachable=true, got %#v", dryRes)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "ef1f37af79c57e69", adm, map[string]any{
		"old_url": ownerSrv.URL,
		"new_url": newOwner.URL,
	}, nil); err != nil {
		t.Fatalf("apply owner url change: %v", err)
	}

	// 6. Untrack/delete federated package with delete_servers=true.
	delRes, err := callRPC(t, reg, rpc.ScopeAdmin, "c3e04fba88ea9457", adm, map[string]any{
		"id":             pkgID,
		"delete_servers": true,
		"count":          1,
	}, nil)
	if err != nil {
		t.Fatalf("delete federated package: %v", err)
	}
	if delRes.(map[string]any)["deleted_servers"].(int64) != 1 {
		t.Fatalf("expected 1 deleted server, got %#v", delRes)
	}
}
