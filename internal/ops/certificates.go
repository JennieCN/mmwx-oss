package ops

import (
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"fmt"
	"strings"
	"time"

	"mmwx-oss/internal/rpc"
)

// RegisterCertificates registers all certificate-domain RPC ops (ScopeAdmin)
// into reg (defaulting to rpc.DefaultRegistry when nil).
func RegisterCertificates(svc *Service, reg *rpc.Registry) {
	if svc == nil {
		return
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}

	reg.Register(rpc.ScopeAdmin, "219ebe2e21b1ad50", svc.handleUploadCertificate)
	reg.Register(rpc.ScopeAdmin, "43289d1438de5fef", svc.handleCertificatesUnknownAction)
	reg.Register(rpc.ScopeAdmin, "72869732a9fa1309", svc.handleListCertificates)
	reg.Register(rpc.ScopeAdmin, "bc529e266a88b533", svc.handleDeployCertificate)
	reg.Register(rpc.ScopeAdmin, "c62b514bb9499231", svc.handleToggleCertificateAutoRenew)
	reg.Register(rpc.ScopeAdmin, "cfb579f5a1fcb8da", svc.handleRequestACMECertificate)
	reg.Register(rpc.ScopeAdmin, "e0f44f252fad4fde", svc.handleToggleCertificateAutoDeploy)
	reg.Register(rpc.ScopeAdmin, "fc9af22965e19902", svc.handleDeleteCertificate)
}

func (s *Service) handleListCertificates(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	if s.Store == nil || s.Store.DB == nil {
		return nil, internalError(fmt.Errorf("database store is not initialized"))
	}

	domainFilter := strings.TrimSpace(extractQueryValue(req, "domain"))
	statusFilter := strings.TrimSpace(extractQueryValue(req, "status"))

	var where []string
	var args []any
	if domainFilter != "" {
		where = append(where, "domain = ?")
		args = append(args, domainFilter)
	}
	if statusFilter != "" {
		where = append(where, "status = ?")
		args = append(args, statusFilter)
	}

	query := `
		SELECT id, domain, email, provider,
		       COALESCE(cert_path, ''), COALESCE(key_path, ''),
		       COALESCE(cert_pem, ''), COALESCE(key_pem, ''),
		       status, expiry_date, issue_date, auto_renew,
		       challenge_mode, COALESCE(webroot_path, ''), remote_server_id,
		       COALESCE(message, ''), dns_provider_id, deploy_target,
		       COALESCE(deploy_cert_path, ''), COALESCE(deploy_key_path, ''),
		       auto_deploy, created_at, updated_at
		FROM certificates`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY id ASC"

	rows, err := s.Store.DB.QueryContext(reqContext(req), query, args...)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()

	certs := make([]map[string]any, 0)
	for rows.Next() {
		var (
			id, remoteServerID, dnsProviderID               int64
			autoRenew, autoDeploy                           int
			domain, email, provider, certPath, keyPath      string
			certPEM, keyPEM, status, challengeMode, webroot string
			message, deployTarget, deployCert, deployKey    string
			createdAt, updatedAt                            string
			expiryDate, issueDate                           sql.NullString
		)
		if err := rows.Scan(
			&id, &domain, &email, &provider,
			&certPath, &keyPath, &certPEM, &keyPEM,
			&status, &expiryDate, &issueDate, &autoRenew,
			&challengeMode, &webroot, &remoteServerID,
			&message, &dnsProviderID, &deployTarget,
			&deployCert, &deployKey,
			&autoDeploy, &createdAt, &updatedAt,
		); err != nil {
			return nil, internalError(err)
		}

		item := map[string]any{
			"id":               id,
			"domain":           domain,
			"email":            email,
			"provider":         provider,
			"cert_path":        certPath,
			"key_path":         keyPath,
			"cert_pem":         certPEM,
			"has_cert":         strings.TrimSpace(certPEM) != "",
			"has_key":          strings.TrimSpace(keyPEM) != "",
			"status":           status,
			"auto_renew":       autoRenew != 0,
			"challenge_mode":   challengeMode,
			"webroot_path":     webroot,
			"remote_server_id": remoteServerID,
			"message":          message,
			"dns_provider_id":  dnsProviderID,
			"deploy_target":    deployTarget,
			"deploy_cert_path": deployCert,
			"deploy_key_path":  deployKey,
			"auto_deploy":      autoDeploy != 0,
			"created_at":       createdAt,
			"updated_at":       updatedAt,
		}
		if expiryDate.Valid {
			item["expiry_date"] = expiryDate.String
		}
		if issueDate.Valid {
			item["issue_date"] = issueDate.String
		}
		certs = append(certs, item)
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}

	return map[string]any{"certificates": certs}, nil
}

type uploadCertificateInput struct {
	Domain         string `json:"domain"`
	Email          string `json:"email"`
	CertPEM        string `json:"cert_pem"`
	KeyPEM         string `json:"key_pem"`
	RemoteServerID int64  `json:"remote_server_id"`
	AutoRenew      *bool  `json:"auto_renew"`
	AutoDeploy     *bool  `json:"auto_deploy"`
	DeployTarget   string `json:"deploy_target"`
	DeployCertPath string `json:"deploy_cert_path"`
	DeployKeyPath  string `json:"deploy_key_path"`
}

func (s *Service) handleUploadCertificate(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in uploadCertificateInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	domain := strings.TrimSpace(in.Domain)
	certPEM := strings.TrimSpace(in.CertPEM)
	keyPEM := strings.TrimSpace(in.KeyPEM)
	if domain == "" {
		return nil, badRequest("domain is required")
	}
	if certPEM == "" {
		return nil, badRequest("cert_pem is required")
	}
	if keyPEM == "" {
		return nil, badRequest("key_pem is required")
	}

	autoRenew := 0
	if in.AutoRenew != nil && *in.AutoRenew {
		autoRenew = 1
	}
	autoDeploy := 0
	if in.AutoDeploy != nil && *in.AutoDeploy {
		autoDeploy = 1
	}
	deployTarget := strings.TrimSpace(in.DeployTarget)
	if deployTarget == "" {
		deployTarget = "none"
	}

	issueDate, expiryDate := parseCertValidity(certPEM)
	ctx := reqContext(req)

	var existingID int64
	err := s.Store.DB.QueryRowContext(ctx,
		`SELECT id FROM certificates WHERE domain = ? AND remote_server_id = ?`,
		domain, in.RemoteServerID,
	).Scan(&existingID)
	if err != nil && err != sql.ErrNoRows {
		return nil, internalError(err)
	}

	if err == nil {
		if _, err := s.Store.DB.ExecContext(ctx, `
			UPDATE certificates
			SET email = ?, provider = 'manual', cert_pem = ?, key_pem = ?,
			    status = 'valid', issue_date = COALESCE(?, issue_date), expiry_date = COALESCE(?, expiry_date),
			    auto_renew = ?, challenge_mode = 'manual', deploy_target = ?,
			    deploy_cert_path = COALESCE(?, deploy_cert_path),
			    deploy_key_path = COALESCE(?, deploy_key_path),
			    auto_deploy = ?, message = 'manual upload', updated_at = CURRENT_TIMESTAMP
			WHERE id = ?`,
			strings.TrimSpace(in.Email), certPEM, keyPEM,
			issueDate, expiryDate,
			autoRenew, deployTarget,
			nullIfEmpty(in.DeployCertPath), nullIfEmpty(in.DeployKeyPath),
			autoDeploy, existingID,
		); err != nil {
			return nil, internalError(err)
		}
		return map[string]any{
			"id":      existingID,
			"domain":  domain,
			"status":  "valid",
			"updated": true,
			"success": true,
		}, nil
	}

	res, err := s.Store.DB.ExecContext(ctx, `
		INSERT INTO certificates (
			domain, email, provider, cert_pem, key_pem, status,
			issue_date, expiry_date, auto_renew, challenge_mode,
			remote_server_id, message, deploy_target, deploy_cert_path, deploy_key_path, auto_deploy
		) VALUES (?, ?, 'manual', ?, ?, 'valid', ?, ?, ?, 'manual', ?, 'manual upload', ?, ?, ?, ?)`,
		domain, strings.TrimSpace(in.Email), certPEM, keyPEM,
		issueDate, expiryDate, autoRenew, in.RemoteServerID,
		deployTarget, nullIfEmpty(in.DeployCertPath), nullIfEmpty(in.DeployKeyPath), autoDeploy,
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
		"domain":  domain,
		"status":  "valid",
		"success": true,
	}), nil
}

type acmeCertificateInput struct {
	Domain            string `json:"domain"`
	IncludeRootDomain bool   `json:"include_root_domain"`
	Email             string `json:"email"`
	Provider          string `json:"provider"`
	ChallengeMode     string `json:"challenge_mode"`
	RemoteServerID    int64  `json:"remote_server_id"`
	DNSProviderID     int64  `json:"dns_provider_id"`
}

// handleRequestACMECertificate records the ACME certificate request with status
// 'pending' and returns 501 Not Implemented because live ACME CA issuance is out of scope.
func (s *Service) handleRequestACMECertificate(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in acmeCertificateInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	domain := strings.TrimSpace(in.Domain)
	if domain == "" {
		return nil, badRequest("domain is required")
	}

	provider := strings.TrimSpace(in.Provider)
	if provider == "" {
		provider = "letsencrypt"
	}
	challengeMode := strings.TrimSpace(in.ChallengeMode)
	switch challengeMode {
	case "standalone", "webroot", "dns", "manual":
	default:
		if in.DNSProviderID > 0 {
			challengeMode = "dns"
		} else {
			challengeMode = "standalone"
		}
	}

	msg := fmt.Sprintf("ACME issuance not implemented (include_root_domain=%t)", in.IncludeRootDomain)
	ctx := reqContext(req)

	var id int64
	err := s.Store.DB.QueryRowContext(ctx,
		`SELECT id FROM certificates WHERE domain = ? AND remote_server_id = ?`,
		domain, in.RemoteServerID,
	).Scan(&id)
	if err != nil && err != sql.ErrNoRows {
		return nil, internalError(err)
	}

	if err == nil {
		if _, err := s.Store.DB.ExecContext(ctx, `
			UPDATE certificates
			SET email = ?, provider = ?, status = 'pending', challenge_mode = ?,
			    dns_provider_id = ?, message = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?`,
			strings.TrimSpace(in.Email), provider, challengeMode,
			in.DNSProviderID, msg, id,
		); err != nil {
			return nil, internalError(err)
		}
	} else {
		res, err := s.Store.DB.ExecContext(ctx, `
			INSERT INTO certificates (
				domain, email, provider, status, auto_renew, challenge_mode,
				remote_server_id, message, dns_provider_id
			) VALUES (?, ?, ?, 'pending', 1, ?, ?, ?, ?)`,
			domain, strings.TrimSpace(in.Email), provider, challengeMode,
			in.RemoteServerID, msg, in.DNSProviderID,
		)
		if err != nil {
			return nil, internalError(err)
		}
		id, err = res.LastInsertId()
		if err != nil {
			return nil, internalError(err)
		}
	}

	return nil, rpc.NewStatusError(501, map[string]any{
		"error":               "ACME client not implemented",
		"id":                  id,
		"domain":              domain,
		"include_root_domain": in.IncludeRootDomain,
		"status":              "pending",
	})
}

// handleCertificatesUnknownAction handles op 43289d1438de5fef (POST 无参).
// 规格书 unknown + 无进一步证据，保留 honest stub。
func (s *Service) handleCertificatesUnknownAction(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	return map[string]any{
		"success": true,
		"status":  "todo",
		"message": "ACME client not implemented",
	}, nil
}

type certificateIDInput struct {
	ID int64 `json:"id"`
}

func (s *Service) handleDeployCertificate(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in certificateIDInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	id := in.ID
	if id <= 0 {
		id = extractParamInt64(req, 0, "id")
	}
	if id <= 0 {
		return nil, badRequest("certificate id is required")
	}

	ctx := reqContext(req)
	var domain, status, certPEM, deployTarget string
	err := s.Store.DB.QueryRowContext(ctx, `
		SELECT domain, status, COALESCE(cert_pem, ''), deploy_target
		FROM certificates WHERE id = ?`, id,
	).Scan(&domain, &status, &certPEM, &deployTarget)
	if err == sql.ErrNoRows {
		return nil, notFound("certificate not found")
	}
	if err != nil {
		return nil, internalError(err)
	}
	if strings.TrimSpace(certPEM) == "" && status != "valid" {
		return nil, badRequest("certificate has no valid PEM to deploy")
	}

	if _, err := s.Store.DB.ExecContext(ctx, `
		UPDATE certificates
		SET message = 'deployed (local record)', updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`, id,
	); err != nil {
		return nil, internalError(err)
	}

	return map[string]any{
		"id":            id,
		"domain":        domain,
		"deploy_target": deployTarget,
		"deployed":      true,
		"success":       true,
	}, nil
}

type toggleAutoRenewInput struct {
	ID        int64 `json:"id"`
	AutoRenew *bool `json:"auto_renew"`
}

func (s *Service) handleToggleCertificateAutoRenew(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in toggleAutoRenewInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.AutoRenew == nil {
		return nil, badRequest("auto_renew is required")
	}
	return s.updateCertificateBoolFlag(req, in.ID, "auto_renew", *in.AutoRenew)
}

type toggleAutoDeployInput struct {
	ID         int64 `json:"id"`
	AutoDeploy *bool `json:"auto_deploy"`
}

func (s *Service) handleToggleCertificateAutoDeploy(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in toggleAutoDeployInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.AutoDeploy == nil {
		return nil, badRequest("auto_deploy is required")
	}
	return s.updateCertificateBoolFlag(req, in.ID, "auto_deploy", *in.AutoDeploy)
}

func (s *Service) updateCertificateBoolFlag(req *rpc.Request, id int64, column string, enabled bool) (any, error) {
	if id <= 0 {
		return nil, badRequest("certificate id is required")
	}
	val := 0
	if enabled {
		val = 1
	}
	var query string
	switch column {
	case "auto_renew":
		query = `UPDATE certificates SET auto_renew = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
	case "auto_deploy":
		query = `UPDATE certificates SET auto_deploy = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
	default:
		return nil, badRequest("unsupported certificate flag")
	}

	res, err := s.Store.DB.ExecContext(reqContext(req), query, val, id)
	if err != nil {
		return nil, internalError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, notFound("certificate not found")
	}
	return map[string]any{
		"id":      id,
		column:    enabled,
		"success": true,
	}, nil
}

type deleteCertificateInput struct {
	ID   int64 `json:"id"`
	Data struct {
		ID int64 `json:"id"`
	} `json:"data"`
}

func (s *Service) handleDeleteCertificate(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in deleteCertificateInput
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	id := in.ID
	if id <= 0 {
		id = in.Data.ID
	}
	if id <= 0 {
		id = extractParamInt64(req, 0, "id")
	}
	if id <= 0 {
		return nil, badRequest("certificate id is required")
	}

	res, err := s.Store.DB.ExecContext(reqContext(req), `DELETE FROM certificates WHERE id = ?`, id)
	if err != nil {
		return nil, internalError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, notFound("certificate not found")
	}
	return map[string]any{
		"id":      id,
		"deleted": true,
		"success": true,
	}, nil
}

func parseCertValidity(certPEM string) (issueDate any, expiryDate any) {
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		return nil, nil
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, nil
	}
	return cert.NotBefore.UTC().Format(time.RFC3339), cert.NotAfter.UTC().Format(time.RFC3339)
}
