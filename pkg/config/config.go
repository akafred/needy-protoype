package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config represents the needy agent configuration
type Config struct {
	AgentName string `json:"agent_name"`
	NatsURL   string `json:"nats_url"`
	TempDir   string `json:"temp_dir"`

	// Internal fields
	Path    string `json:"-"`
	BaseDir string `json:"-"`
}

// Load attempts to load configuration from common locations
// cwd -> parent dirs -> $HOME
func Load() (*Config, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	// 1. Traverse up from CWD
	dir := wd
	for {
		path := filepath.Join(dir, ".needyconfig")
		if _, err := os.Stat(path); err == nil {
			return loadFile(path)
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	// 2. Check HOME
	home, err := os.UserHomeDir()
	if err == nil {
		path := filepath.Join(home, ".needyconfig")
		if _, err := os.Stat(path); err == nil {
			return loadFile(path)
		}
	}

	return nil, os.ErrNotExist
}

// loadFile reads and validates config
func loadFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	cfg.Path = path
	cfg.BaseDir = filepath.Dir(path)

	// Defaults if missing
	if cfg.NatsURL == "" {
		cfg.NatsURL = "nats://localhost:4222"
	}

	return &cfg, nil
}

// Save writes config to file
func (c *Config) Save() error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(c.Path, data, 0644)
}

// GetTempDir returns absolute path to payload directory
func (c *Config) GetTempDir() string {
	path := c.TempDir
	if path == "" {
		path = "payloads"
	}
	
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(c.BaseDir, path)
}
