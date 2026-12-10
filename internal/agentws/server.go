package agentws

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"mmwx-oss/internal/ops"
	"mmwx-oss/internal/storage"
)

const (
	// AgentWSPath is the Master <-> Agent WebSocket endpoint path.
	AgentWSPath = "/api/remote/ws"

	// RequiredUserAgent is the mandatory User-Agent header for agent WS connections.
	RequiredUserAgent = "miaomiaowux/0.1"

	// DefaultReadTimeout is the 300s WS ReadDeadline per SPEC-8.
	DefaultReadTimeout = 300 * time.Second

	// DefaultStaleConnTimeout is the 300s stale connection cleanup threshold per SPEC-8.
	DefaultStaleConnTimeout = 300 * time.Second

	// DefaultMaxFrameBytes caps a single incoming WS message at 16 MiB.
	DefaultMaxFrameBytes int64 = 16 << 20
)

// Server is the Master-side Agent WebSocket hub and http.Handler.
type Server struct {
	db     *sql.DB
	opsSvc *ops.Service

	// Optional configuration fields (safe to set before ServeHTTP).
	SigningPrivKey    ed25519.PrivateKey
	RequireEncryption bool
	LeaseFeaturesRev  string

	readTimeout     time.Duration
	staleTimeout    time.Duration
	leaseAckTimeout time.Duration
	maxFrameBytes   int64
	now             func() time.Time

	rateLimiter *AuthRateLimiter

	connsMu     sync.RWMutex
	conns       map[int64]*AgentConn
	leaseStates sync.Map // map[int64]*LeaseState
	limiterAcks sync.Map // map[string]LimiterConfigAckPayload

	reqSeq atomic.Uint64
	wg     sync.WaitGroup
}

// NewServer creates a new Agent WebSocket Server backed by db.
func NewServer(db *sql.DB) *Server {
	var opsSvc *ops.Service
	if db != nil {
		opsSvc = &ops.Service{
			Store: &storage.Store{
				DB:     db,
				Driver: "sqlite",
			},
		}
	}
	return &Server{
		db:              db,
		opsSvc:          opsSvc,
		readTimeout:     DefaultReadTimeout,
		staleTimeout:    DefaultStaleConnTimeout,
		leaseAckTimeout: DefaultLeaseAckTimeout,
		maxFrameBytes:   DefaultMaxFrameBytes,
		now:             time.Now,
		rateLimiter:     newAuthRateLimiter(DefaultAuthFailureWindow, DefaultAuthFailureThreshold, time.Now),
		conns:           make(map[int64]*AgentConn),
	}
}

// SetClock overrides the internal clock (intended for deterministic tests).
func (s *Server) SetClock(fn func() time.Time) {
	if fn == nil {
		fn = time.Now
	}
	s.now = fn
	s.rateLimiter.mu.Lock()
	s.rateLimiter.now = fn
	s.rateLimiter.mu.Unlock()
}

// SetAuthRateLimit configures the failed auth suppression window and threshold.
func (s *Server) SetAuthRateLimit(window time.Duration, threshold int) {
	s.rateLimiter = newAuthRateLimiter(window, threshold, s.now)
}

// SetLeaseAckTimeout overrides the 30s agent_lease_ack wait timeout.
func (s *Server) SetLeaseAckTimeout(d time.Duration) {
	if d > 0 {
		s.leaseAckTimeout = d
	}
}

// ServeHTTP handles GET /api/remote/ws upgrades from agents.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	clientIP := extractClientIP(r)

	// 1. Check 60s failure suppression window first or after UA check?
	// Check suppression first to drop abusive floods immediately, and also enforce UA.
	if suppressed, count := s.rateLimiter.CheckSuppressed(clientIP); suppressed {
		http.Error(w, "Too many failed auth", http.StatusTooManyRequests)
		if count > 0 {
			log.Printf("[Remote WS] Suppressed %d connection attempts from %s in last 60s", count, clientIP)
		}
		return
	}

	// 2. Mandatory User-Agent check: User-Agent == "miaomiaowux/0.1".
	if r.Header.Get("User-Agent") != RequiredUserAgent {
		s.rateLimiter.RecordFailure(clientIP)
		http.Error(w, "Forbidden", http.StatusForbidden)
		log.Printf("[Remote WS] Rejected connection from %s: invalid User-Agent", r.RemoteAddr)
		return
	}

	// 3. Upgrade to RFC 6455 WebSocket.
	ws, err := upgradeWebSocket(w, r)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		log.Printf("[Remote WS] upgrade failed from %s: %v", clientIP, err)
		return
	}

	conn := &AgentConn{
		ws:       ws,
		ClientIP: clientIP,
		lastSeen: s.now(),
	}
	log.Printf("[Remote WS] new connection from %s", clientIP)

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.readLoop(conn)
	}()
}

func (s *Server) readLoop(conn *AgentConn) {
	defer func() {
		_ = conn.Close()
		s.unregisterConn(conn)
	}()

	for {
		_ = conn.ws.SetReadDeadline(time.Now().Add(s.readTimeout))
		_, data, err := conn.ws.readMessage(s.maxFrameBytes)
		if err != nil {
			if !errors.Is(err, io.EOF) && !errors.Is(err, errConnClosed) {
				log.Printf("[Remote WS] read error from %s (%s): %v", conn.ClientIP, conn.ServerName, err)
			}
			return
		}
		conn.touch(s.now())

		frame, err := DecodeFrame(data)
		if err != nil {
			log.Printf("[Remote WS] decode frame from %s failed: %v", conn.ClientIP, err)
			continue
		}

		s.dispatchFrame(context.Background(), conn, frame)
	}
}

func (s *Server) registerConn(conn *AgentConn) {
	s.connsMu.Lock()
	s.conns[conn.ServerID] = conn
	s.connsMu.Unlock()
}

func (s *Server) unregisterConn(conn *AgentConn) {
	if !conn.IsAuthenticated() {
		return
	}
	removed := false
	s.connsMu.Lock()
	if cur, ok := s.conns[conn.ServerID]; ok && cur == conn {
		delete(s.conns, conn.ServerID)
		removed = true
	}
	s.connsMu.Unlock()

	// 仅当断开的是当前登记的已认证连接时，才将数据库状态置为 offline 并记录 offline_since；
	// 匿名连接与已被同 IP 新连接替换的旧连接不写库。
	if !removed || s.db == nil || conn.ServerID <= 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := s.db.ExecContext(ctx, `
		UPDATE remote_servers
		SET status = 'offline',
		    offline_since = CURRENT_TIMESTAMP,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		conn.ServerID,
	); err != nil {
		log.Printf("[Remote WS] 断线更新 remote_servers 为 offline 失败 (server_id=%d): %v", conn.ServerID, err)
	}
}

func (s *Server) getConn(serverID int64) (*AgentConn, bool) {
	s.connsMu.RLock()
	conn, ok := s.conns[serverID]
	s.connsMu.RUnlock()
	if !ok || conn == nil || conn.ws.closed.Load() {
		return nil, false
	}
	return conn, true
}

// IsConnected reports whether serverID currently has an active authenticated WS connection.
func (s *Server) IsConnected(serverID int64) bool {
	_, ok := s.getConn(serverID)
	return ok
}

// ConnectedServerIDs returns a snapshot of currently connected server IDs.
func (s *Server) ConnectedServerIDs() []int64 {
	s.connsMu.RLock()
	defer s.connsMu.RUnlock()
	ids := make([]int64, 0, len(s.conns))
	for id, c := range s.conns {
		if c != nil && !c.ws.closed.Load() {
			ids = append(ids, id)
		}
	}
	return ids
}

// CleanupStaleConnections closes connections idle longer than staleTimeout (300s).
func (s *Server) CleanupStaleConnections() int {
	now := s.now()
	var stale []*AgentConn

	s.connsMu.RLock()
	for _, c := range s.conns {
		if now.Sub(c.LastSeen()) >= s.staleTimeout {
			stale = append(stale, c)
		}
	}
	s.connsMu.RUnlock()

	for _, c := range stale {
		log.Printf("[Remote WS] closing stale connection for server %d (%s)", c.ServerID, c.ServerName)
		_ = c.Close()
		s.unregisterConn(c)
	}
	s.rateLimiter.Cleanup()
	return len(stale)
}

// StartCleanupLoop periodically cleans up stale connections until ctx is canceled.
func (s *Server) StartCleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.CleanupStaleConnections()
		}
	}
}

// Close closes all active agent connections and waits for reader goroutines to exit.
func (s *Server) Close() {
	s.connsMu.Lock()
	conns := make([]*AgentConn, 0, len(s.conns))
	for _, c := range s.conns {
		conns = append(conns, c)
	}
	s.conns = make(map[int64]*AgentConn)
	s.connsMu.Unlock()

	for _, c := range conns {
		_ = c.Close()
	}
	s.wg.Wait()
}

func (s *Server) sendToServer(serverID int64, frameType string, payload any) error {
	conn, ok := s.getConn(serverID)
	if !ok {
		return fmt.Errorf("%w: server %d", ErrNotConnected, serverID)
	}
	return conn.sendFrame(frameType, payload)
}

func (s *Server) broadcastFrame(frameType string, payload any) {
	s.connsMu.RLock()
	conns := make([]*AgentConn, 0, len(s.conns))
	for _, c := range s.conns {
		conns = append(conns, c)
	}
	s.connsMu.RUnlock()

	for _, c := range conns {
		_ = c.sendFrame(frameType, payload)
	}
}

func (s *Server) nextRequestID(serverID int64) string {
	seq := s.reqSeq.Add(1)
	return fmt.Sprintf("%d-%d-%d", serverID, s.now().UnixNano(), seq)
}

// AgentConn represents a single connected agent WebSocket session.
type AgentConn struct {
	ws       *wsConn
	ClientIP string

	mu            sync.RWMutex
	authenticated bool
	ServerID      int64
	ServerName    string
	Auth          AuthPayload
	lastSeen      time.Time

	pendingRPC    sync.Map // map[string]chan RPCReplyPayload or chan rpcStreamMsg
	pendingProbes sync.Map // map[string]chan DomainLatencyResultPayload
}

func (c *AgentConn) setAuthenticated(serverID int64, serverName string, auth AuthPayload) {
	c.mu.Lock()
	c.authenticated = true
	c.ServerID = serverID
	c.ServerName = serverName
	c.Auth = auth
	c.mu.Unlock()
}

// IsAuthenticated reports whether this connection has completed "auth".
func (c *AgentConn) IsAuthenticated() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.authenticated
}

func (c *AgentConn) touch(t time.Time) {
	c.mu.Lock()
	c.lastSeen = t
	c.mu.Unlock()
}

// LastSeen returns the timestamp of the last received frame.
func (c *AgentConn) LastSeen() time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lastSeen
}

func (c *AgentConn) sendFrame(frameType string, payload any) error {
	raw, err := EncodeFrame(frameType, payload)
	if err != nil {
		return err
	}
	return c.ws.writeEncryptedOrPlain(raw)
}

func (c *AgentConn) sendPlainFrame(frameType string, payload any) error {
	raw, err := EncodeFrame(frameType, payload)
	if err != nil {
		return err
	}
	return c.ws.writePlainText(raw)
}

func (c *AgentConn) sendAuthFailure(msg string) error {
	return c.sendFrame(FrameAuthResult, AuthResultPayload{
		Success: false,
		Message: msg,
	})
}

// Close closes the underlying WebSocket connection.
func (c *AgentConn) Close() error {
	return c.ws.Close()
}
