package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kevinelliott/agentpipe/pkg/agent"
)

func TestLoadOrchestratorDurations(t *testing.T) {
	for _, example := range []struct {
		name, values   string
		timeout, delay time.Duration
	}{
		{"integer seconds", "  turn_timeout: 120\n  response_delay: 2\n", 120 * time.Second, 2 * time.Second},
		{"duration strings", "  turn_timeout: 2m\n  response_delay: 250ms\n", 2 * time.Minute, 250 * time.Millisecond},
		{"defaults", "  mode: round-robin\n", 30 * time.Second, time.Second},
		{"integer alias", "  turn_timeout: &seconds 15\n  response_delay: *seconds\n", 15 * time.Second, 15 * time.Second},
	} {
		t.Run(example.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "agentpipe.yaml")
			content := "agents:\n  - id: fixture\n    type: fixture\n    name: Fixture\norchestrator:\n" + example.values
			if err := os.WriteFile(path, []byte(content), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, err := LoadConfig(path)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Orchestrator.TurnTimeout != example.timeout || cfg.Orchestrator.ResponseDelay != example.delay {
				t.Fatalf("got timeout %v, delay %v; want %v, %v", cfg.Orchestrator.TurnTimeout, cfg.Orchestrator.ResponseDelay, example.timeout, example.delay)
			}
		})
	}
}

func TestLoadRejectsInvalidOrOverflowingOrchestratorDurations(t *testing.T) {
	for _, invalid := range []string{"2.5", "lots", "9223372037"} {
		t.Run(invalid, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "agentpipe.yaml")
			yaml := "agents:\n  - id: fixture\n    type: fixture\n    name: Fixture\norchestrator:\n  turn_timeout: " + invalid + "\n"
			if err := os.WriteFile(path, []byte(yaml), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadConfig(path); err == nil || !strings.Contains(err.Error(), "failed to parse config file") {
				t.Fatalf("LoadConfig error = %v, expected invalid duration", err)
			}
		})
	}
}

func TestNewDefaultConfig(t *testing.T) {
	cfg := NewDefaultConfig()

	if cfg.Version != "1.0" {
		t.Errorf("Expected Version to be '1.0', got %s", cfg.Version)
	}

	if cfg.Orchestrator.Mode != "round-robin" {
		t.Errorf("Expected default mode to be 'round-robin', got %s", cfg.Orchestrator.Mode)
	}

	if cfg.Orchestrator.MaxTurns != 10 {
		t.Errorf("Expected default MaxTurns to be 10, got %d", cfg.Orchestrator.MaxTurns)
	}

	if cfg.Orchestrator.TurnTimeout != 30*time.Second {
		t.Errorf("Expected default TurnTimeout to be 30s, got %v", cfg.Orchestrator.TurnTimeout)
	}

	if !cfg.Logging.Enabled {
		t.Error("Expected logging to be enabled by default")
	}

	if !strings.Contains(cfg.Logging.ChatLogDir, ".agentpipe/chats") {
		t.Errorf("Expected ChatLogDir to contain '.agentpipe/chats', got %s", cfg.Logging.ChatLogDir)
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "empty agents",
			config: &Config{
				Agents: []agent.AgentConfig{},
			},
			wantErr: true,
			errMsg:  "at least one agent must be configured",
		},
		{
			name: "duplicate agent IDs",
			config: &Config{
				Agents: []agent.AgentConfig{
					{ID: "agent1", Type: "claude", Name: "Agent 1"},
					{ID: "agent1", Type: "gemini", Name: "Agent 2"},
				},
			},
			wantErr: true,
			errMsg:  "duplicate agent ID",
		},
		{
			name: "invalid mode",
			config: &Config{
				Agents: []agent.AgentConfig{
					{ID: "agent1", Type: "claude", Name: "Agent 1"},
				},
				Orchestrator: OrchestratorConfig{
					Mode: "invalid-mode",
				},
			},
			wantErr: true,
			errMsg:  "invalid orchestrator mode",
		},
		{
			name: "valid config",
			config: &Config{
				Agents: []agent.AgentConfig{
					{ID: "agent1", Type: "claude", Name: "Agent 1"},
					{ID: "agent2", Type: "gemini", Name: "Agent 2"},
				},
				Orchestrator: OrchestratorConfig{
					Mode:     "round-robin",
					MaxTurns: 10,
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
				t.Errorf("Validate() error message = %v, want to contain %v", err.Error(), tt.errMsg)
			}
		})
	}
}
