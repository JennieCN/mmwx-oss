package ops

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
)

// getSystemSetting reads a raw string value from system_settings.
// Returns (value, true, nil) if found, ("", false, nil) if not found.
func (s *Service) getSystemSetting(ctx context.Context, key string) (string, bool, error) {
	if s == nil || s.Store == nil || s.Store.DB == nil {
		return "", false, nil
	}
	var val string
	err := s.Store.DB.QueryRowContext(ctx, `SELECT value FROM system_settings WHERE key = ?`, key).Scan(&val)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return val, true, nil
}

// setSystemSetting upserts a string value into system_settings.
func (s *Service) setSystemSetting(ctx context.Context, key, value string) error {
	if s == nil || s.Store == nil || s.Store.DB == nil {
		return nil
	}
	_, err := s.Store.DB.ExecContext(ctx, `
		INSERT INTO system_settings (key, value, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP`,
		key, value)
	return err
}

// getSystemSettingBool reads a boolean-like setting ("1", "true") with a default fallback.
func (s *Service) getSystemSettingBool(ctx context.Context, key string, def bool) (bool, error) {
	raw, ok, err := s.getSystemSetting(ctx, key)
	if err != nil || !ok {
		return def, err
	}
	v := strings.ToLower(strings.TrimSpace(raw))
	return v == "1" || v == "true" || v == "yes", nil
}

// setSystemSettingBool writes "1" or "0" (or "true"/"false") into system_settings.
func (s *Service) setSystemSettingBool(ctx context.Context, key string, val bool) error {
	if val {
		return s.setSystemSetting(ctx, key, "1")
	}
	return s.setSystemSetting(ctx, key, "0")
}

// getSystemSettingJSON reads and unmarshals a JSON setting into dst.
// Returns (true, nil) if found and unmarshaled, (false, nil) if not found.
func (s *Service) getSystemSettingJSON(ctx context.Context, key string, dst any) (bool, error) {
	raw, ok, err := s.getSystemSetting(ctx, key)
	if err != nil || !ok || strings.TrimSpace(raw) == "" {
		return false, err
	}
	if err := json.Unmarshal([]byte(raw), dst); err != nil {
		return false, err
	}
	return true, nil
}

// setSystemSettingJSON marshals val to JSON and upserts into system_settings.
func (s *Service) setSystemSettingJSON(ctx context.Context, key string, val any) error {
	b, err := json.Marshal(val)
	if err != nil {
		return err
	}
	return s.setSystemSetting(ctx, key, string(b))
}
