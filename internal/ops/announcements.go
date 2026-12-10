package ops

import (
	"database/sql"
	"encoding/json"
	"strings"

	"mmwx-oss/internal/rpc"
)

const announcementConfigKey = "announcement_config"

func (s *Service) registerAnnouncementOps(reg *rpc.Registry) {
	// announcements-active (4 ops)
	reg.Register(rpc.ScopeAdmin, "a033c4c6c7e96a08", s.handleListAnnouncements)
	reg.Register(rpc.ScopeAdmin, "455465668b6c73ab", s.handleCreateAnnouncement)
	reg.Register(rpc.ScopeAdmin, "af19d06c526a785b", s.handleUpdateAnnouncement)
	reg.Register(rpc.ScopeAdmin, "f04e10c2288dda22", s.handleDeleteAnnouncement)

	// announcement-config (2 ops)
	reg.Register(rpc.ScopeAdmin, "748b417f0aee1429", s.handleGetAnnouncementConfig)
	reg.Register(rpc.ScopeAdmin, "48d8b7f76c0be426", s.handleSaveAnnouncementConfig)
}

func (s *Service) handleListAnnouncements(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT id, type, title, body, node_id, via_bot, via_miniapp,
		       created_at, expires_at, bot_delivered_at, package_ids, bot_is_update
		FROM announcements
		ORDER BY id DESC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, nodeID int64
		var annType, title, body, createdAt, packageIDs string
		var viaBot, viaMiniapp, botIsUpdate int
		var expiresAt, botDeliveredAt sql.NullString
		if err := rows.Scan(
			&id, &annType, &title, &body, &nodeID, &viaBot, &viaMiniapp,
			&createdAt, &expiresAt, &botDeliveredAt, &packageIDs, &botIsUpdate,
		); err != nil {
			return nil, internalError(err)
		}
		item := map[string]any{
			"id":            id,
			"type":          annType,
			"title":         title,
			"body":          body,
			"node_id":       nodeID,
			"via_bot":       viaBot != 0,
			"via_miniapp":   viaMiniapp != 0,
			"created_at":    createdAt,
			"package_ids":   packageIDs,
			"bot_is_update": botIsUpdate != 0,
		}
		if expiresAt.Valid {
			item["expires_at"] = expiresAt.String
		} else {
			item["expires_at"] = nil
		}
		if botDeliveredAt.Valid {
			item["bot_delivered_at"] = botDeliveredAt.String
		} else {
			item["bot_delivered_at"] = nil
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"announcements": items,
		"success":       true,
	}, nil
}

type announcementInput struct {
	ID          int64   `json:"id"`
	Type        *string `json:"type"`
	Title       *string `json:"title"`
	Body        *string `json:"body"`
	NodeID      *int64  `json:"node_id"`
	ViaBot      *bool   `json:"via_bot"`
	ViaMiniapp  *bool   `json:"via_miniapp"`
	ExpiresAt   *string `json:"expires_at"`
	PackageIDs  *string `json:"package_ids"`
	BotIsUpdate *bool   `json:"bot_is_update"`
}

func (s *Service) handleCreateAnnouncement(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in announcementInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	title := ""
	if in.Title != nil {
		title = strings.TrimSpace(*in.Title)
	}
	body := ""
	if in.Body != nil {
		body = strings.TrimSpace(*in.Body)
	}
	if title == "" && body == "" {
		return nil, badRequest("title or body is required")
	}

	annType := "general"
	if in.Type != nil && strings.TrimSpace(*in.Type) != "" {
		annType = strings.TrimSpace(*in.Type)
	}
	var nodeID int64
	if in.NodeID != nil {
		nodeID = *in.NodeID
	}
	viaBot := 1
	if in.ViaBot != nil && !*in.ViaBot {
		viaBot = 0
	}
	viaMiniapp := 1
	if in.ViaMiniapp != nil && !*in.ViaMiniapp {
		viaMiniapp = 0
	}
	var expiresAt sql.NullString
	if in.ExpiresAt != nil && strings.TrimSpace(*in.ExpiresAt) != "" {
		expiresAt = sql.NullString{String: strings.TrimSpace(*in.ExpiresAt), Valid: true}
	}
	packageIDs := ""
	if in.PackageIDs != nil {
		packageIDs = strings.TrimSpace(*in.PackageIDs)
	}
	botIsUpdate := 0
	if in.BotIsUpdate != nil && *in.BotIsUpdate {
		botIsUpdate = 1
	}

	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO announcements (
			type, title, body, node_id, via_bot, via_miniapp, expires_at, package_ids, bot_is_update
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		annType, title, body, nodeID, viaBot, viaMiniapp, expiresAt, packageIDs, botIsUpdate,
	)
	if err != nil {
		return nil, internalError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, internalError(err)
	}
	return rpc.Created(map[string]any{
		"id":      id,
		"success": true,
	}), nil
}

func (s *Service) handleUpdateAnnouncement(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in announcementInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		id = in.ID
	}
	if id <= 0 {
		return nil, badRequest("id is required")
	}

	ctx := reqContext(req)
	var exists int
	if err := s.Store.DB.QueryRowContext(ctx, `SELECT 1 FROM announcements WHERE id = ?`, id).Scan(&exists); err != nil {
		if err == sql.ErrNoRows {
			return nil, notFound("announcement not found")
		}
		return nil, internalError(err)
	}

	setClauses := make([]string, 0)
	args := make([]any, 0)

	if in.Type != nil {
		setClauses = append(setClauses, "type = ?")
		args = append(args, strings.TrimSpace(*in.Type))
	}
	if in.Title != nil {
		setClauses = append(setClauses, "title = ?")
		args = append(args, strings.TrimSpace(*in.Title))
	}
	if in.Body != nil {
		setClauses = append(setClauses, "body = ?")
		args = append(args, strings.TrimSpace(*in.Body))
	}
	if in.NodeID != nil {
		setClauses = append(setClauses, "node_id = ?")
		args = append(args, *in.NodeID)
	}
	if in.ViaBot != nil {
		v := 0
		if *in.ViaBot {
			v = 1
		}
		setClauses = append(setClauses, "via_bot = ?")
		args = append(args, v)
	}
	if in.ViaMiniapp != nil {
		v := 0
		if *in.ViaMiniapp {
			v = 1
		}
		setClauses = append(setClauses, "via_miniapp = ?")
		args = append(args, v)
	}
	if in.ExpiresAt != nil {
		if strings.TrimSpace(*in.ExpiresAt) == "" {
			setClauses = append(setClauses, "expires_at = NULL")
		} else {
			setClauses = append(setClauses, "expires_at = ?")
			args = append(args, strings.TrimSpace(*in.ExpiresAt))
		}
	}
	if in.PackageIDs != nil {
		setClauses = append(setClauses, "package_ids = ?")
		args = append(args, strings.TrimSpace(*in.PackageIDs))
	}
	if in.BotIsUpdate != nil {
		v := 0
		if *in.BotIsUpdate {
			v = 1
		}
		setClauses = append(setClauses, "bot_is_update = ?")
		args = append(args, v)
	}

	if len(setClauses) > 0 {
		args = append(args, id)
		q := `UPDATE announcements SET ` + strings.Join(setClauses, ", ") + ` WHERE id = ?`
		if _, err := s.Store.DB.ExecContext(ctx, q, args...); err != nil {
			return nil, internalError(err)
		}
	}

	return map[string]any{
		"id":      id,
		"success": true,
	}, nil
}

func (s *Service) handleDeleteAnnouncement(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		var in struct {
			ID int64 `json:"id"`
		}
		if err := decodeBody(req, &in); err != nil {
			return nil, err
		}
		id = in.ID
	}
	if id <= 0 {
		return nil, badRequest("id is required")
	}

	res, err := s.Store.DB.ExecContext(reqContext(req), `DELETE FROM announcements WHERE id = ?`, id)
	if err != nil {
		return nil, internalError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, internalError(err)
	}
	if n == 0 {
		return nil, notFound("announcement not found")
	}
	return map[string]any{
		"id":      id,
		"deleted": true,
		"success": true,
	}, nil
}

func (s *Service) handleGetAnnouncementConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var raw string
	err := s.Store.DB.QueryRowContext(reqContext(req),
		`SELECT value FROM system_settings WHERE key = ?`, announcementConfigKey).Scan(&raw)
	if err == sql.ErrNoRows {
		return map[string]any{
			"config":           map[string]any{},
			"types":            []string{},
			"probe_tester_ids": []int64{},
			"official_probe":   false,
			"success":          true,
		}, nil
	}
	if err != nil {
		return nil, internalError(err)
	}
	out := map[string]any{}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		out = map[string]any{}
	}
	out["success"] = true
	return out, nil
}

func (s *Service) handleSaveAnnouncementConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		Config         map[string]any `json:"config"`
		Types          []string       `json:"types"`
		ProbeTesterIDs []int64        `json:"probe_tester_ids"`
		OfficialProbe  bool           `json:"official_probe"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.Config == nil {
		in.Config = map[string]any{}
	}
	if in.Types == nil {
		in.Types = []string{}
	}
	if in.ProbeTesterIDs == nil {
		in.ProbeTesterIDs = []int64{}
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return nil, internalError(err)
	}

	if _, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO system_settings (key, value, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET
			value = excluded.value,
			updated_at = CURRENT_TIMESTAMP`,
		announcementConfigKey, string(raw),
	); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"success": true,
	}, nil
}
