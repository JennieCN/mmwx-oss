package auth

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"mmwx-oss/internal/config"
	"mmwx-oss/internal/storage"
)

func openTestDB(t *testing.T) *storage.Store {
	t.Helper()
	ctx := context.Background()
	cfg := config.DefaultDatabaseConfig(t.TempDir())
	store, err := storage.Open(ctx, cfg)
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	if _, err := store.Migrate(ctx); err != nil {
		t.Fatalf("store.Migrate: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func TestPasswordHashAndVerify(t *testing.T) {
	pw := "S3cur3P@ss!"
	hash, err := HashPassword(pw)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if !VerifyPassword(hash, pw) {
		t.Fatal("VerifyPassword should return true for valid password")
	}
	if VerifyPassword(hash, "wrong") {
		t.Fatal("VerifyPassword should return false for wrong password")
	}

	// $2y$ prefix compatibility
	yHash := "$2y$" + hash[4:]
	if !VerifyPassword(yHash, pw) {
		t.Fatal("VerifyPassword should accept $2y$ bcrypt hashes")
	}

	// Non-bcrypt formats must return false without panicking
	for _, bad := range []string{"", "plaintext", "$argon2id$v=19$m=65536", "$1$abc", "$2a$10$short"} {
		if VerifyPassword(bad, pw) {
			t.Fatalf("VerifyPassword(%q) should return false", bad)
		}
	}
}

func TestLoginRateLimitAndSecurityEvents(t *testing.T) {
	store := openTestDB(t)
	ctx := context.Background()

	hash, err := HashPassword("CorrectPass123!")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if _, err := store.DB.ExecContext(ctx,
		`INSERT INTO users (username, password_hash, email, nickname, role, is_active) VALUES (?, ?, ?, ?, 'admin', 1)`,
		"testadmin", hash, "testadmin@example.local", "Test Admin",
	); err != nil {
		t.Fatalf("insert user: %v", err)
	}

	mgr := NewManager(store.DB)

	// Failures 1..5 -> ErrInvalidCredentials (401)
	for i := 1; i <= 5; i++ {
		_, _, err := mgr.Login(ctx, "127.0.0.1", "/api/login", "testadmin", "wrong")
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("attempt %d: expected ErrInvalidCredentials, got %v", i, err)
		}
	}

	// Attempt 6 -> ErrTooManyAttempts (429), even with correct password
	_, _, err = mgr.Login(ctx, "127.0.0.1", "/api/login", "testadmin", "CorrectPass123!")
	if !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("attempt 6: expected ErrTooManyAttempts, got %v", err)
	}

	// Verify security_events: 4 login_fail + 1 login_locked
	rows, err := store.DB.QueryContext(ctx, `SELECT kind, ip, username FROM security_events ORDER BY id ASC`)
	if err != nil {
		t.Fatalf("query security_events: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var kinds []string
	for rows.Next() {
		var kind, ip, user string
		if err := rows.Scan(&kind, &ip, &user); err != nil {
			t.Fatalf("scan event: %v", err)
		}
		if ip != "127.0.0.1" || user != "testadmin" {
			t.Fatalf("unexpected event metadata: ip=%s user=%s", ip, user)
		}
		kinds = append(kinds, kind)
	}
	want := []string{"login_fail", "login_fail", "login_fail", "login_fail", "login_locked"}
	if len(kinds) != len(want) {
		t.Fatalf("expected %d security_events, got %d (%v)", len(want), len(kinds), kinds)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("event %d: want %s, got %s", i, want[i], kinds[i])
		}
	}

	// After simulated restart (new Manager), login succeeds and issues 43-char token
	mgr2 := NewManager(store.DB)
	user, sess, err := mgr2.Login(ctx, "127.0.0.1", "/api/login", "testadmin", "CorrectPass123!")
	if err != nil {
		t.Fatalf("login after restart: %v", err)
	}
	if len(sess.Token) != 43 {
		t.Fatalf("expected 43-char token, got %d (%q)", len(sess.Token), sess.Token)
	}
	if user.Role != "admin" {
		t.Fatalf("expected role admin, got %s", user.Role)
	}

	// Modifying DB expires_at does not invalidate active in-memory session
	if _, err := store.DB.ExecContext(ctx, `UPDATE sessions SET expires_at = '2020-01-01T00:00:00Z'`); err != nil {
		t.Fatalf("update sessions: %v", err)
	}
	if _, ok := mgr2.ValidateToken(sess.Token); !ok {
		t.Fatal("in-memory session should remain valid even after DB expires_at mutation")
	}

	// After reload from DB, expired session is filtered out
	mgr3 := NewManager(store.DB)
	n, err := mgr3.LoadSessions(ctx)
	if err != nil {
		t.Fatalf("LoadSessions: %v", err)
	}
	if n != 0 {
		t.Fatalf("expected 0 loaded sessions after expiry, got %d", n)
	}
	if _, ok := mgr3.ValidateToken(sess.Token); ok {
		t.Fatal("expired session should not validate after reload")
	}
	// Bearer prefix must not validate
	if _, ok := mgr2.ValidateToken("Bearer " + sess.Token); ok {
		t.Fatal("Bearer-prefixed token must not validate")
	}

	// Verify TTL is 24h
	if diff := sess.ExpiresAt.Sub(time.Now().UTC()); diff < 23*time.Hour || diff > 25*time.Hour {
		t.Fatalf("unexpected session TTL: %v", diff)
	}
}

func TestInMemoryCachesEvictExpired(t *testing.T) {
	mgr := NewManager(nil)
	now := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	mgr.nowFunc = func() time.Time { return now }

	// 1. Expired sessions are swept when creating a new session.
	if _, err := mgr.CreateSession(context.Background(), 1, "u1", "user"); err != nil {
		t.Fatalf("CreateSession u1: %v", err)
	}
	now = now.Add(SessionTTL + time.Minute)
	if _, err := mgr.CreateSession(context.Background(), 2, "u2", "user"); err != nil {
		t.Fatalf("CreateSession u2: %v", err)
	}
	mgr.mu.RLock()
	sessCount := len(mgr.sessions)
	mgr.mu.RUnlock()
	if sessCount != 1 {
		t.Fatalf("expected expired session to be evicted, got len=%d", sessCount)
	}

	// 2. Expired login attempt states are evicted once map crosses sweep threshold.
	for i := 0; i < 70; i++ {
		mgr.recordFailure(fmt.Sprintf("198.51.100.%d", i))
	}
	now = now.Add(DefaultLoginWindow + time.Minute)
	mgr.recordFailure("203.0.113.1")
	mgr.rateMu.Lock()
	attemptCount := len(mgr.attempts)
	mgr.rateMu.Unlock()
	if attemptCount != 1 {
		t.Fatalf("expected expired attempts to be evicted, got len=%d", attemptCount)
	}
}
