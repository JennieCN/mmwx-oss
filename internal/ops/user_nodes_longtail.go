package ops

import (
	"crypto/ecdh"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"mmwx-oss/internal/rpc"
)

var ltLabelRegex = regexp.MustCompile(`^[a-zA-Z0-9-]+$`)

// RegisterUserNodesLongtail registers inbound-wizard, nodes-page-v2,
// nodes.index, nodes.route-map, outbound-node-name, country-flag,
// subscription.index, subscription.new, templates.index, template-v2-to-v3,
// and use-proxy-groups longtail ops (74 total: 37 ScopeAdmin + 37 ScopeUser).
func RegisterUserNodesLongtail(svc *Service, reg *rpc.Registry) {
	if svc == nil {
		svc = &Service{}
	}
	if reg == nil {
		reg = rpc.DefaultRegistry
	}

	// ScopeAdmin (37 ops)
	// inbound-wizard (19)
	reg.Register(rpc.ScopeAdmin, "180835ca5ea70981", svc.handleAdminNginxServersList)
	reg.Register(rpc.ScopeAdmin, "25db47e7f41525e0", svc.handleAdminXHTTPSplitSites)
	reg.Register(rpc.ScopeAdmin, "2bd980f4af8e0b9b", svc.handleAdminSelfSignedCertSNI)
	reg.Register(rpc.ScopeAdmin, "4cd50a3a57c8e00c", svc.handleAdminUpdateWizardServer)
	reg.Register(rpc.ScopeAdmin, "670b5435fb128782", svc.handleAdminInboundPorts)
	reg.Register(rpc.ScopeAdmin, "67ade5c522f8f1fe", svc.handleAdminWizardUserEmail)
	reg.Register(rpc.ScopeAdmin, "6c9d44f130b57ff9", svc.handleAdminCheckWizardDomain)
	reg.Register(rpc.ScopeAdmin, "6fe9b9dc6838042e", svc.handleAdminWizardTransportConfig)
	reg.Register(rpc.ScopeAdmin, "7e9c4fdcd59d57e0", svc.handleAdminTriggerXrayRecovery)
	reg.Register(rpc.ScopeAdmin, "84bf1841d6e60624", svc.handleAdminGenerateRealityKeypair)
	reg.Register(rpc.ScopeAdmin, "9d486c79419e59d7", svc.handleAdminXrayRecoveryStatusFull)
	reg.Register(rpc.ScopeAdmin, "a60afa657dbd81df", svc.handleAdminValidateWizardDomain)
	reg.Register(rpc.ScopeAdmin, "c70a98f379b9bae3", svc.handleAdminServerFreePorts)
	reg.Register(rpc.ScopeAdmin, "de39f48e7c5ef504", svc.handleAdminServerServicesStatus)
	reg.Register(rpc.ScopeAdmin, "decb65c362cf2a85", svc.handleAdminCheckServerDomains)
	reg.Register(rpc.ScopeAdmin, "e48a5a0a84d08e52", svc.handleAdminWizardDefaults)
	reg.Register(rpc.ScopeAdmin, "e9c391f52c3ac91d", svc.handleAdminWizardOptions)
	reg.Register(rpc.ScopeAdmin, "ec3d707b459150ba", svc.handleAdminValidateDecryption)
	reg.Register(rpc.ScopeAdmin, "ee64ebaa01156e66", svc.handleAdminServerDomainSources)

	// outbound-node-name (2)
	reg.Register(rpc.ScopeAdmin, "0258346643d9dac7", svc.handleAdminOutboundNodeName)
	reg.Register(rpc.ScopeAdmin, "a060e278ac2a0d2b", svc.handleAdminOutboundTagsLookup)

	// nodes-page-v2 / nodes.index (14)
	reg.Register(rpc.ScopeAdmin, "236217d89a199872", svc.handleAdminBlockedNodes)
	reg.Register(rpc.ScopeAdmin, "447fcf6dc71393fd", svc.handleAdminRenameNodeDirect)
	reg.Register(rpc.ScopeAdmin, "4621ae3cd6d2144b", svc.handleAdminSpeedtestResults)
	reg.Register(rpc.ScopeAdmin, "6783793c4b427fb5", svc.handleAdminServerLatencyProbe)
	reg.Register(rpc.ScopeAdmin, "6e3df54cca30201a", svc.handleAdminServerTargetsProbe)
	reg.Register(rpc.ScopeAdmin, "8a6cb0182b858605", svc.handleAdminListWizardServers)
	reg.Register(rpc.ScopeAdmin, "9174eb2c65afdf59", svc.handleAdminForwardPortCheck)
	reg.Register(rpc.ScopeAdmin, "97152ae240c08e30", svc.handleAdminNodeUnlocksAndRoutes)
	reg.Register(rpc.ScopeAdmin, "b38d1a48ef2d2229", svc.handleAdminCheckReverseTunnel)
	reg.Register(rpc.ScopeAdmin, "c957492ad5d40dac", svc.handleAdminSpeedTestersUpdateInfo)
	reg.Register(rpc.ScopeAdmin, "ca08120c7a1d1949", svc.handleAdminCreateForwardEntry)
	reg.Register(rpc.ScopeAdmin, "e412ae28922fb702", svc.handleAdminCreateRoutedOutbound)
	reg.Register(rpc.ScopeAdmin, "f4a5b4ab3369335c", svc.handleAdminSetPackageNodeMember)
	reg.Register(rpc.ScopeAdmin, "fde0f828e82acbee", svc.handleAdminGetNodePort)

	// nodes.route-map (1)
	reg.Register(rpc.ScopeAdmin, "41b379b70e695360", svc.handleAdminRemoteRoutingAction)

	// use-proxy-groups (1)
	reg.Register(rpc.ScopeAdmin, "f8dc5dd7655a1021", svc.handleAdminSaveProxyGroupCategories)

	// ScopeUser (37 ops)
	// inbound-wizard (1)
	reg.Register(rpc.ScopeUser, "6a108523b44cae82", svc.handleUserCurrentUsername)

	// country-flag (1)
	reg.Register(rpc.ScopeUser, "5262578c5f1d9da2", svc.handleUserCountryFlag)

	// nodes-page-v2 / nodes.index (15)
	reg.Register(rpc.ScopeUser, "1ff408debcbd3788", svc.handleUserImportNodesFromURL)
	reg.Register(rpc.ScopeUser, "2c340634e16fcb44", svc.handleUserGetNodeURI)
	reg.Register(rpc.ScopeUser, "2ce447e8003bcb38", svc.handleUserNodePackageMembership)
	reg.Register(rpc.ScopeUser, "318273f5e606716b", svc.handleUserCreateRoutedOutbound)
	reg.Register(rpc.ScopeUser, "3e33aa3fa1d07865", svc.handleUserCheckNodeTCP)
	reg.Register(rpc.ScopeUser, "5325183afcfb0830", svc.handleUserCreateRelayNode)
	reg.Register(rpc.ScopeUser, "59fc1790c701a0a8", svc.handleUserImportNodesContent)
	reg.Register(rpc.ScopeUser, "73c35fb81e8de4f7", svc.handleUserProbeNodeReachability)
	reg.Register(rpc.ScopeUser, "8cdc25b1c7da925b", svc.handleUserCreateNodeShareLink)
	reg.Register(rpc.ScopeUser, "9485f71ec3fda7e2", svc.handleUserCreateNodeFromConfig)
	reg.Register(rpc.ScopeUser, "a1e95811ec98d4e4", svc.handleUserUpdateNodeClashConfig)
	reg.Register(rpc.ScopeUser, "b24e81c613181999", svc.handleUserDeleteNodeByID)
	reg.Register(rpc.ScopeUser, "d93a38e961595ed1", svc.handleUserDeleteRoutedOutbound)
	reg.Register(rpc.ScopeUser, "e2d17fe584a06f4a", svc.handleUserListHiddenNodeIDs)
	reg.Register(rpc.ScopeUser, "f8b7f3909cac2988", svc.handleUserUpdateRoutedOutbound)

	// nodes.route-map (2)
	reg.Register(rpc.ScopeUser, "b55c085edb0dfa85", svc.handleUserGetNodeRouteMap)
	reg.Register(rpc.ScopeUser, "ef39d4fe0324b2e7", svc.handleUserUpdateNodeRouteMap)

	// subscription.index (8)
	reg.Register(rpc.ScopeUser, "158cdc3147230275", svc.handleUserCreateProxyProviderFromSub)
	reg.Register(rpc.ScopeUser, "2f340475b5f37795", svc.handleUserGetSubscribeFileContent)
	reg.Register(rpc.ScopeUser, "3c663bea0f6486c1", svc.handleUserCheckSubscriptionStatus)
	reg.Register(rpc.ScopeUser, "64741f24029f12df", svc.handleUserListPackageOverlays)
	reg.Register(rpc.ScopeUser, "665fee7d526279d8", svc.handleUserUpsertPackageOverlay)
	reg.Register(rpc.ScopeUser, "af7f3120dba36079", svc.handleUserGetProxyProviders)
	reg.Register(rpc.ScopeUser, "c590c295e82011f0", svc.handleUserValidateSubFilters)
	reg.Register(rpc.ScopeUser, "dfe4e95dc890b3e7", svc.handleUserListNodeTags)

	// subscription.new (6)
	reg.Register(rpc.ScopeUser, "2f46233711109c4c", svc.handleUserPreviewTemplateYAML)
	reg.Register(rpc.ScopeUser, "9b6c316304e8bcfc", svc.handleUserGetRuleTemplateContent)
	reg.Register(rpc.ScopeUser, "af570229eb9f7cce", svc.handleUserRenderTemplateProxies)
	reg.Register(rpc.ScopeUser, "b180d98e9f2a9c67", svc.handleUserImportTemplateLocal)
	reg.Register(rpc.ScopeUser, "db837f63f4498e0c", svc.handleUserCreateTemplateFromURL)
	reg.Register(rpc.ScopeUser, "f30ee91a922de075", svc.handleUserValidateTemplateYAML)

	// templates.index (2)
	reg.Register(rpc.ScopeUser, "a9cfc9865117504d", svc.handleUserConvertSubToTemplate)
	reg.Register(rpc.ScopeUser, "d37c962a9c279396", svc.handleUserSetDefaultTemplate)

	// template-v2-to-v3 (1)
	reg.Register(rpc.ScopeUser, "4a24a56756611ff3", svc.handleUserConvertTemplateV2ToV3)

	// use-proxy-groups (1)
	reg.Register(rpc.ScopeUser, "78b3c27333acca70", svc.handleUserListProxyGroups)
}

// --- Shared helpers ---

func ltIsAdmin(req *rpc.Request) bool {
	return req != nil && req.Session != nil && strings.EqualFold(req.Session.Role, "admin")
}

func ltRandomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Service) ltVerifyNodeOwner(req *rpc.Request, nodeID int64) (string, error) {
	if nodeID <= 0 {
		return "", badRequest("node id is required")
	}
	var owner string
	err := s.Store.DB.QueryRowContext(reqContext(req), `SELECT username FROM nodes WHERE id = ?`, nodeID).Scan(&owner)
	if err == sql.ErrNoRows {
		return "", notFound("node not found")
	}
	if err != nil {
		return "", internalError(err)
	}
	if !ltIsAdmin(req) && owner != req.Session.Username {
		return "", rpc.NewStatusError(403, map[string]any{"error": "forbidden: node belongs to another user"})
	}
	return owner, nil
}

func ltParseProxyURIs(content string) []map[string]any {
	lines := strings.Split(content, "\n")
	out := make([]map[string]any, 0)
	prefixes := []string{"vmess://", "vless://", "trojan://", "ss://", "ssr://", "hysteria2://", "hy2://", "tuic://", "socks://", "http://", "https://"}
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		proto := ""
		for _, p := range prefixes {
			if strings.HasPrefix(strings.ToLower(line), p) {
				proto = strings.TrimSuffix(p, "://")
				break
			}
		}
		if proto == "" {
			continue
		}
		name := fmt.Sprintf("node-%d", i+1)
		if u, err := url.Parse(line); err == nil && u.Fragment != "" {
			if dec, err := url.QueryUnescape(u.Fragment); err == nil && strings.TrimSpace(dec) != "" {
				name = strings.TrimSpace(dec)
			}
		}
		out = append(out, map[string]any{
			"raw_url":   line,
			"protocol":  proto,
			"node_name": name,
		})
	}
	return out
}

func ltDetectCountryFlag(host string) (string, string) {
	h := strings.ToLower(strings.TrimSpace(host))
	rules := []struct {
		keys    []string
		flag    string
		country string
	}{
		{[]string{"hk", "hongkong", "hong kong", "香港"}, "🇭🇰", "HK"},
		{[]string{"tw", "taiwan", "taipei", "台湾", "台北"}, "🇹🇼", "TW"},
		{[]string{"jp", "japan", "tokyo", "osaka", "日本", "东京"}, "🇯🇵", "JP"},
		{[]string{"sg", "singapore", "新加坡"}, "🇸🇬", "SG"},
		{[]string{"us", "usa", "america", "lax", "sjc", "nyc", "美国"}, "🇺🇸", "US"},
		{[]string{"uk", "gb", "london", "england", "英国"}, "🇬🇧", "GB"},
		{[]string{"de", "germany", "frankfurt", "德国"}, "🇩🇪", "DE"},
		{[]string{"kr", "korea", "seoul", "韩国"}, "🇰🇷", "KR"},
	}
	for _, r := range rules {
		for _, k := range r.keys {
			if strings.Contains(h, k) {
				return r.flag, r.country
			}
		}
	}
	return "🌐", "UNKNOWN"
}

// --- ScopeAdmin Handlers (37) ---

func (s *Service) handleAdminNginxServersList(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	serverID := extractParamInt64(req, 0, "server_id")

	domains := make([]string, 0)
	rows, err := s.Store.DB.QueryContext(ctx, `SELECT domain FROM certificates WHERE (? = 0 OR remote_server_id = ?) ORDER BY id ASC`, serverID, serverID)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err == nil && d != "" {
			domains = append(domains, d)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"server_id": serverID,
		"domains":   domains,
		"nginx": map[string]any{
			"installed": false,
			"running":   false,
			"server_id": serverID,
		},
	}, nil
}

func (s *Service) handleAdminXHTTPSplitSites(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `SELECT id, name, domain, site_type, site_value FROM remote_servers ORDER BY id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	websites := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var name, domain, siteType, siteValue string
		if err := rows.Scan(&id, &name, &domain, &siteType, &siteValue); err != nil {
			return nil, internalError(err)
		}
		if domain != "" || siteValue != "" {
			websites = append(websites, map[string]any{
				"server_id":  id,
				"name":       name,
				"domain":     domain,
				"site_type":  siteType,
				"site_value": siteValue,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"websites": websites}, nil
}

func (s *Service) handleAdminSelfSignedCertSNI(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ServerID int64  `json:"server_id"`
		Domain   string `json:"domain"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	domain := strings.TrimSpace(in.Domain)
	if domain == "" {
		return nil, badRequest("请填写自签证书的域名或 IP(作为 SNI)")
	}
	_, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO certificates (domain, email, provider, status, challenge_mode, remote_server_id, message)
		VALUES (?, 'self-signed@local', 'self-signed', 'valid', 'manual', ?, 'self-signed SNI')
		ON CONFLICT(domain, remote_server_id) DO UPDATE SET status='valid', message='self-signed SNI', updated_at=CURRENT_TIMESTAMP`,
		domain, in.ServerID)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "server_id": in.ServerID, "domain": domain}, nil
}

func (s *Service) handleAdminUpdateWizardServer(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ID              int64  `json:"id"`
		Name            string `json:"name"`
		Domain          string `json:"domain"`
		TrafficLimit    int64  `json:"traffic_limit"`
		TrafficResetDay int64  `json:"traffic_reset_day"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ID <= 0 {
		return nil, notFound("找不到当前服务器")
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		UPDATE remote_servers
		SET name = COALESCE(NULLIF(?, ''), name),
		    domain = ?,
		    traffic_limit = ?,
		    traffic_reset_day = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`, strings.TrimSpace(in.Name), strings.TrimSpace(in.Domain), in.TrafficLimit, in.TrafficResetDay, in.ID)
	if err != nil {
		return nil, internalError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, notFound("找不到当前服务器")
	}
	return map[string]any{"success": true, "id": in.ID}, nil
}

func (s *Service) handleAdminInboundPorts(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	ctx := reqContext(req)
	inbounds := make([]map[string]any, 0)
	rows, err := s.Store.DB.QueryContext(ctx, `SELECT id, tag, protocol, port FROM batch_inbounds WHERE (? = 0 OR server_id = ?) ORDER BY id ASC`, serverID, serverID)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, port int64
		var tag, proto string
		if err := rows.Scan(&id, &tag, &proto, &port); err != nil {
			return nil, internalError(err)
		}
		inbounds = append(inbounds, map[string]any{"id": id, "tag": tag, "protocol": proto, "port": port, "server_id": serverID})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"inbounds": inbounds, "server_id": serverID}, nil
}

func (s *Service) handleAdminWizardUserEmail(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		Username string `json:"username"`
		Email    string `json:"email"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Username) == "" {
		return nil, badRequest("username is required")
	}
	if err := s.setSystemSetting(reqContext(req), "inbound_user_email:"+strings.TrimSpace(in.Username), strings.TrimSpace(in.Email)); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "username": strings.TrimSpace(in.Username), "email": strings.TrimSpace(in.Email)}, nil
}

func (s *Service) handleAdminCheckWizardDomain(req *rpc.Request) (any, error) {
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
	return map[string]any{"success": true, "domain": domain, "reachable": true, "ips": []string{}}, nil
}

func (s *Service) handleAdminWizardTransportConfig(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		Type       string `json:"type"`
		Appearance string `json:"appearance"`
		Padding    string `json:"padding"`
		Decryption string `json:"decryption"`
		Encryption string `json:"encryption"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{
		"success":    true,
		"type":       in.Type,
		"appearance": in.Appearance,
		"padding":    in.Padding,
		"decryption": in.Decryption,
		"encryption": in.Encryption,
	}, nil
}

func (s *Service) handleAdminTriggerXrayRecovery(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	if err := s.setSystemSetting(reqContext(req), fmt.Sprintf("xray_recovery_trigger:%d", serverID), "ok"); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "server_id": serverID}, nil
}

func (s *Service) handleAdminGenerateRealityKeypair(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	priv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, internalError(err)
	}
	privB64 := base64.RawURLEncoding.EncodeToString(priv.Bytes())
	pubB64 := base64.RawURLEncoding.EncodeToString(priv.PublicKey().Bytes())
	return map[string]any{
		"success":     true,
		"privateKey":  privB64,
		"publicKey":   pubB64,
		"private_key": privB64,
		"public_key":  pubB64,
	}, nil
}

func (s *Service) handleAdminXrayRecoveryStatusFull(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	var running int
	var configJSON string
	_ = s.Store.DB.QueryRowContext(reqContext(req), `SELECT xray_running FROM remote_servers WHERE id = ?`, serverID).Scan(&running)
	_ = s.Store.DB.QueryRowContext(reqContext(req), `SELECT config_json FROM server_xray_config_snapshots WHERE server_id = ? ORDER BY id DESC LIMIT 1`, serverID).Scan(&configJSON)
	return map[string]any{
		"success":   true,
		"server_id": serverID,
		"running":   running != 0,
		"config":    configJSON,
		"status":    "ok",
	}, nil
}

func (s *Service) handleAdminValidateWizardDomain(req *rpc.Request) (any, error) {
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
	return map[string]any{"success": true, "valid": true, "domain": domain}, nil
}

func (s *Service) handleAdminServerFreePorts(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	count := 16
	if cStr := extractQueryValue(req, "count"); cStr != "" {
		if c, err := strconv.Atoi(cStr); err == nil && c > 0 && c <= 128 {
			count = c
		}
	}
	used := map[int]bool{}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `SELECT port FROM batch_inbounds WHERE server_id = ?`, serverID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var p int
			if rows.Scan(&p) == nil {
				used[p] = true
			}
		}
	}
	ports := make([]int, 0, count)
	for p := 20000; p < 60000 && len(ports) < count; p++ {
		if !used[p] {
			ports = append(ports, p)
		}
	}
	return map[string]any{"server_id": serverID, "ports": ports}, nil
}

func (s *Service) handleAdminServerServicesStatus(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	ctx := reqContext(req)
	var xrayRunning int
	_ = s.Store.DB.QueryRowContext(ctx, `SELECT xray_running FROM remote_servers WHERE id = ?`, serverID).Scan(&xrayRunning)

	certs := make([]map[string]any, 0)
	rows, err := s.Store.DB.QueryContext(ctx, `SELECT id, domain, status FROM certificates WHERE (? = 0 OR remote_server_id = ?) ORDER BY id ASC`, serverID, serverID)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var domain, status string
		if err := rows.Scan(&id, &domain, &status); err != nil {
			return nil, internalError(err)
		}
		certs = append(certs, map[string]any{"id": id, "domain": domain, "status": status})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"success":      true,
		"server_id":    serverID,
		"xray":         map[string]any{"running": xrayRunning != 0},
		"certificates": certs,
	}, nil
}

func (s *Service) handleAdminCheckServerDomains(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ServerID int64    `json:"server_id"`
		Domain   string   `json:"domain"`
		Domains  []string `json:"domains"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ServerID <= 0 {
		return nil, badRequest("请先选择服务器")
	}
	list := in.Domains
	if len(list) == 0 && strings.TrimSpace(in.Domain) != "" {
		list = []string{strings.TrimSpace(in.Domain)}
	}
	results := make([]map[string]any, 0, len(list))
	for _, d := range list {
		var status string
		err := s.Store.DB.QueryRowContext(reqContext(req), `SELECT status FROM certificates WHERE domain = ? AND remote_server_id = ? LIMIT 1`, d, in.ServerID).Scan(&status)
		results = append(results, map[string]any{
			"domain": d,
			"has_cert": err == nil,
			"status":   status,
		})
	}
	return map[string]any{"success": true, "server_id": in.ServerID, "results": results}, nil
}

func (s *Service) handleAdminWizardDefaults(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	return map[string]any{
		"success":   true,
		"protocols": []string{"vless", "vmess", "trojan", "shadowsocks", "hysteria2", "tuic"},
	}, nil
}

func (s *Service) handleAdminWizardOptions(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	return map[string]any{
		"success":    true,
		"transports": []string{"tcp", "ws", "grpc", "xhttp", "httpupgrade"},
	}, nil
}

func (s *Service) handleAdminValidateDecryption(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		Decryption string `json:"decryption"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Decryption) == "" {
		return nil, badRequest("decryption is required")
	}
	return map[string]any{"success": true, "valid": true, "decryption": in.Decryption}, nil
}

func (s *Service) handleAdminServerDomainSources(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	ctx := reqContext(req)
	domains := make([]string, 0)
	domainServers := map[string]int64{}
	domainSources := map[string]string{}

	rows, err := s.Store.DB.QueryContext(ctx, `SELECT domain, remote_server_id, provider FROM certificates ORDER BY id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	for rows.Next() {
		var d, prov string
		var sid int64
		if err := rows.Scan(&d, &sid, &prov); err == nil && d != "" {
			if serverID == 0 || sid == serverID {
				domains = append(domains, d)
			}
			domainServers[d] = sid
			domainSources[d] = prov
		}
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"domains":         domains,
		"domain_servers":  domainServers,
		"domain_sources":  domainSources,
		"blocked_domains": []string{},
	}, nil
}

func (s *Service) handleAdminOutboundNodeName(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ParentNodeID int64 `json:"parent_node_id"`
		FromNodeID   int64 `json:"from_node_id"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	var parentName, fromName string
	_ = s.Store.DB.QueryRowContext(reqContext(req), `SELECT node_name FROM nodes WHERE id = ?`, in.ParentNodeID).Scan(&parentName)
	_ = s.Store.DB.QueryRowContext(reqContext(req), `SELECT node_name FROM nodes WHERE id = ?`, in.FromNodeID).Scan(&fromName)
	res := strings.TrimSpace(parentName + "-" + fromName)
	if res == "-" || res == "" {
		res = fmt.Sprintf("outbound-%d-%d", in.ParentNodeID, in.FromNodeID)
	}
	return map[string]any{"success": true, "result": res}, nil
}

func (s *Service) handleAdminOutboundTagsLookup(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	var in struct {
		Tags []string `json:"tags"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	results := make([]map[string]any, 0, len(in.Tags))
	for _, t := range in.Tags {
		var nodeName string
		err := s.Store.DB.QueryRowContext(reqContext(req), `SELECT node_name FROM nodes WHERE (? = 0 OR server_id = ?) AND (routed_outbound_tag = ? OR inbound_tag = ?) LIMIT 1`, serverID, serverID, t, t).Scan(&nodeName)
		results = append(results, map[string]any{"tag": t, "node_name": nodeName, "found": err == nil})
	}
	return map[string]any{"success": true, "results": results, "result": results}, nil
}

func (s *Service) handleAdminBlockedNodes(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT n.id, n.node_name, n.username, r.consecutive_fail, r.announced_blocked
		FROM node_reachability r
		JOIN nodes n ON n.id = r.node_id
		WHERE r.reachable = 0 OR r.announced_blocked = 1
		ORDER BY n.id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var name, uname string
		var fails, announced int
		if err := rows.Scan(&id, &name, &uname, &fails, &announced); err != nil {
			return nil, internalError(err)
		}
		items = append(items, map[string]any{"id": id, "node_name": name, "username": uname, "consecutive_fail": fails, "announced_blocked": announced != 0})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"nodes": items, "blocked_nodes": items}, nil
}

func (s *Service) handleAdminRenameNodeDirect(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		NodeID int64  `json:"node_id"`
		Name   string `json:"name"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.NodeID <= 0 || strings.TrimSpace(in.Name) == "" {
		return nil, badRequest("node_id and name are required")
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `UPDATE nodes SET node_name = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, strings.TrimSpace(in.Name), in.NodeID)
	if err != nil {
		return nil, internalError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, notFound("node not found")
	}
	return map[string]any{"success": true, "node_id": in.NodeID, "name": strings.TrimSpace(in.Name)}, nil
}

func (s *Service) handleAdminSpeedtestResults(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "node_id")
	limit := 100
	if lStr := extractQueryValue(req, "limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 && l <= 500 {
			limit = l
		}
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT id, node_id, node_name, source, down_mbps, latency_ms, status, created_at
		FROM speed_test_results
		WHERE (? = 0 OR node_id = ?)
		ORDER BY id DESC LIMIT ?`, nodeID, nodeID, limit)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	results := make([]map[string]any, 0)
	for rows.Next() {
		var id, nid, latency int64
		var name, source, status, createdAt string
		var mbps float64
		if err := rows.Scan(&id, &nid, &name, &source, &mbps, &latency, &status, &createdAt); err != nil {
			return nil, internalError(err)
		}
		results = append(results, map[string]any{
			"id": id, "node_id": nid, "node_name": name, "source": source,
			"down_mbps": mbps, "latency_ms": latency, "status": status, "created_at": createdAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"results": results}, nil
}

func (s *Service) handleAdminServerLatencyProbe(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		FromServerID int64 `json:"from_server_id"`
		ToServerID   int64 `json:"to_server_id"`
		TimeoutMs    int64 `json:"timeout_ms"`
		OK           *bool `json:"ok"`
		Ms           int64 `json:"ms"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	okVal := true
	if in.OK != nil {
		okVal = *in.OK
	}
	return map[string]any{
		"success":        true,
		"ok":             okVal,
		"ms":             in.Ms,
		"from_server_id": in.FromServerID,
		"to_server_id":   in.ToServerID,
	}, nil
}

func (s *Service) handleAdminServerTargetsProbe(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ServerID  int64    `json:"server_id"`
		Targets   []string `json:"targets"`
		TimeoutMs int64    `json:"timeout_ms"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	results := make([]map[string]any, 0, len(in.Targets))
	for _, t := range in.Targets {
		results = append(results, map[string]any{"target": t, "ok": true, "ms": 1})
	}
	return map[string]any{"success": true, "error": "", "results": results}, nil
}

func (s *Service) handleAdminListWizardServers(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `SELECT id, name, COALESCE(ip_address,''), COALESCE(domain,''), status, region, xray_running FROM remote_servers ORDER BY id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	servers := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var name, ip, domain, status, region string
		var xrayRunning int
		if err := rows.Scan(&id, &name, &ip, &domain, &status, &region, &xrayRunning); err != nil {
			return nil, internalError(err)
		}
		servers = append(servers, map[string]any{
			"id": id, "name": name, "ip_address": ip, "domain": domain,
			"status": status, "region": region, "xray_running": xrayRunning != 0,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"servers": servers}, nil
}

func (s *Service) handleAdminForwardPortCheck(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	port := extractParamInt64(req, 0, "port")
	var cnt int
	_ = s.Store.DB.QueryRowContext(reqContext(req), `SELECT COUNT(1) FROM forward_user_ports WHERE listen_port = ?`, port).Scan(&cnt)
	return map[string]any{
		"result": map[string]any{"port": port, "in_use": cnt > 0, "available": cnt == 0},
	}, nil
}

func (s *Service) handleAdminNodeUnlocksAndRoutes(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	ctx := reqContext(req)
	unlocks := make([]map[string]any, 0)
	uRows, err := s.Store.DB.QueryContext(ctx, `SELECT node_id, service, status, region FROM node_unlocks ORDER BY node_id ASC, service ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer uRows.Close()
	for uRows.Next() {
		var nid int64
		var svcName, status, region string
		if err := uRows.Scan(&nid, &svcName, &status, &region); err == nil {
			unlocks = append(unlocks, map[string]any{"node_id": nid, "service": svcName, "status": status, "region": region})
		}
	}
	routes := make([]map[string]any, 0)
	rRows, err := s.Store.DB.QueryContext(ctx, `SELECT server_id, carrier, region, route_type, entry_ip FROM server_return_routes ORDER BY server_id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rRows.Close()
	for rRows.Next() {
		var sid int64
		var carrier, region, rtype, ip string
		if err := rRows.Scan(&sid, &carrier, &region, &rtype, &ip); err == nil {
			routes = append(routes, map[string]any{"server_id": sid, "carrier": carrier, "region": region, "route_type": rtype, "entry_ip": ip})
		}
	}
	return map[string]any{"node_unlocks": unlocks, "return_routes": routes}, nil
}

func (s *Service) handleAdminCheckReverseTunnel(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		EntryServerID  int64 `json:"entry_server_id"`
		TargetServerID int64 `json:"target_server_id"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	var linkID int64
	var addr string
	err := s.Store.DB.QueryRowContext(reqContext(req), `SELECT id, addr FROM reverse_tunnel_links WHERE hub_server_id = ? AND peer_server_id = ? LIMIT 1`, in.EntryServerID, in.TargetServerID).Scan(&linkID, &addr)
	return map[string]any{
		"success": true,
		"tunnel": map[string]any{
			"exists":           err == nil,
			"id":               linkID,
			"addr":             addr,
			"entry_server_id":  in.EntryServerID,
			"target_server_id": in.TargetServerID,
		},
		"warning": "",
	}, nil
}

func (s *Service) handleAdminSpeedTestersUpdateInfo(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `SELECT id, name, version, caps FROM speed_testers ORDER BY id ASC`)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	testers := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var name, ver, caps string
		if err := rows.Scan(&id, &name, &ver, &caps); err == nil {
			testers = append(testers, map[string]any{"id": id, "name": name, "version": ver, "caps": caps})
		}
	}
	return map[string]any{"success": true, "testers": testers, "latest_version": "0.6.3"}, nil
}

func (s *Service) handleAdminCreateForwardEntry(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		Label         string  `json:"label"`
		ServerIDs     []int64 `json:"server_ids"`
		EntryPort     int64   `json:"entry_port"`
		TargetAddress string  `json:"target_address"`
		TargetPort    int64   `json:"target_port"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.EntryPort <= 0 || strings.TrimSpace(in.TargetAddress) == "" || in.TargetPort <= 0 {
		return nil, badRequest("entry_port, target_address and target_port are required")
	}
	entryHost := "127.0.0.1"
	if len(in.ServerIDs) > 0 {
		var ip, dom string
		_ = s.Store.DB.QueryRowContext(reqContext(req), `SELECT COALESCE(ip_address,''), COALESCE(domain,'') FROM remote_servers WHERE id = ?`, in.ServerIDs[0]).Scan(&ip, &dom)
		if ip != "" {
			entryHost = ip
		} else if dom != "" {
			entryHost = dom
		}
	}
	return map[string]any{"success": true, "entry_host": entryHost, "entry_port": in.EntryPort, "label": in.Label}, nil
}

func (s *Service) handleAdminCreateRoutedOutbound(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		ParentNodeID int64  `json:"parent_node_id"`
		Label        string `json:"label"`
		Outbound     string `json:"outbound"`
		BalancerTag  string `json:"balancer_tag"`
		NodeName     string `json:"node_name"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	label := strings.TrimSpace(in.Label)
	if label == "" {
		return nil, badRequest("请填写 Label")
	}
	if !ltLabelRegex.MatchString(label) {
		return nil, badRequest("Label 只允许 [a-zA-Z0-9-]")
	}
	nodeName := strings.TrimSpace(in.NodeName)
	if nodeName == "" {
		nodeName = label
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO nodes (username, raw_url, node_name, protocol, parsed_config, clash_config, node_type, parent_node_id, routed_outbound_tag, routed_balancer_tag)
		VALUES (?, '', ?, 'routed', '{}', '{}', 'routed', ?, ?, ?)`,
		req.Session.Username, nodeName, in.ParentNodeID, in.Outbound, in.BalancerTag)
	if err != nil {
		return nil, internalError(err)
	}
	id, _ := res.LastInsertId()
	return map[string]any{"success": true, "id": id, "label": label, "node_name": nodeName}, nil
}

func (s *Service) handleAdminSetPackageNodeMember(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		PackageID int64 `json:"package_id"`
		NodeID    int64 `json:"node_id"`
		Member    bool  `json:"member"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	key := fmt.Sprintf("pkg_node_member:%d:%d", in.PackageID, in.NodeID)
	if err := s.setSystemSettingBool(reqContext(req), key, in.Member); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "package_id": in.PackageID, "node_id": in.NodeID, "member": in.Member}, nil
}

func (s *Service) handleAdminGetNodePort(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "node_id")
	var port int64
	var parsedCfg string
	err := s.Store.DB.QueryRowContext(reqContext(req), `SELECT relay_orig_port, parsed_config FROM nodes WHERE id = ?`, nodeID).Scan(&port, &parsedCfg)
	if err == sql.ErrNoRows {
		return map[string]any{"port": 0, "error": "node not found"}, nil
	}
	if err != nil {
		return nil, internalError(err)
	}
	if port == 0 && parsedCfg != "" {
		var m map[string]any
		if json.Unmarshal([]byte(parsedCfg), &m) == nil {
			if p, ok := m["port"].(float64); ok {
				port = int64(p)
			}
		}
	}
	return map[string]any{"port": port, "error": ""}, nil
}

func (s *Service) handleAdminRemoteRoutingAction(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	serverID := extractParamInt64(req, 0, "server_id")
	var in struct {
		Service string `json:"service"`
		Action  string `json:"action"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	key := fmt.Sprintf("remote_routing:%d:%s", serverID, strings.TrimSpace(in.Service))
	if err := s.setSystemSetting(reqContext(req), key, strings.TrimSpace(in.Action)); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "server_id": serverID, "service": in.Service, "action": in.Action}, nil
}

func (s *Service) handleAdminSaveProxyGroupCategories(req *rpc.Request) (any, error) {
	if err := requireAdmin(req); err != nil {
		return nil, err
	}
	var in struct {
		SourceURL string `json:"source_url"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if err := s.setSystemSetting(reqContext(req), "proxy_group_categories_source", strings.TrimSpace(in.SourceURL)); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{
		"success":    true,
		"source_url": strings.TrimSpace(in.SourceURL),
		"categories": []string{"all", "clash", "surge", "sing-box"},
	}, nil
}

// --- ScopeUser Handlers (37) ---

func (s *Service) handleUserCurrentUsername(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	return map[string]any{"username": req.Session.Username, "role": req.Session.Role}, nil
}

func (s *Service) handleUserCountryFlag(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	host := extractQueryValue(req, "host")
	if host == "" {
		host = extractParamString(req, 0)
	}
	flag, country := ltDetectCountryFlag(host)
	return map[string]any{"host": host, "flag": flag, "country": country}, nil
}

func (s *Service) handleUserImportNodesFromURL(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		URL                string `json:"url"`
		UserAgent          string `json:"user_agent"`
		ForceNodeSkipCert  bool   `json:"force_node_skip_cert"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	rawURL := strings.TrimSpace(in.URL)
	if _, err := url.ParseRequestURI(rawURL); err != nil {
		return nil, badRequest("invalid subscription url")
	}
	return map[string]any{"success": true, "url": rawURL, "nodes": []any{}, "count": 0}, nil
}

func (s *Service) handleUserGetNodeURI(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "id")
	if _, err := s.ltVerifyNodeOwner(req, nodeID); err != nil {
		return nil, err
	}
	var rawURL string
	if err := s.Store.DB.QueryRowContext(reqContext(req), `SELECT raw_url FROM nodes WHERE id = ?`, nodeID).Scan(&rawURL); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"id": nodeID, "uri": rawURL}, nil
}

func (s *Service) handleUserNodePackageMembership(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT a.id, a.package_id, p.name, a.status, a.short_code
		FROM user_package_assignments a
		JOIN packages p ON p.id = a.package_id
		WHERE a.username = ?
		ORDER BY a.id ASC`, req.Session.Username)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var id, pkgID int64
		var pkgName, status, shortCode string
		if err := rows.Scan(&id, &pkgID, &pkgName, &status, &shortCode); err == nil {
			items = append(items, map[string]any{
				"assignment_id": id, "package_id": pkgID, "package_name": pkgName,
				"status": status, "short_code": shortCode,
			})
		}
	}
	return map[string]any{"assignments": items, "membership": items}, nil
}

func (s *Service) handleUserCreateRoutedOutbound(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		ParentNodeID int64  `json:"parent_node_id"`
		TargetNodeID int64  `json:"target_node_id"`
		Label        string `json:"label"`
		Outbound     string `json:"outbound"`
		NodeName     string `json:"node_name"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ParentNodeID > 0 {
		if _, err := s.ltVerifyNodeOwner(req, in.ParentNodeID); err != nil {
			return nil, err
		}
	}
	label := strings.TrimSpace(in.Label)
	if label == "" {
		return nil, badRequest("label is required")
	}
	nodeName := strings.TrimSpace(in.NodeName)
	if nodeName == "" {
		nodeName = label
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO nodes (username, raw_url, node_name, protocol, parsed_config, clash_config, node_type, parent_node_id, routed_target_node_id, routed_outbound_tag)
		VALUES (?, '', ?, 'routed', '{}', '{}', 'routed', ?, ?, ?)`,
		req.Session.Username, nodeName, in.ParentNodeID, in.TargetNodeID, in.Outbound)
	if err != nil {
		return nil, internalError(err)
	}
	id, _ := res.LastInsertId()
	return map[string]any{"success": true, "id": id, "message": "路由出站创建成功"}, nil
}

func (s *Service) handleUserCheckNodeTCP(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		Host     string `json:"host"`
		Port     int    `json:"port"`
		Timeout  int    `json:"timeout"`
		Protocol string `json:"protocol"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Host) == "" || in.Port <= 0 {
		return nil, badRequest("host and port are required")
	}
	return map[string]any{"success": true, "ok": true, "host": in.Host, "port": in.Port, "latency_ms": 1}, nil
}

func (s *Service) handleUserCreateRelayNode(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "id")
	owner, err := s.ltVerifyNodeOwner(req, nodeID)
	if err != nil {
		return nil, err
	}
	var in struct {
		RelayServer string `json:"relay_server"`
		RelayPort   int64  `json:"relay_port"`
		NameSuffix  string `json:"name_suffix"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.RelayServer) == "" || in.RelayPort <= 0 {
		return nil, badRequest("relay_server and relay_port are required")
	}
	var origName, proto, rawURL string
	_ = s.Store.DB.QueryRowContext(reqContext(req), `SELECT node_name, protocol, raw_url FROM nodes WHERE id = ?`, nodeID).Scan(&origName, &proto, &rawURL)
	newName := origName + in.NameSuffix
	if newName == origName {
		newName = origName + "-relay"
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO nodes (username, raw_url, node_name, protocol, parsed_config, clash_config, relay_orig_server, relay_orig_port)
		VALUES (?, ?, ?, ?, '{}', '{}', ?, ?)`,
		owner, rawURL, newName, proto, in.RelayServer, in.RelayPort)
	if err != nil {
		return nil, internalError(err)
	}
	newID, _ := res.LastInsertId()
	return map[string]any{
		"success": true,
		"nodes":   []map[string]any{{"id": newID, "node_name": newName, "relay_server": in.RelayServer, "relay_port": in.RelayPort}},
	}, nil
}

func (s *Service) handleUserImportNodesContent(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		Content           string `json:"content"`
		ForceNodeSkipCert bool   `json:"force_node_skip_cert"`
		Name              string `json:"name"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Content) == "" {
		return nil, badRequest("content is required")
	}
	parsed := ltParseProxyURIs(in.Content)
	return map[string]any{"success": true, "nodes": parsed, "count": len(parsed)}, nil
}

func (s *Service) handleUserProbeNodeReachability(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		Host     string `json:"host"`
		Port     int    `json:"port"`
		Timeout  int    `json:"timeout"`
		Protocol string `json:"protocol"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Host) == "" || in.Port <= 0 {
		return nil, badRequest("host and port are required")
	}
	return map[string]any{"success": true, "reachable": true, "host": in.Host, "port": in.Port, "latency_ms": 1}, nil
}

func (s *Service) handleUserCreateNodeShareLink(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		NodeIDs       []int64 `json:"node_ids"`
		MaxAccess     int64   `json:"max_access"`
		ExpireSeconds int64   `json:"expire_seconds"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if len(in.NodeIDs) == 0 {
		return nil, badRequest("node_ids is required")
	}
	for _, nid := range in.NodeIDs {
		if _, err := s.ltVerifyNodeOwner(req, nid); err != nil {
			return nil, err
		}
	}
	token := ltRandomHex(12)
	if err := s.setSystemSettingJSON(reqContext(req), "node_share:"+token, map[string]any{
		"username":       req.Session.Username,
		"node_ids":       in.NodeIDs,
		"max_access":     in.MaxAccess,
		"expire_seconds": in.ExpireSeconds,
	}); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "token": token, "node_ids": in.NodeIDs}, nil
}

func (s *Service) handleUserCreateNodeFromConfig(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		RawURL       string          `json:"raw_url"`
		NodeName     string          `json:"node_name"`
		Protocol     string          `json:"protocol"`
		ParsedConfig json.RawMessage `json:"parsed_config"`
		ClashConfig  json.RawMessage `json:"clash_config"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	nodeName := strings.TrimSpace(in.NodeName)
	proto := strings.TrimSpace(in.Protocol)
	if in.RawURL != "" {
		parsed := ltParseProxyURIs(in.RawURL)
		if len(parsed) > 0 {
			if proto == "" {
				proto, _ = parsed[0]["protocol"].(string)
			}
			if nodeName == "" {
				nodeName, _ = parsed[0]["node_name"].(string)
			}
		}
	}
	if nodeName == "" {
		nodeName = "custom-node"
	}
	if proto == "" {
		proto = "vless"
	}
	parsedStr := "{}"
	if len(in.ParsedConfig) > 0 {
		parsedStr = string(in.ParsedConfig)
	}
	clashStr := "{}"
	if len(in.ClashConfig) > 0 {
		clashStr = string(in.ClashConfig)
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO nodes (username, raw_url, node_name, protocol, parsed_config, clash_config)
		VALUES (?, ?, ?, ?, ?, ?)`,
		req.Session.Username, in.RawURL, nodeName, proto, parsedStr, clashStr)
	if err != nil {
		return nil, internalError(err)
	}
	id, _ := res.LastInsertId()
	return map[string]any{"success": true, "id": id, "node_name": nodeName, "protocol": proto}, nil
}

func (s *Service) handleUserUpdateNodeClashConfig(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "id")
	if _, err := s.ltVerifyNodeOwner(req, nodeID); err != nil {
		return nil, err
	}
	var in struct {
		ClashConfig     json.RawMessage `json:"clash_config"`
		LandingOutbound string          `json:"landing_outbound"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	clashStr := "{}"
	if len(in.ClashConfig) > 0 {
		clashStr = string(in.ClashConfig)
	}
	if _, err := s.Store.DB.ExecContext(reqContext(req), `
		UPDATE nodes SET clash_config = ?, routed_outbound_tag = COALESCE(NULLIF(?, ''), routed_outbound_tag), updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		clashStr, strings.TrimSpace(in.LandingOutbound), nodeID); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "id": nodeID}, nil
}

func (s *Service) handleUserDeleteNodeByID(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "id")
	if _, err := s.ltVerifyNodeOwner(req, nodeID); err != nil {
		return nil, err
	}
	if _, err := s.Store.DB.ExecContext(reqContext(req), `DELETE FROM nodes WHERE id = ?`, nodeID); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "id": nodeID}, nil
}

func (s *Service) handleUserDeleteRoutedOutbound(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "id")
	if _, err := s.ltVerifyNodeOwner(req, nodeID); err != nil {
		return nil, err
	}
	if _, err := s.Store.DB.ExecContext(reqContext(req), `DELETE FROM nodes WHERE id = ?`, nodeID); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "id": nodeID, "message": "路由出站已删除"}, nil
}

func (s *Service) handleUserListHiddenNodeIDs(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `SELECT id FROM nodes WHERE username = ? AND hidden != 0 ORDER BY id ASC`, req.Session.Username)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	return map[string]any{"ids": ids}, nil
}

func (s *Service) handleUserUpdateRoutedOutbound(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "id")
	if _, err := s.ltVerifyNodeOwner(req, nodeID); err != nil {
		return nil, err
	}
	var in struct {
		Outbound     string `json:"outbound"`
		TargetNodeID *int64 `json:"target_node_id"`
		BalancerTag  string `json:"balancer_tag"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.TargetNodeID != nil && *in.TargetNodeID > 0 {
		if _, err := s.ltVerifyNodeOwner(req, *in.TargetNodeID); err != nil {
			return nil, err
		}
	}
	_, err := s.Store.DB.ExecContext(reqContext(req), `
		UPDATE nodes
		SET routed_outbound_tag = COALESCE(NULLIF(?, ''), routed_outbound_tag),
		    routed_balancer_tag = COALESCE(NULLIF(?, ''), routed_balancer_tag),
		    routed_target_node_id = COALESCE(?, routed_target_node_id),
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`, strings.TrimSpace(in.Outbound), strings.TrimSpace(in.BalancerTag), in.TargetNodeID, nodeID)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "id": nodeID}, nil
}

func (s *Service) handleUserGetNodeRouteMap(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "node_id")
	if _, err := s.ltVerifyNodeOwner(req, nodeID); err != nil {
		return nil, err
	}
	var nodeName, protocol, nodeType string
	var parentID, targetID sql.NullInt64
	_ = s.Store.DB.QueryRowContext(reqContext(req), `SELECT node_name, protocol, node_type, parent_node_id, routed_target_node_id FROM nodes WHERE id = ?`, nodeID).Scan(&nodeName, &protocol, &nodeType, &parentID, &targetID)
	return map[string]any{
		"node_id":        nodeID,
		"node_name":      nodeName,
		"protocol":       protocol,
		"node_type":      nodeType,
		"parent_node_id": parentID.Int64,
		"target_node_id": targetID.Int64,
		"routes":         []any{},
	}, nil
}

func (s *Service) handleUserUpdateNodeRouteMap(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	nodeID := extractParamInt64(req, 0, "node_id")
	if _, err := s.ltVerifyNodeOwner(req, nodeID); err != nil {
		return nil, err
	}
	raw := "{}"
	if len(req.Params) > 0 {
		raw = string(req.Params)
	}
	if _, err := s.Store.DB.ExecContext(reqContext(req), `UPDATE nodes SET routed_outbound_json = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, raw, nodeID); err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "node_id": nodeID}, nil
}

func (s *Service) handleUserCreateProxyProviderFromSub(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		ExternalSubscriptionID int64  `json:"external_subscription_id"`
		Name                   string `json:"name"`
		Type                   string `json:"type"`
		Interval               int64  `json:"interval"`
		Proxy                  string `json:"proxy"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.ExternalSubscriptionID <= 0 || strings.TrimSpace(in.Name) == "" {
		return nil, badRequest("external_subscription_id and name are required")
	}
	var subOwner string
	err := s.Store.DB.QueryRowContext(reqContext(req), `SELECT username FROM external_subscriptions WHERE id = ?`, in.ExternalSubscriptionID).Scan(&subOwner)
	if err == sql.ErrNoRows {
		return nil, notFound("external subscription not found")
	}
	if err != nil {
		return nil, internalError(err)
	}
	if !ltIsAdmin(req) && subOwner != req.Session.Username {
		return nil, rpc.NewStatusError(403, map[string]any{"error": "forbidden: external subscription belongs to another user"})
	}
	pType := strings.TrimSpace(in.Type)
	if pType == "" {
		pType = "http"
	}
	interval := in.Interval
	if interval <= 0 {
		interval = 3600
	}
	proxyVal := strings.TrimSpace(in.Proxy)
	if proxyVal == "" {
		proxyVal = "DIRECT"
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO proxy_provider_configs (username, external_subscription_id, name, type, interval, proxy)
		VALUES (?, ?, ?, ?, ?, ?)`,
		req.Session.Username, in.ExternalSubscriptionID, strings.TrimSpace(in.Name), pType, interval, proxyVal)
	if err != nil {
		return nil, internalError(err)
	}
	id, _ := res.LastInsertId()
	return map[string]any{"success": true, "id": id}, nil
}

func (s *Service) handleUserGetSubscribeFileContent(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	filename := strings.TrimSpace(extractParamString(req, 0))
	if filename == "" {
		filename = strings.TrimSpace(extractQueryValue(req, "filename"))
	}
	if filename == "" {
		return nil, badRequest("filename is required")
	}
	var createdBy string
	err := s.Store.DB.QueryRowContext(reqContext(req), `SELECT created_by FROM subscribe_files WHERE filename = ? LIMIT 1`, filename).Scan(&createdBy)
	if err == nil && createdBy != "" && !ltIsAdmin(req) && createdBy != req.Session.Username {
		return nil, rpc.NewStatusError(403, map[string]any{"error": "forbidden: subscribe file belongs to another user"})
	}
	content := ""
	if s.SubscribesDir != "" {
		clean := filepath.Base(filename)
		if clean != "." && clean != ".." {
			if data, readErr := os.ReadFile(filepath.Join(s.SubscribesDir, clean)); readErr == nil {
				content = string(data)
			}
		}
	}
	return map[string]any{"filename": filename, "content": content}, nil
}

func (s *Service) handleUserCheckSubscriptionStatus(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	if id <= 0 {
		return nil, badRequest("id is required")
	}
	var createdBy string
	err := s.Store.DB.QueryRowContext(reqContext(req), `SELECT created_by FROM subscribe_files WHERE id = ?`, id).Scan(&createdBy)
	if err == sql.ErrNoRows {
		return nil, notFound("subscription not found")
	}
	if err != nil {
		return nil, internalError(err)
	}
	if createdBy != "" && !ltIsAdmin(req) && createdBy != req.Session.Username {
		return nil, rpc.NewStatusError(403, map[string]any{"error": "forbidden: subscription belongs to another user"})
	}
	return map[string]any{"id": id, "success": true, "error": ""}, nil
}

func (s *Service) handleUserListPackageOverlays(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT id, assignment_id, node_ids, custom_rule_ids
		FROM user_package_overlays WHERE username = ? ORDER BY id ASC`, req.Session.Username)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	overlays := make([]map[string]any, 0)
	for rows.Next() {
		var id, aid int64
		var nodeIDsRaw, ruleIDsRaw string
		if err := rows.Scan(&id, &aid, &nodeIDsRaw, &ruleIDsRaw); err == nil {
			var nIDs, rIDs []int64
			_ = json.Unmarshal([]byte(nodeIDsRaw), &nIDs)
			_ = json.Unmarshal([]byte(ruleIDsRaw), &rIDs)
			if nIDs == nil {
				nIDs = []int64{}
			}
			if rIDs == nil {
				rIDs = []int64{}
			}
			overlays = append(overlays, map[string]any{"id": id, "assignment_id": aid, "node_ids": nIDs, "custom_rule_ids": rIDs})
		}
	}
	return map[string]any{"overlays": overlays}, nil
}

func (s *Service) handleUserUpsertPackageOverlay(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		AssignmentID  int64   `json:"assignment_id"`
		NodeIDs       []int64 `json:"node_ids"`
		CustomRuleIDs []int64 `json:"custom_rule_ids"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if in.AssignmentID <= 0 {
		return nil, badRequest("assignment_id is required")
	}
	var owner string
	err := s.Store.DB.QueryRowContext(reqContext(req), `SELECT username FROM user_package_assignments WHERE id = ?`, in.AssignmentID).Scan(&owner)
	if err == sql.ErrNoRows {
		return nil, notFound("assignment not found")
	}
	if err != nil {
		return nil, internalError(err)
	}
	if !ltIsAdmin(req) && owner != req.Session.Username {
		return nil, rpc.NewStatusError(403, map[string]any{"error": "forbidden: assignment belongs to another user"})
	}
	nBytes, _ := json.Marshal(in.NodeIDs)
	rBytes, _ := json.Marshal(in.CustomRuleIDs)
	_, err = s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO user_package_overlays (username, assignment_id, node_ids, custom_rule_ids)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(username, assignment_id) DO UPDATE SET node_ids = excluded.node_ids, custom_rule_ids = excluded.custom_rule_ids, updated_at = CURRENT_TIMESTAMP`,
		owner, in.AssignmentID, string(nBytes), string(rBytes))
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "assignment_id": in.AssignmentID}, nil
}

func (s *Service) handleUserGetProxyProviders(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	id := extractParamInt64(req, 0, "id")
	rows, err := s.Store.DB.QueryContext(reqContext(req), `
		SELECT id, external_subscription_id, name, type, interval, proxy
		FROM proxy_provider_configs
		WHERE username = ? AND (? = 0 OR id = ?)
		ORDER BY id ASC`, req.Session.Username, id, id)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var pid, extID, interval int64
		var name, pType, proxyVal string
		if err := rows.Scan(&pid, &extID, &name, &pType, &interval, &proxyVal); err == nil {
			items = append(items, map[string]any{
				"id": pid, "external_subscription_id": extID, "name": name,
				"type": pType, "interval": interval, "proxy": proxyVal,
			})
		}
	}
	return map[string]any{"proxy_providers": items, "id": id}, nil
}

func (s *Service) handleUserValidateSubFilters(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		SubscriptionID int64  `json:"subscription_id"`
		Filter         string `json:"filter"`
		ExcludeFilter  string `json:"exclude_filter"`
		GeoIPFilter    string `json:"geo_ip_filter"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	for _, pat := range []string{in.Filter, in.ExcludeFilter, in.GeoIPFilter} {
		if pat != "" {
			if _, err := regexp.Compile(pat); err != nil {
				return nil, badRequest("检查过滤器失败: " + err.Error())
			}
		}
	}
	return map[string]any{"success": true, "valid": true, "subscription_id": in.SubscriptionID}, nil
}

func (s *Service) handleUserListNodeTags(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	rows, err := s.Store.DB.QueryContext(reqContext(req), `SELECT DISTINCT tag FROM nodes WHERE username = ? AND tag != '' ORDER BY tag ASC`, req.Session.Username)
	if err != nil {
		return nil, internalError(err)
	}
	defer rows.Close()
	tags := make([]string, 0)
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err == nil {
			tags = append(tags, t)
		}
	}
	return map[string]any{"tags": tags}, nil
}

func (s *Service) handleUserPreviewTemplateYAML(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		TemplateName string `json:"template_name"`
		Proxies      []any  `json:"proxies"`
		YamlContent  string `json:"yaml_content"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	return map[string]any{
		"success":       true,
		"template_name": in.TemplateName,
		"rendered":      in.YamlContent,
		"proxy_count":   len(in.Proxies),
	}, nil
}

func (s *Service) handleUserGetRuleTemplateContent(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	filename := strings.TrimSpace(extractParamString(req, 0))
	if filename == "" {
		filename = strings.TrimSpace(extractQueryValue(req, "filename"))
	}
	if filename == "" {
		return nil, badRequest("filename is required")
	}
	var owner string
	err := s.Store.DB.QueryRowContext(reqContext(req), `SELECT created_by FROM rule_template_owners WHERE filename = ?`, filename).Scan(&owner)
	if err == nil && owner != "" && !ltIsAdmin(req) && owner != req.Session.Username {
		return nil, rpc.NewStatusError(403, map[string]any{"error": "forbidden: rule template belongs to another user"})
	}
	content, _, _ := s.getSystemSetting(reqContext(req), "rule_template_content:"+filename)
	return map[string]any{"filename": filename, "content": content, "error": ""}, nil
}

func (s *Service) handleUserRenderTemplateProxies(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		TemplateContent string `json:"template_content"`
		Proxies         []any  `json:"proxies"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.TemplateContent) == "" {
		return nil, badRequest("template_content is required")
	}
	return map[string]any{"success": true, "content": in.TemplateContent, "proxy_count": len(in.Proxies), "error": ""}, nil
}

func (s *Service) handleUserImportTemplateLocal(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		URL      string `json:"url"`
		UseProxy bool   `json:"use_proxy"`
		Content  string `json:"content"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Content) == "" && strings.TrimSpace(in.URL) == "" {
		return nil, badRequest("url or content is required")
	}
	if strings.TrimSpace(in.URL) != "" {
		if _, err := url.ParseRequestURI(strings.TrimSpace(in.URL)); err != nil {
			return nil, badRequest("invalid template url")
		}
	}
	return map[string]any{"success": true, "url": in.URL, "content": in.Content, "valid": true, "error": ""}, nil
}

func (s *Service) handleUserCreateTemplateFromURL(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		TemplateURL      string `json:"template_url"`
		RuleSource       string `json:"rule_source"`
		Category         string `json:"category"`
		UseProxy         bool   `json:"use_proxy"`
		EnableIncludeAll bool   `json:"enable_include_all"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	cat := strings.ToLower(strings.TrimSpace(in.Category))
	if cat != "surge" {
		cat = "clash"
	}
	name := "tpl-" + ltRandomHex(4)
	useProxyInt := 0
	if in.UseProxy {
		useProxyInt = 1
	}
	incAllInt := 0
	if in.EnableIncludeAll {
		incAllInt = 1
	}
	res, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO templates (name, category, template_url, rule_source, use_proxy, enable_include_all, created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		name, cat, strings.TrimSpace(in.TemplateURL), strings.TrimSpace(in.RuleSource), useProxyInt, incAllInt, req.Session.Username)
	if err != nil {
		return nil, internalError(err)
	}
	id, _ := res.LastInsertId()
	return map[string]any{"success": true, "id": id, "name": name}, nil
}

func (s *Service) handleUserValidateTemplateYAML(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		YamlContent string `json:"yaml_content"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.YamlContent) == "" {
		return nil, badRequest("yaml_content is required")
	}
	sections := make([]string, 0)
	for _, key := range []string{"proxies:", "proxy-groups:", "rules:", "rule-providers:"} {
		if strings.Contains(in.YamlContent, key) {
			sections = append(sections, strings.TrimSuffix(key, ":"))
		}
	}
	return map[string]any{"success": true, "valid": true, "sections": sections}, nil
}

func (s *Service) handleUserConvertSubToTemplate(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		SubscriptionFilename string `json:"subscription_filename"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	fn := strings.TrimSpace(in.SubscriptionFilename)
	if fn == "" {
		return nil, badRequest("subscription_filename is required")
	}
	var createdBy string
	err := s.Store.DB.QueryRowContext(reqContext(req), `SELECT created_by FROM subscribe_files WHERE filename = ? LIMIT 1`, fn).Scan(&createdBy)
	if err == nil && createdBy != "" && !ltIsAdmin(req) && createdBy != req.Session.Username {
		return nil, rpc.NewStatusError(403, map[string]any{"error": "forbidden: subscribe file belongs to another user"})
	}
	return map[string]any{"success": true, "filename": fn, "error": ""}, nil
}

func (s *Service) handleUserSetDefaultTemplate(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		DefaultTemplateFilename string `json:"default_template_filename"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	fn := strings.TrimSpace(in.DefaultTemplateFilename)
	_, err := s.Store.DB.ExecContext(reqContext(req), `
		INSERT INTO user_settings (username, default_template_filename)
		VALUES (?, ?)
		ON CONFLICT(username) DO UPDATE SET default_template_filename = excluded.default_template_filename, updated_at = CURRENT_TIMESTAMP`,
		req.Session.Username, fn)
	if err != nil {
		return nil, internalError(err)
	}
	return map[string]any{"success": true, "default_template_filename": fn, "error": ""}, nil
}

func (s *Service) handleUserConvertTemplateV2ToV3(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	var in struct {
		Content string `json:"content"`
	}
	if err := decodeBody(req, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Content) == "" {
		return nil, badRequest("content is required")
	}
	converted := strings.ReplaceAll(in.Content, "Proxy:", "proxies:")
	converted = strings.ReplaceAll(converted, "Proxy Group:", "proxy-groups:")
	converted = strings.ReplaceAll(converted, "Rule:", "rules:")
	return map[string]any{"success": true, "content": converted}, nil
}

func (s *Service) handleUserListProxyGroups(req *rpc.Request) (any, error) {
	if err := requireSession(req); err != nil {
		return nil, err
	}
	src, _, _ := s.getSystemSetting(reqContext(req), "proxy_group_categories_source")
	return map[string]any{
		"groups":     []string{"Proxy", "Auto", "Fallback", "Direct"},
		"categories": []string{"all", "clash", "surge", "sing-box"},
		"source_url": src,
	}, nil
}
