package ops

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestExternalSubscriptionsRegistrationCRUDAndSync(t *testing.T) {
	store, reg, svc := setupTestEnv(t)
	RegisterExternalSubscriptions(svc, reg)

	for _, op := range []string{
		"4bfacee840124ace",
		"7cfa87d8ffe6510c",
		"50136e5d82b9c73c",
		"5705e52d5a1940e8",
		"6007543462e36ec9",
		"9f1dc3ce1a48ff9a",
	} {
		if _, ok := reg.Lookup(rpc.ScopeUser, op); !ok {
			t.Fatalf("expected opcode %s to be registered in ScopeUser", op)
		}
	}

	ctx := context.Background()
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO users (username, password_hash, role, is_active) VALUES ('alice', 'hash', 'user', 1), ('bob', 'hash', 'user', 1)`); err != nil {
		t.Fatalf("seed users: %v", err)
	}
	alice := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-alice"}
	bob := &auth.Session{UserID: 3, Username: "bob", Role: "user", Token: "tok-bob"}

	// Unauthenticated request rejected with 401.
	_, err := callRPC(t, reg, rpc.ScopeUser, "5705e52d5a1940e8", nil, nil, nil)
	var se *rpc.StatusError
	if !errors.As(err, &se) || se.Status != 401 {
		t.Fatalf("expected 401 for nil session, got %v", err)
	}

	// Mock external subscription server.
	var seenUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenUA = r.Header.Get("User-Agent")
		w.Header().Set("Subscription-Userinfo", "upload=1024; download=2048; total=1048576; expire=1800000000")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("proxies:\n  - { name: HK-1, type: ss, server: 1.1.1.1, port: 443 }\n  - { name: JP-1, type: vmess, server: 2.2.2.2, port: 443 }\n"))
	}))
	defer srv.Close()

	// Create (4bfacee840124ace).
	res, err := callRPC(t, reg, rpc.ScopeUser, "4bfacee840124ace", alice, map[string]any{
		"name":       "airport-a",
		"url":        srv.URL + "/sub1",
		"user_agent": "clash-meta/2.5.0",
	}, nil)
	if err != nil {
		t.Fatalf("create external sub: %v", err)
	}
	created := res.(rpc.Response)
	if created.Status != 201 {
		t.Fatalf("expected 201 Created, got %d", created.Status)
	}
	subID := created.Body.(map[string]any)["id"].(int64)

	// Update (9f1dc3ce1a48ff9a).
	_, err = callRPC(t, reg, rpc.ScopeUser, "9f1dc3ce1a48ff9a", alice, map[string]any{
		"name":         "airport-a-v2",
		"traffic_mode": "download",
	}, map[string]any{"id": subID})
	if err != nil {
		t.Fatalf("update external sub: %v", err)
	}

	// Cross-user sync rejected with 403.
	_, err = callRPC(t, reg, rpc.ScopeUser, "6007543462e36ec9", bob, nil, map[string]any{"id": subID})
	if !errors.As(err, &se) || se.Status != 403 {
		t.Fatalf("expected 403 for cross-user sync, got %v", err)
	}

	// Sync single with selection=1 (6007543462e36ec9).
	res, err = callRPC(t, reg, rpc.ScopeUser, "6007543462e36ec9", alice, nil, map[string]any{
		"id":        subID,
		"selection": "1",
	})
	if err != nil {
		t.Fatalf("sync external sub: %v", err)
	}
	syncMap := res.(map[string]any)
	if syncMap["node_count"] != 2 || syncMap["upload"] != int64(1024) || syncMap["download"] != int64(2048) {
		t.Fatalf("unexpected sync result: %#v", syncMap)
	}
	if seenUA != "clash-meta/2.5.0" {
		t.Fatalf("expected User-Agent clash-meta/2.5.0, got %q", seenUA)
	}

	// Sync all for user (7cfa87d8ffe6510c).
	res, err = callRPC(t, reg, rpc.ScopeUser, "7cfa87d8ffe6510c", alice, []any{"?selection=1"}, nil)
	if err != nil {
		t.Fatalf("sync all external subs: %v", err)
	}
	allMap := res.(map[string]any)
	if allMap["synced_count"] != 1 || allMap["node_count"] != 2 {
		t.Fatalf("unexpected sync-all result: %#v", allMap)
	}

	// List (5705e52d5a1940e8).
	res, err = callRPC(t, reg, rpc.ScopeUser, "5705e52d5a1940e8", alice, nil, nil)
	if err != nil {
		t.Fatalf("list external subs: %v", err)
	}
	subs := res.(map[string]any)["external_subscriptions"].([]map[string]any)
	if len(subs) != 1 || subs[0]["name"] != "airport-a-v2" || subs[0]["traffic_mode"] != "download" {
		t.Fatalf("unexpected list result: %#v", subs)
	}

	// Delete (50136e5d82b9c73c).
	res, err = callRPC(t, reg, rpc.ScopeUser, "50136e5d82b9c73c", alice, nil, map[string]any{"id": subID})
	if err != nil {
		t.Fatalf("delete external sub: %v", err)
	}
	if res.(map[string]any)["deleted"] != true {
		t.Fatalf("expected deleted=true, got %#v", res)
	}
}
