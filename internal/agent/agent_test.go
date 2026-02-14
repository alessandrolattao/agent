package agent_test

import (
	"testing"

	"github.com/alessandrolattao/agent/internal/agent"
)

func TestNewSession(t *testing.T) {
	s := agent.NewSession()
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
