// Package config provides configuration management for helloclaw.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cornjosh/helloclaw/pkg/errors"
)

// Config is the complete configuration structure.
type Config struct {
	Agent    AgentConfig              `json:"agent"`
	Model    ModelConfig              `json:"model"`
	Shell    ShellConfig              `json:"shell"`
	Gateway  GatewayConfig            `json:"gateway"`
	Channels map[string]ChannelConfig `json:"channels"`
}

// AgentConfig holds agent configuration.
type AgentConfig struct {
	ModelName     string `json:"model_name"`
	MaxIterations int    `json:"max_iterations"`
	Workspace     string `json:"workspace"`
}

// ModelConfig holds model configuration.
type ModelConfig struct {
	Provider    string  `json:"provider"`
	APIKey      string  `json:"api_key"`
	BaseURL     string  `json:"base_url,omitempty"`
	Temperature float32 `json:"temperature,omitempty"`
	MaxTokens   int     `json:"max_tokens,omitempty"`
}

// ShellConfig holds shell configuration.
type ShellConfig struct {
	Timeout             int  `json:"timeout"`
	RestrictToWorkspace bool `json:"restrict_to_workspace"`
	Sandbox             bool `json:"sandbox"`
}

// GatewayConfig holds gateway configuration.
type GatewayConfig struct {
	Enabled   bool `json:"enabled"`
	Port      int  `json:"port"`
	QueueSize int  `json:"queue_size"`
}

// ChannelConfig holds channel configuration.
type ChannelConfig struct {
	Enabled bool `json:"enabled"`
}

// DefaultConfig returns the default configuration.
func DefaultConfig() *Config {
	homeDir, _ := os.UserHomeDir()
	workspace := filepath.Join(homeDir, ".helloclaw", "workspace")

	return &Config{
		Agent: AgentConfig{
			ModelName:     "gpt-4o",
			MaxIterations: 20,
			Workspace:     workspace,
		},
		Model: ModelConfig{
			Provider:    "openai",
			Temperature: 0.7,
		},
		Shell: ShellConfig{
			Timeout:             30,
			RestrictToWorkspace: true,
			Sandbox:             true,
		},
		Gateway: GatewayConfig{
			Enabled:   false,
			Port:      8080,
			QueueSize: 100,
		},
		Channels: map[string]ChannelConfig{
			"cli": {Enabled: true},
		},
	}
}

// Manager manages configuration.
type Manager struct {
	config     *Config
	configPath string
}

// NewManager creates a new configuration manager.
func NewManager() *Manager {
	return &Manager{
		config: DefaultConfig(),
	}
}

// Load loads configuration from a file.
func (m *Manager) Load(path string) error {
	// Expand home directory
	path = expandHome(path)

	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return errors.ErrConfigNotFound
	}

	// Read file
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse JSON
	if err := json.Unmarshal(data, m.config); err != nil {
		return fmt.Errorf("%w: %v", errors.ErrConfigInvalid, err)
	}

	// Expand environment variables in API key
	m.config.Model.APIKey = expandEnv(m.config.Model.APIKey)

	// Expand home directory in workspace path
	m.config.Agent.Workspace = expandHome(m.config.Agent.Workspace)

	m.configPath = path
	return nil
}

// Save saves configuration to file.
func (m *Manager) Save() error {
	if m.configPath == "" {
		return errors.ErrConfigNotFound
	}

	data, err := json.MarshalIndent(m.config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(m.configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// Get returns the current configuration.
func (m *Manager) Get() *Config {
	return m.config
}

// GetModelConfig returns the model configuration.
func (m *Manager) GetModelConfig() *ModelConfig {
	return &m.config.Model
}

// GetAgentConfig returns the agent configuration.
func (m *Manager) GetAgentConfig() *AgentConfig {
	return &m.config.Agent
}

// GetShellConfig returns the shell configuration.
func (m *Manager) GetShellConfig() *ShellConfig {
	return &m.config.Shell
}

// GetGatewayConfig returns the gateway configuration.
func (m *Manager) GetGatewayConfig() *GatewayConfig {
	return &m.config.Gateway
}

// GetChannelConfig returns the configuration for a specific channel.
func (m *Manager) GetChannelConfig(name string) *ChannelConfig {
	if cfg, ok := m.config.Channels[name]; ok {
		return &cfg
	}
	return &ChannelConfig{Enabled: false}
}

// SetConfigPath sets the configuration file path.
func (m *Manager) SetConfigPath(path string) {
	m.configPath = expandHome(path)
}

// Validate validates the configuration.
func (m *Manager) Validate() error {
	if m.config.Model.APIKey == "" {
		return errors.ErrAPIKeyNotSet
	}

	if m.config.Agent.Workspace == "" {
		return fmt.Errorf("%w: workspace not set", errors.ErrConfigInvalid)
	}

	return nil
}

// expandHome expands ~ to the user's home directory.
func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		homeDir, _ := os.UserHomeDir()
		return filepath.Join(homeDir, path[2:])
	}
	return path
}

// expandEnv expands environment variables in a string.
func expandEnv(s string) string {
	if strings.HasPrefix(s, "${") && strings.HasSuffix(s, "}") {
		envVar := s[2 : len(s)-1]
		return os.Getenv(envVar)
	}
	return s
}

// DefaultConfigPath returns the default configuration file path.
func DefaultConfigPath() string {
	homeDir, _ := os.UserHomeDir()
	return filepath.Join(homeDir, ".helloclaw", "config.json")
}
