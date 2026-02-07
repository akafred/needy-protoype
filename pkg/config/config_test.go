package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfig_Save(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, ".needyconfig")

	cfg := &Config{
		AgentName: "test-agent",
		NatsURL:   "nats://localhost:4222",
		TempDir:   "payloads",
		Path:      path,
	}

	if err := cfg.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("expected config file to exist")
	}

	// Verify content
	data, _ := os.ReadFile(path)
	if len(data) == 0 {
		t.Error("expected non-empty config file")
	}
}

func TestConfig_LoadFromCWD(t *testing.T) {
	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get CWD: %v", err)
	}
	defer func() {
		if err := os.Chdir(origDir); err != nil {
			t.Errorf("Failed to restore CWD: %v", err)
		}
	}()

	// Create config in temp dir
	cfgPath := filepath.Join(tmpDir, ".needyconfig")
	// Check error
	if err := os.WriteFile(cfgPath, []byte(`{"agent_name":"alice","nats_url":"nats://test:4222"}`), 0644); err != nil {
		t.Fatalf("Failed to write config: %v", err)
	}

	// Change to temp dir
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to chdir: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if cfg.AgentName != "alice" {
		t.Errorf("expected AgentName=alice, got %s", cfg.AgentName)
	}
	if cfg.NatsURL != "nats://test:4222" {
		t.Errorf("expected NatsURL=nats://test:4222, got %s", cfg.NatsURL)
	}
}

func TestConfig_LoadDefaultNatsURL(t *testing.T) {
	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get CWD: %v", err)
	}
	defer func() {
		if err := os.Chdir(origDir); err != nil {
			t.Errorf("Failed to restore CWD: %v", err)
		}
	}()

	// Create config without nats_url
	cfgPath := filepath.Join(tmpDir, ".needyconfig")
	if err := os.WriteFile(cfgPath, []byte(`{"agent_name":"bob"}`), 0644); err != nil {
		t.Fatalf("Failed to write config: %v", err)
	}

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to chdir: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if cfg.NatsURL != "nats://localhost:4222" {
		t.Errorf("expected default NatsURL, got %s", cfg.NatsURL)
	}
}

func TestConfig_LoadFromParentDir(t *testing.T) {
	tmpDir := t.TempDir()
	subDir := filepath.Join(tmpDir, "sub", "dir")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("Failed to mkdir: %v", err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get CWD: %v", err)
	}
	defer func() {
		if err := os.Chdir(origDir); err != nil {
			t.Errorf("Failed to restore CWD: %v", err)
		}
	}()

	// Create config in parent
	cfgPath := filepath.Join(tmpDir, ".needyconfig")
	if err := os.WriteFile(cfgPath, []byte(`{"agent_name":"parent-agent"}`), 0644); err != nil {
		t.Fatalf("Failed to write config: %v", err)
	}

	// Change to subdir
	if err := os.Chdir(subDir); err != nil {
		t.Fatalf("Failed to chdir: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if cfg.AgentName != "parent-agent" {
		t.Errorf("expected AgentName=parent-agent, got %s", cfg.AgentName)
	}
}

func TestConfig_LoadNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get CWD: %v", err)
	}
	defer func() {
		if err := os.Chdir(origDir); err != nil {
			t.Errorf("Failed to restore CWD: %v", err)
		}
	}()

	// No config file
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to chdir: %v", err)
	}

	_, err = Load()
	if err == nil {
		t.Error("expected error when config not found")
	}
}

func TestConfig_LoadInvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get CWD: %v", err)
	}
	defer func() {
		if err := os.Chdir(origDir); err != nil {
			t.Errorf("Failed to restore CWD: %v", err)
		}
	}()

	// Invalid JSON
	cfgPath := filepath.Join(tmpDir, ".needyconfig")
	if err := os.WriteFile(cfgPath, []byte(`{invalid json`), 0644); err != nil {
		t.Fatalf("Failed to write config: %v", err)
	}

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to chdir: %v", err)
	}

	_, err = Load()
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestConfig_GetTempDir_Default(t *testing.T) {
	cfg := &Config{
		BaseDir: "/home/user/project",
		TempDir: "",
	}

	result := cfg.GetTempDir()
	expected := "/home/user/project/payloads"

	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestConfig_GetTempDir_Relative(t *testing.T) {
	cfg := &Config{
		BaseDir: "/home/user/project",
		TempDir: "custom-payloads",
	}

	result := cfg.GetTempDir()
	expected := "/home/user/project/custom-payloads"

	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestConfig_GetTempDir_Absolute(t *testing.T) {
	cfg := &Config{
		BaseDir: "/home/user/project",
		TempDir: "/tmp/needy-payloads",
	}

	result := cfg.GetTempDir()
	expected := "/tmp/needy-payloads"

	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestConfig_BaseDirSetOnLoad(t *testing.T) {
	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get CWD: %v", err)
	}
	defer func() {
		if err := os.Chdir(origDir); err != nil {
			t.Errorf("Failed to restore CWD: %v", err)
		}
	}()

	cfgPath := filepath.Join(tmpDir, ".needyconfig")
	if err := os.WriteFile(cfgPath, []byte(`{"agent_name":"test"}`), 0644); err != nil {
		t.Fatalf("Failed to write config: %v", err)
	}

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to chdir: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	// Resolve symlinks for comparison (macOS /var -> /private/var)
	expectedBase, _ := filepath.EvalSymlinks(tmpDir)
	actualBase, _ := filepath.EvalSymlinks(cfg.BaseDir)
	if actualBase != expectedBase {
		t.Errorf("expected BaseDir=%s, got %s", expectedBase, actualBase)
	}

	expectedPath, _ := filepath.EvalSymlinks(cfgPath)
	actualPath, _ := filepath.EvalSymlinks(cfg.Path)
	if actualPath != expectedPath {
		t.Errorf("expected Path=%s, got %s", expectedPath, actualPath)
	}
}
