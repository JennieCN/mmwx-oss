package scheduler

import (
	"context"
	"fmt"
	"time"
)

func (s *Scheduler) registerProbeTasks() {
	// #38 节点可达性探测 (NodeProbe)
	s.registerProbe(
		38, "node_reachability_probe", "probe", TierMinute, 5*time.Minute,
		[]string{"nodes", "node_reachability", "system_settings"},
		"Probe node reachability via Prober and update node_reachability",
		s.loadNodeProbeTargets,
	)

	// #39 节点被墙/恢复检测
	s.registerProbe(
		39, "node_blocked_recovery_check", "probe", TierMinute, 5*time.Minute,
		[]string{"nodes", "node_reachability", "remote_servers", "federated_servers"},
		"Detect blocked/recovered nodes via Prober",
		s.loadNodeProbeTargets,
	)

	// #40 探针指标 Checkpoint 落盘
	s.registerNoop(
		40, "probe_metrics_checkpoint", "probe", TierMinute, 0,
		nil,
		"Flush in-memory probe metrics checkpoint to .probe-metrics-*.tmp",
	)

	// #41 流媒体/AI 解锁每日检测
	s.registerProbe(
		41, "streaming_ai_unlock_daily", "probe", TierMinute, 0,
		[]string{"remote_servers", "federated_servers", "server_unlocks", "node_unlocks", "system_settings", "task_runs"},
		"Run scheduled daily streaming/AI unlock detection via Prober",
		s.loadConnectedServerNames,
	)

	// #42 三网回程每日检测
	s.registerProbe(
		42, "return_route_daily", "probe", TierMinute, 0,
		[]string{"remote_servers", "federated_servers", "server_return_routes", "system_settings", "task_runs"},
		"Run scheduled daily three-carrier return route detection via Prober",
		s.loadConnectedServerNames,
	)

	// #43 探针网络质量告警
	s.registerNoop(
		43, "probe_quality_alert", "probe", TierMinute, 0,
		[]string{"system_settings"},
		"Evaluate probe quality metrics against thresholds and dispatch alerts",
	)

	// #44 服务器资源告警
	s.registerNoop(
		44, "server_resource_alert", "probe", TierMinute, 0,
		[]string{"remote_servers", "federated_servers", "system_settings"},
		"Evaluate server CPU/RAM/disk thresholds and dispatch alerts",
	)

	// #45 服务器归属地/运营商同步
	s.registerProbe(
		45, "server_region_isp_sync", "probe", TierHour, 12*time.Hour,
		[]string{"remote_servers", "federated_servers"},
		"Sync server region/ISP metadata via Prober",
		s.loadConnectedServerNames,
	)
}

func (s *Scheduler) loadNodeProbeTargets(ctx context.Context) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, node_name FROM nodes WHERE enabled = 1 AND probe_enabled = 1 ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err == nil {
			out = append(out, fmt.Sprintf("node:%d:%s", id, name))
		}
	}
	return out, rows.Err()
}
