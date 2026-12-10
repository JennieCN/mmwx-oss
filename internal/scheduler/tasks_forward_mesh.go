package scheduler

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func (s *Scheduler) registerForwardMeshTasks() {
	// #30 转发状态轮询器
	s.Register(Task{
		Name:      "forward_status_poller",
		SpecID:    30,
		Subsystem: "forward_mesh",
		Tier:      TierMinute,
		Interval:  17 * time.Second,
		Tables: []string{
			"forward_chain_entry_pause", "forward_chain_entry_probe",
			"forward_group_entry_schedule", "forward_chains", "system_settings",
		},
		Mode: ModeSQL,
		Run:  s.pollForwardStatus,
	})

	// #31 转发入口外部探测
	s.registerProbe(
		31, "forward_entry_probe", "forward_mesh", TierMinute, 30*time.Second,
		[]string{"forward_chain_entry_probe", "remote_servers", "federated_servers"},
		"Probe forward chain entry endpoints via Prober",
		s.loadForwardProbeTargets,
	)

	// #32 转发用户入口端口对账
	s.Register(Task{
		Name:      "forward_user_port_reconcile",
		SpecID:    32,
		Subsystem: "forward_mesh",
		Tier:      TierMinute,
		Tables:    []string{"forward_user_ports", "nodes", "forward_chains", "users"},
		Mode:      ModeSQL,
		Run:       s.reconcileForwardUserPorts,
	})

	// #33 转发链历史检查点落盘
	s.registerNoop(
		33, "forward_chain_history_checkpoint", "forward_mesh", TierMinute, 15*time.Second,
		nil,
		"Persist forward-chain-history.json checkpoint to local disk",
	)

	// #34 转发探针指标内存/库淘汰
	s.Register(Task{
		Name:      "forward_probe_metrics_evict",
		SpecID:    34,
		Subsystem: "forward_mesh",
		Tier:      TierMinute,
		Interval:  5 * time.Minute,
		Tables:    []string{"system_settings", "forward_hop_metrics"},
		Mode:      ModeSQL,
		Run:       s.evictForwardProbeMetrics,
	})

	// #35 负载均衡器配置同步
	s.Register(Task{
		Name:      "load_balancer_sync",
		SpecID:    35,
		Subsystem: "forward_mesh",
		Tier:      TierMinute,
		Interval:  3 * time.Minute,
		Tables:    []string{"load_balancers", "load_balancer_deployments", "remote_servers"},
		Mode:      ModeSQL,
		Run:       s.syncLoadBalancerDeployments,
	})

	// #36 WireGuard 中转隧道探测
	s.registerProbe(
		36, "wg_relay_probe", "forward_mesh", TierMinute, 25*time.Second,
		[]string{"wg_devices", "wg_leases", "remote_servers"},
		"Probe WireGuard relay tunnels via Prober",
		s.loadWGProbeTargets,
	)

	// #37 Meshnet 对账与中继守护
	s.registerNoop(
		37, "meshnet_reconcile_relay", "forward_mesh", TierMinute, 30*time.Second,
		[]string{"remote_servers", "federated_servers", "system_settings"},
		"Reconcile meshnet_settings and meshnet_relay_state across remote/federated servers",
	)
}

func (s *Scheduler) pollForwardStatus(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	if _, err := s.DB.ExecContext(ctx, `
		DELETE FROM forward_chain_entry_pause
		WHERE chain_id NOT IN (SELECT id FROM forward_chains)`); err != nil {
		return err
	}
	_, err := s.DB.ExecContext(ctx, `
		DELETE FROM forward_chain_entry_probe
		WHERE chain_id NOT IN (SELECT id FROM forward_chains)`)
	return err
}

func (s *Scheduler) loadForwardProbeTargets(ctx context.Context) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT chain_id FROM forward_chain_entry_probe ORDER BY chain_id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var cid int64
		if err := rows.Scan(&cid); err == nil {
			out = append(out, fmt.Sprintf("chain:%d", cid))
		}
	}
	return out, rows.Err()
}

func (s *Scheduler) reconcileForwardUserPorts(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	_, err := s.DB.ExecContext(ctx, `
		DELETE FROM forward_user_ports
		WHERE parent_node_id NOT IN (SELECT id FROM nodes)
		   OR chain_id NOT IN (SELECT id FROM forward_chains)
		   OR username NOT IN (SELECT username FROM users)`)
	return err
}

func (s *Scheduler) evictForwardProbeMetrics(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	retentionDays := s.getSettingIntLocked(ctx, "probe_forward_metrics_retention_days", 7)
	cutoff := s.clock.Now().UTC().Add(-time.Duration(retentionDays) * 24 * time.Hour).Format("2006-01-02 15:04:05")
	_, err := s.DB.ExecContext(ctx, `DELETE FROM forward_hop_metrics WHERE datetime(at) < datetime(?)`, cutoff)
	return err
}

func (s *Scheduler) syncLoadBalancerDeployments(ctx context.Context) error {
	if s.DB == nil {
		return errors.New("scheduler DB is nil")
	}
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	_, err := s.DB.ExecContext(ctx, `
		DELETE FROM load_balancer_deployments
		WHERE balancer_id NOT IN (SELECT id FROM load_balancers)
		   OR server_id NOT IN (SELECT id FROM remote_servers)`)
	return err
}

func (s *Scheduler) loadWGProbeTargets(ctx context.Context) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT server_id, inbound_tag FROM wg_devices ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var sid int64
		var tag string
		if err := rows.Scan(&sid, &tag); err == nil {
			out = append(out, fmt.Sprintf("wg:%d:%s", sid, tag))
		}
	}
	return out, rows.Err()
}
