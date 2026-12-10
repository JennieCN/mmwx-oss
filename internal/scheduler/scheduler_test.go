package scheduler

import (
	"context"
	"sync"
	"testing"
	"time"
)

type mockTicker struct {
	ch chan time.Time
}

func (m *mockTicker) C() <-chan time.Time { return m.ch }
func (m *mockTicker) Stop()               {}

type mockClock struct {
	mu      sync.Mutex
	now     time.Time
	tickers map[time.Duration]*mockTicker
}

func newMockClock(start time.Time) *mockClock {
	return &mockClock{
		now:     start,
		tickers: make(map[time.Duration]*mockTicker),
	}
}

func (c *mockClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *mockClock) NewTicker(d time.Duration) Ticker {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &mockTicker{ch: make(chan time.Time, 8)}
	c.tickers[d] = t
	return t
}

func (c *mockClock) AdvanceAndTick(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	now := c.now
	t := c.tickers[d]
	c.mu.Unlock()
	if t != nil {
		t.ch <- now
	}
}

func TestScheduler_MockClockAndBuiltInTasks(t *testing.T) {
	store := openSchedulerTestStore(t)
	ctx := context.Background()

	baseTime := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	clk := newMockClock(baseTime)

	// Seed prerequisites for all 3 built-in tasks:
	// 1. node_traffic for traffic_snapshot_aggregate
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO remote_servers (id, name, token, status) VALUES (1, 'node-1', 'tok-1', 'connected')`); err != nil {
		t.Fatalf("seed remote_servers: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO node_traffic (server_id, tag, type, total_uplink, total_downlink)
		VALUES (1, 'vless-443', 'inbound', 102400, 204800)`); err != nil {
		t.Fatalf("seed node_traffic: %v", err)
	}

	// 2. users, packages, package_expire_policies, user_package_assignments for expired_packages_reconcile
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO users (username, password_hash, role, is_active) VALUES ('u1', 'h', 'user', 1)`); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO packages (id, name) VALUES (1, 'pkg-std'), (2, 'pkg-grace')`); err != nil {
		t.Fatalf("seed packages: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO package_expire_policies (package_id, action, grace_days) VALUES (2, 'grace', 3)`); err != nil {
		t.Fatalf("seed expire policy: %v", err)
	}
	// id=1: expired 1h ago (should expire)
	// id=2: expired 1h ago but has 3-day grace (should remain active)
	// id=3: expires tomorrow (should remain active)
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO user_package_assignments (id, username, package_id, package_end_date, status, short_code) VALUES
		(1, 'u1', 1, '2026-12-09 11:00:00', 'active', 'sc1'),
		(2, 'u1', 2, '2026-12-09 11:00:00', 'active', 'sc2'),
		(3, 'u1', 1, '2026-12-15 12:00:00', 'active', 'sc3')`); err != nil {
		t.Fatalf("seed assignments: %v", err)
	}

	// 3. sessions for sessions_cleanup
	if _, err := store.DB.ExecContext(ctx, `
		INSERT INTO sessions (token, username, expires_at) VALUES
		('expired-tok', 'u1', '2026-12-09 10:00:00'),
		('valid-tok', 'u1', '2026-12-12 12:00:00')`); err != nil {
		t.Fatalf("seed sessions: %v", err)
	}

	sched := NewScheduler(store.DB, WithClock(clk))
	sched.Start(ctx)
	defer sched.Stop()

	// Wait briefly for goroutines to register tickers
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		clk.mu.Lock()
		n := len(clk.tickers)
		clk.mu.Unlock()
		if n == 3 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}

	// Fire each tier via mock clock
	clk.AdvanceAndTick(time.Minute)
	clk.AdvanceAndTick(time.Hour)
	clk.AdvanceAndTick(24 * time.Hour)

	// Wait for all 3 tasks to report RunCount >= 1
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tasks := sched.Tasks()
		allRan := true
		for _, ti := range tasks {
			if ti.RunCount < 1 {
				allRan = false
				break
			}
		}
		if allRan {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}

	for _, ti := range sched.Tasks() {
		if ti.RunCount < 1 || ti.LastErr != "" {
			t.Fatalf("unexpected task state: %+v", ti)
		}
	}

	// Verify traffic_snapshot_aggregate -> node_traffic_snapshots & traffic_daily_nodes
	var snapUp, dailyDown int64
	if err := store.DB.QueryRowContext(ctx, `
		SELECT uplink FROM node_traffic_snapshots WHERE server_id = 1 AND tag = 'vless-443'`).Scan(&snapUp); err != nil {
		t.Fatalf("query node_traffic_snapshots: %v", err)
	}
	if err := store.DB.QueryRowContext(ctx, `
		SELECT downlink FROM traffic_daily_nodes WHERE server_id = 1 AND tag = 'vless-443'`).Scan(&dailyDown); err != nil {
		t.Fatalf("query traffic_daily_nodes: %v", err)
	}
	if snapUp != 102400 || dailyDown != 204800 {
		t.Fatalf("unexpected traffic aggregation: snapUp=%d dailyDown=%d", snapUp, dailyDown)
	}

	// Verify expired_packages_reconcile
	var st1, st2, st3 string
	_ = store.DB.QueryRowContext(ctx, `SELECT status FROM user_package_assignments WHERE id = 1`).Scan(&st1)
	_ = store.DB.QueryRowContext(ctx, `SELECT status FROM user_package_assignments WHERE id = 2`).Scan(&st2)
	_ = store.DB.QueryRowContext(ctx, `SELECT status FROM user_package_assignments WHERE id = 3`).Scan(&st3)
	if st1 != "expired" || st2 != "active" || st3 != "active" {
		t.Fatalf("unexpected assignment statuses: id1=%s id2=%s id3=%s", st1, st2, st3)
	}

	// Verify sessions_cleanup
	var sessCount int
	_ = store.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM sessions`).Scan(&sessCount)
	if sessCount != 1 {
		t.Fatalf("expected 1 remaining session, got %d", sessCount)
	}
}
