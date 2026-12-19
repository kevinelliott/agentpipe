package integration

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	_ "github.com/kevinelliott/agentpipe/pkg/adapters"
	"github.com/kevinelliott/agentpipe/pkg/agent"
)

func TestRovoCLI(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fixture uses a POSIX shell")
	}
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("CAPTURE", filepath.Join(dir, "output-path"))
	const script = `#!/bin/sh
if [ "$1" = "--version" ]; then echo "Rovo CLI: 202612.18.1"; exit 0; fi
[ "$1" = "run" ] || exit 1
shift
if [ "$1" = "--model" ]; then [ "$2" = "auto" ] || exit 2; shift 2; fi
[ "$1" = "--output-file" ] && [ "$3" = "--" ] && [ "$#" = 4 ] || exit 3
case "$4" in *"hello 'world'"*) ;; *) exit 4 ;; esac
echo 'startup noise'
echo 'diagnostic only' >&2
printf '%s' "$2" > "$CAPTURE"
case "$FIXTURE" in
  fail) exit 7 ;;
  missing) exit 0 ;;
  blank) echo " " > "$2" ;;
  *) echo 'final answer' > "$2" ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "rovo"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	msg := []agent.Message{{AgentName: "Peer", Content: "hello 'world'\n--yolo"}}
	for _, model := range []string{"", "auto"} {
		a, err := agent.CreateAgent(agent.AgentConfig{ID: "r", Type: "rovo", Name: "Reviewer", Model: model})
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		if healthErr := a.HealthCheck(ctx); healthErr != nil {
			t.Fatal(healthErr)
		}
		got, err := a.SendMessage(ctx, msg)
		if err != nil || got != "final answer" {
			t.Fatalf("got %q, %v", got, err)
		}
		var buf strings.Builder
		if err := a.StreamMessage(ctx, msg, &buf); err != nil || buf.String() != got {
			t.Fatalf("stream returned %q, %v", buf.String(), err)
		}
		for _, mode := range []string{"fail", "missing", "blank"} {
			t.Setenv("FIXTURE", mode)
			if reply, err := a.SendMessage(ctx, msg); err == nil || reply != "" {
				t.Errorf("%s: got %q, %v", mode, reply, err)
			}
			path, err := os.ReadFile(os.Getenv("CAPTURE"))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Dir(string(path))); !os.IsNotExist(err) {
				t.Fatal("temporary response directory was not cleaned up")
			}
		}
		t.Setenv("FIXTURE", "")
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		if _, err := a.SendMessage(canceled, msg); !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}
	}
}
