package ops

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/pem"
	"errors"
	"math/big"
	"testing"
	"time"

	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/rpc"
	"mmwx-oss/internal/storage"
)

var allCertificateOps = []string{
	"219ebe2e21b1ad50",
	"43289d1438de5fef",
	"72869732a9fa1309",
	"bc529e266a88b533",
	"c62b514bb9499231",
	"cfb579f5a1fcb8da",
	"e0f44f252fad4fde",
	"fc9af22965e19902",
}

func setupCertificatesTestEnv(t *testing.T) (*storage.Store, *rpc.Registry, *Service) {
	t.Helper()
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open(:memory:): %v", err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys = ON;"); err != nil {
		_ = db.Close()
		t.Fatalf("enable foreign_keys: %v", err)
	}
	store := &storage.Store{DB: db, Driver: "sqlite", DSN: ":memory:"}
	t.Cleanup(func() { _ = store.Close() })

	if _, err := store.Migrate(ctx); err != nil {
		t.Fatalf("store.Migrate: %v", err)
	}

	reg := rpc.NewRegistry()
	svc := &Service{Store: store}
	RegisterCertificates(svc, reg)
	return store, reg, svc
}

func generateSelfSignedPEM(t *testing.T, domain string) (string, string) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: domain},
		DNSNames:     []string{domain},
		NotBefore:    time.Now().Add(-time.Hour).UTC(),
		NotAfter:     time.Now().Add(90 * 24 * time.Hour).UTC(),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("CreateCertificate: %v", err)
	}
	keyDER, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		t.Fatalf("MarshalECPrivateKey: %v", err)
	}
	certPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	keyPEM := string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}))
	return certPEM, keyPEM
}

func TestCertificatesRegistrationAndAuthBoundary(t *testing.T) {
	_, reg, _ := setupCertificatesTestEnv(t)
	userSess := &auth.Session{UserID: 2, Username: "alice", Role: "user", Token: "tok-user"}

	for _, op := range allCertificateOps {
		if _, ok := reg.Lookup(rpc.ScopeAdmin, op); !ok {
			t.Fatalf("expected opcode %s registered in ScopeAdmin", op)
		}
		if _, ok := reg.Lookup(rpc.ScopeUser, op); ok {
			t.Fatalf("expected opcode %s NOT registered in ScopeUser", op)
		}

		// Nil session -> 401
		_, err := callRPC(t, reg, rpc.ScopeAdmin, op, nil, nil, nil)
		var se *rpc.StatusError
		if !errors.As(err, &se) || se.Status != 401 {
			t.Fatalf("op %s with nil session: expected 401, got %v", op, err)
		}

		// User role session -> 403
		_, err = callRPC(t, reg, rpc.ScopeAdmin, op, userSess, nil, nil)
		if !errors.As(err, &se) || se.Status != 403 {
			t.Fatalf("op %s with user session: expected 403, got %v", op, err)
		}
	}
}

func TestCertificatesCRUDTogglesAndACMEPlaceholder(t *testing.T) {
	_, reg, _ := setupCertificatesTestEnv(t)
	adm := adminSession()

	// 1. Initial list should be empty.
	listRes, err := callRPC(t, reg, rpc.ScopeAdmin, "72869732a9fa1309", adm, nil, nil)
	if err != nil {
		t.Fatalf("initial list: %v", err)
	}
	certs := listRes.(map[string]any)["certificates"].([]map[string]any)
	if len(certs) != 0 {
		t.Fatalf("expected 0 certificates, got %d", len(certs))
	}

	// 2. Upload manual certificate (219ebe2e21b1ad50).
	certPEM, keyPEM := generateSelfSignedPEM(t, "example.com")
	upRes, err := callRPC(t, reg, rpc.ScopeAdmin, "219ebe2e21b1ad50", adm, map[string]any{
		"domain":   "example.com",
		"email":    "ops@example.com",
		"cert_pem": certPEM,
		"key_pem":  keyPEM,
	}, nil)
	if err != nil {
		t.Fatalf("upload certificate: %v", err)
	}
	createdResp, ok := upRes.(rpc.Response)
	if !ok || createdResp.Status != 201 {
		t.Fatalf("expected 201 Created, got %#v", upRes)
	}
	certID := createdResp.Body.(map[string]any)["id"].(int64)

	// Re-upload same domain updates in place without duplicate error.
	reUpRes, err := callRPC(t, reg, rpc.ScopeAdmin, "219ebe2e21b1ad50", adm, map[string]any{
		"domain":   "example.com",
		"cert_pem": certPEM,
		"key_pem":  keyPEM,
	}, nil)
	if err != nil {
		t.Fatalf("re-upload certificate: %v", err)
	}
	if reUpMap := reUpRes.(map[string]any); reUpMap["id"].(int64) != certID || reUpMap["updated"] != true {
		t.Fatalf("expected in-place update for id=%d, got %#v", certID, reUpMap)
	}

	// 3. Toggle auto_renew (c62b514bb9499231) and auto_deploy (e0f44f252fad4fde).
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "c62b514bb9499231", adm, map[string]any{
		"id":         certID,
		"auto_renew": true,
	}, nil); err != nil {
		t.Fatalf("toggle auto_renew: %v", err)
	}
	if _, err := callRPC(t, reg, rpc.ScopeAdmin, "e0f44f252fad4fde", adm, map[string]any{
		"id":          certID,
		"auto_deploy": true,
	}, nil); err != nil {
		t.Fatalf("toggle auto_deploy: %v", err)
	}

	// 4. Deploy valid certificate (bc529e266a88b533).
	depRes, err := callRPC(t, reg, rpc.ScopeAdmin, "bc529e266a88b533", adm, map[string]any{
		"id": certID,
	}, nil)
	if err != nil {
		t.Fatalf("deploy certificate: %v", err)
	}
	if depRes.(map[string]any)["deployed"] != true {
		t.Fatalf("expected deployed=true, got %#v", depRes)
	}

	// 5. Request ACME certificate (cfb579f5a1fcb8da) -> persists pending row + returns 501.
	_, err = callRPC(t, reg, rpc.ScopeAdmin, "cfb579f5a1fcb8da", adm, map[string]any{
		"domain":              "acme.example.com",
		"include_root_domain": true,
	}, nil)
	var se *rpc.StatusError
	if !errors.As(err, &se) || se.Status != 501 {
		t.Fatalf("expected 501 Not Implemented for ACME request, got %v", err)
	}
	acmeBody := se.Body.(map[string]any)
	acmeID := acmeBody["id"].(int64)
	if acmeBody["status"] != "pending" || acmeBody["include_root_domain"] != true {
		t.Fatalf("unexpected ACME 501 body: %#v", acmeBody)
	}

	// Deploying pending ACME certificate without PEM should fail with 400.
	_, err = callRPC(t, reg, rpc.ScopeAdmin, "bc529e266a88b533", adm, map[string]any{
		"id": acmeID,
	}, nil)
	if !errors.As(err, &se) || se.Status != 400 {
		t.Fatalf("expected 400 deploying pending cert without PEM, got %v", err)
	}

	// 6. Unknown no-arg POST op (43289d1438de5fef) -> generic envelope.
	unkRes, err := callRPC(t, reg, rpc.ScopeAdmin, "43289d1438de5fef", adm, nil, nil)
	if err != nil {
		t.Fatalf("unknown op 43289d1438de5fef: %v", err)
	}
	if unkMap := unkRes.(map[string]any); unkMap["success"] != true {
		t.Fatalf("expected generic envelope success=true, got %#v", unkMap)
	}

	// 7. List and verify persisted fields.
	listRes, err = callRPC(t, reg, rpc.ScopeAdmin, "72869732a9fa1309", adm, nil, nil)
	if err != nil {
		t.Fatalf("list certificates: %v", err)
	}
	certs = listRes.(map[string]any)["certificates"].([]map[string]any)
	if len(certs) != 2 {
		t.Fatalf("expected 2 certificates, got %d", len(certs))
	}
	if certs[0]["auto_renew"] != true || certs[0]["auto_deploy"] != true || certs[0]["has_cert"] != true || certs[0]["has_key"] != true {
		t.Fatalf("unexpected first cert state: %#v", certs[0])
	}
	if _, hasIssueDate := certs[0]["issue_date"]; !hasIssueDate {
		t.Fatalf("expected parsed issue_date on uploaded X.509 cert")
	}
	if certs[1]["domain"] != "acme.example.com" || certs[1]["status"] != "pending" {
		t.Fatalf("unexpected second cert state: %#v", certs[1])
	}

	// 8. Delete via {data: {id}} (fc9af22965e19902) and via {id}.
	delRes1, err := callRPC(t, reg, rpc.ScopeAdmin, "fc9af22965e19902", adm, map[string]any{
		"data": map[string]any{"id": acmeID},
	}, nil)
	if err != nil || delRes1.(map[string]any)["deleted"] != true {
		t.Fatalf("delete acme cert via data.id: res=%#v err=%v", delRes1, err)
	}

	delRes2, err := callRPC(t, reg, rpc.ScopeAdmin, "fc9af22965e19902", adm, map[string]any{
		"id": certID,
	}, nil)
	if err != nil || delRes2.(map[string]any)["deleted"] != true {
		t.Fatalf("delete manual cert via id: res=%#v err=%v", delRes2, err)
	}

	// Deleting again should return 404.
	_, err = callRPC(t, reg, rpc.ScopeAdmin, "fc9af22965e19902", adm, map[string]any{
		"id": certID,
	}, nil)
	if !errors.As(err, &se) || se.Status != 404 {
		t.Fatalf("expected 404 on second delete, got %v", err)
	}
}
