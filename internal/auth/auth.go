package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	// SessionTTL is the default lifetime of a login session token (24h).
	SessionTTL = 24 * time.Hour

	// DefaultLoginMaxAttempts is the number of failed attempts before locking.
	DefaultLoginMaxAttempts = 5
	// DefaultLoginWindow is the sliding window for counting failed login attempts.
	DefaultLoginWindow = 60 * time.Minute
	// DefaultLoginLockDuration is how long an IP stays locked after 5 failures.
	DefaultLoginLockDuration = 60 * time.Minute
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrTooManyAttempts    = errors.New("too many login attempts, please try again later")
)

// Session represents an authenticated user session.
type Session struct {
	UserID    int64
	Username  string
	Role      string
	Token     string
	ExpiresAt time.Time
}

// HashPassword hashes a plaintext password using bcrypt.
func HashPassword(pw string) (string, error) {
	if pw == "" {
		return "", errors.New("password must not be empty")
	}
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// VerifyPassword verifies a plaintext password against a bcrypt hash ($2a/$2b/$2y).
// Any other hash format returns false without panicking.
func VerifyPassword(hash, pw string) bool {
	if len(hash) != 60 || pw == "" {
		return false
	}
	switch {
	case strings.HasPrefix(hash, "$2a$"), strings.HasPrefix(hash, "$2b$"):
		return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
	case strings.HasPrefix(hash, "$2y$"):
		normalized := "$2b$" + hash[4:]
		return bcrypt.CompareHashAndPassword([]byte(normalized), []byte(pw)) == nil
	default:
		return false
	}
}

// GenerateToken generates a 43-character base64url (raw, no padding) opaque token from 32 random bytes.
func GenerateToken() (string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf[:]), nil
}

type loginAttemptState struct {
	failures    int
	windowStart time.Time
	lockedUntil time.Time
}

// Manager manages user authentication, in-memory session cache, and login rate limiting.
type Manager struct {
	db *sql.DB

	mu       sync.RWMutex
	sessions map[string]*Session

	rateMu       sync.Mutex
	attempts     map[string]*loginAttemptState
	maxAttempts  int
	window       time.Duration
	lockDuration time.Duration
	nowFunc      func() time.Time
}

// NewManager creates an auth Manager backed by db.
func NewManager(db *sql.DB) *Manager {
	return &Manager{
		db:           db,
		sessions:     make(map[string]*Session),
		attempts:     make(map[string]*loginAttemptState),
		maxAttempts:  DefaultLoginMaxAttempts,
		window:       DefaultLoginWindow,
		lockDuration: DefaultLoginLockDuration,
		nowFunc:      time.Now,
	}
}

// LoadSessions loads non-expired sessions from SQLite into the in-memory cache.
func (m *Manager) LoadSessions(ctx context.Context) (int, error) {
	if m.db == nil {
		return 0, nil
	}
	now := m.nowFunc().UTC()
	rows, err := m.db.QueryContext(ctx, `
		SELECT s.token, s.username, s.expires_at, COALESCE(u.rowid, 0), COALESCE(u.role, 'user')
		FROM sessions s
		LEFT JOIN users u ON u.username = s.username
		WHERE s.expires_at > ? AND COALESCE(u.is_active, 1) = 1
	`, now)
	if err != nil {
		return 0, fmt.Errorf("load sessions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	loaded := make(map[string]*Session)
	for rows.Next() {
		var (
			token, username, role string
			expiresAt             time.Time
			userID                int64
		)
		if err := rows.Scan(&token, &username, &expiresAt, &userID, &role); err != nil {
			return 0, fmt.Errorf("scan session: %w", err)
		}
		if !expiresAt.After(now) {
			continue
		}
		loaded[token] = &Session{
			UserID:    userID,
			Username:  username,
			Role:      role,
			Token:     token,
			ExpiresAt: expiresAt.UTC(),
		}
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("iterate sessions: %w", err)
	}

	m.mu.Lock()
	m.sessions = loaded
	m.mu.Unlock()
	return len(loaded), nil
}

// ValidateToken validates an opaque token against the in-memory session cache.
// It intentionally does not query the database on each request.
func (m *Manager) ValidateToken(token string) (*Session, bool) {
	if token == "" || strings.ContainsAny(token, " \t\r\n") {
		return nil, false
	}
	m.mu.RLock()
	sess, ok := m.sessions[token]
	m.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if !sess.ExpiresAt.After(m.nowFunc().UTC()) {
		m.mu.Lock()
		delete(m.sessions, token)
		m.mu.Unlock()
		return nil, false
	}
	cp := *sess
	return &cp, true
}

// CreateSession creates and persists a new 24-hour session for username.
func (m *Manager) CreateSession(ctx context.Context, userID int64, username, role string) (*Session, error) {
	token, err := GenerateToken()
	if err != nil {
		return nil, err
	}
	now := m.nowFunc().UTC()
	expiresAt := now.Add(SessionTTL)

	if m.db != nil {
		if _, err := m.db.ExecContext(ctx,
			`INSERT INTO sessions (token, username, expires_at, created_at) VALUES (?, ?, ?, ?)`,
			token, username, expiresAt, now,
		); err != nil {
			return nil, fmt.Errorf("insert session: %w", err)
		}
	}

	sess := &Session{
		UserID:    userID,
		Username:  username,
		Role:      role,
		Token:     token,
		ExpiresAt: expiresAt,
	}
	m.mu.Lock()
	for tok, existing := range m.sessions {
		if !existing.ExpiresAt.After(now) {
			delete(m.sessions, tok)
		}
	}
	m.sessions[token] = sess
	m.mu.Unlock()

	cp := *sess
	return &cp, nil
}

// DeleteSession removes a session from memory and DB.
func (m *Manager) DeleteSession(ctx context.Context, token string) error {
	m.mu.Lock()
	delete(m.sessions, token)
	m.mu.Unlock()

	if m.db != nil {
		_, err := m.db.ExecContext(ctx, `DELETE FROM sessions WHERE token = ?`, token)
		return err
	}
	return nil
}

// UserRecord holds the fields returned on successful authentication.
type UserRecord struct {
	UserID    int64
	Username  string
	Email     string
	Nickname  string
	AvatarURL string
	Role      string
}

// Login authenticates a user by username and password, enforcing the 5-failure rate limit
// and writing security_events (login_fail / login_locked).
func (m *Manager) Login(ctx context.Context, clientIP, path, username, password string) (*UserRecord, *Session, error) {
	if clientIP == "" {
		clientIP = "127.0.0.1"
	}
	if path == "" {
		path = "/api/login"
	}

	if m.isLocked(clientIP) {
		return nil, nil, ErrTooManyAttempts
	}

	var (
		userID       int64
		passwordHash string
		email        sql.NullString
		nickname     sql.NullString
		avatarURL    sql.NullString
		role         string
		isActive     int
	)
	err := m.db.QueryRowContext(ctx, `
		SELECT rowid, password_hash, email, nickname, avatar_url, role, is_active
		FROM users
		WHERE username = ?
	`, username).Scan(&userID, &passwordHash, &email, &nickname, &avatarURL, &role, &isActive)

	if err != nil || isActive == 0 || !VerifyPassword(passwordHash, password) {
		failures := m.recordFailure(clientIP)
		kind := "login_fail"
		if failures >= m.maxAttempts {
			kind = "login_locked"
		}
		m.recordSecurityEvent(ctx, clientIP, kind, path, username, fmt.Sprintf("failures=%d", failures), "")
		return nil, nil, ErrInvalidCredentials
	}

	m.resetFailures(clientIP)

	sess, err := m.CreateSession(ctx, userID, username, role)
	if err != nil {
		return nil, nil, err
	}

	return &UserRecord{
		UserID:    userID,
		Username:  username,
		Email:     email.String,
		Nickname:  nickname.String,
		AvatarURL: avatarURL.String,
		Role:      role,
	}, sess, nil
}

func (m *Manager) isLocked(ip string) bool {
	now := m.nowFunc().UTC()
	m.rateMu.Lock()
	defer m.rateMu.Unlock()

	st, ok := m.attempts[ip]
	if !ok {
		return false
	}
	if !st.lockedUntil.IsZero() && now.Before(st.lockedUntil) {
		return true
	}
	if !st.lockedUntil.IsZero() && !now.Before(st.lockedUntil) {
		delete(m.attempts, ip)
	}
	return false
}

func (m *Manager) recordFailure(ip string) int {
	now := m.nowFunc().UTC()
	m.rateMu.Lock()
	defer m.rateMu.Unlock()

	if len(m.attempts) >= 64 {
		for k, entry := range m.attempts {
			if !entry.lockedUntil.IsZero() {
				if !now.Before(entry.lockedUntil) {
					delete(m.attempts, k)
				}
			} else if now.Sub(entry.windowStart) >= m.window {
				delete(m.attempts, k)
			}
		}
	}

	st, ok := m.attempts[ip]
	if !ok || now.Sub(st.windowStart) >= m.window {
		st = &loginAttemptState{
			failures:    0,
			windowStart: now,
		}
		m.attempts[ip] = st
	}
	st.failures++
	if st.failures >= m.maxAttempts {
		st.lockedUntil = now.Add(m.lockDuration)
	}
	return st.failures
}

func (m *Manager) resetFailures(ip string) {
	m.rateMu.Lock()
	delete(m.attempts, ip)
	m.rateMu.Unlock()
}

func (m *Manager) recordSecurityEvent(ctx context.Context, ip, kind, path, username, detail, actor string) {
	if m.db == nil {
		return
	}
	_, _ = m.db.ExecContext(ctx, `
		INSERT INTO security_events (at, ip, kind, path, username, detail, actor)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, m.nowFunc().UTC(), ip, kind, path, username, detail, actor)
}
