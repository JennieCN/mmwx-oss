package agentws

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultLeaseAckTimeout is the 30s timeout waiting for agent_lease_ack.
	DefaultLeaseAckTimeout = 30 * time.Second

	// MaxLeaseAckAttempts is the maximum number of attempts in the 3-retry state machine.
	MaxLeaseAckAttempts = 3
)

// LeaseOptions configures expected fields and server hash for SendAgentLease.
type LeaseOptions struct {
	ExpectedServerHash string
	RequireIdentity    bool
	Timeout            time.Duration
}

// LeaseState tracks the per-server agent_lease issuance and 3-retry ACK state machine.
type LeaseState struct {
	mu                  sync.Mutex
	serverID            int64
	generation          uint64
	issuedGeneration    uint64
	pending             bool
	pendingConn         *AgentConn
	expectedRequestID   string
	expectedIdentity    string
	expectedServerHash  string
	requireIdentity     bool
	attempts            int
	lastPayload         AgentLeasePayload
	timer               *time.Timer
	waiters             []chan error
	lastError           error
	permanentlyRejected bool
	activated           bool
}

// LeaseSnapshot is a read-only view of a server's lease state for diagnostics/tests.
type LeaseSnapshot struct {
	Generation          uint64
	IssuedGeneration    uint64
	Pending             bool
	Attempts            int
	Activated           bool
	PermanentlyRejected bool
	LastError           error
}

func (s *Server) getOrCreateLeaseState(serverID int64) *LeaseState {
	if v, ok := s.leaseStates.Load(serverID); ok {
		return v.(*LeaseState)
	}
	st := &LeaseState{serverID: serverID}
	actual, _ := s.leaseStates.LoadOrStore(serverID, st)
	return actual.(*LeaseState)
}

// GetLeaseSnapshot returns the current lease state snapshot for serverID.
func (s *Server) GetLeaseSnapshot(serverID int64) (LeaseSnapshot, bool) {
	v, ok := s.leaseStates.Load(serverID)
	if !ok {
		return LeaseSnapshot{}, false
	}
	st := v.(*LeaseState)
	st.mu.Lock()
	defer st.mu.Unlock()
	return LeaseSnapshot{
		Generation:          st.generation,
		IssuedGeneration:    st.issuedGeneration,
		Pending:             st.pending,
		Attempts:            st.attempts,
		Activated:           st.activated,
		PermanentlyRejected: st.permanentlyRejected,
		LastError:           st.lastError,
	}, true
}

// SendAgentLease issues an agent_lease frame to the connected server and registers
// a waiter channel that resolves when agent_lease_ack succeeds, permanently fails,
// exhausts 3 attempts, or times out.
func (s *Server) SendAgentLease(ctx context.Context, serverID int64, payload AgentLeasePayload, opts ...LeaseOptions) error {
	conn, ok := s.getConn(serverID)
	if !ok {
		return fmt.Errorf("server %d: %w", serverID, ErrNotConnected)
	}

	var opt LeaseOptions
	if len(opts) > 0 {
		opt = opts[0]
	}
	timeout := opt.Timeout
	if timeout <= 0 {
		timeout = s.leaseAckTimeout
	}

	if payload.RequestID == "" {
		payload.RequestID = s.nextRequestID(serverID)
	}

	st := s.getOrCreateLeaseState(serverID)
	waitCh := make(chan error, 1)

	st.mu.Lock()
	if st.timer != nil {
		st.timer.Stop()
		st.timer = nil
	}
	st.generation++
	gen := st.generation
	st.issuedGeneration = gen
	st.pending = true
	st.pendingConn = conn
	st.expectedRequestID = payload.RequestID
	st.expectedIdentity = payload.LicenseIdentity
	st.expectedServerHash = opt.ExpectedServerHash
	st.requireIdentity = opt.RequireIdentity
	st.attempts = 0
	st.lastPayload = payload
	st.lastError = nil
	st.permanentlyRejected = false
	st.activated = false
	st.waiters = append(st.waiters, waitCh)

	st.timer = time.AfterFunc(timeout, func() {
		s.handleLeaseAckTimeout(serverID, gen)
	})
	st.mu.Unlock()

	if err := conn.sendFrame(FrameAgentLease, payload); err != nil {
		st.mu.Lock()
		if st.pending && st.generation == gen {
			st.pending = false
			st.issuedGeneration = 0
			st.pendingConn = nil
			if st.timer != nil {
				st.timer.Stop()
				st.timer = nil
			}
			st.lastError = err
			st.notifyWaitersLocked(err)
		}
		st.mu.Unlock()
		return err
	}

	select {
	case err := <-waitCh:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Server) handleLeaseAckTimeout(serverID int64, gen uint64) {
	v, ok := s.leaseStates.Load(serverID)
	if !ok {
		return
	}
	st := v.(*LeaseState)
	st.mu.Lock()
	defer st.mu.Unlock()

	if !st.pending || st.generation != gen {
		return
	}
	if st.attempts+1 < MaxLeaseAckAttempts && st.pendingConn != nil {
		st.attempts++
		st.lastPayload.RequestID = s.nextRequestID(serverID)
		st.expectedRequestID = st.lastPayload.RequestID
		payload := st.lastPayload
		conn := st.pendingConn
		timeout := s.leaseAckTimeout
		st.timer = time.AfterFunc(timeout, func() {
			s.handleLeaseAckTimeout(serverID, gen)
		})
		go func() {
			_ = conn.sendFrame(FrameAgentLease, payload)
		}()
		return
	}

	err := fmt.Errorf("agent_lease_ack timed out after %d attempts", st.attempts+1)
	st.pending = false
	st.issuedGeneration = 0
	st.pendingConn = nil
	st.timer = nil
	st.lastError = err
	st.notifyWaitersLocked(err)
}

func (s *Server) handleAgentLeaseAck(conn *AgentConn, ack AgentLeaseAckPayload) {
	v, ok := s.leaseStates.Load(conn.ServerID)
	if !ok {
		return
	}
	st := v.(*LeaseState)

	st.mu.Lock()
	// Four-fold stale / mismatch guard per SPEC-5 igjYRa1.
	if !st.pending || st.generation != st.issuedGeneration || st.pendingConn != conn {
		gen := st.generation
		st.mu.Unlock()
		log.Printf("[Remote WS] ignored agent_lease_ack from %s before current generation %d was issued", conn.ServerName, gen)
		return
	}
	if st.expectedRequestID != "" && ack.RequestID != st.expectedRequestID {
		expected := st.expectedRequestID
		st.mu.Unlock()
		log.Printf("[Remote WS] ignored stale agent_lease_ack from %s: request_id=%q expected=%q", conn.ServerName, ack.RequestID, expected)
		return
	}
	if st.requireIdentity && st.expectedIdentity != "" && ack.LicenseIdentity != st.expectedIdentity {
		expected := st.expectedIdentity
		st.mu.Unlock()
		log.Printf("[Remote WS] ignored stale agent_lease_ack from %s: lease_identity=%s current=%s", conn.ServerName, ack.LicenseIdentity, expected)
		return
	}
	if st.expectedServerHash != "" && ack.ServerHash != st.expectedServerHash {
		expected := st.expectedServerHash
		st.mu.Unlock()
		log.Printf("[Remote WS] ignored stale agent_lease_ack from %s: server_hash=%s current=%s", conn.ServerName, ack.ServerHash, expected)
		return
	}

	if ack.Success {
		st.pending = false
		st.issuedGeneration = 0
		st.pendingConn = nil
		st.expectedRequestID = ""
		st.activated = true
		st.lastError = nil
		if st.timer != nil {
			st.timer.Stop()
			st.timer = nil
		}
		st.notifyWaitersLocked(nil)
		st.mu.Unlock()
		log.Printf("[Remote WS] Agent %s activated signed lease (server_hash=%s)", conn.ServerName, ack.ServerHash)
		return
	}

	reason := strings.TrimSpace(ack.Error)
	if reason == "" {
		reason = fmt.Sprintf("stale lease ACK identity=%.12s hash=%.12s", ack.LicenseIdentity, ack.ServerHash)
	}

	if isRetryableLeaseAck(ack) {
		if st.attempts+1 < MaxLeaseAckAttempts {
			st.attempts++
			st.lastPayload.RequestID = s.nextRequestID(conn.ServerID)
			st.expectedRequestID = st.lastPayload.RequestID
			payload := st.lastPayload
			gen := st.generation
			if st.timer != nil {
				st.timer.Stop()
			}
			st.timer = time.AfterFunc(s.leaseAckTimeout, func() {
				s.handleLeaseAckTimeout(conn.ServerID, gen)
			})
			st.mu.Unlock()
			if err := conn.sendFrame(FrameAgentLease, payload); err != nil {
				log.Printf("[Remote WS] Agent %s reissue agent_lease failed: %v", conn.ServerName, err)
			}
			return
		}

		err := fmt.Errorf("lease ACK failed after %d attempts: %s", st.attempts+1, reason)
		st.pending = false
		st.issuedGeneration = 0
		st.pendingConn = nil
		if st.timer != nil {
			st.timer.Stop()
			st.timer = nil
		}
		st.lastError = err
		st.notifyWaitersLocked(err)
		attempts := st.attempts + 1
		st.mu.Unlock()
		log.Printf("[Remote WS] Agent %s lease ACK failed after %d attempts: %v", conn.ServerName, attempts, err)
		return
	}

	err := fmt.Errorf("lease activation permanently rejected: %s", reason)
	st.pending = false
	st.issuedGeneration = 0
	st.pendingConn = nil
	st.permanentlyRejected = true
	if st.timer != nil {
		st.timer.Stop()
		st.timer = nil
	}
	st.lastError = err
	st.notifyWaitersLocked(err)
	st.mu.Unlock()
	log.Printf("[Remote WS] Agent %s lease activation permanently rejected: %v", conn.ServerName, err)
}

func (st *LeaseState) notifyWaitersLocked(err error) {
	for _, ch := range st.waiters {
		select {
		case ch <- err:
		default:
		}
	}
	st.waiters = nil
}

func isRetryableLeaseAck(ack AgentLeaseAckPayload) bool {
	code := strings.ToLower(strings.TrimSpace(ack.Code))
	switch code {
	case "permanently_rejected", "invalid_license", "license_revoked", "forbidden", "unauthorized", "machine_mismatch":
		return false
	case "stale_lease", "retry", "rate_limited", "temporary_error", "timeout":
		return true
	}
	if ack.RetryAfter > 0 || ack.UpstreamStatus == 429 || ack.UpstreamStatus >= 500 {
		return true
	}
	if ack.UpstreamStatus >= 400 && ack.UpstreamStatus < 500 {
		return false
	}
	return strings.TrimSpace(ack.Error) == ""
}
