package agentws

import (
	"encoding/json"
	"fmt"
	"time"
)

// Inbound frame types (Agent -> Master, 13 total).
const (
	FrameKeyExchange         = "key_exchange"
	FrameAuth                = "auth"
	FrameTraffic             = "traffic"
	FrameHeartbeat           = "heartbeat"
	FramePing                = "ping"
	FrameSpeed               = "speed"
	FrameCertUpdate          = "cert_update"
	FrameRPCReply            = "rpc_reply"
	FrameRPCStreamData       = "rpc_stream_data"
	FrameScanResult          = "scan_result"
	FrameDomainLatencyResult = "domain_latency_result"
	FrameAgentLeaseAck       = "agent_lease_ack"
	FrameLimiterConfigAck    = "limiter_config_ack"
)

// Outbound frame types (Master -> Agent, 14 total).
const (
	FrameKeyExchangeResp    = "key_exchange_resp"
	FrameAuthResult         = "auth_result"
	FrameHeartbeatAck       = "heartbeat_ack"
	FramePong               = "pong"
	FrameConfig             = "config"
	FrameConfigUpdate       = "config_update"
	FrameLimiterConfig      = "limiter_config"
	FrameLicenseStatus      = "license_status"
	FrameAgentLease         = "agent_lease"
	FrameCertRequest        = "cert_request"
	FrameCertDeploy         = "cert_deploy"
	FrameTokenUpdate        = "token_update"
	FrameDomainLatencyProbe = "domain_latency_probe"
	FrameRPCCall            = "rpc_call"
)

// WSFrame is the outer WebSocket JSON envelope.
type WSFrame struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// EncodeFrame marshals a frame type and optional payload into JSON bytes.
func EncodeFrame(frameType string, payload any) ([]byte, error) {
	var raw json.RawMessage
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("marshal %s payload: %w", frameType, err)
		}
		raw = b
	}
	return json.Marshal(WSFrame{
		Type:    frameType,
		Payload: raw,
	})
}

// DecodeFrame unmarshals an outer WSFrame from raw JSON bytes.
func DecodeFrame(data []byte) (WSFrame, error) {
	var f WSFrame
	if err := json.Unmarshal(data, &f); err != nil {
		return f, fmt.Errorf("unmarshal ws frame: %w", err)
	}
	if f.Type == "" {
		return f, fmt.Errorf("missing frame type")
	}
	return f, nil
}

// --- Inbound Payloads (13) ---

// KeyExchangePayload is the payload for "key_exchange".
type KeyExchangePayload struct {
	AgentEphemeralPub string `json:"agent_ephemeral_pub"`
}

// AgentCapabilities lists the feature flags advertised by an agent in "auth".
type AgentCapabilities struct {
	RPC                        bool `json:"rpc,omitempty"`
	Stream                     bool `json:"stream,omitempty"`
	ReturnRouteTest            bool `json:"return_route_test,omitempty"`
	TrafficAudit               bool `json:"traffic_audit,omitempty"`
	TrafficAuditBytes          bool `json:"traffic_audit_bytes,omitempty"`
	UnlockTest                 bool `json:"unlock_test,omitempty"`
	UnlockTestOutbound         bool `json:"unlock_test_outbound,omitempty"`
	LeaseAck                   bool `json:"lease_ack,omitempty"`
	LeaseIdentity              bool `json:"lease_identity,omitempty"`
	LeaseRequestID             bool `json:"lease_request_id,omitempty"`
	LimiterAck                 bool `json:"limiter_ack,omitempty"`
	SSObfs                     bool `json:"ss_obfs,omitempty"`
	SnellShadowTLSOutbound     bool `json:"snell_shadowtls_outbound,omitempty"`
	XraySSHOutbound            bool `json:"xray_ssh_outbound,omitempty"`
	ForwardProbe               bool `json:"forward_probe,omitempty"`
	ForwardIperf               bool `json:"forward_iperf,omitempty"`
	ForwardSpeed               bool `json:"forward_speed,omitempty"`
	ForwardServerStats         bool `json:"forward_server_stats,omitempty"`
	UnixListen                 bool `json:"unix_listen,omitempty"`
	ShareRateGroup             bool `json:"share_rate_group,omitempty"`
	UserExitRank               bool `json:"user_exit_rank,omitempty"`
	ForwardProxySpeed          bool `json:"forward_proxy_speed,omitempty"`
	OutboundTest               bool `json:"outbound_test,omitempty"`
	ForwardPriority            bool `json:"forward_priority,omitempty"`
	ForwardProxyProtocol       bool `json:"forward_proxy_protocol,omitempty"`
	LimiterIPExempt            bool `json:"limiter_ip_exempt,omitempty"`
	ForwardSticky              bool `json:"forward_sticky,omitempty"`
	ForwardBindAddr            bool `json:"forward_bind_addr,omitempty"`
	PortHop                    bool `json:"port_hop,omitempty"`
	XrayConfigCAS              bool `json:"xray_config_cas,omitempty"`
	NICCounters                bool `json:"nic_counters,omitempty"`
	XrayTrustedProxyProtocol   bool `json:"xray_trusted_proxy_protocol,omitempty"`
	ForwardTOA                 bool `json:"forward_toa,omitempty"`
	XrayTOA                    bool `json:"xray_toa,omitempty"`
	ForwardPPAuth              bool `json:"forward_pp_auth,omitempty"`
	XrayPPAuth                 bool `json:"xray_pp_auth,omitempty"`
	ForwardStatusFlags         bool `json:"forward_status_flags,omitempty"`
	ForwardKernelState         bool `json:"forward_kernel_state,omitempty"`
	ForwardWGTunnel            bool `json:"forward_wg_tunnel,omitempty"`
	MeshRelay                  bool `json:"mesh_relay,omitempty"`
	MeshRelayControl           bool `json:"mesh_relay_control,omitempty"`
	AgentUpgradeVersion        bool `json:"agent_upgrade_version,omitempty"`
	XrayDNS                    bool `json:"xray_dns,omitempty"`
	EgressFamily               bool `json:"egress_family,omitempty"`
	NginxUpgrade               bool `json:"nginx_upgrade,omitempty"`
	MonitorOnly                bool `json:"monitor_only,omitempty"`
	RouteSplitSync             bool `json:"route_split_sync,omitempty"`
	RouteSplitUsers            bool `json:"route_split_users,omitempty"`
}

// AuthPayload is the payload for "auth".
type AuthPayload struct {
	Token                     string            `json:"token"`
	Probe                     bool              `json:"probe,omitempty"`
	PublicIPv4                string            `json:"public_ipv4,omitempty"`
	PublicIPv6                string            `json:"public_ipv6,omitempty"`
	Capabilities              AgentCapabilities `json:"capabilities,omitempty"`
	WarpInstalled             bool              `json:"warp_installed,omitempty"`
	SameHostAsMaster          *bool             `json:"same_host_as_master,omitempty"`
	AgentVersion              string            `json:"agent_version,omitempty"`
	AgentNeedsLease           bool              `json:"agent_needs_lease,omitempty"`
	AgentLeaseIdentityCapable bool              `json:"agent_lease_identity_capable,omitempty"`
	AgentLeaseIdentity        string            `json:"agent_lease_identity,omitempty"`
	MinMasterVersion          string            `json:"min_master_version,omitempty"`
	ControlProtocol           int               `json:"control_protocol,omitempty"`
	XrayMode                  string            `json:"xray_mode,omitempty"`
	BuildProof                string            `json:"build_proof,omitempty"`
}

// TrafficCounter holds uplink/downlink byte counters for a tag.
type TrafficCounter struct {
	Uplink   int64 `json:"uplink"`
	Downlink int64 `json:"downlink"`
}

// TrafficNodeStat represents a single node traffic counter entry.
type TrafficNodeStat struct {
	Tag      string `json:"tag"`
	Type     string `json:"type"`
	Uplink   int64  `json:"uplink"`
	Downlink int64  `json:"downlink"`
}

// TrafficStats holds node-level traffic counters reported in "traffic".
type TrafficStats struct {
	Inbounds  map[string]TrafficCounter `json:"inbounds,omitempty"`
	Outbounds map[string]TrafficCounter `json:"outbounds,omitempty"`
	Nodes     []TrafficNodeStat         `json:"nodes,omitempty"`
}

// LatencySample is a latency probe sample in "traffic".
type LatencySample struct {
	Key       string `json:"key"`
	Success   bool   `json:"success"`
	LatencyMs int64  `json:"latency_ms"`
	At        int64  `json:"at"`
}

// ForwardUpstreamStat describes one upstream's health/RTT in "traffic".
type ForwardUpstreamStat struct {
	Addr         string  `json:"addr"`
	Healthy      bool    `json:"healthy"`
	RTTMs        float64 `json:"rtt_ms"`
	LossPermille int     `json:"loss_permille"`
	JitterMs     float64 `json:"jitter_ms"`
	BytesUp      int64   `json:"bytes_up"`
	BytesDown    int64   `json:"bytes_down"`
	Probe        string  `json:"probe,omitempty"`
}

// ForwardRuleStat describes a forward rule's runtime status in "traffic".
type ForwardRuleStat struct {
	RuleID            int64                 `json:"rule_id"`
	Listen            string                `json:"listen"`
	Upstreams         []ForwardUpstreamStat `json:"upstreams,omitempty"`
	Conns             int                   `json:"conns"`
	IPs               []string              `json:"ips,omitempty"`
	Error             string                `json:"error,omitempty"`
	Engine            string                `json:"engine,omitempty"`
	EngineNote        string                `json:"engine_note,omitempty"`
	RelayForPP        bool                  `json:"relay_for_pp,omitempty"`
	TOAInject         bool                  `json:"toa_inject,omitempty"`
	SendProxyProtocol bool                  `json:"send_proxy_protocol,omitempty"`
	AllowSources      []string              `json:"allow_sources,omitempty"`
	ProxyDownstream   bool                  `json:"proxy_downstream,omitempty"`
	KernelDNAT        bool                  `json:"kernel_dnat,omitempty"`
	KernelGated       bool                  `json:"kernel_gated,omitempty"`
	KernelSourced     bool                  `json:"kernel_sourced,omitempty"`
	KernelPending     bool                  `json:"kernel_pending,omitempty"`
}

// AutoLimitEvent represents an automatic rate/connection limit event in "traffic".
type AutoLimitEvent struct {
	Event     string  `json:"event"`
	Email     string  `json:"email,omitempty"`
	Username  string  `json:"username,omitempty"`
	Rule      string  `json:"rule,omitempty"`
	Metric    string  `json:"metric,omitempty"`
	Observed  float64 `json:"observed,omitempty"`
	Threshold float64 `json:"threshold,omitempty"`
	Action    string  `json:"action,omitempty"`
	Value     float64 `json:"value,omitempty"`
	Until     int64   `json:"until,omitempty"`
	Reason    string  `json:"reason,omitempty"`
	Timestamp int64   `json:"timestamp,omitempty"`
}

// TrafficPayload is the payload for "traffic".
type TrafficPayload struct {
	Stats                *TrafficStats      `json:"stats,omitempty"`
	OnlineUsers          map[string]any     `json:"online_users,omitempty"`
	UserSpeeds           map[string]any     `json:"user_speeds,omitempty"`
	UserSpeedPeaks       map[string]any     `json:"user_speed_peaks,omitempty"`
	UserSpeedPeaksUD     map[string]any     `json:"user_speed_peaks_ud,omitempty"`
	ConnCounts           map[string]int     `json:"conn_counts,omitempty"`
	NodeConnCounts       map[string]int     `json:"node_conn_counts,omitempty"`
	ConnIPs              map[string]any     `json:"conn_ips,omitempty"`
	NodeConnIPs          map[string]any     `json:"node_conn_ips,omitempty"`
	ConnectionCountReady *bool              `json:"connection_count_ready,omitempty"`
	System               map[string]any     `json:"system,omitempty"`
	Sysmetrics           map[string]any     `json:"sysmetrics,omitempty"`
	Latency              []LatencySample    `json:"latency,omitempty"`
	Forward              []ForwardRuleStat  `json:"forward,omitempty"`
	TOA                  map[string]any     `json:"toa,omitempty"`
	UploadSpeed          *int64             `json:"upload_speed,omitempty"`
	DownloadSpeed        *int64             `json:"download_speed,omitempty"`
	AutoLimitEvents      []AutoLimitEvent   `json:"auto_limit_events,omitempty"`
	DeviceKicks          map[string]any     `json:"device_kicks,omitempty"`
}

// HeartbeatPayload is the payload for "heartbeat".
type HeartbeatPayload struct {
	BootTime                  *int64 `json:"boot_time,omitempty"`
	XrayBootTime              *int64 `json:"xray_boot_time,omitempty"`
	ListenPort                int    `json:"listen_port,omitempty"`
	LocalTime                 int64  `json:"local_time,omitempty"`
	PublicIPv4                string `json:"public_ipv4,omitempty"`
	PublicIPv6                string `json:"public_ipv6,omitempty"`
	WarpInstalled             bool   `json:"warp_installed,omitempty"`
	SameHostAsMaster          *bool  `json:"same_host_as_master,omitempty"`
	AgentNeedsLease           bool   `json:"agent_needs_lease,omitempty"`
	AgentLeaseIdentityCapable bool   `json:"agent_lease_identity_capable,omitempty"`
	AgentLeaseIdentity        string `json:"agent_lease_identity,omitempty"`
}

// SpeedPayload is the payload for "speed".
type SpeedPayload struct {
	UploadSpeed   int64 `json:"upload_speed"`
	DownloadSpeed int64 `json:"download_speed"`
}

// CertUpdatePayload is the payload for "cert_update".
type CertUpdatePayload struct {
	CertID     int64     `json:"cert_id"`
	Domain     string    `json:"domain"`
	Success    bool      `json:"success"`
	CertPath   string    `json:"cert_path,omitempty"`
	KeyPath    string    `json:"key_path,omitempty"`
	CertPEM    string    `json:"cert_pem,omitempty"`
	KeyPEM     string    `json:"key_pem,omitempty"`
	IssueDate  time.Time `json:"issue_date,omitempty"`
	ExpiryDate time.Time `json:"expiry_date,omitempty"`
	Error      string    `json:"error,omitempty"`
}

// RPCReplyPayload is the payload for "rpc_reply".
type RPCReplyPayload struct {
	RequestID string          `json:"request_id"`
	Status    int             `json:"status"`
	Body      json.RawMessage `json:"body,omitempty"`
	Error     string          `json:"error,omitempty"`
}

// RPCStreamDataPayload is the payload for "rpc_stream_data".
type RPCStreamDataPayload struct {
	RequestID string `json:"request_id"`
	Data      string `json:"data"`
}

// ScanResultPayload is the payload for "scan_result".
type ScanResultPayload struct {
	XrayRunning bool             `json:"xray_running"`
	XrayVersion string           `json:"xray_version"`
	Inbounds    []map[string]any `json:"inbounds,omitempty"`
	DeviceKicks map[string]any   `json:"device_kicks,omitempty"`
}

// DomainLatencyItem describes one domain probe result inside "domain_latency_result".
type DomainLatencyItem struct {
	Domain          string `json:"domain"`
	Target          string `json:"target,omitempty"`
	Success         bool   `json:"success"`
	LatencyMs       int64  `json:"latency_ms"`
	Error           string `json:"error,omitempty"`
	NginxSSLPort    int    `json:"nginx_ssl_port,omitempty"`
	RealityUsable   bool   `json:"reality_usable,omitempty"`
	RealityError    string `json:"reality_error,omitempty"`
	RealityDest     string `json:"reality_dest,omitempty"`
}

// DomainLatencyResultPayload is the payload for "domain_latency_result".
type DomainLatencyResultPayload struct {
	RequestID string              `json:"request_id"`
	Success   bool                `json:"success"`
	Results   []DomainLatencyItem `json:"results,omitempty"`
	Error     string              `json:"error,omitempty"`
}

// AgentLeaseAckPayload is the payload for "agent_lease_ack".
type AgentLeaseAckPayload struct {
	Success         bool   `json:"success"`
	Error           string `json:"error,omitempty"`
	Code            string `json:"code,omitempty"`
	UpstreamStatus  int    `json:"upstream_status,omitempty"`
	RetryAfter      int64  `json:"retry_after,omitempty"`
	ServerHash      string `json:"server_hash,omitempty"`
	LicenseIdentity string `json:"license_identity,omitempty"`
	RequestID       string `json:"request_id,omitempty"`
}

// LimiterConfigAckPayload is the payload for "limiter_config_ack".
type LimiterConfigAckPayload struct {
	Generation   string `json:"generation"`
	Checksum     string `json:"checksum"`
	InboundTag   string `json:"inbound_tag"`
	Applied      bool   `json:"applied"`
	PendingLease bool   `json:"pending_lease,omitempty"`
	Error        string `json:"error,omitempty"`
}

// --- Outbound Payloads (14) ---

// KeyExchangeRespPayload is the payload for "key_exchange_resp".
type KeyExchangeRespPayload struct {
	MasterEphemeralPub string `json:"master_ephemeral_pub"`
	Signature          string `json:"signature,omitempty"`
}

// AuthResultPayload is the payload for "auth_result".
type AuthResultPayload struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

// HeartbeatAckPayload is the payload for "heartbeat_ack".
type HeartbeatAckPayload struct {
	ServerTime       int64  `json:"server_time"`
	LeaseFeaturesRev string `json:"lease_features_rev,omitempty"`
}

// LimiterUserRule defines per-user limits in "limiter_config".
type LimiterUserRule struct {
	UID            int64  `json:"uid,omitempty"`
	Email          string `json:"email"`
	SpeedLimit     uint64 `json:"speed_limit,omitempty"`
	DeviceLimit    int    `json:"device_limit,omitempty"`
	ConnGroup      string `json:"conn_group,omitempty"`
	ConnStatGroup  string `json:"conn_stat_group,omitempty"`
	ConnStatGroupV6 string `json:"conn_stat_group_v6,omitempty"`
	IPLimit        int    `json:"ip_limit,omitempty"`
	IPAction       string `json:"ip_action,omitempty"`
	IPGroup        string `json:"ip_group,omitempty"`
	RateGroup      string `json:"rate_group,omitempty"`
	RateGroupUp    string `json:"rate_group_up,omitempty"`
	RateGroupDown  string `json:"rate_group_down,omitempty"`
}

// AutoSpeedRule defines an automatic speed throttling rule in "limiter_config".
type AutoSpeedRule struct {
	Type             string  `json:"type"`
	ThresholdMbps    float64 `json:"threshold_mbps"`
	SustainedSeconds int     `json:"sustained_seconds"`
	WindowSeconds    int     `json:"window_seconds"`
	BurstCount       int     `json:"burst_count"`
	LimitMbps        float64 `json:"limit_mbps"`
	LimitDuration    int     `json:"limit_duration"`
}

// LimiterConfigPayload is the payload for "limiter_config".
type LimiterConfigPayload struct {
	InboundTag     string            `json:"inbound_tag"`
	NodeLimit      uint64            `json:"node_limit"`
	Users          []LimiterUserRule `json:"users,omitempty"`
	AutoSpeedRules []AutoSpeedRule   `json:"auto_speed_rules,omitempty"`
	Generation     string            `json:"generation"`
	Checksum       string            `json:"checksum"`
	ConfigCount    int               `json:"config_count"`
	TrackingOnly   bool              `json:"tracking_only,omitempty"`
	IPLimitExempt  []string          `json:"ip_limit_exempt,omitempty"`
}

// LicenseStatusPayload is the payload for "license_status".
type LicenseStatusPayload struct {
	Valid             bool     `json:"valid"`
	PlanName          string   `json:"plan_name,omitempty"`
	ExpiresAt         int64    `json:"expires_at,omitempty"`
	MaxServers        int      `json:"max_servers,omitempty"`
	MaxNodes          int      `json:"max_nodes,omitempty"`
	MaxUsers          int      `json:"max_users,omitempty"`
	VerificationLevel string   `json:"verification_level,omitempty"`
	Features          []string `json:"features,omitempty"`
}

// AgentLeasePayload is the payload for "agent_lease".
type AgentLeasePayload struct {
	Reservation          string `json:"reservation"`
	LicenseServerURL     string `json:"license_server_url"`
	ReservationExpiresAt int64  `json:"reservation_expires_at"`
	LicenseIdentity      string `json:"license_identity,omitempty"`
	RequestID            string `json:"request_id,omitempty"`
}

// CertRequestPayload is the payload for "cert_request".
type CertRequestPayload struct {
	CertID         int64  `json:"cert_id"`
	Domain         string `json:"domain"`
	Email          string `json:"email"`
	Provider       string `json:"provider"`
	ChallengeMode  string `json:"challenge_mode"`
	WebrootPath    string `json:"webroot_path,omitempty"`
	DNSProvider    string `json:"dns_provider,omitempty"`
	DNSCredentials string `json:"dns_credentials,omitempty"`
}

// CertDeployPayload is the payload for "cert_deploy".
type CertDeployPayload struct {
	Domain   string `json:"domain"`
	CertPEM  string `json:"cert_pem"`
	KeyPEM   string `json:"key_pem"`
	CertPath string `json:"cert_path"`
	KeyPath  string `json:"key_path"`
	Reload   string `json:"reload,omitempty"`
}

// TokenUpdatePayload is the payload for "token_update".
type TokenUpdatePayload struct {
	ServerToken string    `json:"server_token"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// DomainLatencyProbePayload is the payload for "domain_latency_probe".
type DomainLatencyProbePayload struct {
	RequestID           string   `json:"request_id"`
	Domains             []string `json:"domains"`
	TimeoutMs           int      `json:"timeout_ms,omitempty"`
	RealityCheck        bool     `json:"reality_check,omitempty"`
	RealityLocalDomains []string `json:"reality_local_domains,omitempty"`
}

// RPCCallPayload is the payload for "rpc_call".
type RPCCallPayload struct {
	RequestID string          `json:"request_id"`
	Method    string          `json:"method"`
	Path      string          `json:"path"`
	Query     string          `json:"query,omitempty"`
	Body      json.RawMessage `json:"body,omitempty"`
	TimeoutMs int64           `json:"timeout_ms,omitempty"`
	Stream    bool            `json:"stream,omitempty"`
}
