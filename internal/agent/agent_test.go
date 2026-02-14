package agent

import (
	"testing"
)

func TestNewSession(t *testing.T) {
	s := NewSession()
	if len(s.Messages) != 1 {
		t.Errorf("expected 1 system message, got %d", len(s.Messages))
	}
	if s.Messages[0].Role != "system" {
		t.Errorf("expected system role, got %s", s.Messages[0].Role)
	}
	if s.Token != "" {
		t.Error("token should be empty initially")
	}
}

func TestToolDefinitions(t *testing.T) {
	a := New("http://localhost:11434", "llama3.1:8b", nil)
	defs := a.toolDefinitions()
	if len(defs) != 3 {
		t.Errorf("expected 3 tools, got %d", len(defs))
	}

	names := map[string]bool{}
	for _, d := range defs {
		names[d.Function.Name] = true
	}
	for _, expected := range []string{"login", "search_products", "book_product"} {
		if !names[expected] {
			t.Errorf("missing tool: %s", expected)
		}
	}
}
