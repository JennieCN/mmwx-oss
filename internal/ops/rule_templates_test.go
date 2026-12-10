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

func TestRuleTemplatesRegistrationCRUDAndURLSync(t *testing.T) {
	store, reg, svc := setupTestEnv(t)
	RegisterRuleTemplates(svc, reg)

	for _, op := range []string{
		"4edd01bbd3a063ad",
		"6b71e1c62e3ef15d",
		"7350c569b58ac1b6",
		"7d4e282af52ca583",
		"722b1ef523a3d485",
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

	// Unauthenticated list rejected with 401.
	_, err := callRPC(t, reg, rpc.ScopeUser, "4edd01bbd3a063ad", nil, nil, nil)
	var se *rpc.StatusError
	if !errors.As(err, &se) || se.Status != 401 {
		t.Fatalf("expected 401 for nil session, got %v", err)
	}

	// Put/create template (7350c569b58ac1b6).
	res, err := callRPC(t, reg, rpc.ScopeUser, "7350c569b58ac1b6", alice, map[string]any{
		"params":  []any{"custom.yaml"},
		"content": "rules:\n  - MATCH,PROXY\n",
	}, nil)
	if err != nil {
		t.Fatalf("put rule template: %v", err)
	}
	if created, ok := res.(rpc.Response); !ok || created.Status != 201 {
		t.Fatalf("expected 201 Created, got %#v", res)
	}

	// Update existing template.
	_, err = callRPC(t, reg, rpc.ScopeUser, "7350c569b58ac1b6", alice, map[string]any{
		"params":  []any{"custom.yaml"},
		"content": "rules:\n  - DOMAIN-SUFFIX,example.com,DIRECT\n  - MATCH,PROXY\n",
	}, nil)
	if err != nil {
		t.Fatalf("update rule template: %v", err)
	}

	// Cross-user rename forbidden.
	_, err = callRPC(t, reg, rpc.ScopeUser, "7d4e282af52ca583", bob, map[string]any{
		"old_name": "custom.yaml",
		"new_name": "stolen.yaml",
	}, nil)
	if !errors.As(err, &se) || se.Status != 403 {
		t.Fatalf("expected 403 on cross-user rename, got %v", err)
	}

	// Rename template (7d4e282af52ca583).
	res, err = callRPC(t, reg, rpc.ScopeUser, "7d4e282af52ca583", alice, map[string]any{
		"old_name": "custom.yaml",
		"new_name": "renamed.yaml",
	}, nil)
	if err != nil {
		t.Fatalf("rename rule template: %v", err)
	}
	if res.(map[string]any)["new_name"] != "renamed.yaml" {
		t.Fatalf("unexpected rename response: %#v", res)
	}

	// Sync template from URL via httptest mock (722b1ef523a3d485).
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("rules:\n  - GEOIP,CN,DIRECT\n"))
	}))
	defer srv.Close()

	res, err = callRPC(t, reg, rpc.ScopeUser, "722b1ef523a3d485", alice, map[string]any{
		"name": "remote.yaml",
		"url":  srv.URL + "/tpl.yaml",
	}, nil)
	if err != nil {
		t.Fatalf("sync rule template from url: %v", err)
	}
	if res.(map[string]any)["content"] != "rules:\n  - GEOIP,CN,DIRECT\n" {
		t.Fatalf("unexpected synced content: %#v", res)
	}

	// List templates (4edd01bbd3a063ad).
	res, err = callRPC(t, reg, rpc.ScopeUser, "4edd01bbd3a063ad", alice, nil, nil)
	if err != nil {
		t.Fatalf("list rule templates: %v", err)
	}
	tpls := res.(map[string]any)["templates"].([]map[string]any)
	if len(tpls) != 2 {
		t.Fatalf("expected 2 templates, got %d", len(tpls))
	}

	// Delete template (6b71e1c62e3ef15d).
	res, err = callRPC(t, reg, rpc.ScopeUser, "6b71e1c62e3ef15d", alice, []any{"renamed.yaml"}, nil)
	if err != nil {
		t.Fatalf("delete rule template: %v", err)
	}
	if res.(map[string]any)["deleted"] != true {
		t.Fatalf("expected deleted=true, got %#v", res)
	}
}
