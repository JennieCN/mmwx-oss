package ops

import (
	"database/sql"
	"encoding/json"
	"strings"

	"mmwx-oss/internal/rpc"
)

func (s *Service) registerPackageOps(reg *rpc.Registry) {
	reg.Register(rpc.ScopeAdmin, "25fbdb45e139b359", s.handleListPackages)
	reg.Register(rpc.ScopeAdmin, "0c1c68f1468c5a15", s.handleGetPackageDetail)
	reg.Register(rpc.ScopeAdmin, "43fefbe6737f2b43", s.handleCreatePackage)
	reg.Register(rpc.ScopeAdmin, "9b9530c8dc1ccf0f", s.handleSavePackage)
	reg.Register(rpc.ScopeAdmin, "e0b1a5c511b33dd2", s.handleDeletePackage)
	reg.Register(rpc.ScopeAdmin, "fbde858f09a017a9", s.handleReorderPackages)
}

func (s *Service) handleListPackages(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT id, name, COALESCE(description, ''), traffic_limit_bytes, cycle_days,
		       is_reset, reset_day, COALESCE(nodes, '[]'), COALESCE(short_code, ''),
		       COALESCE(node_multipliers, '{}'), COALESCE(node_name_overrides, '{}'),
		       node_name_override_enabled, speed_limit_mbps, device_limit,
		       traffic_mode, sort_order, ip_limit, ip_over_limit_action,
		       is_permanent, reset_day_mode, created_at, updated_at
		FROM packages
		ORDER BY sort_order ASC, id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	pkgs := make([]map[string]any, 0)
	for rows.Next() {
		item, err := scanPackageRow(rows)
		if err != nil {
			return nil, internalError(err)
		}
		pkgs = append(pkgs, item)
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"packages": pkgs}, nil
}

func (s *Service) handleGetPackageDetail(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	pkgID := extractParamInt64(req, 0, "id")
	if pkgID <= 0 {
		var body struct {
			ID        int64 `json:"id"`
			PackageID int64 `json:"package_id"`
		}
		if err := decodeBody(req, &body); err != nil {
			return nil, err
		}
		if body.ID > 0 {
			pkgID = body.ID
		} else {
			pkgID = body.PackageID
		}
	}
	if pkgID <= 0 {
		return nil, badRequest("package id is required")
	}

	ctx := reqContext(req)
	row := s.Store.DB.QueryRowContext(ctx, `
		SELECT id, name, COALESCE(description, ''), traffic_limit_bytes, cycle_days,
		       is_reset, reset_day, COALESCE(nodes, '[]'), COALESCE(short_code, ''),
		       COALESCE(node_multipliers, '{}'), COALESCE(node_name_overrides, '{}'),
		       node_name_override_enabled, speed_limit_mbps, device_limit,
		       traffic_mode, sort_order, ip_limit, ip_over_limit_action,
		       is_permanent, reset_day_mode, created_at, updated_at
		FROM packages WHERE id = ?`, pkgID)

	pkg, err := scanPackageRow(row)
	if err == sql.ErrNoRows {
		return nil, notFound("package not found")
	}
	if err != nil {
		return nil, internalError(err)
	}

	nodeIDs, _ := pkg["nodes"].([]int64)
	nodes := make([]map[string]any, 0)
	if len(nodeIDs) > 0 {
		for _, nid := range nodeIDs {
			var id int64
			var nodeName, protocol, tag string
			var enabled int
			if err := s.Store.DB.QueryRowContext(ctx,
				`SELECT id, node_name, protocol, tag, enabled FROM nodes WHERE id = ?`, nid).
				Scan(&id, &nodeName, &protocol, &tag, &enabled); err == nil {
				nodes = append(nodes, map[string]any{
					"id":        id,
					"node_name": nodeName,
					"protocol":  protocol,
					"tag":       tag,
					"enabled":   enabled != 0,
				})
			}
		}
	}

	return map[string]any{
		"package": pkg,
		"nodes":   nodes,
	}, nil
}

type packageInput struct {
	ID                      int64           `json:"id"`
	Name                    string          `json:"name"`
	Description             string          `json:"description"`
	TrafficLimitBytes       int64           `json:"traffic_limit_bytes"`
	CycleDays               *int            `json:"cycle_days"`
	IsReset                 *bool           `json:"is_reset"`
	ResetDay                *int            `json:"reset_day"`
	Nodes                   json.RawMessage `json:"nodes"`
	ShortCode               string          `json:"short_code"`
	NodeMultipliers         json.RawMessage `json:"node_multipliers"`
	NodeNameOverrides       json.RawMessage `json:"node_name_overrides"`
	NodeNameOverrideEnabled *bool           `json:"node_name_override_enabled"`
	SpeedLimitMbps          float64         `json:"speed_limit_mbps"`
	DeviceLimit             int             `json:"device_limit"`
	TrafficMode             string          `json:"traffic_mode"`
	SortOrder               int             `json:"sort_order"`
	IPLimit                 int             `json:"ip_limit"`
	IPOverLimitAction       string          `json:"ip_over_limit_action"`
	IsPermanent             *bool           `json:"is_permanent"`
	ResetDayMode            string          `json:"reset_day_mode"`
}

func (s *Service) handleCreatePackage(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in packageInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	id, err := s.insertPackage(req, in)
	if err != nil {
		return nil, err
	}
	return rpc.Created(map[string]any{"id": id, "success": true}), nil
}

func (s *Service) handleSavePackage(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in packageInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ID <= 0 {
		in.ID = extractParamInt64(req, 0, "id")
	}
	if in.ID > 0 {
		if err := s.updatePackage(req, in); err != nil {
			return nil, err
		}
		return map[string]any{"id": in.ID, "success": true}, nil
	}
	id, err := s.insertPackage(req, in)
	if err != nil {
		return nil, err
	}
	return rpc.Created(map[string]any{"id": id, "success": true}), nil
}

func (s *Service) insertPackage(req *rpc.Request, in packageInput) (int64, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return 0, badRequest("package name is required")
	}
	cycleDays := 30
	if in.CycleDays != nil && *in.CycleDays > 0 {
		cycleDays = *in.CycleDays
	}
	resetDay := 1
	if in.ResetDay != nil && *in.ResetDay > 0 {
		resetDay = *in.ResetDay
	}
	nodesJSON := normalizeJSONArray(in.Nodes)
	multipliersJSON := normalizeJSONObject(in.NodeMultipliers)
	overridesJSON := normalizeJSONObject(in.NodeNameOverrides)
	trafficMode := strings.TrimSpace(in.TrafficMode)
	if trafficMode == "" {
		trafficMode = "oneway"
	}
	ipAction := strings.TrimSpace(in.IPOverLimitAction)
	if ipAction == "" {
		ipAction = "reject"
	}
	resetDayMode := strings.TrimSpace(in.ResetDayMode)
	if resetDayMode == "" {
		resetDayMode = "binding"
	}

	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO packages (
			name, description, traffic_limit_bytes, cycle_days, is_reset, reset_day,
			nodes, short_code, node_multipliers, node_name_overrides, node_name_override_enabled,
			speed_limit_mbps, device_limit, traffic_mode, sort_order, ip_limit, ip_over_limit_action,
			is_permanent, reset_day_mode
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		name, nullIfEmpty(in.Description), in.TrafficLimitBytes, cycleDays, boolToInt(in.IsReset), resetDay,
		nodesJSON, strings.TrimSpace(in.ShortCode), multipliersJSON, overridesJSON, boolToInt(in.NodeNameOverrideEnabled),
		in.SpeedLimitMbps, in.DeviceLimit, trafficMode, in.SortOrder, in.IPLimit, ipAction,
		boolToInt(in.IsPermanent), resetDayMode,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return 0, rpc.NewStatusError(409, map[string]any{"error": "package name already exists"})
		}
		return 0, internalError(err)
	}
	id, _ := res.LastInsertId()
	return id, nil
}

func (s *Service) updatePackage(req *rpc.Request, in packageInput) error {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return badRequest("package name is required")
	}
	cycleDays := 30
	if in.CycleDays != nil && *in.CycleDays > 0 {
		cycleDays = *in.CycleDays
	}
	resetDay := 1
	if in.ResetDay != nil && *in.ResetDay > 0 {
		resetDay = *in.ResetDay
	}
	trafficMode := strings.TrimSpace(in.TrafficMode)
	if trafficMode == "" {
		trafficMode = "oneway"
	}
	ipAction := strings.TrimSpace(in.IPOverLimitAction)
	if ipAction == "" {
		ipAction = "reject"
	}
	resetDayMode := strings.TrimSpace(in.ResetDayMode)
	if resetDayMode == "" {
		resetDayMode = "binding"
	}

	res, err := s.Store.DB.ExecContext(reqContext(req), `
		UPDATE packages
		SET name = ?, description = ?, traffic_limit_bytes = ?, cycle_days = ?,
		    is_reset = ?, reset_day = ?, nodes = ?, short_code = ?,
		    node_multipliers = ?, node_name_overrides = ?, node_name_override_enabled = ?,
		    speed_limit_mbps = ?, device_limit = ?, traffic_mode = ?, sort_order = ?,
		    ip_limit = ?, ip_over_limit_action = ?, is_permanent = ?, reset_day_mode = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		name, nullIfEmpty(in.Description), in.TrafficLimitBytes, cycleDays,
		boolToInt(in.IsReset), resetDay, normalizeJSONArray(in.Nodes), strings.TrimSpace(in.ShortCode),
		normalizeJSONObject(in.NodeMultipliers), normalizeJSONObject(in.NodeNameOverrides), boolToInt(in.NodeNameOverrideEnabled),
		in.SpeedLimitMbps, in.DeviceLimit, trafficMode, in.SortOrder,
		in.IPLimit, ipAction, boolToInt(in.IsPermanent), resetDayMode,
		in.ID,
	)
	if err != nil {
		return internalError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return notFound("package not found")
	}
	return nil
}

func (s *Service) handleDeletePackage(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	pkgID := extractParamInt64(req, 0, "id")
	if pkgID <= 0 {
		var body struct {
			ID int64 `json:"id"`
		}
		if err := decodeBody(req, &body); err != nil {
			return nil, err
		}
		pkgID = body.ID
	}
	if pkgID <= 0 {
		return nil, badRequest("package id is required")
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `DELETE FROM packages WHERE id = ?`, pkgID)
	if err != nil {
		return nil, internalError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, notFound("package not found")
	}
	return map[string]any{"id": pkgID, "deleted": true}, nil
}

func (s *Service) handleReorderPackages(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		IDs []int64 `json:"ids"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, internalError(err)
	}
	defer func() { _ = tx.Rollback() }()

	for i, id := range in.IDs {
		if _, err := tx.ExecContext(ctx,
			`UPDATE packages SET sort_order = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			i, id); err != nil {
			return nil, internalError(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true}, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanPackageRow(row scanner) (map[string]any, error) {
	var id, trafficLimit int64
	var name, description, nodesStr, shortCode, multipliersStr, overridesStr string
	var trafficMode, ipAction, resetDayMode, createdAt, updatedAt string
	var cycleDays, isReset, resetDay, overrideEnabled, deviceLimit, sortOrder, ipLimit, isPermanent int
	var speedLimit float64

	if err := row.Scan(
		&id, &name, &description, &trafficLimit, &cycleDays,
		&isReset, &resetDay, &nodesStr, &shortCode,
		&multipliersStr, &overridesStr,
		&overrideEnabled, &speedLimit, &deviceLimit,
		&trafficMode, &sortOrder, &ipLimit, &ipAction,
		&isPermanent, &resetDayMode, &createdAt, &updatedAt,
	); err != nil {
		return nil, err
	}
	var nodeIDs []int64
	_ = json.Unmarshal([]byte(nodesStr), &nodeIDs)
	if nodeIDs == nil {
		nodeIDs = []int64{}
	}
	return map[string]any{
		"id":                         id,
		"name":                       name,
		"description":                description,
		"traffic_limit_bytes":        trafficLimit,
		"cycle_days":                 cycleDays,
		"is_reset":                   isReset != 0,
		"reset_day":                  resetDay,
		"nodes":                      nodeIDs,
		"short_code":                 shortCode,
		"node_multipliers":           json.RawMessage(multipliersStr),
		"node_name_overrides":        json.RawMessage(overridesStr),
		"node_name_override_enabled": overrideEnabled != 0,
		"speed_limit_mbps":           speedLimit,
		"device_limit":               deviceLimit,
		"traffic_mode":               trafficMode,
		"sort_order":                 sortOrder,
		"ip_limit":                   ipLimit,
		"ip_over_limit_action":       ipAction,
		"is_permanent":               isPermanent != 0,
		"reset_day_mode":             resetDayMode,
		"created_at":                 createdAt,
		"updated_at":                 updatedAt,
	}, nil
}

func boolToInt(b *bool) int {
	if b != nil && *b {
		return 1
	}
	return 0
}

func normalizeJSONArray(raw json.RawMessage) string {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return "[]"
	}
	return s
}

func normalizeJSONObject(raw json.RawMessage) string {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return "{}"
	}
	return s
}
