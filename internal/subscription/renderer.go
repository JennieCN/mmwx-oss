package subscription

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// OutputFormat identifies the subscription output format.
type OutputFormat string

const (
	FormatClashYAML  OutputFormat = "clash"
	FormatSingbox    OutputFormat = "sing-box"
	DefaultSubDir                 = "subscribes"
	DefaultProxyGroup             = "PROXY"
)

// NodeRecord represents a node row used for subscription assembly.
type NodeRecord struct {
	ID           int64
	Username     string
	NodeName     string
	Protocol     string
	ParsedConfig string
	ClashConfig  string
	Tag          string
	TagsJSON     string
	Enabled      bool
	Hidden       bool
}

// SubscribeFileRecord represents a subscribe_files row.
type SubscribeFileRecord struct {
	ID              int64
	Name            string
	Type            string
	Filename        string
	SelectedTags    []string
	SelectedNodeIDs []int64
	RawOutput       bool
	Aggregate       bool
	CreatedBy       string
}

// CustomRuleRecord represents a custom_rules row applied during Clash YAML rendering.
type CustomRuleRecord struct {
	ID      int64
	Name    string
	Type    string
	Mode    string
	Content string
	Enabled bool
}

// RenderOptions controls Clash YAML / sing-box JSON generation.
type RenderOptions struct {
	GroupName   string
	MixedPort   int
	AllowLAN    bool
	Mode        string
	LogLevel    string
	RawOutput   bool
	CustomRules []CustomRuleRecord
}

func (o RenderOptions) withDefaults() RenderOptions {
	if strings.TrimSpace(o.GroupName) == "" {
		o.GroupName = DefaultProxyGroup
	}
	if o.MixedPort <= 0 {
		o.MixedPort = 7890
	}
	if strings.TrimSpace(o.Mode) == "" {
		o.Mode = "rule"
	}
	if strings.TrimSpace(o.LogLevel) == "" {
		o.LogLevel = "info"
	}
	return o
}

// AssembledSubscription holds assembled and deduplicated proxy entries.
type AssembledSubscription struct {
	Username         string
	Filename         string
	Proxies          []map[string]any
	SingboxOutbounds []map[string]any
}

// Renderer assembles, deduplicates, renders, and optionally persists subscriptions.
type Renderer struct {
	DB            *sql.DB
	SubscribesDir string
}

// NewRenderer creates a Renderer with the given DB and subscribes output directory.
func NewRenderer(db *sql.DB, subscribesDir string) *Renderer {
	dir := strings.TrimSpace(subscribesDir)
	if dir == "" {
		dir = DefaultSubDir
	}
	return &Renderer{
		DB:            db,
		SubscribesDir: dir,
	}
}

// ResolveUserSubscribePath resolves and validates the per-user output path under baseDir.
// It rejects empty filenames and path traversal attempts.
func ResolveUserSubscribePath(baseDir, username, filename string) (string, error) {
	base := strings.TrimSpace(baseDir)
	if base == "" {
		base = DefaultSubDir
	}
	cleanName := strings.TrimSpace(filename)
	if cleanName == "" {
		return "", errors.New("subscribe filename must not be empty")
	}
	if strings.Contains(cleanName, "/") || strings.Contains(cleanName, "\\") || cleanName == "." || cleanName == ".." {
		return "", fmt.Errorf("invalid subscribe filename %q", filename)
	}

	cleanUser := strings.TrimSpace(username)
	if cleanUser != "" {
		if strings.Contains(cleanUser, "/") || strings.Contains(cleanUser, "\\") || cleanUser == "." || cleanUser == ".." {
			return "", fmt.Errorf("invalid username %q for subscribe path", username)
		}
		return filepath.Join(base, cleanUser, cleanName), nil
	}
	return filepath.Join(base, cleanName), nil
}

// WriteRenderedFile writes rendered subscription bytes to the per-user path under SubscribesDir.
func (r *Renderer) WriteRenderedFile(username, filename string, data []byte) (string, error) {
	base := DefaultSubDir
	if r != nil && strings.TrimSpace(r.SubscribesDir) != "" {
		base = r.SubscribesDir
	}
	target, err := ResolveUserSubscribePath(base, username, filename)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", fmt.Errorf("create subscribes dir: %w", err)
	}
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return "", fmt.Errorf("write temp subscribe file: %w", err)
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("rename subscribe file: %w", err)
	}
	return target, nil
}

// AssembleForSubscribeFile loads nodes referenced by subscribe_files (selected_node_ids,
// selected_tags, and fallback active user package assignments) and deduplicates names.
func (r *Renderer) AssembleForSubscribeFile(ctx context.Context, subscribeFileID int64, username string) (*AssembledSubscription, error) {
	if r == nil || r.DB == nil {
		return nil, errors.New("renderer db is nil")
	}

	sf, err := r.loadSubscribeFile(ctx, subscribeFileID)
	if err != nil {
		return nil, err
	}

	targetUser := strings.TrimSpace(username)
	if targetUser == "" {
		targetUser = sf.CreatedBy
	}

	nodeMap := make(map[int64]NodeRecord)
	orderedIDs := make([]int64, 0)
	addNode := func(n NodeRecord) {
		if !n.Enabled || n.Hidden {
			return
		}
		if _, exists := nodeMap[n.ID]; !exists {
			nodeMap[n.ID] = n
			orderedIDs = append(orderedIDs, n.ID)
		}
	}

	if len(sf.SelectedNodeIDs) > 0 {
		nodes, err := r.loadNodesByIDs(ctx, sf.SelectedNodeIDs)
		if err != nil {
			return nil, err
		}
		for _, n := range nodes {
			addNode(n)
		}
	}

	if len(sf.SelectedTags) > 0 {
		nodes, err := r.loadNodesByTags(ctx, targetUser, sf.SelectedTags)
		if err != nil {
			return nil, err
		}
		for _, n := range nodes {
			addNode(n)
		}
	}

	// If neither explicit node IDs nor tags were selected, assemble from active package assignments.
	if len(sf.SelectedNodeIDs) == 0 && len(sf.SelectedTags) == 0 && targetUser != "" {
		pkgNodes, _, err := r.loadUserActivePackageNodes(ctx, targetUser, 0)
		if err != nil {
			return nil, err
		}
		for _, n := range pkgNodes {
			addNode(n)
		}
	}

	nodes := make([]NodeRecord, 0, len(orderedIDs))
	for _, id := range orderedIDs {
		nodes = append(nodes, nodeMap[id])
	}

	return BuildAssembledSubscription(targetUser, sf.Filename, nodes, nil), nil
}

// AssembleForUserPackage loads nodes for a user's active package assignment(s)
// (when assignmentID == 0, aggregates all active assignments for the user) and applies
// package node_name_overrides when enabled.
func (r *Renderer) AssembleForUserPackage(ctx context.Context, username string, assignmentID int64) (*AssembledSubscription, error) {
	if r == nil || r.DB == nil {
		return nil, errors.New("renderer db is nil")
	}
	if strings.TrimSpace(username) == "" {
		return nil, errors.New("username is required")
	}
	nodes, overrides, err := r.loadUserActivePackageNodes(ctx, username, assignmentID)
	if err != nil {
		return nil, err
	}
	filename := "package.yaml"
	if assignmentID > 0 {
		filename = fmt.Sprintf("package_%d.yaml", assignmentID)
	}
	return BuildAssembledSubscription(username, filename, nodes, overrides), nil
}

// BuildAssembledSubscription converts NodeRecords into deduplicated Clash proxies and sing-box outbounds.
func BuildAssembledSubscription(username, filename string, nodes []NodeRecord, nameOverrides map[int64]string) *AssembledSubscription {
	dedup := NewNameDeduplicator()
	proxies := make([]map[string]any, 0, len(nodes))
	rawOutbounds := make([]map[string]any, 0, len(nodes))

	for _, n := range nodes {
		displayName := n.NodeName
		if override, ok := nameOverrides[n.ID]; ok && strings.TrimSpace(override) != "" {
			displayName = override
		}
		proxy := nodeToClashProxy(n, displayName)
		if proxy != nil {
			dedup.DeduplicateProxy(proxy)
			proxies = append(proxies, proxy)
		}
		if ob := nodeToSingboxOutbound(n, displayName); ob != nil {
			rawOutbounds = append(rawOutbounds, ob)
		}
	}

	return &AssembledSubscription{
		Username:         username,
		Filename:         filename,
		Proxies:          proxies,
		SingboxOutbounds: DeduplicateSingboxOutbounds(rawOutbounds),
	}
}

// RenderClashYAML renders proxies into a Clash/Mihomo YAML document.
func RenderClashYAML(proxies []map[string]any, opts RenderOptions) ([]byte, error) {
	opts = opts.withDefaults()

	deduped := make([]map[string]any, 0, len(proxies))
	dedup := NewNameDeduplicator()
	proxyNames := make([]string, 0, len(proxies))
	for _, p := range proxies {
		if p == nil {
			continue
		}
		cp := cloneMap(p)
		dedup.DeduplicateProxy(cp)
		if name, ok := cp["name"].(string); ok && name != "" {
			proxyNames = append(proxyNames, name)
		}
		deduped = append(deduped, cp)
	}

	var buf bytes.Buffer
	if !opts.RawOutput {
		fmt.Fprintf(&buf, "mixed-port: %d\n", opts.MixedPort)
		fmt.Fprintf(&buf, "allow-lan: %t\n", opts.AllowLAN)
		fmt.Fprintf(&buf, "mode: %s\n", yamlScalar(opts.Mode))
		fmt.Fprintf(&buf, "log-level: %s\n", yamlScalar(opts.LogLevel))
	}

	buf.WriteString("proxies:\n")
	if len(deduped) == 0 {
		buf.WriteString("  []\n")
	} else {
		for _, p := range deduped {
			writeYAMLMapListItem(&buf, p, 2)
		}
	}

	if !opts.RawOutput {
		buf.WriteString("proxy-groups:\n")
		fmt.Fprintf(&buf, "  - name: %s\n", yamlScalar(opts.GroupName))
		buf.WriteString("    type: select\n")
		buf.WriteString("    proxies:\n")
		for _, name := range proxyNames {
			fmt.Fprintf(&buf, "      - %s\n", yamlScalar(name))
		}
		buf.WriteString("      - DIRECT\n")

		writeCustomYAMLSection(&buf, "rule-providers", opts.CustomRules)

		rules := applyCustomRules([]string{fmt.Sprintf("MATCH,%s", opts.GroupName)}, opts.CustomRules)
		buf.WriteString("rules:\n")
		for _, rule := range rules {
			fmt.Fprintf(&buf, "  - %s\n", rule)
		}

		writeCustomYAMLSection(&buf, "dns", opts.CustomRules)
		for _, cr := range opts.CustomRules {
			if cr.Enabled && cr.Type == "extend" && strings.TrimSpace(cr.Content) != "" {
				buf.WriteString(strings.TrimRight(cr.Content, "\n") + "\n")
			}
		}
	}

	return buf.Bytes(), nil
}

// LoadEnabledCustomRules loads enabled custom_rules visible to username (own + global).
func (r *Renderer) LoadEnabledCustomRules(ctx context.Context, username string) ([]CustomRuleRecord, error) {
	if r == nil || r.DB == nil {
		return nil, nil
	}
	var rows *sql.Rows
	var err error
	u := strings.TrimSpace(username)
	if u != "" {
		rows, err = r.DB.QueryContext(ctx, `
			SELECT id, name, type, mode, content, enabled
			FROM custom_rules
			WHERE enabled = 1 AND (created_by = ? OR created_by = '')
			ORDER BY id ASC`, u)
	} else {
		rows, err = r.DB.QueryContext(ctx, `
			SELECT id, name, type, mode, content, enabled
			FROM custom_rules
			WHERE enabled = 1
			ORDER BY id ASC`)
	}
	if err != nil {
		return nil, fmt.Errorf("query custom_rules: %w", err)
	}
	defer rows.Close()

	var out []CustomRuleRecord
	for rows.Next() {
		var cr CustomRuleRecord
		var enabled int
		if err := rows.Scan(&cr.ID, &cr.Name, &cr.Type, &cr.Mode, &cr.Content, &enabled); err != nil {
			return nil, err
		}
		cr.Enabled = enabled != 0
		out = append(out, cr)
	}
	return out, rows.Err()
}

// RenderClashYAMLForUser loads enabled custom_rules for username and renders Clash YAML.
func (r *Renderer) RenderClashYAMLForUser(ctx context.Context, username string, proxies []map[string]any, opts RenderOptions) ([]byte, error) {
	if r != nil && r.DB != nil && len(opts.CustomRules) == 0 {
		crs, err := r.LoadEnabledCustomRules(ctx, username)
		if err != nil {
			return nil, err
		}
		opts.CustomRules = crs
	}
	return RenderClashYAML(proxies, opts)
}

func applyCustomRules(base []string, customRules []CustomRuleRecord) []string {
	rules := append([]string{}, base...)
	for _, cr := range customRules {
		if !cr.Enabled || cr.Type != "rules" {
			continue
		}
		lines := parseRuleLines(cr.Content)
		if len(lines) == 0 {
			continue
		}
		switch cr.Mode {
		case "replace":
			rules = lines
		case "prepend":
			rules = append(lines, rules...)
		case "append":
			rules = append(rules, lines...)
		}
	}
	return rules
}

func parseRuleLines(content string) []string {
	var lines []string
	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || line == "rules:" {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "- "))
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func writeCustomYAMLSection(buf *bytes.Buffer, section string, customRules []CustomRuleRecord) {
	var blocks []string
	for _, cr := range customRules {
		if !cr.Enabled || cr.Type != section || strings.TrimSpace(cr.Content) == "" {
			continue
		}
		if cr.Mode == "replace" {
			blocks = []string{cr.Content}
		} else {
			blocks = append(blocks, cr.Content)
		}
	}
	if len(blocks) == 0 {
		return
	}
	header := section + ":"
	wroteHeader := false
	for _, block := range blocks {
		trimmed := strings.TrimRight(block, "\n")
		if strings.HasPrefix(strings.TrimSpace(trimmed), header) {
			buf.WriteString(trimmed + "\n")
			wroteHeader = true
			continue
		}
		if !wroteHeader {
			buf.WriteString(header + "\n")
			wroteHeader = true
		}
		for _, line := range strings.Split(trimmed, "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
				buf.WriteString(line + "\n")
			} else {
				buf.WriteString("  " + line + "\n")
			}
		}
	}
}

// RenderSingboxJSON renders outbounds into a sing-box JSON configuration.
// Duplicate outbound tags are skipped (first-come-first-served).
func RenderSingboxJSON(outbounds []map[string]any, opts RenderOptions) ([]byte, error) {
	opts = opts.withDefaults()
	unique := DeduplicateSingboxOutbounds(outbounds)

	proxyTags := make([]string, 0, len(unique))
	allOutbounds := make([]map[string]any, 0, len(unique)+3)

	for _, ob := range unique {
		tag, _ := ob["tag"].(string)
		obType, _ := ob["type"].(string)
		if tag != "" && obType != "direct" && obType != "block" && obType != "dns" && obType != "selector" && obType != "urltest" {
			proxyTags = append(proxyTags, tag)
		}
	}

	if !opts.RawOutput {
		selectorTags := append([]string{}, proxyTags...)
		selectorTags = append(selectorTags, "direct")
		allOutbounds = append(allOutbounds, map[string]any{
			"type":      "selector",
			"tag":       opts.GroupName,
			"outbounds": selectorTags,
		})
	}

	allOutbounds = append(allOutbounds, unique...)

	if !opts.RawOutput {
		seen := make(map[string]bool, len(allOutbounds))
		for _, ob := range allOutbounds {
			if t, ok := ob["tag"].(string); ok && t != "" {
				seen[t] = true
			}
		}
		if !seen["direct"] {
			allOutbounds = append(allOutbounds, map[string]any{"type": "direct", "tag": "direct"})
		}
		if !seen["block"] {
			allOutbounds = append(allOutbounds, map[string]any{"type": "block", "tag": "block"})
		}
	}

	doc := map[string]any{
		"log": map[string]any{
			"level": opts.LogLevel,
		},
		"outbounds": allOutbounds,
		"route": map[string]any{
			"final": opts.GroupName,
		},
	}

	return json.MarshalIndent(doc, "", "  ")
}

func (r *Renderer) loadSubscribeFile(ctx context.Context, id int64) (*SubscribeFileRecord, error) {
	row := r.DB.QueryRowContext(ctx, `
		SELECT id, name, type, filename, selected_tags, selected_node_ids, raw_output, aggregate, created_by
		FROM subscribe_files WHERE id = ?`, id)

	var sf SubscribeFileRecord
	var tagsJSON, nodeIDsJSON string
	var rawOut, agg int
	if err := row.Scan(&sf.ID, &sf.Name, &sf.Type, &sf.Filename, &tagsJSON, &nodeIDsJSON, &rawOut, &agg, &sf.CreatedBy); err != nil {
		return nil, fmt.Errorf("load subscribe_file %d: %w", id, err)
	}
	sf.RawOutput = rawOut != 0
	sf.Aggregate = agg != 0
	_ = json.Unmarshal([]byte(tagsJSON), &sf.SelectedTags)
	_ = json.Unmarshal([]byte(nodeIDsJSON), &sf.SelectedNodeIDs)
	return &sf, nil
}

func (r *Renderer) loadNodesByIDs(ctx context.Context, ids []int64) ([]NodeRecord, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}
	q := fmt.Sprintf(`
		SELECT id, username, node_name, protocol, parsed_config, clash_config, tag, tags, enabled, hidden
		FROM nodes WHERE id IN (%s)`, strings.Join(placeholders, ","))
	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("query nodes by ids: %w", err)
	}
	defer rows.Close()

	byID := make(map[int64]NodeRecord, len(ids))
	for rows.Next() {
		n, err := scanNodeRecord(rows)
		if err != nil {
			return nil, err
		}
		byID[n.ID] = n
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]NodeRecord, 0, len(ids))
	for _, id := range ids {
		if n, ok := byID[id]; ok {
			out = append(out, n)
		}
	}
	return out, nil
}

func (r *Renderer) loadNodesByTags(ctx context.Context, username string, tags []string) ([]NodeRecord, error) {
	if len(tags) == 0 {
		return nil, nil
	}
	tagSet := make(map[string]bool, len(tags))
	for _, t := range tags {
		tagSet[t] = true
	}

	var rows *sql.Rows
	var err error
	if username != "" {
		rows, err = r.DB.QueryContext(ctx, `
			SELECT id, username, node_name, protocol, parsed_config, clash_config, tag, tags, enabled, hidden
			FROM nodes WHERE username = ? AND enabled = 1 AND hidden = 0 ORDER BY id ASC`, username)
	} else {
		rows, err = r.DB.QueryContext(ctx, `
			SELECT id, username, node_name, protocol, parsed_config, clash_config, tag, tags, enabled, hidden
			FROM nodes WHERE enabled = 1 AND hidden = 0 ORDER BY id ASC`)
	}
	if err != nil {
		return nil, fmt.Errorf("query nodes by tags: %w", err)
	}
	defer rows.Close()

	var out []NodeRecord
	for rows.Next() {
		n, err := scanNodeRecord(rows)
		if err != nil {
			return nil, err
		}
		if matchesTags(n, tagSet) {
			out = append(out, n)
		}
	}
	return out, rows.Err()
}

func (r *Renderer) loadUserActivePackageNodes(ctx context.Context, username string, assignmentID int64) ([]NodeRecord, map[int64]string, error) {
	query := `
		SELECT p.nodes, p.node_name_override_enabled, p.node_name_overrides
		FROM user_package_assignments a
		JOIN packages p ON p.id = a.package_id
		WHERE a.username = ? AND a.status = 'active'`
	args := []any{username}
	if assignmentID > 0 {
		query += ` AND a.id = ?`
		args = append(args, assignmentID)
	}
	query += ` ORDER BY a.is_primary DESC, a.id ASC`

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, nil, fmt.Errorf("query user active package assignments: %w", err)
	}
	defer rows.Close()

	var allIDs []int64
	seenID := make(map[int64]bool)
	overrides := make(map[int64]string)

	for rows.Next() {
		var nodesJSON, overridesJSON string
		var overrideEnabled int
		if err := rows.Scan(&nodesJSON, &overrideEnabled, &overridesJSON); err != nil {
			return nil, nil, err
		}
		var ids []int64
		if err := json.Unmarshal([]byte(nodesJSON), &ids); err == nil {
			for _, id := range ids {
				if !seenID[id] {
					seenID[id] = true
					allIDs = append(allIDs, id)
				}
			}
		}
		if overrideEnabled != 0 && strings.TrimSpace(overridesJSON) != "" {
			var rawMap map[string]string
			if err := json.Unmarshal([]byte(overridesJSON), &rawMap); err == nil {
				for k, v := range rawMap {
					if id, err := strconv.ParseInt(k, 10, 64); err == nil {
						overrides[id] = v
					}
				}
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	nodes, err := r.loadNodesByIDs(ctx, allIDs)
	if err != nil {
		return nil, nil, err
	}
	return nodes, overrides, nil
}

func scanNodeRecord(rows *sql.Rows) (NodeRecord, error) {
	var n NodeRecord
	var enabled, hidden int
	if err := rows.Scan(&n.ID, &n.Username, &n.NodeName, &n.Protocol, &n.ParsedConfig, &n.ClashConfig, &n.Tag, &n.TagsJSON, &enabled, &hidden); err != nil {
		return n, err
	}
	n.Enabled = enabled != 0
	n.Hidden = hidden != 0
	return n, nil
}

func matchesTags(n NodeRecord, tagSet map[string]bool) bool {
	if tagSet[n.Tag] {
		return true
	}
	var tags []string
	if err := json.Unmarshal([]byte(n.TagsJSON), &tags); err == nil {
		for _, t := range tags {
			if tagSet[t] {
				return true
			}
		}
	}
	return false
}

func nodeToClashProxy(n NodeRecord, displayName string) map[string]any {
	out := make(map[string]any)
	if strings.TrimSpace(n.ClashConfig) != "" {
		_ = json.Unmarshal([]byte(n.ClashConfig), &out)
	}
	if len(out) == 0 && strings.TrimSpace(n.ParsedConfig) != "" {
		_ = json.Unmarshal([]byte(n.ParsedConfig), &out)
	}
	if displayName != "" {
		out["name"] = displayName
	} else if _, ok := out["name"]; !ok {
		out["name"] = n.NodeName
	}
	if _, ok := out["type"]; !ok && n.Protocol != "" {
		out["type"] = normalizeClashType(n.Protocol)
	}
	return out
}

func nodeToSingboxOutbound(n NodeRecord, displayName string) map[string]any {
	parsed := make(map[string]any)
	if strings.TrimSpace(n.ParsedConfig) != "" {
		_ = json.Unmarshal([]byte(n.ParsedConfig), &parsed)
	}
	if len(parsed) == 0 && strings.TrimSpace(n.ClashConfig) != "" {
		_ = json.Unmarshal([]byte(n.ClashConfig), &parsed)
	}

	tag := displayName
	if tag == "" {
		tag = n.NodeName
	}
	obType := normalizeSingboxType(n.Protocol)
	if t, ok := parsed["type"].(string); ok && t != "" {
		obType = normalizeSingboxType(t)
	}

	out := map[string]any{
		"tag":  tag,
		"type": obType,
	}
	if srv, ok := parsed["server"]; ok {
		out["server"] = srv
	}
	if port, ok := parsed["server_port"]; ok {
		out["server_port"] = port
	} else if port, ok := parsed["port"]; ok {
		out["server_port"] = port
	}
	for _, k := range []string{"uuid", "password", "method", "alter_id", "security", "flow", "network", "tls", "transport"} {
		if v, ok := parsed[k]; ok {
			out[k] = v
		}
	}
	return out
}

func normalizeClashType(proto string) string {
	switch strings.ToLower(strings.TrimSpace(proto)) {
	case "shadowsocks":
		return "ss"
	case "hy2":
		return "hysteria2"
	default:
		return strings.ToLower(strings.TrimSpace(proto))
	}
}

func normalizeSingboxType(proto string) string {
	switch strings.ToLower(strings.TrimSpace(proto)) {
	case "ss":
		return "shadowsocks"
	case "hy2":
		return "hysteria2"
	case "socks5":
		return "socks"
	default:
		return strings.ToLower(strings.TrimSpace(proto))
	}
}

func cloneMap(src map[string]any) map[string]any {
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func writeYAMLMapListItem(buf *bytes.Buffer, m map[string]any, indent int) {
	keys := make([]string, 0, len(m))
	hasName := false
	for k := range m {
		if k == "name" {
			hasName = true
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if hasName {
		keys = append([]string{"name"}, keys...)
	}
	prefix := strings.Repeat(" ", indent)
	for i, k := range keys {
		if i == 0 {
			fmt.Fprintf(buf, "%s- %s: %s\n", prefix, k, yamlScalar(m[k]))
		} else {
			fmt.Fprintf(buf, "%s  %s: %s\n", prefix, k, yamlScalar(m[k]))
		}
	}
}

func yamlScalar(v any) string {
	switch val := v.(type) {
	case string:
		escaped := strings.ReplaceAll(val, `\`, `\\`)
		escaped = strings.ReplaceAll(escaped, `"`, `\"`)
		return `"` + escaped + `"`
	case bool:
		if val {
			return "true"
		}
		return "false"
	case int, int64, float64:
		return fmt.Sprintf("%v", val)
	default:
		b, err := json.Marshal(val)
		if err != nil {
			return `""`
		}
		return string(b)
	}
}
