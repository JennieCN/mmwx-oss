package rpc

import (
	"encoding/base64"
	"testing"
)

func TestRegisterAndLookup(t *testing.T) {
	reg := NewRegistry()
	called := false
	reg.Register(ScopeAdmin, "ABCDEF0123456789", func(req *Request) (any, error) {
		called = true
		return map[string]any{"ok": true}, nil
	})

	if _, ok := reg.Lookup(ScopeUser, "abcdef0123456789"); ok {
		t.Fatal("admin op should not be found in user scope")
	}
	h, ok := reg.Lookup(ScopeAdmin, "abcdef0123456789")
	if !ok {
		t.Fatal("expected admin op to be found")
	}
	if _, err := h(&Request{Scope: ScopeAdmin, Opcode: "abcdef0123456789"}); err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if !called {
		t.Fatal("handler was not invoked")
	}
}

func TestParseOpcode(t *testing.T) {
	op, params, ok := ParseOpcode("6aef8420eb880008")
	if !ok || op != "6aef8420eb880008" || params != nil {
		t.Fatalf("unexpected parse result: op=%q params=%s ok=%v", op, params, ok)
	}

	b64 := base64.RawURLEncoding.EncodeToString([]byte(`{"id":42}`))
	op, params, ok = ParseOpcode("6aef8420eb880008!" + b64)
	if !ok || op != "6aef8420eb880008" || string(params) != `{"id":42}` {
		t.Fatalf("unexpected parse with bang params: op=%q params=%s ok=%v", op, params, ok)
	}

	for _, bad := range []string{"", "short", "zzzzzzzzzzzzzzzz", "6aef8420eb880008?", "6aef8420eb880008!"} {
		if _, _, ok := ParseOpcode(bad); ok {
			t.Fatalf("expected ParseOpcode(%q) to fail", bad)
		}
	}
}
