package scheduler

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	// MaxForwardSyncConcurrency matches SPEC-5 SyncServersForwarding (0x39381f8: makechan(..., 8)).
	MaxForwardSyncConcurrency = 8
	// DefaultPushRetries is the conservative retry count for /api/child/forward/apply.
	DefaultPushRetries = 3
	// DefaultPushTimeout is the per-request HTTP timeout for child agent pushes.
	DefaultPushTimeout = 10 * time.Second
)

// ForwardRule represents a single forwarding rule pushed to a child agent.
type ForwardRule struct {
	ChainID            int64   `json:"chain_id"`
	NodeID             int64   `json:"node_id"`
	EntryPort          int64   `json:"entry_port"`
	ListenPort         int64   `json:"listen_port"`
	Protocol           string  `json:"protocol"`
	TerminusAddr       string  `json:"terminus_addr"`
	PinnedExitServerID int64   `json:"pinned_exit_server_id,omitempty"`
	RateLimitMbps      float64 `json:"rate_limit_mbps,omitempty"`
	ConnLimit          int64   `json:"conn_limit,omitempty"`
	IPLimit            int64   `json:"ip_limit,omitempty"`
	ManualAddr         string  `json:"manual_addr,omitempty"`
	BindAddr           string  `json:"bind_addr,omitempty"`
}

// ForwardApplyPayload is the JSON body POSTed to /api/child/forward/apply.
type ForwardApplyPayload struct {
	ServerID int64         `json:"server_id"`
	ChainIDs []int64       `json:"chain_ids"`
	Rules    []ForwardRule `json:"rules"`
}

// ServerApplyResult records the per-server outcome of SyncServersForwarding.
type ServerApplyResult struct {
	ServerID     int64  `json:"server_id"`
	ServerName   string `json:"server_name,omitempty"`
	Endpoint     string `json:"endpoint,omitempty"`
	Status       string `json:"status"` // "ok", "push_failed", "skipped"
	KeepExisting bool   `json:"keep_existing"`
	Attempts     int    `json:"attempts"`
	RulesCount   int    `json:"rules_count"`
	Error        string `json:"error,omitempty"`
}

// ForwardSyncReport summarizes a SyncServersForwarding run.
type ForwardSyncReport struct {
	ChainIDs   []int64             `json:"chain_ids,omitempty"`
	Total      int                 `json:"total"`
	Succeeded  int                 `json:"succeeded"`
	Failed     int                 `json:"failed"`
	Skipped    int                 `json:"skipped"`
	RolledBack bool                `json:"rolled_back"` // always false: single-server failure never rolls back others
	Results    []ServerApplyResult `json:"results"`
}

type remoteServerTarget struct {
	ID         int64
	Name       string
	IPAddress  string
	PullAddr   string
	PullPort   int64
	ListenPort int64
	Token      string
	AgentToken string
}

// ForwardSyncer implements concurrent, non-rollback forward rule distribution
// equivalent to SyncServersForwarding (SPEC-5 §3).
type ForwardSyncer struct {
	DB             *sql.DB
	Client         *http.Client
	MaxConcurrency int
	MaxRetries     int
	RetryBackoff   time.Duration
}

// NewForwardSyncer creates a ForwardSyncer with SPEC-5 defaults (8 concurrency, 3 retries, 10s timeout).
func NewForwardSyncer(db *sql.DB) *ForwardSyncer {
	return &ForwardSyncer{
		DB: db,
		Client: &http.Client{
			Timeout: DefaultPushTimeout,
			Transport: &http.Transport{
				Proxy:                 http.ProxyFromEnvironment,
				MaxIdleConns:          128,
				MaxIdleConnsPerHost:   16,
				IdleConnTimeout:       90 * time.Second,
				TLSHandshakeTimeout:   5 * time.Second,
				ResponseHeaderTimeout: DefaultPushTimeout,
				ForceAttemptHTTP2:     true,
			},
		},
		MaxConcurrency: MaxForwardSyncConcurrency,
		MaxRetries:     DefaultPushRetries,
		RetryBackoff:   100 * time.Millisecond,
	}
}

// SyncServersForwarding aggregates forwarding rules for affected servers and pushes
// POST /api/child/forward/apply with bounded concurrency (8).
// If a server fails, it records push_failed, preserves existing rules on that agent,
// continues pushing remaining servers, and never rolls back already-succeeded servers.
func (f *ForwardSyncer) SyncServersForwarding(ctx context.Context, serverIDs []int64, chainIDs ...int64) (*ForwardSyncReport, error) {
	if f == nil || f.DB == nil {
		return nil, errors.New("forward syncer requires non-nil DB")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	resolvedChains, resolvedServers, err := f.resolveScope(ctx, serverIDs, chainIDs)
	if err != nil {
		return nil, err
	}

	report := &ForwardSyncReport{
		ChainIDs:   resolvedChains,
		Total:      len(resolvedServers),
		RolledBack: false,
		Results:    make([]ServerApplyResult, 0, len(resolvedServers)),
	}
	if len(resolvedServers) == 0 {
		return report, nil
	}

	rulesByServer, err := f.buildRulesByServer(ctx, resolvedChains, resolvedServers)
	if err != nil {
		return nil, err
	}
	targets, err := f.loadRemoteServers(ctx, resolvedServers)
	if err != nil {
		return nil, err
	}

	maxConc := f.MaxConcurrency
	if maxConc <= 0 {
		maxConc = MaxForwardSyncConcurrency
	}
	sem := make(chan struct{}, maxConc)
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
	)

	results := make([]ServerApplyResult, len(resolvedServers))
	for i, sid := range resolvedServers {
		rules := rulesByServer[sid]
		target, hasTarget := targets[sid]
		if !hasTarget || len(rules) == 0 {
			results[i] = ServerApplyResult{
				ServerID:     sid,
				ServerName:   target.Name,
				Status:       "skipped",
				KeepExisting: true,
				RulesCount:   len(rules),
			}
			continue
		}

		endpoint := buildApplyEndpoint(target)
		if endpoint == "" {
			errMsg := "missing server endpoint address"
			f.markPushFailed(ctx, sid)
			results[i] = ServerApplyResult{
				ServerID:     sid,
				ServerName:   target.Name,
				Status:       "push_failed",
				KeepExisting: true,
				RulesCount:   len(rules),
				Error:        errMsg,
			}
			mu.Lock()
			if firstErr == nil {
				firstErr = fmt.Errorf("server %d: %s", sid, errMsg)
			}
			mu.Unlock()
			continue
		}

		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, serverID int64, srv remoteServerTarget, ep string, srvRules []ForwardRule) {
			defer wg.Done()
			defer func() { <-sem }()

			payload := ForwardApplyPayload{
				ServerID: serverID,
				ChainIDs: resolvedChains,
				Rules:    srvRules,
			}
			attempts, pushErr := f.pushWithRetry(ctx, ep, srv, payload)
			if pushErr != nil {
				f.markPushFailed(ctx, serverID)
				results[idx] = ServerApplyResult{
					ServerID:     serverID,
					ServerName:   srv.Name,
					Endpoint:     ep,
					Status:       "push_failed",
					KeepExisting: true, // preserve existing agent rules on failure
					Attempts:     attempts,
					RulesCount:   len(srvRules),
					Error:        pushErr.Error(),
				}
				mu.Lock()
				if firstErr == nil {
					firstErr = fmt.Errorf("server %d (%s): %w", serverID, ep, pushErr)
				}
				mu.Unlock()
				return
			}

			f.markPushSuccess(ctx, serverID)
			results[idx] = ServerApplyResult{
				ServerID:     serverID,
				ServerName:   srv.Name,
				Endpoint:     ep,
				Status:       "ok",
				KeepExisting: false,
				Attempts:     attempts,
				RulesCount:   len(srvRules),
			}
		}(i, sid, target, endpoint, rules)
	}

	wg.Wait()

	for _, r := range results {
		switch r.Status {
		case "ok":
			report.Succeeded++
		case "push_failed":
			report.Failed++
		case "skipped":
			report.Skipped++
		}
	}
	report.Results = results
	return report, firstErr
}

func (f *ForwardSyncer) pushWithRetry(ctx context.Context, endpoint string, srv remoteServerTarget, payload ForwardApplyPayload) (int, error) {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return 0, err
	}
	retries := f.MaxRetries
	if retries <= 0 {
		retries = DefaultPushRetries
	}
	client := f.Client
	if client == nil {
		client = &http.Client{Timeout: DefaultPushTimeout}
	}
	backoff := f.RetryBackoff
	if backoff <= 0 {
		backoff = 50 * time.Millisecond
	}

	token := strings.TrimSpace(srv.AgentToken)
	if token == "" {
		token = strings.TrimSpace(srv.Token)
	}

	var lastErr error
	for attempt := 1; attempt <= retries; attempt++ {
		if ctx.Err() != nil {
			return attempt - 1, ctx.Err()
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
		if err != nil {
			return attempt, err
		}
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}

		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
		} else {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return attempt, nil
			}
			lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
			if resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
				return attempt, lastErr
			}
		}

		if attempt < retries {
			timer := time.NewTimer(backoff * time.Duration(attempt))
			select {
			case <-ctx.Done():
				timer.Stop()
				return attempt, ctx.Err()
			case <-timer.C:
			}
		}
	}
	return retries, lastErr
}

func (f *ForwardSyncer) resolveScope(ctx context.Context, serverIDs []int64, chainIDs []int64) ([]int64, []int64, error) {
	chainSet := make(map[int64]bool)
	for _, cid := range chainIDs {
		if cid > 0 {
			chainSet[cid] = true
		}
	}
	serverSet := make(map[int64]bool)
	for _, sid := range serverIDs {
		if sid > 0 {
			serverSet[sid] = true
		}
	}

	if len(chainSet) == 0 && len(serverSet) == 0 {
		rows, err := f.DB.QueryContext(ctx, `SELECT id FROM forward_chains ORDER BY id ASC`)
		if err != nil {
			return nil, nil, err
		}
		for rows.Next() {
			var cid int64
			if err := rows.Scan(&cid); err == nil && cid > 0 {
				chainSet[cid] = true
			}
		}
		_ = rows.Close()
	}

	// Expand chains from seed servers (matches SPEC-5 x_7coxg)
	if len(serverSet) > 0 {
		for sid := range serverSet {
			rows, err := f.DB.QueryContext(ctx, `
				SELECT DISTINCT h.chain_id FROM forward_chain_hops h
				JOIN forward_group_members m ON m.group_id = h.group_id
				WHERE m.server_id = ?
				UNION
				SELECT DISTINCT chain_id FROM forward_chain_nodes WHERE pinned_exit_server_id = ?
				UNION
				SELECT DISTINCT chain_id FROM forward_chain_server_addrs WHERE server_id = ?
				UNION
				SELECT DISTINCT chain_id FROM forward_hop_ports WHERE server_id = ?`,
				sid, sid, sid, sid,
			)
			if err != nil {
				return nil, nil, err
			}
			for rows.Next() {
				var cid int64
				if err := rows.Scan(&cid); err == nil && cid > 0 {
					chainSet[cid] = true
				}
			}
			_ = rows.Close()
		}
	}

	// Expand servers from chains (matches SPEC-5 ukhLmozzbMl)
	for cid := range chainSet {
		rows, err := f.DB.QueryContext(ctx, `
			SELECT DISTINCT m.server_id FROM forward_chain_hops h
			JOIN forward_group_members m ON m.group_id = h.group_id
			WHERE h.chain_id = ?
			UNION
			SELECT DISTINCT pinned_exit_server_id FROM forward_chain_nodes WHERE chain_id = ? AND pinned_exit_server_id > 0
			UNION
			SELECT DISTINCT server_id FROM forward_chain_server_addrs WHERE chain_id = ?
			UNION
			SELECT DISTINCT server_id FROM forward_hop_ports WHERE chain_id = ?`,
			cid, cid, cid, cid,
		)
		if err != nil {
			return nil, nil, err
		}
		for rows.Next() {
			var sid int64
			if err := rows.Scan(&sid); err == nil && sid > 0 {
				serverSet[sid] = true
			}
		}
		_ = rows.Close()
	}

	return sortedKeys(chainSet), sortedKeys(serverSet), nil
}

func (f *ForwardSyncer) buildRulesByServer(ctx context.Context, chainIDs []int64, serverIDs []int64) (map[int64][]ForwardRule, error) {
	out := make(map[int64][]ForwardRule, len(serverIDs))
	if len(chainIDs) == 0 {
		return out, nil
	}

	// Load server_addrs overrides keyed by (chain_id, server_id)
	type addrPair struct {
		manualAddr string
		bindAddr   string
	}
	addrs := make(map[[2]int64]addrPair)
	aRows, err := f.DB.QueryContext(ctx, `SELECT chain_id, server_id, manual_addr, bind_addr FROM forward_chain_server_addrs`)
	if err == nil {
		for aRows.Next() {
			var cid, sid int64
			var manual, bind string
			if err := aRows.Scan(&cid, &sid, &manual, &bind); err == nil {
				addrs[[2]int64{cid, sid}] = addrPair{manualAddr: manual, bindAddr: bind}
			}
		}
		_ = aRows.Close()
	}

	// Load hop_ports keyed by (chain_id, entry_port, server_id)
	hopPorts := make(map[[3]int64]int64)
	hpRows, err := f.DB.QueryContext(ctx, `SELECT chain_id, entry_port, server_id, listen_port FROM forward_hop_ports`)
	if err == nil {
		for hpRows.Next() {
			var cid, ep, sid, lp int64
			if err := hpRows.Scan(&cid, &ep, &sid, &lp); err == nil {
				hopPorts[[3]int64{cid, ep, sid}] = lp
			}
		}
		_ = hpRows.Close()
	}

	// Map chain_id -> member server_ids via forward_chain_hops + forward_group_members
	chainServers := make(map[int64]map[int64]bool)
	hRows, err := f.DB.QueryContext(ctx, `
		SELECT h.chain_id, m.server_id
		FROM forward_chain_hops h
		JOIN forward_group_members m ON m.group_id = h.group_id`)
	if err == nil {
		for hRows.Next() {
			var cid, sid int64
			if err := hRows.Scan(&cid, &sid); err == nil && sid > 0 {
				if chainServers[cid] == nil {
					chainServers[cid] = make(map[int64]bool)
				}
				chainServers[cid][sid] = true
			}
		}
		_ = hRows.Close()
	}

	chainFilter := make(map[int64]bool, len(chainIDs))
	for _, cid := range chainIDs {
		chainFilter[cid] = true
	}
	serverFilter := make(map[int64]bool, len(serverIDs))
	for _, sid := range serverIDs {
		serverFilter[sid] = true
	}

	nRows, err := f.DB.QueryContext(ctx, `
		SELECT node_id, chain_id, port, terminus_addr, protocol, pinned_exit_server_id, rate_limit_mbps, conn_limit, ip_limit
		FROM forward_chain_nodes
		ORDER BY chain_id ASC, node_id ASC`)
	if err != nil {
		return nil, err
	}
	defer nRows.Close()

	for nRows.Next() {
		var nodeID, cid, port, pinnedExit, connLimit, ipLimit int64
		var terminus, proto string
		var rateLimit float64
		if err := nRows.Scan(&nodeID, &cid, &port, &terminus, &proto, &pinnedExit, &rateLimit, &connLimit, &ipLimit); err != nil {
			return nil, err
		}
		if !chainFilter[cid] {
			continue
		}
		targetServers := make(map[int64]bool)
		for sid := range chainServers[cid] {
			targetServers[sid] = true
		}
		if pinnedExit > 0 {
			targetServers[pinnedExit] = true
		}
		for sid := range targetServers {
			if !serverFilter[sid] {
				continue
			}
			listenPort := port
			if lp, ok := hopPorts[[3]int64{cid, port, sid}]; ok && lp > 0 {
				listenPort = lp
			}
			ap := addrs[[2]int64{cid, sid}]
			out[sid] = append(out[sid], ForwardRule{
				ChainID:            cid,
				NodeID:             nodeID,
				EntryPort:          port,
				ListenPort:         listenPort,
				Protocol:           proto,
				TerminusAddr:       terminus,
				PinnedExitServerID: pinnedExit,
				RateLimitMbps:      rateLimit,
				ConnLimit:          connLimit,
				IPLimit:            ipLimit,
				ManualAddr:         ap.manualAddr,
				BindAddr:           ap.bindAddr,
			})
		}
	}
	return out, nRows.Err()
}

func (f *ForwardSyncer) loadRemoteServers(ctx context.Context, serverIDs []int64) (map[int64]remoteServerTarget, error) {
	out := make(map[int64]remoteServerTarget, len(serverIDs))
	if len(serverIDs) == 0 {
		return out, nil
	}
	placeholders := strings.Repeat("?,", len(serverIDs))
	placeholders = strings.TrimSuffix(placeholders, ",")
	args := make([]any, len(serverIDs))
	for i, sid := range serverIDs {
		args[i] = sid
	}
	rows, err := f.DB.QueryContext(ctx, `
		SELECT id, name, COALESCE(ip_address, ''), COALESCE(pull_address, ''), pull_port, listen_port, COALESCE(token, ''), COALESCE(agent_token, '')
		FROM remote_servers
		WHERE id IN (`+placeholders+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var s remoteServerTarget
		if err := rows.Scan(&s.ID, &s.Name, &s.IPAddress, &s.PullAddr, &s.PullPort, &s.ListenPort, &s.Token, &s.AgentToken); err != nil {
			return nil, err
		}
		out[s.ID] = s
	}
	return out, rows.Err()
}

func (f *ForwardSyncer) markPushFailed(ctx context.Context, serverID int64) {
	_, _ = f.DB.ExecContext(ctx, `
		UPDATE remote_servers
		SET push_fail_count = push_fail_count + 1,
		    last_push_fail = CURRENT_TIMESTAMP,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`, serverID)
}

func (f *ForwardSyncer) markPushSuccess(ctx context.Context, serverID int64) {
	_, _ = f.DB.ExecContext(ctx, `
		UPDATE remote_servers
		SET push_fail_count = 0,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`, serverID)
}

func buildApplyEndpoint(s remoteServerTarget) string {
	host := strings.TrimSpace(s.PullAddr)
	if host == "" {
		host = strings.TrimSpace(s.IPAddress)
	}
	if host == "" {
		return ""
	}
	if strings.HasPrefix(host, "http://") || strings.HasPrefix(host, "https://") {
		base := strings.TrimRight(host, "/")
		if s.PullPort > 0 && !hasExplicitPort(base) {
			base = fmt.Sprintf("%s:%d", base, s.PullPort)
		}
		return base + "/api/child/forward/apply"
	}
	port := s.PullPort
	if port <= 0 {
		port = s.ListenPort
	}
	if port > 0 {
		return fmt.Sprintf("http://%s:%d/api/child/forward/apply", host, port)
	}
	return fmt.Sprintf("http://%s/api/child/forward/apply", host)
}

func hasExplicitPort(raw string) bool {
	idx := strings.Index(raw, "://")
	if idx >= 0 {
		raw = raw[idx+3:]
	}
	return strings.Contains(raw, ":")
}

func sortedKeys(m map[int64]bool) []int64 {
	out := make([]int64, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
