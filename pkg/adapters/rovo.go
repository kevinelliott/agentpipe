package adapters

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/kevinelliott/agentpipe/internal/registry"
	"github.com/kevinelliott/agentpipe/pkg/agent"
	"github.com/kevinelliott/agentpipe/pkg/log"
)

// RovoAgent runs the standalone Atlassian Rovo CLI once per conversation turn.
type RovoAgent struct {
	agent.BaseAgent
	execPath string
}

// NewRovoAgent creates a Rovo CLI adapter.
func NewRovoAgent() agent.Agent {
	return &RovoAgent{}
}

// Initialize configures the agent and locates the Rovo executable.
func (r *RovoAgent) Initialize(config agent.AgentConfig) error {
	if err := r.BaseAgent.Initialize(config); err != nil {
		return err
	}
	path, err := exec.LookPath("rovo")
	if err != nil {
		return fmt.Errorf("rovo CLI not found: %w", err)
	}
	r.execPath = path
	log.WithField("agent_name", r.Name).Debug("rovo agent initialized")
	return nil
}

// IsAvailable reports whether rovo is on PATH.
func (r *RovoAgent) IsAvailable() bool {
	_, err := exec.LookPath("rovo")
	return err == nil
}

// GetCLIVersion returns the installed Rovo version.
func (r *RovoAgent) GetCLIVersion() string {
	return registry.GetInstalledVersion("rovo")
}

// HealthCheck checks the CLI without sending a prompt or using credits.
func (r *RovoAgent) HealthCheck(ctx context.Context) error {
	if r.execPath == "" {
		return fmt.Errorf("rovo not initialized")
	}
	if err := exec.CommandContext(ctx, r.execPath, "--version").Run(); err != nil {
		return fmt.Errorf("rovo health check failed: %w", err)
	}
	return nil
}

func (r *RovoAgent) buildPrompt(messages []agent.Message) string {
	var conversation strings.Builder
	for _, msg := range messages {
		if (r.ID != "" && msg.AgentID == r.ID) || (r.Name != "" && msg.AgentName == r.Name) {
			continue
		}
		if msg.Role == "system" && (msg.AgentID == "host" || msg.AgentName == "HOST") {
			fmt.Fprintf(&conversation, "YOUR TASK: %s\n", msg.Content)
			continue
		}
		fmt.Fprintf(&conversation, "[%s] %s: %s\n", time.Unix(msg.Timestamp, 0).Format("15:04:05"), msg.AgentName, msg.Content)
	}
	return BuildAgentPrompt(r.Name, r.Config.Prompt, conversation.String())
}

// SendMessage reads only the final reply, keeping CLI progress out of the conversation.
func (r *RovoAgent) SendMessage(ctx context.Context, messages []agent.Message) (string, error) {
	if len(messages) == 0 {
		return "", nil
	}
	if r.execPath == "" {
		return "", fmt.Errorf("rovo not initialized")
	}

	dir, err := os.MkdirTemp("", "agentpipe-rovo-*")
	if err != nil {
		return "", fmt.Errorf("create rovo response directory: %w", err)
	}
	defer func() {
		if cleanupErr := os.RemoveAll(dir); cleanupErr != nil {
			log.WithError(cleanupErr).Warn("could not remove rovo response directory")
		}
	}()
	path := filepath.Join(dir, "response.txt")
	args := []string{"run"}
	if r.Config.Model != "" {
		args = append(args, "--model", r.Config.Model)
	}
	args = append(args, "--output-file", path, "--", r.buildPrompt(messages))

	start := time.Now()
	err = exec.CommandContext(ctx, r.execPath, args...).Run()
	entry := log.WithFields(map[string]interface{}{
		"agent_name": r.Name, "message_count": len(messages), "duration": time.Since(start).String(),
	})
	if err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("rovo execution canceled: %w", ctx.Err())
		}
		entry.WithError(err).Error("rovo execution failed")
		return "", fmt.Errorf("rovo run failed (check CLI sign-in and --output-file support): %w", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read rovo response: %w", err)
	}
	reply := strings.TrimSpace(string(data))
	if reply == "" {
		return "", fmt.Errorf("rovo returned an empty response")
	}
	entry.WithField("response_size", len(reply)).Debug("rovo turn complete")
	return reply, nil
}

// StreamMessage writes the completed answer in one chunk.
func (r *RovoAgent) StreamMessage(ctx context.Context, messages []agent.Message, writer io.Writer) error {
	reply, err := r.SendMessage(ctx, messages)
	if err != nil || reply == "" {
		return err
	}
	_, err = io.WriteString(writer, reply)
	return err
}

func init() {
	agent.RegisterFactory("rovo", NewRovoAgent)
}
