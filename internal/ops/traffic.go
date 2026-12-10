package ops

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"mmwx-oss/internal/rpc"
)

// NodeTrafficItem represents one inbound/outbound traffic counter sample from an agent/Xray.
type NodeTrafficItem struct {
	Tag      string `json:"tag"`
	Type     string `json:"type"` // "inbound" or "outbound"
	Uplink   int64  `json:"uplink"`
	Downlink int64  `json:"downlink"`
}

type nodeTrafficSnapshot struct {
	ID        int64
	Tag       string
	Type      string
	TotalUp   int64
	TotalDown int64
	LastUp    int64
	LastDown  int64
}

func (s *Service) registerTrafficOps(reg *rpc.Registry) {
	reg.Register(rpc.ScopeAdmin, "f77d3daba209f03d", s.handleTrafficOverview)
	reg.Register(rpc.ScopeAdmin, "70f7e4e3c2683a0d", s.handleListDailyServers)
	reg.Register(rpc.ScopeAdmin, "d5d8341eb344fcb9", s.handleListDailyUsers)
	reg.Register(rpc.ScopeAdmin, "f8bda9b20fb08324", s.handleListDailyNodes)
	reg.Register(rpc.ScopeAdmin, "03b81ac7f6ef6d23", s.handleTrafficSnapshotsOrWrite)
}

// ComputeDailyBackfillDelta implements MAX(cur - snap - daily, 0).
func ComputeDailyBackfillDelta(cur, snap, daily int64) int64 {
	delta := cur - snap - daily
	if delta < 0 {
		return 0
	}
	return delta
}

// UpsertNodeTrafficBatch atomically upserts node_traffic and traffic_daily_nodes
// for serverID using BEGIN IMMEDIATE on SQLite, clamping negative deltas (on
// counter reset/restart) to zero.
func (s *Service) UpsertNodeTrafficBatch(ctx context.Context, serverID int64, items []NodeTrafficItem, nowOverride ...time.Time) error {
	if s == nil || s.Store == nil || s.Store.DB == nil {
		return errors.New("traffic repository not initialized")
	}
	if serverID <= 0 {
		return errors.New("server id is required")
	}

	conn, err := s.Store.DB.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquire conn for node traffic batch: %w", err)
	}
	defer conn.Close()

	committed := false
	if s.Store.Driver != "postgres" {
		if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
			return fmt.Errorf("begin immediate node traffic batch: %w", err)
		}
	} else {
		if _, err := conn.ExecContext(ctx, "BEGIN"); err != nil {
			return fmt.Errorf("begin node traffic batch: %w", err)
		}
	}
	defer func() {
		if !committed {
			_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
		}
	}()

	rows, err := conn.QueryContext(ctx,
		`SELECT id, tag, type, total_uplink, total_downlink, last_uplink, last_downlink
		 FROM node_traffic WHERE server_id = ?`, serverID)
	if err != nil {
		return fmt.Errorf("query node traffic batch: %w", err)
	}

	existing := make(map[string]nodeTrafficSnapshot)
	for rows.Next() {
		var snap nodeTrafficSnapshot
		if err := rows.Scan(&snap.ID, &snap.Tag, &snap.Type, &snap.TotalUp, &snap.TotalDown, &snap.LastUp, &snap.LastDown); err != nil {
			rows.Close()
			return fmt.Errorf("scan node traffic batch: %w", err)
		}
		existing[snap.Tag+"\x00"+snap.Type] = snap
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate node traffic batch: %w", err)
	}
	rows.Close()

	ts := time.Now().UTC()
	if len(nowOverride) > 0 && !nowOverride[0].IsZero() {
		ts = nowOverride[0].UTC()
	}
	dateStr := ts.Format("2006-01-02")

	for _, item := range items {
		key := item.Tag + "\x00" + item.Type
		snap, ok := existing[key]
		if !ok {
			if item.Uplink <= 0 && item.Downlink <= 0 {
				continue
			}
			if _, err := conn.ExecContext(ctx, `
				INSERT INTO node_traffic (
					server_id, tag, type, uplink, downlink,
					total_uplink, total_downlink, last_uplink, last_downlink, updated_at
				) VALUES (?, ?, ?, ?, ?, 0, 0, ?, ?, CURRENT_TIMESTAMP)`,
				serverID, item.Tag, item.Type, item.Uplink, item.Downlink, item.Uplink, item.Downlink,
			); err != nil {
				return fmt.Errorf("insert node traffic %s/%s: %w", item.Tag, item.Type, err)
			}
			if err := upsertDailyNodeTrafficConn(ctx, conn, serverID, item.Tag, item.Type, dateStr, item.Uplink, item.Downlink); err != nil {
				return fmt.Errorf("update daily node traffic %s/%s: %w", item.Tag, item.Type, err)
			}
			continue
		}

		deltaUp := item.Uplink - snap.LastUp
		if snap.LastUp > item.Uplink {
			deltaUp = 0
		}
		deltaDown := item.Downlink - snap.LastDown
		if snap.LastDown > item.Downlink {
			deltaDown = 0
		}
		newTotalUp := snap.TotalUp + deltaUp
		newTotalDown := snap.TotalDown + deltaDown

		if _, err := conn.ExecContext(ctx, `
			UPDATE node_traffic
			SET uplink = uplink + ?, downlink = downlink + ?,
			    total_uplink = ?, total_downlink = ?,
			    last_uplink = ?, last_downlink = ?,
			    updated_at = CURRENT_TIMESTAMP
			WHERE id = ?`,
			deltaUp, deltaDown, newTotalUp, newTotalDown, item.Uplink, item.Downlink, snap.ID,
		); err != nil {
			return fmt.Errorf("update node traffic %s/%s: %w", item.Tag, item.Type, err)
		}
		if err := upsertDailyNodeTrafficConn(ctx, conn, serverID, item.Tag, item.Type, dateStr, deltaUp, deltaDown); err != nil {
			return fmt.Errorf("update daily node traffic %s/%s: %w", item.Tag, item.Type, err)
		}
	}

	if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
		return fmt.Errorf("commit node traffic batch: %w", err)
	}
	committed = true
	return nil
}

// BackfillDailyNodeTraffic applies MAX(cur - snap - daily, 0) compensation
// against traffic_daily_nodes for the given date.
func (s *Service) BackfillDailyNodeTraffic(ctx context.Context, serverID int64, tag, nodeType, dateStr string, curUp, curDown, snapUp, snapDown int64) error {
	if s == nil || s.Store == nil || s.Store.DB == nil {
		return errors.New("traffic repository not initialized")
	}
	var dailyUp, dailyDown int64
	err := s.Store.DB.QueryRowContext(ctx, `
		SELECT uplink, downlink FROM traffic_daily_nodes
		WHERE server_id = ? AND tag = ? AND type = ? AND date = ?`,
		serverID, tag, nodeType, dateStr).Scan(&dailyUp, &dailyDown)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	addUp := ComputeDailyBackfillDelta(curUp, snapUp, dailyUp)
	addDown := ComputeDailyBackfillDelta(curDown, snapDown, dailyDown)
	if addUp == 0 && addDown == 0 {
		return nil
	}
	return s.UpsertDailyNodeTraffic(ctx, serverID, tag, nodeType, dateStr, addUp, addDown)
}

// UpsertDailyNodeTraffic upserts traffic_daily_nodes.
func (s *Service) UpsertDailyNodeTraffic(ctx context.Context, serverID int64, tag, nodeType, dateStr string, uplink, downlink int64) error {
	conn, err := s.Store.DB.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	return upsertDailyNodeTrafficConn(ctx, conn, serverID, tag, nodeType, dateStr, uplink, downlink)
}

func upsertDailyNodeTrafficConn(ctx context.Context, conn *sql.Conn, serverID int64, tag, nodeType, dateStr string, uplink, downlink int64) error {
	_, err := conn.ExecContext(ctx, `
		INSERT INTO traffic_daily_nodes (server_id, tag, type, date, uplink, downlink, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(server_id, tag, type, date) DO UPDATE SET
			uplink = traffic_daily_nodes.uplink + excluded.uplink,
			downlink = traffic_daily_nodes.downlink + excluded.downlink,
			updated_at = CURRENT_TIMESTAMP`,
		serverID, tag, nodeType, dateStr, uplink, downlink)
	return err
}

// UpsertDailyUserTraffic upserts traffic_daily_users.
func (s *Service) UpsertDailyUserTraffic(ctx context.Context, serverID int64, username, dateStr string, uplink, downlink int64) error {
	_, err := s.Store.DB.ExecContext(ctx, `
		INSERT INTO traffic_daily_users (server_id, username, date, uplink, downlink, updated_at)
		VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(server_id, username, date) DO UPDATE SET
			uplink = traffic_daily_users.uplink + excluded.uplink,
			downlink = traffic_daily_users.downlink + excluded.downlink,
			updated_at = CURRENT_TIMESTAMP`,
		serverID, username, dateStr, uplink, downlink)
	return err
}

// UpsertDailyUserNodeTraffic upserts traffic_daily_user_nodes.
func (s *Service) UpsertDailyUserNodeTraffic(ctx context.Context, serverID, nodeID int64, username, nodeName, dateStr string, uplink, downlink, weightedUp, weightedDown float64) error {
	_, err := s.Store.DB.ExecContext(ctx, `
		INSERT INTO traffic_daily_user_nodes (
			server_id, node_id, username, date, uplink, downlink, weighted_uplink, weighted_downlink, node_name, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(server_id, node_id, username, date) DO UPDATE SET
			uplink = traffic_daily_user_nodes.uplink + excluded.uplink,
			downlink = traffic_daily_user_nodes.downlink + excluded.downlink,
			weighted_uplink = traffic_daily_user_nodes.weighted_uplink + excluded.weighted_uplink,
			weighted_downlink = traffic_daily_user_nodes.weighted_downlink + excluded.weighted_downlink,
			node_name = CASE WHEN excluded.node_name <> '' THEN excluded.node_name ELSE traffic_daily_user_nodes.node_name END,
			updated_at = CURRENT_TIMESTAMP`,
		serverID, nodeID, username, dateStr, uplink, downlink, weightedUp, weightedDown, nodeName)
	return err
}

// UpsertDailyUserEmailTraffic upserts traffic_daily_user_emails.
func (s *Service) UpsertDailyUserEmailTraffic(ctx context.Context, serverID int64, email, attributedUser, dateStr string, uplink, downlink int64, weightedUp, weightedDown float64) error {
	_, err := s.Store.DB.ExecContext(ctx, `
		INSERT INTO traffic_daily_user_emails (
			server_id, email, attributed_username, date, uplink, downlink, weighted_uplink, weighted_downlink, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(server_id, email, attributed_username, date) DO UPDATE SET
			uplink = traffic_daily_user_emails.uplink + excluded.uplink,
			downlink = traffic_daily_user_emails.downlink + excluded.downlink,
			weighted_uplink = traffic_daily_user_emails.weighted_uplink + excluded.weighted_uplink,
			weighted_downlink = traffic_daily_user_emails.weighted_downlink + excluded.weighted_downlink,
			updated_at = CURRENT_TIMESTAMP`,
		serverID, email, attributedUser, dateStr, uplink, downlink, weightedUp, weightedDown)
	return err
}

// UpsertDailySystemServerTraffic upserts traffic_daily_system_servers.
func (s *Service) UpsertDailySystemServerTraffic(ctx context.Context, serverID int64, dateStr string, uplink, downlink int64) error {
	_, err := s.Store.DB.ExecContext(ctx, `
		INSERT INTO traffic_daily_system_servers (server_id, date, uplink, downlink, updated_at)
		VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(server_id, date) DO UPDATE SET
			uplink = traffic_daily_system_servers.uplink + excluded.uplink,
			downlink = traffic_daily_system_servers.downlink + excluded.downlink,
			updated_at = CURRENT_TIMESTAMP`,
		serverID, dateStr, uplink, downlink)
	return err
}

func (s *Service) handleTrafficOverview(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	var totalUp, totalDown int64
	if err := s.Store.DB.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(uplink), 0), COALESCE(SUM(downlink), 0) FROM traffic_daily_nodes`).
		Scan(&totalUp, &totalDown); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"total_uplink":   totalUp,
		"total_downlink": totalDown,
		"total_bytes":    totalUp + totalDown,
	}, nil
}

func (s *Service) handleListDailyServers(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	from := strings.TrimSpace(extractQueryValue(req, "from"))
	to := strings.TrimSpace(extractQueryValue(req, "to"))
	query := `SELECT server_id, date, uplink, downlink FROM traffic_daily_system_servers WHERE 1=1`
	args := make([]any, 0, 2)
	if from != "" {
		query += ` AND date >= ?`
		args = append(args, from)
	}
	if to != "" {
		query += ` AND date <= ?`
		args = append(args, to)
	}
	query += ` ORDER BY date DESC, server_id ASC`

	rows, err := s.Store.DB.QueryContext(reqContext(req), query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	servers := make([]map[string]any, 0)
	for rows.Next() {
		var sid, up, down int64
		var date string
		if err := rows.Scan(&sid, &date, &up, &down); err != nil {
			return nil, internalError(err)
		}
		servers = append(servers, map[string]any{
			"server_id": sid,
			"date":      date,
			"uplink":    up,
			"downlink":  down,
		})
	}
	return map[string]any{"servers": servers}, rows.Err()
}

func (s *Service) handleListDailyUsers(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	username := strings.TrimSpace(extractQueryValue(req, "username"))
	from := strings.TrimSpace(extractQueryValue(req, "from"))
	to := strings.TrimSpace(extractQueryValue(req, "to"))

	query := `SELECT server_id, username, date, uplink, downlink FROM traffic_daily_users WHERE 1=1`
	args := make([]any, 0, 3)
	if username != "" {
		query += ` AND username = ?`
		args = append(args, username)
	}
	if from != "" {
		query += ` AND date >= ?`
		args = append(args, from)
	}
	if to != "" {
		query += ` AND date <= ?`
		args = append(args, to)
	}
	query += ` ORDER BY date DESC, username ASC`

	rows, err := s.Store.DB.QueryContext(reqContext(req), query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	list := make([]map[string]any, 0)
	for rows.Next() {
		var sid, up, down int64
		var uname, date string
		if err := rows.Scan(&sid, &uname, &date, &up, &down); err != nil {
			return nil, internalError(err)
		}
		list = append(list, map[string]any{
			"server_id": sid,
			"username":  uname,
			"date":      date,
			"uplink":    up,
			"downlink":  down,
		})
	}
	return map[string]any{"rows": list}, rows.Err()
}

func (s *Service) handleListDailyNodes(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	tag := strings.TrimSpace(extractQueryValue(req, "tag"))
	from := strings.TrimSpace(extractQueryValue(req, "from"))
	to := strings.TrimSpace(extractQueryValue(req, "to"))

	query := `SELECT server_id, tag, type, date, uplink, downlink FROM traffic_daily_nodes WHERE 1=1`
	args := make([]any, 0, 3)
	if tag != "" {
		query += ` AND tag = ?`
		args = append(args, tag)
	}
	if from != "" {
		query += ` AND date >= ?`
		args = append(args, from)
	}
	if to != "" {
		query += ` AND date <= ?`
		args = append(args, to)
	}
	query += ` ORDER BY date DESC, server_id ASC, tag ASC`

	rows, err := s.Store.DB.QueryContext(reqContext(req), query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	list := make([]map[string]any, 0)
	for rows.Next() {
		var sid, up, down int64
		var t, ntype, date string
		if err := rows.Scan(&sid, &t, &ntype, &date, &up, &down); err != nil {
			return nil, internalError(err)
		}
		list = append(list, map[string]any{
			"server_id": sid,
			"tag":       t,
			"type":      ntype,
			"date":      date,
			"uplink":    up,
			"downlink":  down,
		})
	}
	return map[string]any{"rows": list}, rows.Err()
}

func (s *Service) handleTrafficSnapshotsOrWrite(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		Action         string            `json:"action"`
		ServerID       int64             `json:"server_id"`
		Items          []NodeTrafficItem `json:"items"`
		Date           string            `json:"date"`
		Username       string            `json:"username"`
		NodeID         int64             `json:"node_id"`
		NodeName       string            `json:"node_name"`
		Email          string            `json:"email"`
		AttributedUser string            `json:"attributed_username"`
		Tag            string            `json:"tag"`
		Type           string            `json:"type"`
		Uplink         int64             `json:"uplink"`
		Downlink       int64             `json:"downlink"`
		WeightedUp     float64           `json:"weighted_uplink"`
		WeightedDown   float64           `json:"weighted_downlink"`
		CurUp          int64             `json:"cur_uplink"`
		CurDown        int64             `json:"cur_downlink"`
		SnapUp         int64             `json:"snap_uplink"`
		SnapDown       int64             `json:"snap_downlink"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}

	ctx := reqContext(req)
	dateStr := strings.TrimSpace(in.Date)
	if dateStr == "" {
		dateStr = time.Now().UTC().Format("2006-01-02")
	}

	switch in.Action {
	case "upsert_node_batch":
		if err := s.UpsertNodeTrafficBatch(ctx, in.ServerID, in.Items); err != nil {
			return nil, badRequest(err.Error())
		}
		return map[string]any{"success": true, "count": len(in.Items)}, nil
	case "backfill_daily_node":
		if err := s.BackfillDailyNodeTraffic(ctx, in.ServerID, in.Tag, in.Type, dateStr, in.CurUp, in.CurDown, in.SnapUp, in.SnapDown); err != nil {
			return nil, internalError(err)
		}
		return map[string]any{"success": true}, nil
	case "upsert_daily_user":
		if err := s.UpsertDailyUserTraffic(ctx, in.ServerID, in.Username, dateStr, in.Uplink, in.Downlink); err != nil {
			return nil, internalError(err)
		}
		return map[string]any{"success": true}, nil
	case "upsert_daily_user_node":
		if err := s.UpsertDailyUserNodeTraffic(ctx, in.ServerID, in.NodeID, in.Username, in.NodeName, dateStr, float64(in.Uplink), float64(in.Downlink), in.WeightedUp, in.WeightedDown); err != nil {
			return nil, internalError(err)
		}
		return map[string]any{"success": true}, nil
	case "upsert_daily_user_email":
		if err := s.UpsertDailyUserEmailTraffic(ctx, in.ServerID, in.Email, in.AttributedUser, dateStr, in.Uplink, in.Downlink, in.WeightedUp, in.WeightedDown); err != nil {
			return nil, internalError(err)
		}
		return map[string]any{"success": true}, nil
	case "upsert_daily_system_server":
		if err := s.UpsertDailySystemServerTraffic(ctx, in.ServerID, dateStr, in.Uplink, in.Downlink); err != nil {
			return nil, internalError(err)
		}
		return map[string]any{"success": true}, nil
	default:
		qDate := strings.TrimSpace(extractQueryValue(req, "date"))
		if qDate == "" {
			qDate = dateStr
		}
		rows, err := s.Store.DB.QueryContext(ctx,
			`SELECT server_id, tag, type, date, uplink, downlink FROM traffic_daily_nodes WHERE date = ?`, qDate)
		if err != nil {
			return nil, internalError(err)
		}
		defer rows.Close()
		out := make([]map[string]any, 0)
		for rows.Next() {
			var sid, up, down int64
			var t, ntype, d string
			if err := rows.Scan(&sid, &t, &ntype, &d, &up, &down); err != nil {
				return nil, internalError(err)
			}
			out = append(out, map[string]any{
				"server_id": sid, "tag": t, "type": ntype, "date": d, "uplink": up, "downlink": down,
			})
		}
		return map[string]any{"date": qDate, "snapshots": out}, rows.Err()
	}
}
