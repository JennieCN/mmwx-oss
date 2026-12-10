package ops

import (
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"

	"mmwx-oss/internal/rpc"
)

// RegisterTrafficLedger registers traffic-ledger, traffic-audit, server-period-totals,
// and subscribe-files-traffic op handlers.
func RegisterTrafficLedger(svc *Service, reg *rpc.Registry) {
	if svc == nil {
		svc = &Service{}
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}

	// traffic-ledger (6 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "2609cecc3a4133f0", svc.handleLedgerUserSpeedPeaks)
	reg.Register(rpc.ScopeAdmin, "2b503193ca2622ee", svc.handleLedgerForwardTraffic)
	reg.Register(rpc.ScopeAdmin, "3504c21794deb8e2", svc.handleLedgerServerDetail)
	reg.Register(rpc.ScopeAdmin, "51c86e1bf8ca6dbb", svc.handleLedgerUnattributed)
	reg.Register(rpc.ScopeAdmin, "c1c76e89d3cd02df", svc.handleLedgerUserIPs)
	reg.Register(rpc.ScopeAdmin, "e64cf20db3fff173", svc.handleLedgerForwardChains)

	// traffic-audit (6 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "e0705a5fb8105eae", svc.handleAuditSetEnabled)
	reg.Register(rpc.ScopeAdmin, "3cb1642f8b9f3d4d", svc.handleAuditActive)
	reg.Register(rpc.ScopeAdmin, "6a83eebc501a5852", svc.handleAuditUsers)
	reg.Register(rpc.ScopeAdmin, "a526ce27d2d5b536", svc.handleAuditSites)
	reg.Register(rpc.ScopeAdmin, "a76d5782a91b051f", svc.handleAuditOverview)
	reg.Register(rpc.ScopeAdmin, "bbe5f6e86ed427bd", svc.handleAuditConfig)

	// server-period-totals (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "3a1873ac470977b5", svc.handleServerPeriodTotalsByDate)
	reg.Register(rpc.ScopeAdmin, "79817c79a124f7bb", svc.handleServerPeriodTotalsByRange)

	// subscribe-files-traffic (2 ops, ScopeUser)
	reg.Register(rpc.ScopeUser, "9dc2c80c18df0b9d", svc.handleGetSubscribeFilesTraffic)
	reg.Register(rpc.ScopeUser, "e754421ea5082fa7", svc.handlePutSubscribeFilesTraffic)
}

func (s *Service) handleLedgerUserSpeedPeaks(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	username := strings.TrimSpace(extractQueryValue(req, "username"))
	from := strings.TrimSpace(extractQueryValue(req, "from"))
	to := strings.TrimSpace(extractQueryValue(req, "to"))

	query := `SELECT username, server_id, node_id, bucket, peak_up, peak_down, peak_at FROM user_speed_peaks WHERE 1=1`
	args := make([]any, 0, 3)
	if username != "" {
		query += ` AND username = ?`
		args = append(args, username)
	}
	if from != "" {
		query += ` AND bucket >= ?`
		args = append(args, from)
	}
	if to != "" {
		query += ` AND bucket <= ?`
		args = append(args, to)
	}
	query += ` ORDER BY peak_at DESC LIMIT 500`

	rows, err := s.Store.DB.QueryContext(reqContext(req), query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var u, bucket, peakAt string
		var sid, nid, up, down int64
		if err := rows.Scan(&u, &sid, &nid, &bucket, &up, &down, &peakAt); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"username":  u,
			"server_id": sid,
			"node_id":   nid,
			"bucket":    bucket,
			"peak_up":   up,
			"peak_down": down,
			"peak_at":   peakAt,
		})
	}
	return map[string]any{"items": items, "peaks": items}, rows.Err()
}

func (s *Service) handleLedgerForwardTraffic(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	from := strings.TrimSpace(extractQueryValue(req, "from"))
	to := strings.TrimSpace(extractQueryValue(req, "to"))
	chainID := strings.TrimSpace(extractQueryValue(req, "chain_id"))
	serverID := strings.TrimSpace(extractQueryValue(req, "server_id"))

	query := `SELECT chain_id, server_id, date, bytes_up, bytes_down, updated_at FROM forward_daily_traffic WHERE 1=1`
	args := make([]any, 0, 4)
	if chainID != "" {
		if cid, err := strconv.ParseInt(chainID, 10, 64); err == nil {
			query += ` AND chain_id = ?`
			args = append(args, cid)
		}
	}
	if serverID != "" {
		if sid, err := strconv.ParseInt(serverID, 10, 64); err == nil {
			query += ` AND server_id = ?`
			args = append(args, sid)
		}
	}
	if from != "" {
		query += ` AND date >= ?`
		args = append(args, from)
	}
	if to != "" {
		query += ` AND date <= ?`
		args = append(args, to)
	}
	query += ` ORDER BY date DESC, chain_id ASC LIMIT 500`

	rows, err := s.Store.DB.QueryContext(reqContext(req), query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var cid, sid, up, down int64
		var date, updatedAt string
		if err := rows.Scan(&cid, &sid, &date, &up, &down, &updatedAt); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"chain_id":   cid,
			"server_id":  sid,
			"date":       date,
			"bytes_up":   up,
			"bytes_down": down,
			"total":      up + down,
			"updated_at": updatedAt,
		})
	}
	return map[string]any{"items": items, "rows": items}, rows.Err()
}

func (s *Service) handleLedgerServerDetail(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	serverIDStr := strings.TrimSpace(extractQueryValue(req, "server_id"))
	from := strings.TrimSpace(extractQueryValue(req, "from"))
	to := strings.TrimSpace(extractQueryValue(req, "to"))

	var sid int64
	if serverIDStr != "" {
		var err error
		sid, err = strconv.ParseInt(serverIDStr, 10, 64)
		if err != nil {
			return nil, badRequest("invalid server_id")
		}
	}

	query := `SELECT server_id, date, uplink, downlink FROM traffic_daily_system_servers WHERE 1=1`
	args := make([]any, 0, 3)
	if sid > 0 {
		query += ` AND server_id = ?`
		args = append(args, sid)
	}
	if from != "" {
		query += ` AND date >= ?`
		args = append(args, from)
	}
	if to != "" {
		query += ` AND date <= ?`
		args = append(args, to)
	}
	query += ` ORDER BY date DESC, server_id ASC`

	rows, err := s.Store.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	servers := make([]map[string]any, 0)
	for rows.Next() {
		var sID, up, down int64
		var date string
		if err := rows.Scan(&sID, &date, &up, &down); err != nil {
			return nil, internalError(err)
		}
		servers = append(servers, map[string]any{
			"server_id": sID,
			"date":      date,
			"uplink":    up,
			"downlink":  down,
			"total":     up + down,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}

	return map[string]any{
		"server_id": sid,
		"servers":   servers,
		"items":     servers,
	}, nil
}

func (s *Service) handleLedgerUnattributed(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	from := strings.TrimSpace(extractQueryValue(req, "from"))
	to := strings.TrimSpace(extractQueryValue(req, "to"))
	serverID := strings.TrimSpace(extractQueryValue(req, "server_id"))

	query := `SELECT server_id, email, date, uplink, downlink FROM traffic_daily_user_emails WHERE attributed_username = ''`
	args := make([]any, 0, 3)
	if serverID != "" {
		if sid, err := strconv.ParseInt(serverID, 10, 64); err == nil {
			query += ` AND server_id = ?`
			args = append(args, sid)
		}
	}
	if from != "" {
		query += ` AND date >= ?`
		args = append(args, from)
	}
	if to != "" {
		query += ` AND date <= ?`
		args = append(args, to)
	}
	query += ` ORDER BY (uplink + downlink) DESC LIMIT 500`

	rows, err := s.Store.DB.QueryContext(reqContext(req), query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var sid, up, down int64
		var email, date string
		if err := rows.Scan(&sid, &email, &date, &up, &down); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"server_id": sid,
			"email":     email,
			"date":      date,
			"uplink":    up,
			"downlink":  down,
			"total":     up + down,
		})
	}
	return map[string]any{"items": items, "rows": items}, rows.Err()
}

func (s *Service) handleLedgerUserIPs(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	username := strings.TrimSpace(extractQueryValue(req, "username"))
	from := strings.TrimSpace(extractQueryValue(req, "from"))
	to := strings.TrimSpace(extractQueryValue(req, "to"))

	query := `SELECT username, server_id, node_id, ip, first_seen, last_seen, hits FROM user_conn_ip_history WHERE 1=1`
	args := make([]any, 0, 3)
	if username != "" {
		query += ` AND username = ?`
		args = append(args, username)
	}
	if from != "" {
		query += ` AND last_seen >= ?`
		args = append(args, from)
	}
	if to != "" {
		query += ` AND last_seen <= ?`
		args = append(args, to)
	}
	query += ` ORDER BY last_seen DESC LIMIT 500`

	rows, err := s.Store.DB.QueryContext(reqContext(req), query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var u, ip, firstSeen, lastSeen string
		var sid, nid, hits int64
		if err := rows.Scan(&u, &sid, &nid, &ip, &firstSeen, &lastSeen, &hits); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"username":   u,
			"server_id":  sid,
			"node_id":    nid,
			"ip":         ip,
			"first_seen": firstSeen,
			"last_seen":  lastSeen,
			"hits":       hits,
		})
	}
	return map[string]any{"items": items, "ips": items}, rows.Err()
}

func (s *Service) handleLedgerForwardChains(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	from := strings.TrimSpace(extractQueryValue(req, "from"))
	to := strings.TrimSpace(extractQueryValue(req, "to"))

	query := `
		SELECT f.chain_id, COALESCE(c.name, ''), COALESCE(SUM(f.bytes_up), 0), COALESCE(SUM(f.bytes_down), 0)
		FROM forward_daily_traffic f
		LEFT JOIN forward_chains c ON c.id = f.chain_id
		WHERE 1=1`
	args := make([]any, 0, 2)
	if from != "" {
		query += ` AND f.date >= ?`
		args = append(args, from)
	}
	if to != "" {
		query += ` AND f.date <= ?`
		args = append(args, to)
	}
	query += ` GROUP BY f.chain_id ORDER BY (SUM(f.bytes_up) + SUM(f.bytes_down)) DESC`

	rows, err := s.Store.DB.QueryContext(reqContext(req), query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	chains := make([]map[string]any, 0)
	for rows.Next() {
		var cid, up, down int64
		var name string
		if err := rows.Scan(&cid, &name, &up, &down); err != nil {
			return nil, internalError(err)
		}
		chains = append(chains, map[string]any{
			"chain_id":   cid,
			"name":       name,
			"bytes_up":   up,
			"bytes_down": down,
			"total":      up + down,
		})
	}
	return map[string]any{"chains": chains}, rows.Err()
}

func (s *Service) handleAuditSetEnabled(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	if err := s.setSystemSettingBool(reqContext(req), "traffic_audit_enabled", body.Enabled); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"enabled": body.Enabled, "ok": true}, nil
}

func (s *Service) handleAuditActive(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT server_id, hour, username, inbound_tag, outbound_tag, host, is_ip, category, node_id, day, hod, visits, uplink, downlink
		FROM traffic_audit_hourly
		ORDER BY hour DESC, (uplink + downlink) DESC
		LIMIT 200`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var sid, hour, isIP, nid, hod, visits, up, down int64
		var username, inTag, outTag, host, cat, day string
		if err := rows.Scan(&sid, &hour, &username, &inTag, &outTag, &host, &isIP, &cat, &nid, &day, &hod, &visits, &up, &down); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{
			"server_id":    sid,
			"hour":         hour,
			"username":     username,
			"inbound_tag":  inTag,
			"outbound_tag": outTag,
			"host":         host,
			"is_ip":        isIP != 0,
			"category":     cat,
			"node_id":      nid,
			"day":          day,
			"hod":          hod,
			"visits":       visits,
			"uplink":       up,
			"downlink":     down,
		})
	}
	return map[string]any{"items": items, "active": items}, rows.Err()
}

func (s *Service) handleAuditUsers(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT username, COUNT(DISTINCT host) AS host_count, COALESCE(SUM(visits), 0), COALESCE(SUM(uplink), 0), COALESCE(SUM(downlink), 0)
		FROM traffic_audit_hourly
		GROUP BY username
		ORDER BY (SUM(uplink) + SUM(downlink)) DESC
		LIMIT 200`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	users := make([]map[string]any, 0)
	for rows.Next() {
		var username string
		var hostCount, visits, up, down int64
		if err := rows.Scan(&username, &hostCount, &visits, &up, &down); err != nil {
			return nil, internalError(err)
		}
		users = append(users, map[string]any{
			"username":   username,
			"host_count": hostCount,
			"visits":     visits,
			"uplink":     up,
			"downlink":   down,
			"total":      up + down,
		})
	}
	return map[string]any{"users": users, "items": users}, rows.Err()
}

func (s *Service) handleAuditSites(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT host, category, is_ip, COUNT(DISTINCT username) AS user_count, COALESCE(SUM(visits), 0), COALESCE(SUM(uplink), 0), COALESCE(SUM(downlink), 0)
		FROM traffic_audit_hourly
		GROUP BY host, category, is_ip
		ORDER BY (SUM(uplink) + SUM(downlink)) DESC
		LIMIT 200`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	sites := make([]map[string]any, 0)
	for rows.Next() {
		var host, cat string
		var isIP, userCount, visits, up, down int64
		if err := rows.Scan(&host, &cat, &isIP, &userCount, &visits, &up, &down); err != nil {
			return nil, internalError(err)
		}
		sites = append(sites, map[string]any{
			"host":       host,
			"category":   cat,
			"is_ip":      isIP != 0,
			"user_count": userCount,
			"visits":     visits,
			"uplink":     up,
			"downlink":   down,
			"total":      up + down,
		})
	}
	return map[string]any{"sites": sites, "items": sites}, rows.Err()
}

func (s *Service) handleAuditOverview(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	enabled, err := s.getSystemSettingBool(ctx, "traffic_audit_enabled", false)
	if err != nil {
		return nil, internalError(err)
	}
	var visits, up, down, hosts, users int64
	if err := s.Store.DB.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(visits), 0), COALESCE(SUM(uplink), 0), COALESCE(SUM(downlink), 0),
		       COUNT(DISTINCT host), COUNT(DISTINCT username)
		FROM traffic_audit_hourly`).Scan(&visits, &up, &down, &hosts, &users); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"enabled":      enabled,
		"total_visits": visits,
		"uplink":       up,
		"downlink":     down,
		"total_bytes":  up + down,
		"unique_hosts": hosts,
		"unique_users": users,
	}, nil
}

func (s *Service) handleAuditConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	enabled, err := s.getSystemSettingBool(ctx, "traffic_audit_enabled", false)
	if err != nil {
		return nil, internalError(err)
	}
	cfg := map[string]any{}
	if _, err := s.getSystemSettingJSON(ctx, "traffic_audit_config", &cfg); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"enabled": enabled,
		"config":  cfg,
	}, nil
}

func (s *Service) handleServerPeriodTotalsByDate(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	date := strings.TrimSpace(extractQueryValue(req, "date"))

	query := `SELECT server_id, COALESCE(SUM(uplink), 0), COALESCE(SUM(downlink), 0) FROM traffic_daily_system_servers`
	args := make([]any, 0, 1)
	if date != "" {
		query += ` WHERE date = ?`
		args = append(args, date)
	}
	query += ` GROUP BY server_id ORDER BY server_id ASC`

	rows, err := s.Store.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	totals := make([]map[string]any, 0)
	for rows.Next() {
		var sid, up, down int64
		if err := rows.Scan(&sid, &up, &down); err != nil {
			return nil, internalError(err)
		}
		totals = append(totals, map[string]any{
			"server_id": sid,
			"uplink":    up,
			"downlink":  down,
			"total":     up + down,
		})
	}
	return map[string]any{"date": date, "servers": totals, "items": totals}, rows.Err()
}

func (s *Service) handleServerPeriodTotalsByRange(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	view := strings.TrimSpace(extractQueryValue(req, "view"))
	rng := strings.TrimSpace(extractQueryValue(req, "range"))

	switch view {
	case "nodes":
		rows, err := s.Store.DB.QueryContext(ctx, `
			SELECT server_id, tag, type, COALESCE(SUM(uplink), 0), COALESCE(SUM(downlink), 0)
			FROM traffic_daily_nodes GROUP BY server_id, tag, type ORDER BY (SUM(uplink) + SUM(downlink)) DESC LIMIT 500`)
		if err != nil {
			return nil, internalError(err)
		}
		defer rows.Close()
		items := make([]map[string]any, 0)
		for rows.Next() {
			var sid, up, down int64
			var tag, typ string
			if err := rows.Scan(&sid, &tag, &typ, &up, &down); err != nil {
				return nil, internalError(err)
			}
			items = append(items, map[string]any{"server_id": sid, "tag": tag, "type": typ, "uplink": up, "downlink": down, "total": up + down})
		}
		return map[string]any{"view": "nodes", "range": rng, "items": items}, rows.Err()
	case "users":
		rows, err := s.Store.DB.QueryContext(ctx, `
			SELECT username, COALESCE(SUM(uplink), 0), COALESCE(SUM(downlink), 0)
			FROM traffic_daily_users GROUP BY username ORDER BY (SUM(uplink) + SUM(downlink)) DESC LIMIT 500`)
		if err != nil {
			return nil, internalError(err)
		}
		defer rows.Close()
		items := make([]map[string]any, 0)
		for rows.Next() {
			var username string
			var up, down int64
			if err := rows.Scan(&username, &up, &down); err != nil {
				return nil, internalError(err)
			}
			items = append(items, map[string]any{"username": username, "uplink": up, "downlink": down, "total": up + down})
		}
		return map[string]any{"view": "users", "range": rng, "items": items}, rows.Err()
	default:
		rows, err := s.Store.DB.QueryContext(ctx, `
			SELECT server_id, COALESCE(SUM(uplink), 0), COALESCE(SUM(downlink), 0)
			FROM traffic_daily_system_servers GROUP BY server_id ORDER BY server_id ASC`)
		if err != nil {
			return nil, internalError(err)
		}
		defer rows.Close()
		items := make([]map[string]any, 0)
		for rows.Next() {
			var sid, up, down int64
			if err := rows.Scan(&sid, &up, &down); err != nil {
				return nil, internalError(err)
			}
			items = append(items, map[string]any{"server_id": sid, "uplink": up, "downlink": down, "total": up + down})
		}
		return map[string]any{"view": "servers", "range": rng, "servers": items, "items": items}, rows.Err()
	}
}

func (s *Service) handleGetSubscribeFilesTraffic(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	return s.querySubscribeFilesTraffic(req, nil)
}

func (s *Service) handlePutSubscribeFilesTraffic(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var body struct {
		IDs []int64 `json:"ids"`
	}
	if err := decodeBody(req, &body); err != nil {
		return nil, err
	}
	return s.querySubscribeFilesTraffic(req, body.IDs)
}

func (s *Service) querySubscribeFilesTraffic(req *rpc.Request, filterIDs []int64) (any, error) {
	ctx := reqContext(req)
	isAdmin := strings.EqualFold(req.Session.Role, "admin")

	var rows *sql.Rows
	var err error
	if isAdmin {
		rows, err = s.Store.DB.QueryContext(ctx, `SELECT id, name, COALESCE(traffic_limit, 0), stats_server_ids, created_by FROM subscribe_files ORDER BY id ASC`)
	} else {
		rows, err = s.Store.DB.QueryContext(ctx, `SELECT id, name, COALESCE(traffic_limit, 0), stats_server_ids, created_by FROM subscribe_files WHERE created_by = ? OR created_by = '' ORDER BY id ASC`, req.Session.Username)
	}
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	want := map[int64]bool{}
	for _, id := range filterIDs {
		want[id] = true
	}

	var userUp, userDown int64
	_ = s.Store.DB.QueryRowContext(ctx, `SELECT COALESCE(SUM(uplink), 0), COALESCE(SUM(downlink), 0) FROM traffic_daily_users WHERE username = ?`, req.Session.Username).Scan(&userUp, &userDown)

	items := make([]map[string]any, 0)
	byID := make(map[string]any)
	for rows.Next() {
		var id int64
		var name, statsServerIDs, createdBy string
		var trafficLimit float64
		if err := rows.Scan(&id, &name, &trafficLimit, &statsServerIDs, &createdBy); err != nil {
			return nil, internalError(err)
		}
		if len(want) > 0 && !want[id] {
			continue
		}
		entry := map[string]any{
			"id":               id,
			"name":             name,
			"traffic_limit":    trafficLimit,
			"stats_server_ids": statsServerIDs,
			"uplink":           userUp,
			"downlink":         userDown,
			"used":             userUp + userDown,
		}
		// Keep raw JSON compatibility if stats_server_ids is queried.
		_ = json.Valid([]byte(statsServerIDs))
		items = append(items, entry)
		byID[strconv.FormatInt(id, 10)] = entry
	}
	return map[string]any{"items": items, "traffic": byID}, rows.Err()
}
