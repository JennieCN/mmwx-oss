package childmode

import (
	"crypto/subtle"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// APIResponse is the standard JSON response envelope {code, message, data}.
type APIResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// ForwardRule represents a single forwarding rule applied via /api/child/forward/apply.
type ForwardRule struct {
	ID       string `json:"id"`
	Listen   string `json:"listen"`
	Upstream string `json:"upstream"`
	Protocol string `json:"protocol,omitempty"`
	Enabled  *bool  `json:"enabled,omitempty"`
}

// Option customizes a childmode Server.
type Option func(*Server)

// WithRunner overrides the CommandRunner used for systemctl/nginx/xray calls.
func WithRunner(r CommandRunner) Option {
	return func(s *Server) {
		if r != nil {
			s.runner = r
		}
	}
}

// WithLogger overrides the logger used for error and lifecycle logging.
func WithLogger(l *log.Logger) Option {
	return func(s *Server) {
		if l != nil {
			s.logger = l
		}
	}
}

// WithGuardVerifier overrides the GuardVerifier instance.
func WithGuardVerifier(g *GuardVerifier) Option {
	return func(s *Server) {
		if g != nil {
			s.guard = g
		}
	}
}

// Server implements the MMWX_MODE=child local HTTP control plane.
type Server struct {
	cfg      Config
	runner   CommandRunner
	guard    *GuardVerifier
	logger   *log.Logger
	mux      *http.ServeMux
	bootTime int64

	forwardMu       sync.RWMutex
	forwardHash     string
	forwardRules    []ForwardRule
	forwardRevision int64
}

// NewServer constructs a childmode HTTP Server and registers all child routes.
func NewServer(cfg Config, opts ...Option) *Server {
	s := &Server{
		cfg:      cfg,
		runner:   ExecRunner{},
		guard:    NewGuardVerifier(nil),
		logger:   log.New(os.Stderr, "[Child Mode] ", log.LstdFlags),
		mux:      http.NewServeMux(),
		bootTime: time.Now().Unix(),
	}
	for _, opt := range opts {
		opt(s)
	}
	s.registerRoutes()
	return s
}

// Handler returns the http.Handler wrapped with child token authentication.
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.checkAuth(r) {
			s.writeError(w, r, http.StatusUnauthorized, "unauthorized")
			return
		}
		s.mux.ServeHTTP(w, r)
	})
}

func (s *Server) registerRoutes() {
	// Group A: System, services & probe (Built-in)
	s.mux.HandleFunc("GET /api/child/system/info", s.handleSystemInfo)
	s.mux.HandleFunc("GET /api/child/system/nics", s.handleSystemNICs)
	s.mux.HandleFunc("GET /api/child/services/status", s.handleServicesStatus)
	s.mux.HandleFunc("POST /api/child/services/control", s.handleServiceControl)
	s.mux.HandleFunc("POST /api/child/scan", s.handleScan)
	s.mux.HandleFunc("POST /api/child/domains/latency", s.handleDomainLatency)

	// Group B: Traffic, speed & traffic-audit
	s.mux.HandleFunc("GET /api/child/traffic", s.handleTraffic)
	s.mux.HandleFunc("GET /api/child/speed", s.handleSpeed)
	s.mux.HandleFunc("/api/child/traffic-audit", s.handleTrafficAuditNotImplemented)
	s.mux.HandleFunc("/api/child/traffic-audit/", s.handleTrafficAuditNotImplemented)

	// Group C: Xray lifecycle, config & dynamic routing (Built-in)
	s.mux.HandleFunc("POST /api/child/xray/install", s.handleXrayInstall)
	s.mux.HandleFunc("POST /api/child/xray/remove", s.handleXrayRemove)
	s.mux.HandleFunc("GET /api/child/xray/config", s.handleXrayConfigGet)
	s.mux.HandleFunc("POST /api/child/xray/config", s.handleXrayConfigPost)
	s.mux.HandleFunc("GET /api/child/xray/config/files", s.handleXrayConfigFilesGet)
	s.mux.HandleFunc("POST /api/child/xray/config/files", s.handleXrayConfigFilesPost)
	s.mux.HandleFunc("GET /api/child/xray/system-config", s.handleXraySystemConfigGet)
	s.mux.HandleFunc("POST /api/child/xray/system-config", s.handleXraySystemConfigPost)
	s.mux.HandleFunc("GET /api/child/inbounds", s.handleInboundsGet)
	s.mux.HandleFunc("POST /api/child/inbounds", s.handleInboundsPost)
	s.mux.HandleFunc("GET /api/child/outbounds", s.handleOutboundsGet)
	s.mux.HandleFunc("POST /api/child/outbounds", s.handleOutboundsPost)
	s.mux.HandleFunc("GET /api/child/routing", s.handleRoutingGet)
	s.mux.HandleFunc("POST /api/child/routing", s.handleRoutingPost)

	// Group D: Nginx lifecycle & config (Built-in)
	s.mux.HandleFunc("POST /api/child/nginx/install", s.handleNginxInstall)
	s.mux.HandleFunc("POST /api/child/nginx/remove", s.handleNginxRemove)
	s.mux.HandleFunc("GET /api/child/nginx/config", s.handleNginxConfigGet)
	s.mux.HandleFunc("POST /api/child/nginx/config", s.handleNginxConfigPost)
	s.mux.HandleFunc("GET /api/child/nginx/config/files", s.handleNginxConfigFilesGet)
	s.mux.HandleFunc("POST /api/child/nginx/config/files", s.handleNginxConfigFilesPost)

	// Group E & F: Forward apply & Cert deploy (requested in Phase 2-B2)
	s.mux.HandleFunc("POST /api/child/forward/apply", s.handleForwardApply)
	s.mux.HandleFunc("GET /api/child/forward/rules", s.handleForwardRules)
	s.mux.HandleFunc("POST /api/child/cert/deploy", s.handleCertDeploy)
}

// checkAuth implements SPEC-8 §3.3 (2) child HTTP API token authentication:
// - Empty configured token => allow
// - Check Authorization header, fallback to MM-Remote-Token
// - Strip "Bearer " prefix if present
// - Constant-time comparison
func (s *Server) checkAuth(r *http.Request) bool {
	if s.cfg.ChildAPIToken == "" {
		return true
	}
	raw := r.Header.Get("Authorization")
	if raw == "" {
		raw = r.Header.Get("MM-Remote-Token")
	}
	if strings.HasPrefix(raw, "Bearer ") {
		raw = raw[len("Bearer "):]
	}
	raw = strings.TrimSpace(raw)
	if len(raw) != len(s.cfg.ChildAPIToken) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(raw), []byte(s.cfg.ChildAPIToken)) == 1
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, message string, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(APIResponse{
		Code:    status,
		Message: message,
		Data:    data,
	})
}

func (s *Server) writeError(w http.ResponseWriter, r *http.Request, status int, message string) {
	if s.logger != nil {
		s.logger.Printf("error %s %s status=%d msg=%s", r.Method, r.URL.Path, status, message)
	}
	s.writeJSON(w, status, message, nil)
}

func decodeJSONBody(w http.ResponseWriter, r *http.Request, maxBytes int64, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return err
	}
	// Ensure no trailing garbage other than whitespace.
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return io.ErrUnexpectedEOF
	}
	return nil
}
