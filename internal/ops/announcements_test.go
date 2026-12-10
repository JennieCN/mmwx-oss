package ops

import (
	"errors"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestAnnouncementsAndConfigCRUD(t *testing.T) {
	_, reg, _ := setupTestEnv(t)
	adm := adminSession()
	usr := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-user"}

	// Auth boundary: non-admin rejected on all announcement ops.
	for _, op := range []string{
		"a033c4c6c7e96a08", "455465668b6c73ab", "af19d06c526a785b", "f04e10c2288dda22",
		"748b417f0aee1429", "48d8b7f76c0be426",
	} {
		_, err := callRPC(t, reg, rpc.ScopeAdmin, op, usr, nil, nil)
		var se *rpc.StatusError
		if !errors.As(err, &se) || se.Status != 403 {
			t.Fatalf("op %s expected 403 for user role, got %v", op, err)
		}
	}

	// 1. Create announcement.
	createdRes, err := callRPC(t, reg, rpc.ScopeAdmin, "455465668b6c73ab", adm, map[string]any{
		"type":        "maintenance",
		"title":       "HK Maintenance",
		"body":        "Scheduled reboot at 03:00 UTC",
		"via_bot":     true,
		"via_miniapp": true,
		"package_ids": "1,2",
	}, nil)
	if err != nil {
		t.Fatalf("create announcement: %v", err)
	}
	resp, ok := createdRes.(rpc.Response)
	if !ok || resp.Status != 201 {
		t.Fatalf("expected 201 rpc.Response, got %#v", createdRes)
	}
	annID := resp.Body.(map[string]any)["id"].(int64)

	// 2. List announcements.
	listRes, err := callRPC(t, reg, rpc.ScopeAdmin, "a033c4c6c7e96a08", adm, nil, nil)
	if err != nil {
		t.Fatalf("list announcements: %v", err)
	}
	anns := listRes.(map[string]any)["announcements"].([]map[string]any)
	if len(anns) != 1 || anns[0]["title"] != "HK Maintenance" {
		t.Fatalf("unexpected announcements: %#v", anns)
	}

	// 3. Update announcement.
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "af19d06c526a785b", adm, map[string]any{
		"title":         "HK Maintenance Extended",
		"bot_is_update": true,
	}, map[string]any{"id": annID}); err != nil {
		t.Fatalf("update announcement: %v", err)
	}

	// 4. Delete announcement.
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "f04e10c2288dda22", adm, nil, map[string]any{"id": annID}); err != nil {
		t.Fatalf("delete announcement: %v", err)
	}

	// 5. Save and get announcement config.
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "48d8b7f76c0be426", adm, map[string]any{
		"config":           map[string]any{"auto_push": true},
		"types":            []string{"general", "maintenance"},
		"probe_tester_ids": []int64{10, 20},
		"official_probe":   true,
	}, nil); err != nil {
		t.Fatalf("save announcement config: %v", err)
	}

	cfgRes, err := callRPC(t, reg, rpc.ScopeAdmin, "748b417f0aee1429", adm, nil, nil)
	if err != nil {
		t.Fatalf("get announcement config: %v", err)
	}
	cfgMap := cfgRes.(map[string]any)
	if cfgMap["official_probe"] != true {
		t.Fatalf("expected official_probe=true, got %#v", cfgMap)
	}
}
