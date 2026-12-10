package scheduler

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"
)

// Task execution modes.
const (
	ModeSQL   = "sql"
	ModeProbe = "probe"
	ModeNoop  = "noop"
)

// ScheduleTier defines fixed-interval scheduling buckets matching SPEC-5.
type ScheduleTier string

const (
	TierMinute ScheduleTier = "minute"
	TierHour   ScheduleTier = "hour"
	TierDay    ScheduleTier = "day"
)

func tierDuration(tier ScheduleTier) time.Duration {
	switch tier {
	case TierMinute:
		return time.Minute
	case TierHour:
		return time.Hour
	case TierDay:
		return 24 * time.Hour
	default:
		return time.Minute
	}
}

// Clock abstracts time.Now and ticker creation for deterministic testing.
type Clock interface {
	Now() time.Time
	NewTicker(d time.Duration) Ticker
}

// Ticker abstracts time.Ticker.
type Ticker interface {
	C() <-chan time.Time
	Stop()
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

func (realClock) NewTicker(d time.Duration) Ticker {
	return &realTicker{t: time.NewTicker(d)}
}

type realTicker struct {
	t *time.Ticker
}

func (r *realTicker) C() <-chan time.Time { return r.t.C }
func (r *realTicker) Stop()               { r.t.Stop() }

// ProbeRequest describes a non-blocking network/agent probe invocation.
type ProbeRequest struct {
	SpecID    int
	TaskName  string
	Subsystem string
	Targets   []string
}

// ProbeResult describes the outcome of a probe invocation.
type ProbeResult struct {
	Skipped bool
	Probed  int
	Detail  string
}

// Prober abstracts external/network probing for probe-mode tasks.
// The default implementation is a no-op that never performs real network calls.
type Prober interface {
	Probe(ctx context.Context, req ProbeRequest) (ProbeResult, error)
}

type noopProber struct{}

func (noopProber) Probe(_ context.Context, _ ProbeRequest) (ProbeResult, error) {
	return ProbeResult{
		Skipped: true,
		Detail:  "noopProber: network probing disabled",
	}, nil
}

// Task defines a periodic background job managed by Scheduler.
type Task struct {
	Name      string
	SpecID    int
	Subsystem string
	Tier      ScheduleTier
	Interval  time.Duration // optional override; defaults to Tier duration
	Tables    []string
	Mode      string // "sql" | "probe" | "noop"
	TODO      string
	Run       func(ctx context.Context) error
}

// TaskInfo exposes runtime status for a registered task.
type TaskInfo struct {
	Name      string        `json:"name"`
	SpecID    int           `json:"spec_id"`
	Subsystem string        `json:"subsystem"`
	Tier      ScheduleTier  `json:"tier"`
	Interval  time.Duration `json:"interval"`
	Tables    []string      `json:"tables,omitempty"`
	Mode      string        `json:"mode"`
	TODO      string        `json:"todo,omitempty"`
	RunCount  int64         `json:"run_count"`
	LastRun   time.Time     `json:"last_run,omitempty"`
	LastErr   string        `json:"last_error,omitempty"`
}

// SchedulerOption configures a Scheduler instance.
type SchedulerOption func(*Scheduler)

// WithClock overrides the clock used by Scheduler (e.g. a mock clock in tests).
func WithClock(c Clock) SchedulerOption {
	return func(s *Scheduler) {
		if c != nil {
			s.clock = c
		}
	}
}

// WithForwardSyncer attaches a ForwardSyncer to the Scheduler.
func WithForwardSyncer(syncer *ForwardSyncer) SchedulerOption {
	return func(s *Scheduler) {
		s.ForwardSyncer = syncer
	}
}

// WithoutDefaultTasks skips auto-registering the default built-in tasks.
func WithoutDefaultTasks() SchedulerOption {
	return func(s *Scheduler) {
		s.skipDefaults = true
	}
}

// WithProber injects a custom Prober implementation for probe-mode tasks.
func WithProber(p Prober) SchedulerOption {
	return func(s *Scheduler) {
		if p != nil {
			s.prober = p
		}
	}
}

// WithAllSpecTasks registers all 72 SPEC-5 background tasks (excluding #55 and #67)
// upon scheduler construction.
func WithAllSpecTasks() SchedulerOption {
	return func(s *Scheduler) {
		s.registerAllSpec = true
	}
}

type taskEntry struct {
	task     Task
	interval time.Duration
	runCount int64
	lastRun  time.Time
	lastErr  string
}

// Scheduler is a lightweight fixed-interval cron-like background task runner.
//
// Integration point for cmd/mmwx-oss/main.go:
//
//	sched := scheduler.NewScheduler(store.DB)
//	sched.Start(ctx)
//	defer sched.Stop()
type Scheduler struct {
	DB            *sql.DB
	ForwardSyncer *ForwardSyncer

	clock           Clock
	prober          Prober
	logger          *slog.Logger
	skipDefaults    bool
	registerAllSpec bool

	mu      sync.Mutex
	dbMu    sync.Mutex
	tasks   []*taskEntry
	taskIdx map[string]int
	started bool
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

// NewScheduler constructs a Scheduler bound to db and registers default tasks
// unless WithoutDefaultTasks() is provided.
func NewScheduler(db *sql.DB, opts ...SchedulerOption) *Scheduler {
	s := &Scheduler{
		DB:      db,
		clock:   realClock{},
		prober:  noopProber{},
		logger:  slog.Default(),
		taskIdx: make(map[string]int),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	if s.registerAllSpec {
		s.RegisterAllTasks()
	} else if !s.skipDefaults && db != nil {
		s.RegisterDefaultTasks()
	}
	return s
}

// Register adds a task to the scheduler. Safe to call before Start.
// Duplicate registrations with the same Name are ignored to preserve idempotency.
func (s *Scheduler) Register(t Task) {
	if t.Name == "" || t.Run == nil {
		return
	}
	interval := t.Interval
	if interval <= 0 {
		interval = tierDuration(t.Tier)
	}
	if t.Mode == "" {
		t.Mode = ModeNoop
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.taskIdx == nil {
		s.taskIdx = make(map[string]int)
	}
	if _, exists := s.taskIdx[t.Name]; exists {
		return
	}
	s.taskIdx[t.Name] = len(s.tasks)
	s.tasks = append(s.tasks, &taskEntry{
		task:     t,
		interval: interval,
	})
}

// RegisterDefaultTasks registers the three core high-value SPEC-5 background tasks:
//   - traffic_snapshot_aggregate (#3, TierHour): node_traffic -> node_traffic_snapshots -> traffic_daily_nodes
//   - expired_packages_reconcile (#9, TierMinute/5m): expires overdue user_package_assignments
//   - sessions_cleanup (#62, TierDay): deletes expired sessions
func (s *Scheduler) RegisterDefaultTasks() {
	s.Register(Task{
		Name:      "traffic_snapshot_aggregate",
		SpecID:    3,
		Subsystem: "traffic",
		Tier:      TierHour,
		Tables: []string{
			"remote_servers", "federated_servers", "node_traffic",
			"node_traffic_snapshots", "user_traffic", "user_traffic_snapshots",
			"user_email_traffic", "user_email_traffic_snapshots",
			"traffic_snapshots", "server_system_traffic_snapshots", "traffic_daily_nodes",
		},
		Mode: ModeSQL,
		Run:  s.aggregateTrafficSnapshots,
	})
	s.Register(Task{
		Name:      "expired_packages_reconcile",
		SpecID:    9,
		Subsystem: "limits",
		Tier:      TierMinute,
		Tables:    []string{"user_package_assignments", "package_expire_policies"},
		Mode:      ModeSQL,
		Run:       s.reconcileExpiredPackages,
	})
	s.Register(Task{
		Name:      "sessions_cleanup",
		SpecID:    62,
		Subsystem: "system",
		Tier:      TierDay,
		Tables:    []string{"sessions"},
		Mode:      ModeSQL,
		Run:       s.cleanupExpiredSessions,
	})
}

// RegisterAllTasks registers all 72 SPEC-5 background tasks across all 11 subsystems
// (explicitly skipping #55 App-Secure cert renew and #67 license monotonic time floor).
func (s *Scheduler) RegisterAllTasks() {
	s.RegisterDefaultTasks()
	s.registerTrafficTasks()
	s.registerLimitTasks()
	s.registerReconcileTasks()
	s.registerForwardMeshTasks()
	s.registerProbeTasks()
	s.registerSubFedTasks()
	s.registerSystemTasks()
}

// Start launches one goroutine per registered task. Calling Start more than once is a no-op.
func (s *Scheduler) Start(ctx context.Context) {
	if ctx == nil {
		ctx = context.Background()
	}
	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return
	}
	runCtx, cancel := context.WithCancel(ctx)
	s.cancel = cancel
	s.started = true
	entries := append([]*taskEntry(nil), s.tasks...)
	s.mu.Unlock()

	for _, entry := range entries {
		s.wg.Add(1)
		go func(e *taskEntry) {
			defer s.wg.Done()
			ticker := s.clock.NewTicker(e.interval)
			defer ticker.Stop()
			for {
				select {
				case <-runCtx.Done():
					return
				case <-ticker.C():
					s.execEntry(runCtx, e)
				}
			}
		}(entry)
	}
}

// Stop cancels all running task loops and waits for them to exit.
func (s *Scheduler) Stop() {
	s.mu.Lock()
	cancel := s.cancel
	s.started = false
	s.cancel = nil
	s.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	s.wg.Wait()
}

// RunOnce executes a registered task immediately by name.
func (s *Scheduler) RunOnce(ctx context.Context, name string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	s.mu.Lock()
	var target *taskEntry
	for _, e := range s.tasks {
		if e.task.Name == name {
			target = e
			break
		}
	}
	s.mu.Unlock()
	if target == nil {
		return fmt.Errorf("unknown task %q", name)
	}
	return s.execEntry(ctx, target)
}

// Tasks returns a snapshot of registered task metadata and execution counters.
func (s *Scheduler) Tasks() []TaskInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]TaskInfo, 0, len(s.tasks))
	for _, e := range s.tasks {
		var tablesCopy []string
		if len(e.task.Tables) > 0 {
			tablesCopy = append([]string(nil), e.task.Tables...)
		}
		out = append(out, TaskInfo{
			Name:      e.task.Name,
			SpecID:    e.task.SpecID,
			Subsystem: e.task.Subsystem,
			Tier:      e.task.Tier,
			Interval:  e.interval,
			Tables:    tablesCopy,
			Mode:      e.task.Mode,
			TODO:      e.task.TODO,
			RunCount:  e.runCount,
			LastRun:   e.lastRun,
			LastErr:   e.lastErr,
		})
	}
	return out
}

func (s *Scheduler) execEntry(ctx context.Context, e *taskEntry) error {
	err := e.task.Run(ctx)
	s.mu.Lock()
	e.runCount++
	e.lastRun = s.clock.Now()
	if err != nil {
		e.lastErr = err.Error()
	} else {
		e.lastErr = ""
	}
	s.mu.Unlock()
	return err
}

// --- Built-in task implementations ---

func (s *Scheduler) aggregateTrafficSnapshots(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()
	today := s.clock.Now().UTC().Format("2006-01-02")

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `
		SELECT server_id, tag, type, total_uplink, total_downlink
		FROM node_traffic`)
	if err != nil {
		return err
	}
	type trafficRow struct {
		serverID  int64
		tag       string
		typ       string
		totalUp   int64
		totalDown int64
	}
	var items []trafficRow
	for rows.Next() {
		var r trafficRow
		if err := rows.Scan(&r.serverID, &r.tag, &r.typ, &r.totalUp, &r.totalDown); err != nil {
			_ = rows.Close()
			return err
		}
		items = append(items, r)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()

	for _, it := range items {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO node_traffic_snapshots (server_id, tag, type, date, uplink, downlink)
			VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT(server_id, tag, type, date) DO UPDATE SET
				uplink = CASE WHEN excluded.uplink > node_traffic_snapshots.uplink THEN excluded.uplink ELSE node_traffic_snapshots.uplink END,
				downlink = CASE WHEN excluded.downlink > node_traffic_snapshots.downlink THEN excluded.downlink ELSE node_traffic_snapshots.downlink END`,
			it.serverID, it.tag, it.typ, today, it.totalUp, it.totalDown,
		); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO traffic_daily_nodes (server_id, tag, type, date, uplink, downlink, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
			ON CONFLICT(server_id, tag, type, date) DO UPDATE SET
				uplink = MAX(excluded.uplink, traffic_daily_nodes.uplink),
				downlink = MAX(excluded.downlink, traffic_daily_nodes.downlink),
				updated_at = CURRENT_TIMESTAMP`,
			it.serverID, it.tag, it.typ, today, it.totalUp, it.totalDown,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Scheduler) reconcileExpiredPackages(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()
	now := s.clock.Now().UTC()

	rows, err := s.DB.QueryContext(ctx, `
		SELECT a.id, a.package_end_date, COALESCE(p.grace_days, 0)
		FROM user_package_assignments a
		LEFT JOIN package_expire_policies p ON p.package_id = a.package_id
		WHERE a.status = 'active' AND a.package_end_date IS NOT NULL`)
	if err != nil {
		return err
	}
	var toExpire []int64
	for rows.Next() {
		var id, graceDays int64
		var endDate sql.NullTime
		if err := rows.Scan(&id, &endDate, &graceDays); err != nil {
			_ = rows.Close()
			return err
		}
		if !endDate.Valid {
			continue
		}
		cutoff := endDate.Time.UTC().Add(time.Duration(graceDays) * 24 * time.Hour)
		if now.After(cutoff) {
			toExpire = append(toExpire, id)
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()

	if len(toExpire) == 0 {
		return nil
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, id := range toExpire {
		if _, err := tx.ExecContext(ctx, `
			UPDATE user_package_assignments
			SET status = 'expired', updated_at = CURRENT_TIMESTAMP
			WHERE id = ? AND status = 'active'`, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Scheduler) cleanupExpiredSessions(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()
	nowStr := s.clock.Now().UTC().Format("2006-01-02 15:04:05")
	_, err := s.DB.ExecContext(ctx, `DELETE FROM sessions WHERE datetime(expires_at) < datetime(?)`, nowStr)
	return err
}

// --- Shared helpers for subsystem tasks ---

func (s *Scheduler) registerNoop(specID int, name, subsystem string, tier ScheduleTier, interval time.Duration, tables []string, todo string) {
	s.Register(Task{
		Name:      name,
		SpecID:    specID,
		Subsystem: subsystem,
		Tier:      tier,
		Interval:  interval,
		Tables:    tables,
		Mode:      ModeNoop,
		TODO:      todo,
		Run: func(_ context.Context) error {
			if s.logger != nil {
				s.logger.Debug("scheduler task noop",
					"spec_id", specID,
					"task", name,
					"subsystem", subsystem,
					"todo", todo,
				)
			}
			return nil
		},
	})
}

func (s *Scheduler) registerProbe(specID int, name, subsystem string, tier ScheduleTier, interval time.Duration, tables []string, todo string, targetLoader func(ctx context.Context) ([]string, error)) {
	s.Register(Task{
		Name:      name,
		SpecID:    specID,
		Subsystem: subsystem,
		Tier:      tier,
		Interval:  interval,
		Tables:    tables,
		Mode:      ModeProbe,
		TODO:      todo,
		Run: func(ctx context.Context) error {
			var targets []string
			if targetLoader != nil && s.DB != nil {
				var err error
				targets, err = targetLoader(ctx)
				if err != nil {
					return err
				}
			}
			p := s.prober
			if p == nil {
				p = noopProber{}
			}
			res, err := p.Probe(ctx, ProbeRequest{
				SpecID:    specID,
				TaskName:  name,
				Subsystem: subsystem,
				Targets:   targets,
			})
			if err != nil {
				return err
			}
			if res.Skipped && s.logger != nil {
				s.logger.Debug("scheduler probe skipped",
					"spec_id", specID,
					"task", name,
					"detail", res.Detail,
				)
			}
			return nil
		},
	})
}

func (s *Scheduler) recordTaskRunLocked(ctx context.Context, taskName string, started time.Time, status, detail string) error {
	if s.DB == nil {
		return nil
	}
	durMs := s.clock.Now().Sub(started).Milliseconds()
	if durMs < 0 {
		durMs = 0
	}
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO task_runs (task_name, started_at, duration_ms, status, detail)
		VALUES (?, ?, ?, ?, ?)`,
		taskName, started.UTC().Format("2006-01-02 15:04:05"), durMs, status, detail,
	)
	return err
}

func (s *Scheduler) getSettingIntLocked(ctx context.Context, key string, def int) int {
	if s.DB == nil {
		return def
	}
	var raw string
	if err := s.DB.QueryRowContext(ctx, `SELECT value FROM system_settings WHERE key = ?`, key).Scan(&raw); err != nil {
		return def
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return def
	}
	return v
}

func (s *Scheduler) getSettingStrLocked(ctx context.Context, key string) (string, bool) {
	if s.DB == nil {
		return "", false
	}
	var raw string
	if err := s.DB.QueryRowContext(ctx, `SELECT value FROM system_settings WHERE key = ?`, key).Scan(&raw); err != nil {
		return "", false
	}
	return raw, true
}

func (s *Scheduler) setSettingLocked(ctx context.Context, key, value string) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO system_settings (key, value, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET
			value = excluded.value,
			updated_at = CURRENT_TIMESTAMP`,
		key, value,
	)
	return err
}
