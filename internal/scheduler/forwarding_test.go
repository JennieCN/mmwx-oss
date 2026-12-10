package scheduler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"mmwx-oss/internal/config"
	"mmwx-oss/internal/storage"
)

func openSchedulerTestStore(t *testing.T) *storage.Store {
	t.Helper()
	ctx := context.Background()
	store, err := storage.Open(ctx, config.DatabaseConfig{
		Driver: "sqlite",
		Path:   filepath.Join(t.TempDir(), "sched_test.db"),
	})
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if _, err := store.Migrate(ctx); err != nil {
		t.Fatalf("store.Migrate: %v", err)
	}
	return store
}

func TestSyncServersForwarding_TwoSuccessOneFailNoRollback(t *testing.T) {
	store := openSchedulerTestStore(t)
	ctx := context.Background()

	var ok1Hits, ok2Hits, failHits atomic.Int32
	var ok1Rollback, ok2Rollback atomic.Int32

	srv1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/child/forward/apply" && r.Method == http.MethodPost {
			ok1Hits.Add(1)
			var body ForwardApplyPayload
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Rules) == 0 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
			return
		}
		ok1Rollback.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv1.Close()

	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/child/forward/apply" && r.Method == http.MethodPost {
			ok2Hits.Add(1)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
			return
		}
		ok2Rollback.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv2.Close()

	srv3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/child/forward/apply" && r.Method == http.MethodPost {
			failHits.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"agent apply failed"}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv3.Close()

	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO remote_servers (id, name, token, status, pull_address) VALUES
		(1, 'child-ok-1', 't1', 'connected', ?),
		(2, 'child-ok-2', 't2', 'connected', ?),
		(3, 'child-fail-3', 't3', 'connected', ?)`,
		srv1.URL, srv2.URL, srv3.URL,
	); err != nil {
		t.Fatalf("seed remote_servers: %v", err)
	}

	if _, err := store.DB.ExecContext(ctx, `INSERT INTO forward_groups (id, name) VALUES (10, 'g1')`); err != nil {
		t.Fatalf("seed forward_groups: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO forward_group_members (group_id, server_id, weight, seq) VALUES
		(10, 1, 1, 0), (10, 2, 1, 1), (10, 3, 1, 2)`); err != nil {
		t.Fatalf("seed forward_group_members: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `INSERT INTO forward_chains (id, name) VALUES (100, 'chain-1')`); err != nil {
		t.Fatalf("seed forward_chains: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `INSERT INTO forward_chain_hops (chain_id, seq, group_id) VALUES (100, 0, 10)`); err != nil {
		t.Fatalf("seed forward_chain_hops: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO forward_chain_nodes (node_id, chain_id, port, terminus_addr, protocol)
		VALUES (1000, 100, 22001, '8.8.8.8:443', 'tcp')`); err != nil {
		t.Fatalf("seed forward_chain_nodes: %v", err)
	}

	syncer := NewForwardSyncer(store.DB)
	syncer.RetryBackoff = 5 * time.Millisecond

	report, err := syncer.SyncServersForwarding(ctx, nil, 100)
	if err == nil {
		t.Fatalf("expected non-nil error because server 3 failed")
	}
	if report == nil {
		t.Fatalf("expected non-nil report")
	}
	if report.Total != 3 || report.Succeeded != 2 || report.Failed != 1 || report.RolledBack {
		t.Fatalf("unexpected report summary: %+v", report)
	}

	byID := make(map[int64]ServerApplyResult)
	for _, r := range report.Results {
		byID[r.ServerID] = r
	}
	if byID[1].Status != "ok" || byID[1].KeepExisting {
		t.Fatalf("expected server 1 ok without keep_existing, got %+v", byID[1])
	}
	if byID[2].Status != "ok" || byID[2].KeepExisting {
		t.Fatalf("expected server 2 ok without keep_existing, got %+v", byID[2])
	}
	if byID[3].Status != "push_failed" || !byID[3].KeepExisting || byID[3].Attempts != DefaultPushRetries {
		t.Fatalf("expected server 3 push_failed with keep_existing=true and 3 attempts, got %+v", byID[3])
	}

	if ok1Hits.Load() != 1 || ok2Hits.Load() != 1 || failHits.Load() != DefaultPushRetries {
		t.Fatalf("unexpected hit counts: s1=%d s2=%d s3=%d", ok1Hits.Load(), ok2Hits.Load(), failHits.Load())
	}
	if ok1Rollback.Load() != 0 || ok2Rollback.Load() != 0 {
		t.Fatalf("expected zero rollback calls, got s1=%d s2=%d", ok1Rollback.Load(), ok2Rollback.Load())
	}

	var failCount int
	if err := store.DB.QueryRowContext(ctx, `SELECT push_fail_count FROM remote_servers WHERE id = 3`).Scan(&failCount); err != nil {
		t.Fatalf("query push_fail_count: %v", err)
	}
	if failCount != 1 {
		t.Fatalf("expected push_fail_count=1 for server 3, got %d", failCount)
	}
}

func TestSyncServersForwarding_BoundedConcurrency8(t *testing.T) {
	store := openSchedulerTestStore(t)
	ctx := context.Background()

	var current, peak atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cur := current.Add(1)
		for {
			p := peak.Load()
			if cur <= p || peak.CompareAndSwap(p, cur) {
				break
			}
		}
		time.Sleep(15 * time.Millisecond)
		current.Add(-1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	if _, err := store.DB.ExecContext(ctx, `INSERT INTO forward_groups (id, name) VALUES (20, 'g20')`); err != nil {
		t.Fatalf("seed group: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `INSERT INTO forward_chains (id, name) VALUES (200, 'c200')`); err != nil {
		t.Fatalf("seed chain: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `INSERT INTO forward_chain_hops (chain_id, seq, group_id) VALUES (200, 0, 20)`); err != nil {
		t.Fatalf("seed hop: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `INSERT INTO forward_chain_nodes (node_id, chain_id, port) VALUES (2000, 200, 23000)`); err != nil {
		t.Fatalf("seed node: %v", err)
	}
	for id := int64(1); id <= 16; id++ {
		if _, err := store.DB.ExecContext(ctx, `
			INSERT INTO remote_servers (id, name, token, status, pull_address) VALUES (?, 's', ?, 'connected', ?)`,
			id, id, srv.URL); err != nil {
			t.Fatalf("seed server %d: %v", id, err)
		}
		if _, err := store.DB.ExecContext(ctx, `INSERT INTO forward_group_members (group_id, server_id) VALUES (20, ?)`, id); err != nil {
			t.Fatalf("seed member %d: %v", id, err)
		}
	}

	syncer := NewForwardSyncer(store.DB)
	report, err := syncer.SyncServersForwarding(ctx, nil, 200)
	if err != nil {
		t.Fatalf("SyncServersForwarding: %v", err)
	}
	if report.Succeeded != 16 {
		t.Fatalf("expected 16 succeeded, got %+v", report)
	}
	if peak.Load() > MaxForwardSyncConcurrency {
		t.Fatalf("peak concurrency %d exceeded MaxForwardSyncConcurrency=%d", peak.Load(), MaxForwardSyncConcurrency)
	}
}
