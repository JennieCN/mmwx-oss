package ops

import (
	"errors"
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestSharePackagesAndAssignmentsCRUD(t *testing.T) {
	_, reg, _ := setupTestEnv(t)
	adm := adminSession()
	usr := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-user"}

	// Auth boundary: non-admin rejected on all share-package ops.
	for _, op := range []string{
		"dd54fd142afb6c1c", "080a03c35965fc54", "abac20895810e4a0", "0909c77c386c322f",
		"623213b66bfb7127", "c34cf6646d8dcc0c", "6b5473d581be78b1", "5163487445ae0d06",
	} {
		_, err := callRPC(t, reg, rpc.ScopeAdmin, op, usr, nil, nil)
		var se *rpc.StatusError
		if !errors.As(err, &se) || se.Status != 403 {
			t.Fatalf("op %s expected 403 for user role, got %v", op, err)
		}
	}

	// 1. Create share package.
	createdRes, err := callRPC(t, reg, rpc.ScopeAdmin, "080a03c35965fc54", adm, map[string]any{
		"name":         "HK-Car",
		"description":  "shared hk",
		"servers":      []int64{1, 2},
		"quota_bytes":  107374182400,
		"default_days": 30,
	}, nil)
	if err != nil {
		t.Fatalf("create share package: %v", err)
	}
	resp, ok := createdRes.(rpc.Response)
	if !ok || resp.Status != 201 {
		t.Fatalf("expected 201 rpc.Response, got %#v", createdRes)
	}
	pkgID := resp.Body.(map[string]any)["id"].(int64)

	// 2. List share packages.
	listRes, err := callRPC(t, reg, rpc.ScopeAdmin, "dd54fd142afb6c1c", adm, nil, nil)
	if err != nil {
		t.Fatalf("list share packages: %v", err)
	}
	pkgs := listRes.(map[string]any)["share_packages"].([]map[string]any)
	if len(pkgs) != 1 || pkgs[0]["name"] != "HK-Car" {
		t.Fatalf("unexpected share packages list: %#v", pkgs)
	}

	// 3. Update share package.
	_, err = callRPC(t, reg, rpc.ScopeAdmin, "abac20895810e4a0", adm, map[string]any{
		"name":        "HK-Car-V2",
		"quota_bytes": 214748364800,
	}, map[string]any{"id": pkgID})
	if err != nil {
		t.Fatalf("update share package: %v", err)
	}

	// 4. Create assignment.
	assignRes, err := callRPC(t, reg, rpc.ScopeAdmin, "c34cf6646d8dcc0c", adm, map[string]any{
		"package_id": pkgID,
		"label":      "member-1",
		"days":       15,
	}, nil)
	if err != nil {
		t.Fatalf("create assignment: %v", err)
	}
	assignBody := assignRes.(rpc.Response).Body.(map[string]any)
	assignID := assignBody["id"].(int64)
	if assignBody["token"] == "" {
		t.Fatalf("expected non-empty token")
	}

	// 5. List assignments.
	listAssignRes, err := callRPC(t, reg, rpc.ScopeAdmin, "623213b66bfb7127", adm, nil, map[string]any{"package_id": pkgID})
	if err != nil {
		t.Fatalf("list assignments: %v", err)
	}
	assigns := listAssignRes.(map[string]any)["assignments"].([]map[string]any)
	if len(assigns) != 1 || assigns[0]["label"] != "member-1" {
		t.Fatalf("unexpected assignments: %#v", assigns)
	}

	// 6. Reset assignment.
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "6b5473d581be78b1", adm, map[string]any{"id": assignID}, nil); err != nil {
		t.Fatalf("reset assignment: %v", err)
	}

	// 7. Revoke assignment via positional params.
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "5163487445ae0d06", adm, []any{assignID}, nil); err != nil {
		t.Fatalf("revoke assignment: %v", err)
	}

	// 8. Delete share package.
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "0909c77c386c322f", adm, nil, map[string]any{"id": pkgID}); err != nil {
		t.Fatalf("delete share package: %v", err)
	}
}
