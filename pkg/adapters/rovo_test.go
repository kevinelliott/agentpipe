package adapters

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/kevinelliott/agentpipe/pkg/agent"
)

func TestRovoPrompt(t *testing.T) {
	a := &RovoAgent{}
	if err := a.BaseAgent.Initialize(agent.AgentConfig{ID: "r1", Name: "Reviewer", Prompt: "Review for clarity."}); err != nil {
		t.Fatal(err)
	}
	got := a.buildPrompt([]agent.Message{
		{Role: "system", AgentID: "host", AgentName: "HOST", Content: "Explain retries."},
		{AgentName: "Peer", Content: "Consider backoff."},
		{AgentID: "r1", Content: "old answer"},
		{AgentName: "Reviewer", Content: "another old answer"},
	})
	for _, part := range []string{"Reviewer", "Review for clarity.", "Explain retries.", "Peer", "Consider backoff."} {
		if !strings.Contains(got, part) {
			t.Errorf("missing %q in prompt: %s", part, got)
		}
	}
	if strings.Contains(got, "old answer") {
		t.Error("included the agent's own messages")
	}
}

func TestRovoUnavailable(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	a := NewRovoAgent()
	if a.IsAvailable() || a.Initialize(agent.AgentConfig{}) == nil {
		t.Fatal("missing rovo executable must fail initialization")
	}
	if err := a.HealthCheck(context.Background()); err == nil {
		t.Error("uninitialized health check succeeded")
	}
	if got, err := a.SendMessage(context.Background(), nil); got != "" || err != nil {
		t.Fatalf("empty turn returned %q, %v", got, err)
	}
	if err := a.StreamMessage(context.Background(), nil, io.Discard); err != nil {
		t.Fatal(err)
	}
}
