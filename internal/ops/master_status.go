package ops

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"mmwx-oss/internal/rpc"
)

// RegisterMasterStatus registers all master status, URL, setup, HTTPS,
// encryption, DDNS, and GeoIP RPC ops into reg.
func RegisterMasterStatus(svc *Service, reg *rpc.Registry) {
	if svc == nil {
		return
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}

	// master-domain-leftover (3 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "8d2555c4a19495ee", svc.handleGetMasterDomainLeftover)
	reg.Register(rpc.ScopeAdmin, "16446f2850b7dc51", svc.handleRemoveMasterDomainLeftover)
	reg.Register(rpc.ScopeAdmin, "9b471b65b1e37715", svc.handleUpsertMasterDomainLeftover)

	// master-cert-status (3 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "743263cc80e4744a", svc.handleGetMasterCertStatus)
	reg.Register(rpc.ScopeAdmin, "2b4a14fd81b303f1", svc.handleCheckMasterCertStatus)
	reg.Register(rpc.ScopeAdmin, "93a2aa4ba4a332c1", svc.handleSyncMasterCertStatus)

	// master-url (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "134e1d71011eb2d2", svc.handleGetMasterURL)
	reg.Register(rpc.ScopeAdmin, "0286224930af2b52", svc.handleSaveMasterURL)

	// external-https (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "5ff027958dad90c5", svc.handleGetSystemSettingJSON("external_https", map[string]any{"external_https": false}))
	reg.Register(rpc.ScopeAdmin, "30cbcdf39e2e7870", svc.handleSaveSystemSettingJSON("external_https"))

	// require-encryption (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "8fecb49039d10a00", svc.handleGetSystemSettingJSON("require_encryption", map[string]any{"require_encryption": false}))
	reg.Register(rpc.ScopeAdmin, "0675681e1d9164a8", svc.handleSaveSystemSettingJSON("require_encryption"))

	// silent-mode (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "890d2b627575e902", svc.handleGetSystemSettingJSON("silent_mode", map[string]any{"silent_mode": false}))
	reg.Register(rpc.ScopeAdmin, "c0f2a1094de704cb", svc.handleSaveSystemSettingJSON("silent_mode"))

	// setup-status (2 ops, ScopeUser public per SPEC-2)
	reg.RegisterPublic(rpc.ScopeUser, "6aef8420eb880008", svc.handleGetSetupStatus)
	reg.RegisterPublic(rpc.ScopeUser, "af571db73f44f298", svc.handleSaveSetupStatus)

	// update-cdn-enabled (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "214ba9687f121b29", svc.handleGetSystemSettingJSON("update_cdn_enabled", map[string]any{"enabled": false}))
	reg.Register(rpc.ScopeAdmin, "8396e301da00840f", svc.handleSaveSystemSettingJSON("update_cdn_enabled"))

	// short-link-enabled (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "ed3d3efadc94014c", svc.handleGetSystemSettingJSON("short_link_enabled", map[string]any{"enable_short_link": false}))
	reg.Register(rpc.ScopeAdmin, "bdf9573c8d84db16", svc.handleSaveSystemSettingJSON("short_link_enabled"))

	// ddns-status (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "56902d2eb08b45d4", svc.handleGetDDNSStatus)
	reg.Register(rpc.ScopeAdmin, "8e98d2d40fca3105", svc.handleSyncDDNSStatus)

	// geoip-status (2 ops, ScopeAdmin)
	reg.Register(rpc.ScopeAdmin, "1d13e2fef713ef21", svc.handleGetSystemSettingJSON("geoip_status", map[string]any{"ready": true, "family": "ipv4"}))
	reg.Register(rpc.ScopeAdmin, "4d101eff17bf5c59", svc.handleSaveGeoIPStatus)
}

func (s *Service) loadLeftoverDomains(req *rpc.Request) (map[string]string, error) {
	raw, ok, err := s.getSystemSettingRaw(req, "master_domain_leftover")
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	if ok && strings.TrimSpace(raw) != "" {
		_ = json.Unmarshal([]byte(raw), &m)
	}
	return m, nil
}

func (s *Service) saveLeftoverDomains(req *rpc.Request, m map[string]string) error {
	raw, err := json.Marshal(m)
	if err != nil {
		return internalError(err)
	}
	return s.saveSystemSettingRaw(req, "master_domain_leftover", string(raw))
}

func (s *Service) handleGetMasterDomainLeftover(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	m, err := s.loadLeftoverDomains(req)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(m))
	for d, st := range m {
		items = append(items, map[string]any{
			"domain": d,
			"status": st,
		})
	}
	return map[string]any{
		"leftovers": items,
		"domains":   m,
		"message":   "",
		"success":   true,
	}, nil
}

func (s *Service) handleRemoveMasterDomainLeftover(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		Domain string `json:"domain"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	domain := strings.TrimSpace(in.Domain)
	if domain == "" {
		return nil, badRequest("domain is required")
	}
	m, err := s.loadLeftoverDomains(req)
	if err != nil {
		return nil, err
	}
	delete(m, domain)
	if err := s.saveLeftoverDomains(req, m); err != nil {
		return nil, err
	}
	return map[string]any{
		"domain":  domain,
		"removed": true,
		"success": true,
	}, nil
}

func (s *Service) handleUpsertMasterDomainLeftover(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		Domain string `json:"domain"`
		Status string `json:"status"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	domain := strings.TrimSpace(in.Domain)
	if domain == "" {
		return nil, badRequest("domain is required")
	}
	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = "configured"
	}
	m, err := s.loadLeftoverDomains(req)
	if err != nil {
		return nil, err
	}
	m[domain] = status
	if err := s.saveLeftoverDomains(req, m); err != nil {
		return nil, err
	}
	return map[string]any{
		"domain":  domain,
		"status":  status,
		"success": true,
	}, nil
}

func (s *Service) handleGetMasterCertStatus(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT id, domain, provider, status, expiry_date
		FROM certificates
		ORDER BY id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	certs := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var domain, provider, status string
		var expiryDate sql.NullString
		if err := rows.Scan(&id, &domain, &provider, &status, &expiryDate); err != nil {
			return nil, internalError(err)
		}
		item := map[string]any{
			"id":       id,
			"domain":   domain,
			"provider": provider,
			"status":   status,
		}
		if expiryDate.Valid {
			item["expiry_date"] = expiryDate.String
		} else {
			item["expiry_date"] = nil
		}
		certs = append(certs, item)
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}

	providers := make([]map[string]any, 0)
	if pRows, pErr := s.Store.DB.QueryContext(reqContext(req), `
		SELECT id, name, provider_type, created_at, updated_at
		FROM dns_providers
		ORDER BY id ASC`); pErr == nil {
		defer pRows.Close()
		for pRows.Next() {
			var pid int64
			var pname, ptype, createdAt, updatedAt string
			if scanErr := pRows.Scan(&pid, &pname, &ptype, &createdAt, &updatedAt); scanErr == nil {
				providers = append(providers, map[string]any{
					"id":            pid,
					"name":          pname,
					"provider_type": ptype,
					"created_at":    createdAt,
					"updated_at":    updatedAt,
				})
			}
		}
	}

	out, err := s.getSystemSettingMap(req, "master_cert_status", map[string]any{
		"status": "ok",
	})
	if err != nil {
		return nil, err
	}
	out["certificates"] = certs
	out["providers"] = providers
	return out, nil
}

func (s *Service) handleCheckMasterCertStatus(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	payload, _ := json.Marshal(map[string]any{
		"status":          "checked",
		"last_checked_at": time.Now().UTC().Format(time.RFC3339),
	})
	if err := s.saveSystemSettingRaw(req, "master_cert_status", string(payload)); err != nil {
		return nil, err
	}
	return map[string]any{
		"checked": true,
		"success": true,
	}, nil
}

func (s *Service) handleSyncMasterCertStatus(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	payload, _ := json.Marshal(map[string]any{
		"status":         "synced",
		"last_synced_at": time.Now().UTC().Format(time.RFC3339),
	})
	if err := s.saveSystemSettingRaw(req, "master_cert_status", string(payload)); err != nil {
		return nil, err
	}
	return map[string]any{
		"synced":  true,
		"success": true,
	}, nil
}

func (s *Service) handleGetMasterURL(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	out, err := s.getSystemSettingMap(req, "master_url_config", nil)
	if err != nil {
		return nil, err
	}
	if raw, ok, err := s.getSystemSettingRaw(req, "master_url"); err != nil {
		return nil, err
	} else if ok {
		out["master_url"] = raw
	}
	if raw, ok, err := s.getSystemSettingRaw(req, "subscription_url"); err != nil {
		return nil, err
	} else if ok {
		out["subscription_url"] = raw
	}
	return out, nil
}

func (s *Service) handleSaveMasterURL(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	payload := map[string]any{}
	if err := decodeBody(req, &payload); err != nil {
		return nil, err
	}
	if v, ok := payload["master_url"].(string); ok {
		if err := s.saveSystemSettingRaw(req, "master_url", strings.TrimSpace(v)); err != nil {
			return nil, err
		}
	}
	if v, ok := payload["subscription_url"].(string); ok {
		if err := s.saveSystemSettingRaw(req, "subscription_url", strings.TrimSpace(v)); err != nil {
			return nil, err
		}
	}
	existing, err := s.getSystemSettingMap(req, "master_url_config", nil)
	if err != nil {
		return nil, err
	}
	delete(existing, "success")
	for k, v := range payload {
		existing[k] = v
	}
	raw, err := json.Marshal(existing)
	if err != nil {
		return nil, internalError(err)
	}
	if err := s.saveSystemSettingRaw(req, "master_url_config", string(raw)); err != nil {
		return nil, err
	}
	return map[string]any{"success": true}, nil
}

func (s *Service) handleGetSetupStatus(req *rpc.Request) (any, error) {
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	var adminCount int
	if err := s.Store.DB.QueryRowContext(reqContext(req),
		`SELECT COUNT(*) FROM users WHERE role = 'admin'`).Scan(&adminCount); err != nil {
		return nil, internalError(err)
	}
	out, err := s.getSystemSettingMap(req, "setup_status", map[string]any{
		"initialized": adminCount > 0,
	})
	if err != nil {
		return nil, err
	}
	out["has_admin"] = adminCount > 0
	return out, nil
}

func (s *Service) handleSaveSetupStatus(req *rpc.Request) (any, error) {
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	existing, err := s.getSystemSettingMap(req, "setup_status", nil)
	if err != nil {
		return nil, err
	}
	if initialized, _ := existing["initialized"].(bool); initialized {
		if err := requireAdmin(req); err != nil {
			return nil, err
		}
	}
	payload := map[string]any{}
	if err := decodeBody(req, &payload); err != nil {
		return nil, err
	}
	payload["initialized"] = true
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, internalError(err)
	}
	if err := s.saveSystemSettingRaw(req, "setup_status", string(raw)); err != nil {
		return nil, err
	}
	return map[string]any{
		"initialized": true,
		"success":     true,
	}, nil
}

func (s *Service) handleGetDDNSStatus(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	key := "ddns_status"
	if serverID > 0 {
		key = "ddns_status:" + anyToString(serverID)
	}
	out, err := s.getSystemSettingMap(req, key, map[string]any{
		"server_id": serverID,
		"status":    "idle",
	})
	if err != nil {
		return nil, err
	}
	out["server_id"] = serverID
	return out, nil
}

func (s *Service) handleSyncDDNSStatus(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	key := "ddns_status"
	if serverID > 0 {
		key = "ddns_status:" + anyToString(serverID)
	}
	raw, _ := json.Marshal(map[string]any{
		"server_id":      serverID,
		"status":         "syncing",
		"last_synced_at": time.Now().UTC().Format(time.RFC3339),
	})
	if err := s.saveSystemSettingRaw(req, key, string(raw)); err != nil {
		return nil, err
	}
	return map[string]any{
		"server_id": serverID,
		"syncing":   true,
		"success":   true,
	}, nil
}

func (s *Service) handleSaveGeoIPStatus(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		Family string `json:"family"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	family := strings.TrimSpace(in.Family)
	if family == "" {
		family = "ipv4"
	}
	raw, _ := json.Marshal(map[string]any{
		"family":          family,
		"ready":           true,
		"last_checked_at": time.Now().UTC().Format(time.RFC3339),
	})
	if err := s.saveSystemSettingRaw(req, "geoip_status", string(raw)); err != nil {
		return nil, err
	}
	return map[string]any{
		"family":  family,
		"ready":   true,
		"success": true,
	}, nil
}
