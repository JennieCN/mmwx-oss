package httpapi

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
	"mmwx-oss/internal/securechan"
)

// Server wires HTTP routes for securechan v2 handshake, /api/v3, /api/v3u, and setup guards.
type Server struct {
	db       *sql.DB
	driver   string
	scMgr    *securechan.Manager
	authMgr  *auth.Manager
	registry *rpc.Registry
	mux      *http.ServeMux
}

// NewServer constructs an HTTP API Server and registers core routes and setup/auth ops.
func NewServer(db *sql.DB, driver string, scMgr *securechan.Manager, authMgr *auth.Manager, registry *rpc.Registry) *Server {
	if registry == nil {
		registry = rpc.DefaultRegistry
	}
	if driver == "" {
		driver = "sqlite"
	}
	s := &Server{
		db:       db,
		driver:   driver,
		scMgr:    scMgr,
		authMgr:  authMgr,
		registry: registry,
		mux:      http.NewServeMux(),
	}
	s.registerSetupAndAuthOps()
	s.registerRoutes()
	return s
}

// Handler returns the http.Handler for the API server.
func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) registerRoutes() {
	s.registerWebRoutes()
	s.mux.HandleFunc("POST /api/securechan/handshake", s.handleHandshake)
	s.mux.HandleFunc("POST /api/v3", s.handleRPC(rpc.ScopeAdmin))
	s.mux.HandleFunc("POST /api/v3u", s.handleRPC(rpc.ScopeUser))
	s.mux.HandleFunc("POST /api/setup/restore-backup", s.handleRestoreBackup)
}

func (s *Server) handleHandshake(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, private")
	w.Header().Set("Pragma", "no-cache")

	var req securechan.HandshakeRequest
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid handshake request"})
		return
	}

	resp, err := s.scMgr.Handshake(req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

type rpcEnvelope struct {
	Op      string          `json:"op"`
	Payload json.RawMessage `json:"payload"`
	P       json.RawMessage `json:"p"`
	Q       json.RawMessage `json:"q"`
}

func (s *Server) handleRPC(scope rpc.Scope) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scHeader := strings.TrimSpace(r.Header.Get("X-Secure-Channel"))
		sessionID := strings.TrimSpace(r.Header.Get("X-Session-Id"))
		if scHeader != "v1" || sessionID == "" {
			writeJSON(w, http.StatusForbidden, map[string]any{
				"code":  "SECURE_CHANNEL_REQUIRED",
				"error": "secure channel required",
			})
			return
		}

		scSess, ok := s.scMgr.GetSession(sessionID)
		if !ok {
			w.Header().Set("X-Secure-Channel-Expired", "1")
			writeJSON(w, http.StatusPreconditionFailed, map[string]any{
				"error": "secure channel session expired",
				"code":  "session_expired",
			})
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, securechan.MaxRequestBodyBytes)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "request body too large or unreadable", http.StatusRequestEntityTooLarge)
			return
		}

		plaintext, err := scSess.Decrypt(bytesTrimSpace(body))
		if err != nil {
			if errors.Is(err, securechan.ErrReplay) {
				http.Error(w, "decrypt failed: replay", http.StatusBadRequest)
				return
			}
			http.Error(w, "decrypt failed: "+err.Error(), http.StatusBadRequest)
			return
		}

		var env rpcEnvelope
		if err := json.Unmarshal(plaintext, &env); err != nil {
			s.writeEncryptedJSON(w, scSess, http.StatusBadRequest, map[string]any{"error": "invalid rpc payload"})
			return
		}

		opcode, bangParams, ok := rpc.ParseOpcode(env.Op)
		if !ok {
			w.Header().Set("X-Client-Stale", "1")
			s.writeEncryptedJSON(w, scSess, http.StatusNotFound, map[string]any{"error": "not found"})
			return
		}

		handler, isPublic, found := s.registry.LookupEntry(scope, opcode)

		// Admin scope (/api/v3) always requires valid MM-Authorization and admin role.
		var authSess *auth.Session
		if scope == rpc.ScopeAdmin || (found && !isPublic) {
			token := r.Header.Get("MM-Authorization")
			var valid bool
			authSess, valid = s.authMgr.ValidateToken(token)
			if !valid {
				s.writeEncryptedJSON(w, scSess, http.StatusUnauthorized, map[string]any{
					"code": 401,
					"msg":  "无效凭据",
				})
				return
			}
			if scope == rpc.ScopeAdmin && authSess.Role != "admin" {
				s.writeEncryptedJSON(w, scSess, http.StatusForbidden, map[string]any{
					"error": "forbidden",
				})
				return
			}
		}

		if !found {
			w.Header().Set("X-Client-Stale", "1")
			s.writeEncryptedJSON(w, scSess, http.StatusNotFound, map[string]any{"error": "not found"})
			return
		}

		params := env.Payload
		if len(params) == 0 || string(params) == "null" {
			if len(bangParams) > 0 {
				params = bangParams
			} else if len(env.P) > 0 && string(env.P) != "null" {
				params = env.P
			}
		}

		res, err := handler(&rpc.Request{
			Scope:    scope,
			Opcode:   opcode,
			Params:   params,
			Query:    env.Q,
			Session:  authSess,
			Context:  r.Context(),
			ClientIP: extractClientIP(r),
		})
		if err != nil {
			var se *rpc.StatusError
			if errors.As(err, &se) {
				s.writeEncryptedJSON(w, scSess, se.Status, se.Body)
				return
			}
			s.writeEncryptedJSON(w, scSess, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}

		if wrapped, ok := res.(rpc.Response); ok {
			status := wrapped.Status
			if status == 0 {
				status = http.StatusOK
			}
			s.writeEncryptedJSON(w, scSess, status, wrapped.Body)
			return
		}
		s.writeEncryptedJSON(w, scSess, http.StatusOK, res)
	}
}

func (s *Server) handleRestoreBackup(w http.ResponseWriter, r *http.Request) {
	var userCount int
	if err := s.db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM users`).Scan(&userCount); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	if userCount > 0 {
		writeJSON(w, http.StatusForbidden, map[string]any{
			"error": "系统已初始化，无法使用此接口恢复备份",
		})
		return
	}
	ct := r.Header.Get("Content-Type")
	if !strings.HasPrefix(strings.ToLower(ct), "multipart/form-data") {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "failed to read backup file: request Content-Type isn't multipart/form-data",
		})
		return
	}
	writeJSON(w, http.StatusNotImplemented, map[string]any{
		"error": "restore-backup not implemented in oss build",
	})
}

func (s *Server) writeEncryptedJSON(w http.ResponseWriter, scSess *securechan.Session, status int, payload any) {
	raw, err := json.Marshal(payload)
	if err != nil {
		raw = []byte(`{"error":"marshal response failed"}`)
		status = http.StatusInternalServerError
	}
	enc := scSess.Encrypt(raw)
	w.Header().Set("X-Secure-Channel", "v1")
	w.Header().Set("X-Session-Id", scSess.ID)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(enc))
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func extractClientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		if idx := strings.IndexByte(xff, ','); idx >= 0 {
			return strings.TrimSpace(xff[:idx])
		}
		return xff
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}

func bytesTrimSpace(b []byte) []byte {
	return bytes.TrimSpace(b)
}
