package subscription

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mmwx-oss/internal/config"
	"mmwx-oss/internal/storage"
)

func TestDeduplicateProxiesTable(t *testing.T) {
	tests := []struct {
		name  string
		input []map[string]any
		want  []any
	}{
		{
			name: "unique names unchanged",
			input: []map[string]any{
				{"name": "HK-01"},
				{"name": "JP-01"},
				{"name": "US-01"},
			},
			want: []any{"HK-01", "JP-01", "US-01"},
		},
		{
			name: "duplicate and triple renamed",
			input: []map[string]any{
				{"name": "HK-01"},
				{"name": "HK-01"},
				{"name": "HK-01"},
			},
			want: []any{"HK-01", "HK-01 (2)", "HK-01 (3)"},
		},
		{
			name: "pre-existing (2) skipped to (3)",
			input: []map[string]any{
				{"name": "SG"},
				{"name": "SG (2)"},
				{"name": "SG"},
			},
			want: []any{"SG", "SG (2)", "SG (3)"},
		},
		{
			name: "empty and non-string names untouched",
			input: []map[string]any{
				{"name": ""},
				{"name": ""},
				{"name": 123},
				{"type": "vmess"},
			},
			want: []any{"", "", 123, nil},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			DeduplicateProxies(tc.input)
			for i, p := range tc.input {
				if p["name"] != tc.want[i] {
					t.Fatalf("idx %d: got %#v, want %#v", i, p["name"], tc.want[i])
				}
			}
		})
	}
}

func TestDeduplicateSingboxOutboundsTable(t *testing.T) {
	tests := []struct {
		name     string
		input    []map[string]any
		wantTags []string
	}{
		{
			name: "skips duplicate tags first-come-first-served",
			input: []map[string]any{
				{"tag": "HK-01", "type": "vmess", "server": "1.1.1.1"},
				{"tag": "HK-01", "type": "vmess", "server": "2.2.2.2"},
				{"tag": "JP-01", "type": "trojan", "server": "3.3.3.3"},
				{"tag": "HK-01", "type": "ss", "server": "4.4.4.4"},
			},
			wantTags: []string{"HK-01", "JP-01"},
		},
		{
			name: "skips nil and keeps first server on collision",
			input: []map[string]any{
				nil,
				{"tag": "US-01", "type": "vless", "server": "first.example.com"},
				{"tag": "US-01", "type": "vless", "server": "second.example.com"},
			},
			wantTags: []string{"US-01"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := DeduplicateSingboxOutbounds(tc.input)
			if len(got) != len(tc.wantTags) {
				t.Fatalf("len = %d, want %d", len(got), len(tc.wantTags))
			}
			for i, ob := range got {
				if ob["tag"] != tc.wantTags[i] {
					t.Fatalf("idx %d tag = %v, want %v", i, ob["tag"], tc.wantTags[i])
				}
			}
			if tc.name == "skips nil and keeps first server on collision" {
				if got[0]["server"] != "first.example.com" {
					t.Fatalf("expected first outbound to win, got server=%v", got[0]["server"])
				}
			}
		})
	}
}

func TestRenderClashYAMLAndSingboxJSON(t *testing.T) {
	proxies := []map[string]any{
		{"name": "HK", "type": "vmess", "server": "hk1.example.com", "port": 443},
		{"name": "HK", "type": "vmess", "server": "hk2.example.com", "port": 443},
		{"name": "HK", "type": "vmess", "server": "hk3.example.com", "port": 443},
	}
	yamlBytes, err := RenderClashYAML(proxies, RenderOptions{GroupName: "MMWX"})
	if err != nil {
		t.Fatalf("RenderClashYAML: %v", err)
	}
	yamlStr := string(yamlBytes)
	for _, expected := range []string{`"HK"`, `"HK (2)"`, `"HK (3)"`, "MATCH,MMWX"} {
		if !strings.Contains(yamlStr, expected) {
			t.Fatalf("Clash YAML missing %q:\n%s", expected, yamlStr)
		}
	}

	outbounds := []map[string]any{
		{"tag": "HK", "type": "vmess", "server": "hk1.example.com", "server_port": 443},
		{"tag": "HK", "type": "vmess", "server": "hk2.example.com", "server_port": 443},
		{"tag": "JP", "type": "trojan", "server": "jp1.example.com", "server_port": 443},
	}
	jsonBytes, err := RenderSingboxJSON(outbounds, RenderOptions{GroupName: "MMWX"})
	if err != nil {
		t.Fatalf("RenderSingboxJSON: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(jsonBytes, &doc); err != nil {
		t.Fatalf("invalid sing-box JSON: %v", err)
	}
	obs, _ := doc["outbounds"].([]any)
	// selector + HK + JP + direct + block = 5
	if len(obs) != 5 {
		t.Fatalf("expected 5 outbounds (duplicate HK skipped), got %d: %s", len(obs), string(jsonBytes))
	}
}

func TestResolveUserSubscribePathAndWrite(t *testing.T) {
	dir := t.TempDir()
	p, err := ResolveUserSubscribePath(dir, "alice", "clash.yaml")
	if err != nil {
		t.Fatalf("ResolveUserSubscribePath: %v", err)
	}
	want := filepath.Join(dir, "alice", "clash.yaml")
	if p != want {
		t.Fatalf("got %q, want %q", p, want)
	}

	for _, bad := range [][2]string{
		{"../evil", "clash.yaml"},
		{"alice", "../secret.yaml"},
		{"alice", ""},
	} {
		if _, err := ResolveUserSubscribePath(dir, bad[0], bad[1]); err == nil {
			t.Fatalf("expected error for %v", bad)
		}
	}

	r := NewRenderer(nil, dir)
	written, err := r.WriteRenderedFile("alice", "clash.yaml", []byte("proxies: []\n"))
	if err != nil {
		t.Fatalf("WriteRenderedFile: %v", err)
	}
	raw, err := os.ReadFile(written)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(raw) != "proxies: []\n" {
		t.Fatalf("unexpected file content: %q", string(raw))
	}
}

func TestAssembleFromMigratedSQLite(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	store, err := storage.Open(ctx, config.DatabaseConfig{
		Driver: "sqlite",
		Path:   dbPath,
	})
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	defer store.Close()

	if _, err := store.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	_, err = store.DB.ExecContext(ctx, `
		INSERT INTO users (username, password_hash, role) VALUES ('alice', '$2a$10$abcdefghijklmnopqrstuv', 'user');
		INSERT INTO nodes (id, username, raw_url, node_name, protocol, parsed_config, clash_config, enabled, hidden, tag)
		VALUES
		  (1, 'alice', 'vmess://1', 'HK-Node', 'vmess', '{"server":"1.1.1.1","server_port":443,"uuid":"u1"}', '{"name":"HK-Node","type":"vmess","server":"1.1.1.1","port":443}', 1, 0, 'hk'),
		  (2, 'alice', 'vmess://2', 'HK-Node', 'vmess', '{"server":"2.2.2.2","server_port":443,"uuid":"u2"}', '{"name":"HK-Node","type":"vmess","server":"2.2.2.2","port":443}', 1, 0, 'hk');
		INSERT INTO packages (id, name, nodes, node_name_override_enabled, node_name_overrides)
		VALUES (1, 'VIP', '[1,2]', 0, '{}');
		INSERT INTO user_package_assignments (id, username, package_id, status, is_primary, short_code)
		VALUES (10, 'alice', 1, 'active', 1, 'alice_vip');
		INSERT INTO subscribe_files (id, name, url, type, filename, selected_node_ids, created_by)
		VALUES (5, 'alice-main', 'http://localhost/sub', 'create', 'alice.yaml', '[1,2]', 'alice');
	`)
	if err != nil {
		t.Fatalf("seed db: %v", err)
	}

	r := NewRenderer(store.DB, t.TempDir())
	sfSub, err := r.AssembleForSubscribeFile(ctx, 5, "alice")
	if err != nil {
		t.Fatalf("AssembleForSubscribeFile: %v", err)
	}
	if len(sfSub.Proxies) != 2 {
		t.Fatalf("expected 2 proxies, got %d", len(sfSub.Proxies))
	}
	if sfSub.Proxies[0]["name"] != "HK-Node" || sfSub.Proxies[1]["name"] != "HK-Node (2)" {
		t.Fatalf("unexpected deduped proxy names: %v, %v", sfSub.Proxies[0]["name"], sfSub.Proxies[1]["name"])
	}
	if len(sfSub.SingboxOutbounds) != 1 {
		t.Fatalf("expected 1 singbox outbound after duplicate tag skip, got %d", len(sfSub.SingboxOutbounds))
	}

	pkgSub, err := r.AssembleForUserPackage(ctx, "alice", 10)
	if err != nil {
		t.Fatalf("AssembleForUserPackage: %v", err)
	}
	if len(pkgSub.Proxies) != 2 {
		t.Fatalf("expected 2 package proxies, got %d", len(pkgSub.Proxies))
	}
}

func TestRenderClashYAMLWithCustomRulesFromSQLite(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "custom_rules_test.db")
	store, err := storage.Open(ctx, config.DatabaseConfig{
		Driver: "sqlite",
		Path:   dbPath,
	})
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	defer store.Close()

	if _, err := store.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	_, err = store.DB.ExecContext(ctx, `
		INSERT INTO custom_rules (name, type, mode, content, enabled, created_by) VALUES
		  ('cn-direct', 'rules', 'prepend', 'DOMAIN-SUFFIX,cn,DIRECT', 1, 'alice'),
		  ('disabled-rule', 'rules', 'replace', 'MATCH,REJECT', 0, 'alice'),
		  ('reject-provider', 'rule-providers', 'append', 'reject:\n  type: http\n  behavior: domain', 1, 'alice'),
		  ('bob-only', 'rules', 'prepend', 'DOMAIN,bob.example.com,DIRECT', 1, 'bob');
	`)
	if err != nil {
		t.Fatalf("seed custom_rules: %v", err)
	}

	r := NewRenderer(store.DB, t.TempDir())
	proxies := []map[string]any{
		{"name": "HK-1", "type": "vmess", "server": "hk.example.com", "port": 443},
	}
	out, err := r.RenderClashYAMLForUser(ctx, "alice", proxies, RenderOptions{GroupName: "PROXY"})
	if err != nil {
		t.Fatalf("RenderClashYAMLForUser: %v", err)
	}
	yamlStr := string(out)
	for _, want := range []string{
		"rule-providers:",
		"  reject:",
		"  - DOMAIN-SUFFIX,cn,DIRECT",
		"  - MATCH,PROXY",
	} {
		if !strings.Contains(yamlStr, want) {
			t.Fatalf("expected %q in rendered YAML:\n%s", want, yamlStr)
		}
	}
	if strings.Contains(yamlStr, "MATCH,REJECT") || strings.Contains(yamlStr, "bob.example.com") {
		t.Fatalf("unexpected disabled or other-user rule in YAML:\n%s", yamlStr)
	}
}
