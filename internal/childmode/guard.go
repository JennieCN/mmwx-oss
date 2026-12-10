package childmode

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"sync"
)

// GuardIPCSessionDomainPrefix is the Ed25519 domain separation prefix used by
// mmwx-guard IPC session verification (SPEC-8 §2.2).
const GuardIPCSessionDomainPrefix = "mmwx-guard-ipc-session-v1\n"

var (
	ErrGuardKeyUnavailable = errors.New("guard public key unavailable")
	ErrGuardIdentityChanged = errors.New("guard identity changed during process lifetime")
	ErrGuardInvalidSig      = errors.New("invalid guard session signature")
	ErrGuardProofIncomplete = errors.New("incomplete guard_proof")
)

// GuardKeyProvider supplies the trusted Ed25519 public key for Guard IPC verification.
// In production, this would come from /run/mmwx-guard/guard.sock or a pinned config.
type GuardKeyProvider interface {
	GetGuardPublicKey(ctx context.Context) (ed25519.PublicKey, error)
}

// GuardProof mirrors the guard_proof JSON payload from SPEC-8 §2.2.
type GuardProof struct {
	Action              string `json:"action"`
	OriginalPayloadHash string `json:"original_payload_hash"`
	RequestMethod       string `json:"request_method"`
	RequestPath         string `json:"request_path"`
	ChallengeID         string `json:"challenge_id"`
	FrontendPublicKey   string `json:"frontend_public_key"`
	FrontendSignature   string `json:"frontend_signature"`
}

// GuardSessionResponse mirrors the /v1/sessions response from mmwx-guard (SPEC-8 §2.2).
type GuardSessionResponse struct {
	Version              int    `json:"version"`
	SessionID            string `json:"session_id"`
	Role                 string `json:"role"`
	ServerPublicKey      string `json:"server_public_key"`
	ServerNonce          string `json:"server_nonce"`
	GuardPublicKey       string `json:"guard_public_key"`
	CallerExecutableSHA256 string `json:"caller_executable_sha256"`
	IssuedAt             int64  `json:"issued_at"`
	ExpiresAt            int64  `json:"expires_at"`
	Signature            string `json:"signature"`
}

// GuardVerifier provides Ed25519 session verification with TOFU pinning and a
// guard_proof verification skeleton.
//
// NOTE (SKELETON): Per SPEC-8 §5.2 Gap-2, no real Guard key sample or
// mmwx-guard frontend_signature signing canonicalization is available in the
// master binary spec; VerifyGuardProof is therefore a structural skeleton.
type GuardVerifier struct {
	keyProvider GuardKeyProvider

	mu        sync.Mutex
	pinnedKey ed25519.PublicKey
}

// NewGuardVerifier constructs a GuardVerifier with an optional GuardKeyProvider.
func NewGuardVerifier(provider GuardKeyProvider) *GuardVerifier {
	return &GuardVerifier{keyProvider: provider}
}

// VerifySessionSignature verifies a raw session payload and signature using
// Ed25519 with the "mmwx-guard-ipc-session-v1\n" domain prefix and enforces
// process-lifetime TOFU identity pinning.
func (v *GuardVerifier) VerifySessionSignature(ctx context.Context, rawPayload, signature []byte, guardPubB64 string) error {
	var pub ed25519.PublicKey
	if guardPubB64 != "" {
		decoded, err := base64.StdEncoding.DecodeString(guardPubB64)
		if err != nil {
			return fmt.Errorf("decode guard_public_key: %w", err)
		}
		if len(decoded) != ed25519.PublicKeySize {
			return fmt.Errorf("invalid guard_public_key length: %d", len(decoded))
		}
		pub = ed25519.PublicKey(decoded)
	} else if v.keyProvider != nil {
		k, err := v.keyProvider.GetGuardPublicKey(ctx)
		if err != nil {
			return err
		}
		pub = k
	} else {
		return ErrGuardKeyUnavailable
	}

	v.mu.Lock()
	if len(v.pinnedKey) == 0 {
		v.pinnedKey = append(ed25519.PublicKey(nil), pub...)
	} else if !bytes.Equal(v.pinnedKey, pub) {
		v.mu.Unlock()
		return ErrGuardIdentityChanged
	}
	v.mu.Unlock()

	msg := make([]byte, 0, len(GuardIPCSessionDomainPrefix)+len(rawPayload))
	msg = append(msg, GuardIPCSessionDomainPrefix...)
	msg = append(msg, rawPayload...)

	if !ed25519.Verify(pub, msg, signature) {
		return ErrGuardInvalidSig
	}
	return nil
}

// VerifyGuardProof is a skeleton placeholder for federated guard_proof checks.
// It validates structural completeness; full cryptographic verification of
// frontend_signature requires external mmwx-guard (/v1/grants/consume).
func (v *GuardVerifier) VerifyGuardProof(_ context.Context, proof *GuardProof) error {
	if proof == nil {
		return ErrGuardProofIncomplete
	}
	if proof.Action == "" || proof.ChallengeID == "" || proof.FrontendPublicKey == "" || proof.FrontendSignature == "" {
		return ErrGuardProofIncomplete
	}
	return nil
}
