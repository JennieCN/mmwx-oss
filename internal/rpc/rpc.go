package rpc

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"sync"

	"mmwx-oss/internal/auth"
)

// Scope identifies the virtual RPC channel scope.
type Scope byte

const (
	ScopeAdmin Scope = 0x01 // § (/api/v3)
	ScopeUser  Scope = 0x02 // ¤ (/api/v3u)
)

// Request represents a decoded virtual RPC request.
type Request struct {
	Scope    Scope
	Opcode   string
	Params   json.RawMessage
	Query    json.RawMessage
	Session  *auth.Session
	Context  context.Context
	ClientIP string
}

// Handler handles an RPC request and returns a JSON-serializable body or an error.
type Handler func(req *Request) (any, error)

// Response wraps a handler return value with an explicit HTTP status code.
type Response struct {
	Status int
	Body   any
}

// Created returns a 201 Created Response wrapper.
func Created(body any) Response {
	return Response{Status: 201, Body: body}
}

// StatusError represents an error with an explicit HTTP status code and JSON body.
type StatusError struct {
	Status int
	Body   any
	Err    error
}

func (e *StatusError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return "rpc status error"
}

func (e *StatusError) Unwrap() error {
	return e.Err
}

// NewStatusError creates a StatusError with the given HTTP status and JSON body.
func NewStatusError(status int, body any) *StatusError {
	return &StatusError{Status: status, Body: body}
}

type regKey struct {
	scope  Scope
	opcode string
}

type regEntry struct {
	handler Handler
	public  bool
}

// Registry stores registered RPC handlers keyed by (Scope, 16-hex opcode).
type Registry struct {
	mu      sync.RWMutex
	entries map[regKey]regEntry
}

// NewRegistry creates an empty Registry.
func NewRegistry() *Registry {
	return &Registry{
		entries: make(map[regKey]regEntry),
	}
}

// Register registers an authenticated handler for (scope, opcode).
func (r *Registry) Register(scope Scope, opcode string, h Handler) {
	r.register(scope, opcode, h, false)
}

// RegisterPublic registers an unauthenticated handler (e.g. setup/login) for (scope, opcode).
func (r *Registry) RegisterPublic(scope Scope, opcode string, h Handler) {
	r.register(scope, opcode, h, true)
}

func (r *Registry) register(scope Scope, opcode string, h Handler, public bool) {
	norm := strings.ToLower(strings.TrimSpace(opcode))
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries[regKey{scope: scope, opcode: norm}] = regEntry{
		handler: h,
		public:  public,
	}
}

// Lookup looks up a handler for (scope, opcode).
func (r *Registry) Lookup(scope Scope, opcode string) (Handler, bool) {
	norm := strings.ToLower(strings.TrimSpace(opcode))
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.entries[regKey{scope: scope, opcode: norm}]
	if !ok {
		return nil, false
	}
	return e.handler, true
}

// LookupEntry returns the handler and whether it is public (no MM-Authorization required).
func (r *Registry) LookupEntry(scope Scope, opcode string) (Handler, bool, bool) {
	norm := strings.ToLower(strings.TrimSpace(opcode))
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.entries[regKey{scope: scope, opcode: norm}]
	if !ok {
		return nil, false, false
	}
	return e.handler, e.public, true
}

// DefaultRegistry is the global RPC handler registry.
var DefaultRegistry = NewRegistry()

// Register registers a handler in DefaultRegistry.
func Register(scope Scope, opcode string, h Handler) {
	DefaultRegistry.Register(scope, opcode, h)
}

// RegisterPublic registers a public handler in DefaultRegistry.
func RegisterPublic(scope Scope, opcode string, h Handler) {
	DefaultRegistry.RegisterPublic(scope, opcode, h)
}

// Lookup looks up a handler in DefaultRegistry.
func Lookup(scope Scope, opcode string) (Handler, bool) {
	return DefaultRegistry.Lookup(scope, opcode)
}

// ParseOpcode parses "<16hex>" or "<16hex>!<base64url(JSON)>".
// Returns the normalized 16-char lowercase hex opcode, optional decoded JSON params, and validity.
func ParseOpcode(raw string) (string, json.RawMessage, bool) {
	raw = strings.TrimSpace(raw)
	if len(raw) < 16 {
		return "", nil, false
	}
	op := raw[:16]
	for i := 0; i < 16; i++ {
		c := op[i]
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
		if !isHex {
			return "", nil, false
		}
	}
	op = strings.ToLower(op)
	if len(raw) == 16 {
		return op, nil, true
	}
	if raw[16] != '!' {
		return "", nil, false
	}
	b64Part := raw[17:]
	if b64Part == "" {
		return "", nil, false
	}
	decoded, err := base64.RawURLEncoding.DecodeString(b64Part)
	if err != nil {
		// Fallback to padded URL encoding if client included '='
		decoded, err = base64.URLEncoding.DecodeString(b64Part)
		if err != nil {
			return "", nil, false
		}
	}
	if !json.Valid(decoded) {
		return "", nil, false
	}
	return op, json.RawMessage(decoded), true
}
