//go:build !windows

package adapters

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kevinelliott/agentpipe/pkg/agent"
)

func TestCodexSendMessage_DeadlineWithPartialOutput(t *testing.T) {
	dir := t.TempDir()
	execPath := filepath.Join(dir, "fake-cli")
	// The subprocess emits a diagnostic from a normal file lookup, then stalls.
	// exec keeps the sleeper in the same process so cancellation closes stdout.
	script := "#!/bin/sh\nprintf 'file not found during scan\\n'\n: > \"$AGENTPIPE_TEST_READY\"\nexec /bin/sleep 30\n"
	if err := os.WriteFile(execPath, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(dir, "ready")
	t.Setenv("AGENTPIPE_TEST_READY", ready)
	a := &CodexAgent{execPath: execPath}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	got, err := a.SendMessage(ctx, []agent.Message{{AgentID: "user", Content: "test"}})
	if _, statErr := os.Stat(ready); statErr != nil {
		t.Fatalf("fake subprocess did not emit partial output before cancellation: %v", statErr)
	}
	if got != "" || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got (%q, %v), want an empty response and context deadline exceeded", got, err)
	}
}

func TestCodexSendMessage_CompletedFailure(t *testing.T) {
	execPath := filepath.Join(t.TempDir(), "fake-cli")
	script := "#!/bin/sh\nprintf 'HTTP 401 Unauthorized\\n' >&2\nexit 1\n"
	if err := os.WriteFile(execPath, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	a := &CodexAgent{execPath: execPath}
	got, err := a.SendMessage(context.Background(), []agent.Message{{AgentID: "user", Content: "test"}})
	if got != "" || err == nil || !strings.Contains(err.Error(), "codex authentication failed") {
		t.Fatalf("got (%q, %v), want an empty response and an authentication error", got, err)
	}
}
