package agentws

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultAuthFailureWindow is the 60-second failed auth suppression window.
	DefaultAuthFailureWindow = 60 * time.Second

	// DefaultAuthFailureThreshold is the number of failures within the window
	// before subsequent attempts from the same IP are suppressed with HTTP 429.
	DefaultAuthFailureThreshold = 3
)

// IsRedactedToken reports whether token is a Phase 1 redacted placeholder
// (e.g. "__redacted_agent_token_1__" or "__redacted_token_1__").
func IsRedactedToken(token string) bool {
	trimmed := strings.TrimSpace(token)
	return strings.HasPrefix(trimmed, "__redacted_") && strings.HasSuffix(trimmed, "__")
}

type authFailureEntry struct {
	windowStart time.Time
	failures    int
	suppressed  int
}

// AuthRateLimiter tracks per-IP authentication failures and enforces a 60s
// suppression window to prevent log/CPU flooding.
type AuthRateLimiter struct {
	mu        sync.Mutex
	window    time.Duration
	threshold int
	now       func() time.Time
	entries   map[string]*authFailureEntry
}

func newAuthRateLimiter(window time.Duration, threshold int, clock func() time.Time) *AuthRateLimiter {
	if window <= 0 {
		window = DefaultAuthFailureWindow
	}
	if threshold <= 0 {
		threshold = DefaultAuthFailureThreshold
	}
	if clock == nil {
		clock = time.Now
	}
	return &AuthRateLimiter{
		window:    window,
		threshold: threshold,
		now:       clock,
		entries:   make(map[string]*authFailureEntry),
	}
}

// CheckSuppressed returns (true, suppressedCount) if clientIP is currently in
// a 60s suppression window. When suppressed, it increments the suppressed counter.
func (l *AuthRateLimiter) CheckSuppressed(clientIP string) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.entries[clientIP]
	if !ok {
		return false, 0
	}
	now := l.now()
	if now.Sub(entry.windowStart) >= l.window {
		delete(l.entries, clientIP)
		return false, 0
	}
	if entry.failures >= l.threshold {
		entry.suppressed++
		return true, entry.suppressed
	}
	return false, 0
}

// RecordFailure records an authentication or User-Agent failure for clientIP.
func (l *AuthRateLimiter) RecordFailure(clientIP string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	entry, ok := l.entries[clientIP]
	if !ok || now.Sub(entry.windowStart) >= l.window {
		l.entries[clientIP] = &authFailureEntry{
			windowStart: now,
			failures:    1,
		}
		return
	}
	entry.failures++
}

// Reset clears failure state for clientIP (e.g. on successful auth).
func (l *AuthRateLimiter) Reset(clientIP string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, clientIP)
}

// Cleanup removes expired entries from the rate limiter map.
func (l *AuthRateLimiter) Cleanup() {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	for ip, entry := range l.entries {
		if now.Sub(entry.windowStart) >= l.window {
			delete(l.entries, ip)
		}
	}
}

func extractClientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		if first, _, ok := strings.Cut(xff, ","); ok {
			xff = first
		}
		if ip := strings.TrimSpace(xff); ip != "" {
			return ip
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}
