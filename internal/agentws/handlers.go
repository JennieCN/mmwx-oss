package agentws

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"mmwx-oss/internal/ops"
)

const (
	// MinRPCTimeoutMs is the minimum timeout enforced on CallAgent RPCs (SPEC-8).
	MinRPCTimeoutMs int64 = 1000
)

var (
	ErrNotConnected       = errors.New("ws not connected")
	ErrRPCCapability      = errors.New("agent does not advertise rpc capability")
	ErrStreamCapability   = errors.New("agent does not advertise stream capability")
	ErrRedactedToken      = errors.New("agent_token is a redacted placeholder; provision a real token")
	ErrInvalidToken       = errors.New("Invalid token")
	ErrTokenConflict      = errors.New("token conflict: another agent is using this token; each server must have a unique agent_token")
	ErrEncryptionRequired = errors.New("Encryption required")
)

func (s *Server) dispatchFrame(ctx context.Context, conn *AgentConn, frame WSFrame) {
	switch frame.Type {
	case FrameKeyExchange:
		var p KeyExchangePayload
		if err := json.Unmarshal(frame.Payload, &p); err != nil {
			log.Printf("[Remote WS] invalid key_exchange from %s: %v", conn.ClientIP, err)
			return
		}
		s.handleKeyExchange(conn, p)

	case FrameAuth:
		var p AuthPayload
		if err := json.Unmarshal(frame.Payload, &p); err != nil {
			s.rateLimiter.RecordFailure(conn.ClientIP)
			_ = conn.sendAuthFailure("Invalid auth payload")
			_ = conn.Close()
			return
		}
		s.handleAuth(ctx, conn, p)

	case FramePing:
		s.handlePing(conn)

	default:
		if !conn.IsAuthenticated() {
			log.Printf("[Remote WS] unauthenticated frame %q from %s ignored", frame.Type, conn.ClientIP)
			return
		}
	}

	switch frame.Type {
	case FrameKeyExchange, FrameAuth, FramePing:
		// Already handled above.
	case FrameTraffic:
		var p TrafficPayload
		if err := json.Unmarshal(frame.Payload, &p); err != nil {
			log.Printf("[Remote WS] invalid traffic from %s: %v", conn.ServerName, err)
			return
		}
		s.handleTraffic(ctx, conn, p)

	case FrameHeartbeat:
		var p HeartbeatPayload
		if err := json.Unmarshal(frame.Payload, &p); err != nil {
			log.Printf("[Remote WS] invalid heartbeat from %s: %v", conn.ServerName, err)
			return
		}
		s.handleHeartbeat(ctx, conn, p)

	case FrameSpeed:
		var p SpeedPayload
		if err := json.Unmarshal(frame.Payload, &p); err != nil {
			log.Printf("[Remote WS] invalid speed from %s: %v", conn.ServerName, err)
			return
		}
		s.handleSpeed(ctx, conn, p)

	case FrameCertUpdate:
		var p CertUpdatePayload
		if err := json.Unmarshal(frame.Payload, &p); err != nil {
			log.Printf("[Remote WS] invalid cert_update from %s: %v", conn.ServerName, err)
			return
		}
		s.handleCertUpdate(ctx, conn, p)

	case FrameRPCReply:
		var p RPCReplyPayload
		if err := json.Unmarshal(frame.Payload, &p); err != nil {
			log.Printf("[Remote WS] invalid rpc_reply from %s: %v", conn.ServerName, err)
			return
		}
		s.handleRPCReply(conn, p)

	case FrameRPCStreamData:
		var p RPCStreamDataPayload
		if err := json.Unmarshal(frame.Payload, &p); err != nil {
			log.Printf("[Remote WS] invalid rpc_stream_data from %s: %v", conn.ServerName, err)
			return
		}
		s.handleRPCStreamData(conn, p)

	case FrameScanResult:
		var p ScanResultPayload
		if err := json.Unmarshal(frame.Payload, &p); err != nil {
			log.Printf("[Remote WS] invalid scan_result from %s: %v", conn.ServerName, err)
			return
		}
		s.handleScanResult(ctx, conn, p)

	case FrameDomainLatencyResult:
		var p DomainLatencyResultPayload
		if err := json.Unmarshal(frame.Payload, &p); err != nil {
			log.Printf("[Remote WS] invalid domain_latency_result from %s: %v", conn.ServerName, err)
			return
		}
		s.handleDomainLatencyResult(conn, p)

	case FrameAgentLeaseAck:
		var p AgentLeaseAckPayload
		if err := json.Unmarshal(frame.Payload, &p); err != nil {
			log.Printf("[Remote WS] invalid agent_lease_ack from %s: %v", conn.ServerName, err)
			return
		}
		s.handleAgentLeaseAck(conn, p)

	case FrameLimiterConfigAck:
		var p LimiterConfigAckPayload
		if err := json.Unmarshal(frame.Payload, &p); err != nil {
			log.Printf("[Remote WS] invalid limiter_config_ack from %s: %v", conn.ServerName, err)
			return
		}
		s.handleLimiterConfigAck(conn, p)

	default:
		log.Printf("[Remote WS] unknown frame type %q from %s", frame.Type, conn.ServerName)
	}
}

func (s *Server) handleKeyExchange(conn *AgentConn, p KeyExchangePayload) {
	agentPub, err := base64.StdEncoding.DecodeString(strings.TrimSpace(p.AgentEphemeralPub))
	if err != nil || len(agentPub) != 32 {
		log.Printf("[Remote WS] invalid key_exchange pubkey from %s", conn.ClientIP)
		_ = conn.sendPlainFrame(FrameAuthResult, AuthResultPayload{
			Success: false,
			Message: "Invalid key_exchange public key",
		})
		_ = conn.Close()
		return
	}

	masterPub, err := conn.ws.enableCipher(agentPub)
	if err != nil {
		log.Printf("[Remote WS] key_exchange failed from %s: %v", conn.ClientIP, err)
		_ = conn.Close()
		return
	}

	resp := KeyExchangeRespPayload{
		MasterEphemeralPub: base64.StdEncoding.EncodeToString(masterPub),
	}
	if len(s.SigningPrivKey) == ed25519.PrivateKeySize {
		sig := ed25519.Sign(s.SigningPrivKey, masterPub)
		resp.Signature = base64.StdEncoding.EncodeToString(sig)
	}

	if err := conn.sendPlainFrame(FrameKeyExchangeResp, resp); err != nil {
		log.Printf("[Remote WS] send key_exchange_resp failed to %s: %v", conn.ClientIP, err)
		_ = conn.Close()
	}
}

func (s *Server) handleAuth(ctx context.Context, conn *AgentConn, p AuthPayload) {
	if s.RequireEncryption && !conn.ws.hasCipher() {
		s.rateLimiter.RecordFailure(conn.ClientIP)
		_ = conn.sendAuthFailure(ErrEncryptionRequired.Error())
		_ = conn.Close()
		return
	}

	token := strings.TrimSpace(p.Token)
	if token == "" {
		s.rateLimiter.RecordFailure(conn.ClientIP)
		_ = conn.sendAuthFailure(ErrInvalidToken.Error())
		_ = conn.Close()
		return
	}
	if IsRedactedToken(token) {
		s.rateLimiter.RecordFailure(conn.ClientIP)
		_ = conn.sendAuthFailure(ErrRedactedToken.Error())
		_ = conn.Close()
		return
	}
	if s.db == nil {
		_ = conn.sendAuthFailure("Database not configured")
		_ = conn.Close()
		return
	}

	var serverID int64
	var serverName, dbAgentToken string
	err := s.db.QueryRowContext(
		ctx,
		`SELECT id, name, agent_token FROM remote_servers WHERE agent_token = ? LIMIT 1`,
		token,
	).Scan(&serverID, &serverName, &dbAgentToken)
	if err != nil {
		s.rateLimiter.RecordFailure(conn.ClientIP)
		_ = conn.sendAuthFailure(ErrInvalidToken.Error())
		_ = conn.Close()
		return
	}
	if IsRedactedToken(dbAgentToken) {
		s.rateLimiter.RecordFailure(conn.ClientIP)
		_ = conn.sendAuthFailure(ErrRedactedToken.Error())
		_ = conn.Close()
		return
	}

	// Single-IP token lock: reject if another active connection from a different IP holds this serverID.
	if existing, ok := s.getConn(serverID); ok && existing != conn {
		if existing.ClientIP != conn.ClientIP {
			s.rateLimiter.RecordFailure(conn.ClientIP)
			_ = conn.sendAuthFailure(ErrTokenConflict.Error())
			_ = conn.Close()
			return
		}
		// Same IP reconnecting: replace old connection.
		_ = existing.Close()
	}

	sameHost := 0
	if p.SameHostAsMaster != nil && *p.SameHostAsMaster {
		sameHost = 1
	}
	warpInstalled := 0
	if p.WarpInstalled {
		warpInstalled = 1
	}
	xrayMode := strings.TrimSpace(p.XrayMode)
	if xrayMode == "" {
		xrayMode = "external"
	}

	if _, err := s.db.ExecContext(ctx, `
		UPDATE remote_servers
		SET status = 'connected',
		    last_heartbeat = CURRENT_TIMESTAMP,
		    ip_address = CASE WHEN ip_address IS NULL OR ip_address = '' THEN ? ELSE ip_address END,
		    observed_ip = CASE WHEN ? <> '' THEN ? ELSE observed_ip END,
		    observed_ip_v6 = CASE WHEN ? <> '' THEN ? ELSE observed_ip_v6 END,
		    warp_installed = ?,
		    same_host_as_master = ?,
		    xray_mode = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		conn.ClientIP,
		p.PublicIPv4, p.PublicIPv4,
		p.PublicIPv6, p.PublicIPv6,
		warpInstalled,
		sameHost,
		xrayMode,
		serverID,
	); err != nil {
		log.Printf("[Remote WS] update remote_servers on auth failed: %v", err)
	}

	conn.setAuthenticated(serverID, serverName, p)
	s.registerConn(conn)
	s.rateLimiter.Reset(conn.ClientIP)

	if err := conn.sendFrame(FrameAuthResult, AuthResultPayload{
		Success: true,
		Message: "Authenticated",
	}); err != nil {
		log.Printf("[Remote WS] send auth_result failed to %s: %v", serverName, err)
	}
}

func (s *Server) handleTraffic(ctx context.Context, conn *AgentConn, p TrafficPayload) {
	if s.opsSvc != nil && p.Stats != nil {
		items := extractNodeTrafficItems(p.Stats)
		if len(items) > 0 {
			if err := s.opsSvc.UpsertNodeTrafficBatch(ctx, conn.ServerID, items); err != nil {
				log.Printf("[Remote WS] UpsertNodeTrafficBatch for %s failed: %v", conn.ServerName, err)
			}
		}
	}

	if s.db != nil && (p.UploadSpeed != nil || p.DownloadSpeed != nil) {
		var up, down int64
		if p.UploadSpeed != nil {
			up = *p.UploadSpeed
		}
		if p.DownloadSpeed != nil {
			down = *p.DownloadSpeed
		}
		_, _ = s.db.ExecContext(ctx, `
			UPDATE remote_servers
			SET current_upload_speed = ?, current_download_speed = ?, speed_updated_at = CURRENT_TIMESTAMP
			WHERE id = ?`,
			up, down, conn.ServerID,
		)
	}

	if s.db != nil && len(p.AutoLimitEvents) > 0 {
		if tx, err := s.db.BeginTx(ctx, nil); err == nil {
			stmt, prepErr := tx.PrepareContext(ctx, `
				INSERT INTO auto_limit_events (
					server_id, server_name, username, email, event, rule, metric,
					observed, threshold, action, value, until_unix, reason, ts_unix
				) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
			if prepErr == nil {
				for _, ev := range p.AutoLimitEvents {
					ts := ev.Timestamp
					if ts == 0 {
						ts = s.now().Unix()
					}
					_, _ = stmt.ExecContext(ctx,
						conn.ServerID, conn.ServerName, ev.Username, ev.Email, ev.Event, ev.Rule, ev.Metric,
						ev.Observed, ev.Threshold, ev.Action, ev.Value, ev.Until, ev.Reason, ts,
					)
				}
				_ = stmt.Close()
				_ = tx.Commit()
			} else {
				_ = tx.Rollback()
			}
		}
	}
}

func extractNodeTrafficItems(stats *TrafficStats) []ops.NodeTrafficItem {
	if stats == nil {
		return nil
	}
	items := make([]ops.NodeTrafficItem, 0, len(stats.Inbounds)+len(stats.Outbounds)+len(stats.Nodes))
	for tag, c := range stats.Inbounds {
		if tag == "" {
			continue
		}
		items = append(items, ops.NodeTrafficItem{
			Tag:      tag,
			Type:     "inbound",
			Uplink:   c.Uplink,
			Downlink: c.Downlink,
		})
	}
	for tag, c := range stats.Outbounds {
		if tag == "" {
			continue
		}
		items = append(items, ops.NodeTrafficItem{
			Tag:      tag,
			Type:     "outbound",
			Uplink:   c.Uplink,
			Downlink: c.Downlink,
		})
	}
	for _, n := range stats.Nodes {
		if n.Tag == "" || (n.Type != "inbound" && n.Type != "outbound") {
			continue
		}
		items = append(items, ops.NodeTrafficItem{
			Tag:      n.Tag,
			Type:     n.Type,
			Uplink:   n.Uplink,
			Downlink: n.Downlink,
		})
	}
	return items
}

func (s *Server) handleHeartbeat(ctx context.Context, conn *AgentConn, p HeartbeatPayload) {
	if s.db != nil {
		warpInstalled := 0
		if p.WarpInstalled {
			warpInstalled = 1
		}
		sameHost := 0
		if p.SameHostAsMaster != nil && *p.SameHostAsMaster {
			sameHost = 1
		}
		_, _ = s.db.ExecContext(ctx, `
			UPDATE remote_servers
			SET status = 'connected',
			    last_heartbeat = CURRENT_TIMESTAMP,
			    listen_port = CASE WHEN ? > 0 THEN ? ELSE listen_port END,
			    observed_ip = CASE WHEN ? <> '' THEN ? ELSE observed_ip END,
			    observed_ip_v6 = CASE WHEN ? <> '' THEN ? ELSE observed_ip_v6 END,
			    warp_installed = ?,
			    same_host_as_master = ?,
			    updated_at = CURRENT_TIMESTAMP
			WHERE id = ?`,
			p.ListenPort, p.ListenPort,
			p.PublicIPv4, p.PublicIPv4,
			p.PublicIPv6, p.PublicIPv6,
			warpInstalled,
			sameHost,
			conn.ServerID,
		)
	}

	ack := HeartbeatAckPayload{
		ServerTime:       s.now().Unix(),
		LeaseFeaturesRev: s.LeaseFeaturesRev,
	}
	if err := conn.sendFrame(FrameHeartbeatAck, ack); err != nil {
		log.Printf("[Remote WS] send heartbeat_ack to %s failed: %v", conn.ServerName, err)
	}
}

func (s *Server) handlePing(conn *AgentConn) {
	conn.touch(s.now())
	_ = conn.ws.SetReadDeadline(time.Now().Add(s.readTimeout))
	if err := conn.sendFrame(FramePong, nil); err != nil {
		log.Printf("[Remote WS] send pong to %s failed: %v", conn.ClientIP, err)
	}
}

func (s *Server) handleSpeed(ctx context.Context, conn *AgentConn, p SpeedPayload) {
	if s.db == nil {
		return
	}
	_, _ = s.db.ExecContext(ctx, `
		UPDATE remote_servers
		SET current_upload_speed = ?, current_download_speed = ?, speed_updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		p.UploadSpeed, p.DownloadSpeed, conn.ServerID,
	)
}

func (s *Server) handleCertUpdate(ctx context.Context, conn *AgentConn, p CertUpdatePayload) {
	if s.db == nil || p.CertID <= 0 {
		return
	}
	status := "failed"
	if p.Success {
		status = "valid"
	}
	_, _ = s.db.ExecContext(ctx, `
		UPDATE certificates
		SET status = ?,
		    cert_path = CASE WHEN ? <> '' THEN ? ELSE cert_path END,
		    key_path = CASE WHEN ? <> '' THEN ? ELSE key_path END,
		    cert_pem = CASE WHEN ? <> '' THEN ? ELSE cert_pem END,
		    key_pem = CASE WHEN ? <> '' THEN ? ELSE key_pem END,
		    message = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		status,
		p.CertPath, p.CertPath,
		p.KeyPath, p.KeyPath,
		p.CertPEM, p.CertPEM,
		p.KeyPEM, p.KeyPEM,
		p.Error,
		p.CertID,
	)
}

func (s *Server) handleRPCReply(conn *AgentConn, p RPCReplyPayload) {
	v, ok := conn.pendingRPC.Load(p.RequestID)
	if !ok {
		log.Printf("[Remote WS] rpc_reply with unknown/expired request_id=%s", p.RequestID)
		return
	}
	switch ch := v.(type) {
	case chan RPCReplyPayload:
		select {
		case ch <- p:
		default:
			log.Printf("[Remote WS] rpc_reply dropped (channel full) for request_id=%s", p.RequestID)
		}
	case chan rpcStreamMsg:
		select {
		case ch <- rpcStreamMsg{done: true, reply: p}:
		default:
			log.Printf("[Remote WS] rpc_reply stream dropped (channel full) for request_id=%s", p.RequestID)
		}
	}
}

func (s *Server) handleRPCStreamData(conn *AgentConn, p RPCStreamDataPayload) {
	v, ok := conn.pendingRPC.Load(p.RequestID)
	if !ok {
		log.Printf("[Remote WS] rpc_stream_data with unknown/expired request_id=%s", p.RequestID)
		return
	}
	if ch, ok := v.(chan rpcStreamMsg); ok {
		select {
		case ch <- rpcStreamMsg{data: p.Data}:
		default:
			log.Printf("[Remote WS] rpc_stream_data dropped (channel full) for request_id=%s", p.RequestID)
		}
	}
}

func (s *Server) handleScanResult(ctx context.Context, conn *AgentConn, p ScanResultPayload) {
	if s.db == nil {
		return
	}
	running := 0
	if p.XrayRunning {
		running = 1
	}
	_, _ = s.db.ExecContext(ctx, `
		UPDATE remote_servers
		SET xray_running = ?, xray_version = ?, xray_scanned_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		running, p.XrayVersion, conn.ServerID,
	)
}

func (s *Server) handleDomainLatencyResult(conn *AgentConn, p DomainLatencyResultPayload) {
	v, ok := conn.pendingProbes.LoadAndDelete(p.RequestID)
	if !ok {
		return
	}
	if ch, ok := v.(chan DomainLatencyResultPayload); ok {
		select {
		case ch <- p:
		default:
		}
	}
}

func (s *Server) handleLimiterConfigAck(conn *AgentConn, p LimiterConfigAckPayload) {
	key := fmt.Sprintf("%d:%s:%s", conn.ServerID, p.InboundTag, p.Generation)
	s.limiterAcks.Store(key, p)
}

// --- Outbound Senders (14 frame types) ---

// SendConfig sends a "config" frame to a connected server.
func (s *Server) SendConfig(serverID int64, cfg any) error {
	return s.sendToServer(serverID, FrameConfig, cfg)
}

// BroadcastConfig broadcasts a "config" frame to all connected servers.
func (s *Server) BroadcastConfig(cfg any) {
	s.broadcastFrame(FrameConfig, cfg)
}

// SendConfigUpdate sends a "config_update" incremental frame to a server.
func (s *Server) SendConfigUpdate(serverID int64, updates map[string]any) error {
	return s.sendToServer(serverID, FrameConfigUpdate, updates)
}

// BroadcastConfigUpdate broadcasts a "config_update" frame to all connected servers.
func (s *Server) BroadcastConfigUpdate(updates map[string]any) {
	s.broadcastFrame(FrameConfigUpdate, updates)
}

// SendLimiterConfig sends a "limiter_config" frame to a server.
func (s *Server) SendLimiterConfig(serverID int64, payload LimiterConfigPayload) error {
	return s.sendToServer(serverID, FrameLimiterConfig, payload)
}

// SendLicenseStatus sends a "license_status" frame to a server.
func (s *Server) SendLicenseStatus(serverID int64, payload LicenseStatusPayload) error {
	return s.sendToServer(serverID, FrameLicenseStatus, payload)
}

// SendCertRequest sends a "cert_request" frame to a server.
func (s *Server) SendCertRequest(serverID int64, payload CertRequestPayload) error {
	return s.sendToServer(serverID, FrameCertRequest, payload)
}

// SendCertDeploy sends a "cert_deploy" frame to a server.
func (s *Server) SendCertDeploy(serverID int64, payload CertDeployPayload) error {
	return s.sendToServer(serverID, FrameCertDeploy, payload)
}

// SendTokenUpdate sends a "token_update" frame to a server.
func (s *Server) SendTokenUpdate(serverID int64, payload TokenUpdatePayload) error {
	return s.sendToServer(serverID, FrameTokenUpdate, payload)
}

// SendDomainLatencyProbe sends a "domain_latency_probe" frame to a server.
func (s *Server) SendDomainLatencyProbe(serverID int64, payload DomainLatencyProbePayload) error {
	if payload.RequestID == "" {
		payload.RequestID = s.nextRequestID(serverID)
	}
	return s.sendToServer(serverID, FrameDomainLatencyProbe, payload)
}

// CallAgent sends a synchronous "rpc_call" to serverID and waits for "rpc_reply".
// Enforces MinRPCTimeoutMs (1000ms) floor per SPEC-8.
func (s *Server) CallAgent(ctx context.Context, serverID int64, method, path, query string, body json.RawMessage, timeout time.Duration) (RPCReplyPayload, error) {
	conn, ok := s.getConn(serverID)
	if !ok {
		return RPCReplyPayload{}, fmt.Errorf("%w: server %d", ErrNotConnected, serverID)
	}
	if !conn.Auth.Capabilities.RPC {
		return RPCReplyPayload{}, ErrRPCCapability
	}

	timeoutMs := timeout.Milliseconds()
	if timeoutMs < MinRPCTimeoutMs {
		timeoutMs = MinRPCTimeoutMs
	}

	reqID := s.nextRequestID(serverID)
	ch := make(chan RPCReplyPayload, 1)
	conn.pendingRPC.Store(reqID, ch)
	defer conn.pendingRPC.Delete(reqID)

	call := RPCCallPayload{
		RequestID: reqID,
		Method:    method,
		Path:      path,
		Query:     query,
		Body:      body,
		TimeoutMs: timeoutMs,
		Stream:    false,
	}
	if err := conn.sendFrame(FrameRPCCall, call); err != nil {
		return RPCReplyPayload{}, fmt.Errorf("send rpc_call: %w", err)
	}

	timer := time.NewTimer(time.Duration(timeoutMs) * time.Millisecond)
	defer timer.Stop()

	select {
	case reply := <-ch:
		if reply.Error != "" {
			return reply, fmt.Errorf("agent rpc error: %s", reply.Error)
		}
		return reply, nil
	case <-timer.C:
		return RPCReplyPayload{}, fmt.Errorf("master timeout after %dms", timeoutMs)
	case <-ctx.Done():
		return RPCReplyPayload{}, fmt.Errorf("ctx done: %w", ctx.Err())
	}
}

type rpcStreamMsg struct {
	data  string
	done  bool
	reply RPCReplyPayload
}

// CallAgentStream sends a streaming "rpc_call" (stream=true) and invokes onData
// for each "rpc_stream_data" chunk until "rpc_reply" or timeout.
func (s *Server) CallAgentStream(ctx context.Context, serverID int64, method, path, query string, body json.RawMessage, timeout time.Duration, onData func(string) error) (RPCReplyPayload, error) {
	conn, ok := s.getConn(serverID)
	if !ok {
		return RPCReplyPayload{}, fmt.Errorf("%w: server %d", ErrNotConnected, serverID)
	}
	if !conn.Auth.Capabilities.Stream {
		return RPCReplyPayload{}, ErrStreamCapability
	}

	timeoutMs := timeout.Milliseconds()
	if timeoutMs < MinRPCTimeoutMs {
		timeoutMs = MinRPCTimeoutMs
	}

	reqID := s.nextRequestID(serverID)
	ch := make(chan rpcStreamMsg, 32)
	conn.pendingRPC.Store(reqID, ch)
	defer conn.pendingRPC.Delete(reqID)

	call := RPCCallPayload{
		RequestID: reqID,
		Method:    method,
		Path:      path,
		Query:     query,
		Body:      body,
		TimeoutMs: timeoutMs,
		Stream:    true,
	}
	if err := conn.sendFrame(FrameRPCCall, call); err != nil {
		return RPCReplyPayload{}, fmt.Errorf("send rpc_call stream: %w", err)
	}

	timer := time.NewTimer(time.Duration(timeoutMs) * time.Millisecond)
	defer timer.Stop()

	for {
		select {
		case msg := <-ch:
			if msg.done {
				if msg.reply.Error != "" {
					return msg.reply, fmt.Errorf("agent stream error: %s", msg.reply.Error)
				}
				return msg.reply, nil
			}
			if onData != nil {
				if err := onData(msg.data); err != nil {
					return RPCReplyPayload{}, err
				}
			}
		case <-timer.C:
			return RPCReplyPayload{}, fmt.Errorf("master stream timeout after %dms", timeoutMs)
		case <-ctx.Done():
			return RPCReplyPayload{}, fmt.Errorf("stream interrupted by ctx: %w", ctx.Err())
		}
	}
}
