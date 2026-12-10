package ops

import (
	"testing"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
)

func TestPanelSettingsAuthAndRoundTrip(t *testing.T) {
	_, reg, _ := setupTestEnv(t)
	adm := adminSession()
	usr := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-user"}

	allOps := []string{
		"47fd41b2c6932bde", "edf13ec4fc980305",
		"2a210940fdc5951c", "9a6d0713158026bf",
		"d2da52ff6986f558", "1673813232fa595a",
		"31ea573129102a91", "9fb1299e4e2f6e9f",
		"393ea85eb806011e", "1525275f028f8815",
		"2a0e2ceb4808aa92", "bad7a725df80ea8b",
		"b4c8a3163da1f675", "3f5874dc8f5d8b7f",
	}
	for _, op := range allOps {
		if _, ok := reg.Lookup(rpc.ScopeAdmin, op); !ok {
			t.Fatalf("panel settings op %s not registered", op)
		}
		_, err := callRPC(t, reg, rpc.ScopeAdmin, op, usr, nil, nil)
		assertStatusErr(t, err, 403, "non-admin on panel settings op "+op)
	}

	cases := []struct {
		name  string
		getOp string
		putOp string
		body  map[string]any
		key   string
		want  any
	}{
		{
			name:  "admin-branding",
			getOp: "47fd41b2c6932bde",
			putOp: "edf13ec4fc980305",
			body: map[string]any{
				"site_title":       "MMWX OSS",
				"site_description": "Clean-room panel",
				"brand_title":      "MMWX",
				"logo_url":         "/logo.png",
				"icon_url":         "/favicon.ico",
			},
			key:  "brand_title",
			want: "MMWX",
		},
		{
			name:  "panel-wallpaper",
			getOp: "2a210940fdc5951c",
			putOp: "9a6d0713158026bf",
			body:  map[string]any{"url": "/bg.jpg", "blur": 4},
			key:   "url",
			want:  "/bg.jpg",
		},
		{
			name:  "login-wallpaper-settings",
			getOp: "d2da52ff6986f558",
			putOp: "1673813232fa595a",
			body:  map[string]any{"enabled": true, "url": "/login.jpg"},
			key:   "url",
			want:  "/login.jpg",
		},
		{
			name:  "login-card-opacity-settings",
			getOp: "31ea573129102a91",
			putOp: "9fb1299e4e2f6e9f",
			body:  map[string]any{"opacity": 0.85},
			key:   "opacity",
			want:  0.85,
		},
		{
			name:  "meow-font-settings",
			getOp: "393ea85eb806011e",
			putOp: "1525275f028f8815",
			body:  map[string]any{"meow_font": true},
			key:   "meow_font",
			want:  true,
		},
		{
			name:  "default-theme-settings",
			getOp: "2a0e2ceb4808aa92",
			putOp: "bad7a725df80ea8b",
			body:  map[string]any{"default_theme": "pixel"},
			key:   "default_theme",
			want:  "pixel",
		},
		{
			name:  "license-badge-display",
			getOp: "b4c8a3163da1f675",
			putOp: "3f5874dc8f5d8b7f",
			body:  map[string]any{"about": true, "login": false, "probe_footer": true},
			key:   "login",
			want:  false,
		},
	}

	for _, tc := range cases {
		if _, err := callRPC(t, reg, rpc.ScopeAdmin, tc.putOp, adm, tc.body, nil); err != nil {
			t.Fatalf("%s put: %v", tc.name, err)
		}
		gotRes, err := callRPC(t, reg, rpc.ScopeAdmin, tc.getOp, adm, nil, nil)
		if err != nil {
			t.Fatalf("%s get: %v", tc.name, err)
		}
		gotMap := gotRes.(map[string]any)
		if gotMap["success"] != true || gotMap[tc.key] != tc.want {
			t.Fatalf("%s mismatch: got %#v, want %s=%v", tc.name, gotMap, tc.key, tc.want)
		}
	}
}
