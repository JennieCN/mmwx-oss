package ops

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"mmwx-oss/internal/rpc"
)

// RegisterPanelSettings registers all panel branding, appearance, and UI
// preference RPC ops (ScopeAdmin) into reg.
func RegisterPanelSettings(svc *Service, reg *rpc.Registry) {
	if svc == nil {
		return
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}

	// admin-branding (2 ops)
	reg.Register(rpc.ScopeAdmin, "47fd41b2c6932bde", svc.handleGetAdminBranding)
	reg.Register(rpc.ScopeAdmin, "edf13ec4fc980305", svc.handleSaveAdminBranding)

	// panel-wallpaper (2 ops)
	reg.Register(rpc.ScopeAdmin, "2a210940fdc5951c", svc.handleGetSystemSettingJSON("panel_wallpaper", nil))
	reg.Register(rpc.ScopeAdmin, "9a6d0713158026bf", svc.handleSaveSystemSettingJSON("panel_wallpaper"))

	// login-wallpaper-settings (2 ops)
	reg.Register(rpc.ScopeAdmin, "d2da52ff6986f558", svc.handleGetSystemSettingJSON("login_wallpaper_settings", nil))
	reg.Register(rpc.ScopeAdmin, "1673813232fa595a", svc.handleSaveSystemSettingJSON("login_wallpaper_settings"))

	// login-card-opacity-settings (2 ops)
	reg.Register(rpc.ScopeAdmin, "31ea573129102a91", svc.handleGetSystemSettingJSON("login_card_opacity_settings", nil))
	reg.Register(rpc.ScopeAdmin, "9fb1299e4e2f6e9f", svc.handleSaveSystemSettingJSON("login_card_opacity_settings"))

	// meow-font-settings (2 ops)
	reg.Register(rpc.ScopeAdmin, "393ea85eb806011e", svc.handleGetSystemSettingJSON("meow_font_settings", map[string]any{"meow_font": false}))
	reg.Register(rpc.ScopeAdmin, "1525275f028f8815", svc.handleSaveSystemSettingJSON("meow_font_settings"))

	// default-theme-settings (2 ops)
	reg.Register(rpc.ScopeAdmin, "2a0e2ceb4808aa92", svc.handleGetDefaultThemeSettings)
	reg.Register(rpc.ScopeAdmin, "bad7a725df80ea8b", svc.handleSaveDefaultThemeSettings)

	// license-badge-display (2 ops; display flags only, never license verification)
	reg.Register(rpc.ScopeAdmin, "b4c8a3163da1f675", svc.handleGetSystemSettingJSON("license_badge_display", map[string]any{
		"about":        true,
		"login":        true,
		"probe_footer": false,
		"probe_header": false,
		"probe_login":  true,
	}))
	reg.Register(rpc.ScopeAdmin, "3f5874dc8f5d8b7f", svc.handleSaveSystemSettingJSON("license_badge_display"))
}

func (s *Service) requireDB() error {
	if s == nil || s.Store == nil || s.Store.DB == nil {
		return internalError(fmt.Errorf("database store is not initialized"))
	}
	return nil
}

func (s *Service) getSystemSettingRaw(req *rpc.Request, key string) (string, bool, error) {
	if err := s.requireDB(); err != nil {
		return "", false, err
	}
	var raw string
	err := s.Store.DB.QueryRowContext(reqContext(req),
		`SELECT value FROM system_settings WHERE key = ?`, key).Scan(&raw)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, internalError(err)
	}
	return raw, true, nil
}

func (s *Service) saveSystemSettingRaw(req *rpc.Request, key, value string) error {
	if err := s.requireDB(); err != nil {
		return err
	}
	_, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO system_settings (key, value, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET
			value = excluded.value,
			updated_at = CURRENT_TIMESTAMP`,
		key, value,
	)
	if err != nil {
		return internalError(err)
	}
	return nil
}

func (s *Service) getSystemSettingMap(req *rpc.Request, key string, defaults map[string]any) (map[string]any, error) {
	out := make(map[string]any, len(defaults)+1)
	for k, v := range defaults {
		out[k] = v
	}
	raw, ok, err := s.getSystemSettingRaw(req, key)
	if err != nil {
		return nil, err
	}
	if ok && strings.TrimSpace(raw) != "" {
		var parsed map[string]any
		if err := json.Unmarshal([]byte(raw), &parsed); err == nil {
			for k, v := range parsed {
				out[k] = v
			}
		} else {
			out["value"] = raw
		}
	}
	out["success"] = true
	return out, nil
}

func (s *Service) saveSystemSettingMap(req *rpc.Request, key string) error {
	payload := map[string]any{}
	if err := decodeBody(req, &payload); err != nil {
		return err
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return internalError(err)
	}
	return s.saveSystemSettingRaw(req, key, string(raw))
}

func (s *Service) handleGetSystemSettingJSON(key string, defaults map[string]any) rpc.Handler {
	return func(req *rpc.Request) (any, error) {
		if err := requireAdmin(req); err != nil {
			return nil, err
		}
		return s.getSystemSettingMap(req, key, defaults)
	}
}

func (s *Service) handleSaveSystemSettingJSON(key string) rpc.Handler {
	return func(req *rpc.Request) (any, error) {
		if err := requireAdmin(req); err != nil {
			return nil, err
		}
		if err := s.saveSystemSettingMap(req, key); err != nil {
			return nil, err
		}
		return map[string]any{"success": true}, nil
	}
}

func (s *Service) handleGetAdminBranding(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	return s.getSystemSettingMap(req, "admin_branding", map[string]any{
		"site_title":       "",
		"site_description": "",
		"brand_title":      "",
		"logo_url":         "",
		"icon_url":         "",
	})
}

func (s *Service) handleSaveAdminBranding(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		SiteTitle       string `json:"site_title"`
		SiteDescription string `json:"site_description"`
		BrandTitle      string `json:"brand_title"`
		LogoURL         string `json:"logo_url"`
		IconURL         string `json:"icon_url"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return nil, internalError(err)
	}
	if err := s.saveSystemSettingRaw(req, "admin_branding", string(raw)); err != nil {
		return nil, err
	}
	return map[string]any{"success": true}, nil
}

func (s *Service) handleGetDefaultThemeSettings(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	raw, ok, err := s.getSystemSettingRaw(req, "default_theme")
	if err != nil {
		return nil, err
	}
	if !ok || strings.TrimSpace(raw) == "" {
		return map[string]any{
			"default_theme": "default",
			"theme":         "default",
			"success":       true,
		}, nil
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(raw), &parsed); err == nil {
		parsed["success"] = true
		return parsed, nil
	}
	return map[string]any{
		"default_theme": raw,
		"theme":         raw,
		"success":       true,
	}, nil
}

func (s *Service) handleSaveDefaultThemeSettings(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	payload := map[string]any{}
	if err := decodeBody(req, &payload); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, internalError(err)
	}
	if err := s.saveSystemSettingRaw(req, "default_theme", string(raw)); err != nil {
		return nil, err
	}
	return map[string]any{"success": true}, nil
}
