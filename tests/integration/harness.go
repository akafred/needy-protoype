// Package integration provides integration tests that invoke the compiled nd/ndadm binaries.
// These tests verify end-to-end CLI behavior.
package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestHarness manages the test environment for integration tests.
type TestHarness struct {
	t         *testing.T
	baseDir   string
	serverCmd *exec.Cmd
	port      int
	agents    map[string]*Agent
	mu        sync.Mutex
}

// Agent represents a CLI agent for testing.
type Agent struct {
	name      string
	configDir string
	harness   *TestHarness
	watchCmd  *exec.Cmd
	watchOut  *bytes.Buffer
}

// NewTestHarness creates a new test harness with a temporary directory.
func NewTestHarness(t *testing.T) *TestHarness {
	dir, err := os.MkdirTemp("", "needy-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	return &TestHarness{
		t:       t,
		baseDir: dir,
		agents:  make(map[string]*Agent),
	}
}

// Cleanup removes all temporary files and stops the server.
func (h *TestHarness) Cleanup() {
	// Stop all watch processes
	for _, agent := range h.agents {
		agent.StopWatch()
	}

	// Stop server
	h.StopServer()

	// Remove temp directory
	_ = os.RemoveAll(h.baseDir)
}

// getFreePort finds an available TCP port.
func getFreePort() (int, error) {
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return 0, err
	}
	defer func() { _ = listener.Close() }()
	return listener.Addr().(*net.TCPAddr).Port, nil
}

// getBinaryPath returns the absolute path to a binary in the project root.
func getBinaryPath(name string) string {
	// Find project root (where go.mod is)
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return filepath.Join(dir, name)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return name
}

// StartServer starts the embedded NATS server via ndadm.
func (h *TestHarness) StartServer() {
	port, err := getFreePort()
	if err != nil {
		h.t.Fatalf("Failed to get free port: %v", err)
	}
	h.port = port

	ndadmPath := getBinaryPath("ndadm")
	h.serverCmd = exec.Command(ndadmPath, "start", "--port", fmt.Sprintf("%d", port))
	h.serverCmd.Stdout = io.Discard
	h.serverCmd.Stderr = io.Discard

	if err := h.serverCmd.Start(); err != nil {
		h.t.Fatalf("Failed to start server: %v", err)
	}

	// Wait for server to be ready
	time.Sleep(300 * time.Millisecond)
}

// StopServer stops the NATS server.
func (h *TestHarness) StopServer() {
	if h.serverCmd != nil && h.serverCmd.Process != nil {
		_ = h.serverCmd.Process.Kill()
		_ = h.serverCmd.Wait()
	}
}

// AddAgent creates and initializes a new agent.
func (h *TestHarness) AddAgent(name string) *Agent {
	h.mu.Lock()
	defer h.mu.Unlock()

	agentDir := filepath.Join(h.baseDir, name)
	if err := os.MkdirAll(agentDir, 0755); err != nil {
		h.t.Fatalf("Failed to create agent dir: %v", err)
	}

	agent := &Agent{
		name:      name,
		configDir: agentDir,
		harness:   h,
		watchOut:  &bytes.Buffer{},
	}

	// Initialize the agent
	natsURL := fmt.Sprintf("nats://localhost:%d", h.port)
	result := agent.RunCLI("init", "--name", name, "--nats-url", natsURL)
	if result.ExitCode != 0 {
		h.t.Fatalf("Failed to init agent %s: %s", name, result.Stderr)
	}

	h.agents[name] = agent
	return agent
}

// CLIResult holds the result of a CLI command execution.
type CLIResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// RunCLI executes a nd CLI command for this agent.
func (a *Agent) RunCLI(args ...string) CLIResult {
	ndPath := getBinaryPath("nd")
	cmd := exec.Command(ndPath, args...)
	cmd.Dir = a.configDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = 1
		}
	}

	return CLIResult{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		ExitCode: exitCode,
	}
}

// NeedOffers sends a need offers request.
func (a *Agent) NeedOffers(content string, payload ...string) (string, string) {
	args := []string{"need", "offers", content}
	if len(payload) > 0 {
		args = append(args, "--payload", payload[0])
	}
	result := a.RunCLI(args...)
	if result.ExitCode != 0 {
		a.harness.t.Fatalf("need offers failed: %s", result.Stderr)
	}
	return extractCorrID(result.Stdout), result.Stdout
}

// NeedJob sends a job assignment.
func (a *Agent) NeedJob(to, corrID, content string, payload ...string) string {
	args := []string{"need", "job", to, corrID, content}
	if len(payload) > 0 {
		args = append(args, "--payload", payload[0])
	}
	result := a.RunCLI(args...)
	if result.ExitCode != 0 {
		a.harness.t.Fatalf("need job failed: %s", result.Stderr)
	}
	return result.Stdout
}

// RespondOffer sends an offer response.
func (a *Agent) RespondOffer(corrID, content string) string {
	result := a.RunCLI("respond", corrID, "offer", content)
	if result.ExitCode != 0 {
		a.harness.t.Fatalf("respond offer failed: %s", result.Stderr)
	}
	return result.Stdout
}

// RespondDone sends a done response.
func (a *Agent) RespondDone(corrID, content string, payload ...string) string {
	args := []string{"respond", corrID, "done", content}
	if len(payload) > 0 {
		args = append(args, "--payload", payload[0])
	}
	result := a.RunCLI(args...)
	if result.ExitCode != 0 {
		a.harness.t.Fatalf("respond done failed: %s", result.Stderr)
	}
	return result.Stdout
}

// RespondFail sends a fail response.
func (a *Agent) RespondFail(corrID, content string) string {
	result := a.RunCLI("respond", corrID, "fail", content)
	if result.ExitCode != 0 {
		a.harness.t.Fatalf("respond fail failed: %s", result.Stderr)
	}
	return result.Stdout
}

// RespondDecline sends a decline response.
func (a *Agent) RespondDecline(corrID, content string) string {
	result := a.RunCLI("respond", corrID, "decline", content)
	if result.ExitCode != 0 {
		a.harness.t.Fatalf("respond decline failed: %s", result.Stderr)
	}
	return result.Stdout
}

// StartWatch starts watching for messages in background.
func (a *Agent) StartWatch() {
	ndPath := getBinaryPath("nd")
	a.watchCmd = exec.Command(ndPath, "watch", "--timeout", "30")
	a.watchCmd.Dir = a.configDir
	a.watchCmd.Stdout = a.watchOut
	a.watchCmd.Stderr = a.watchOut

	if err := a.watchCmd.Start(); err != nil {
		a.harness.t.Fatalf("Failed to start watch: %v", err)
	}
	time.Sleep(200 * time.Millisecond)
}

// StopWatch stops the watch process.
func (a *Agent) StopWatch() {
	if a.watchCmd != nil && a.watchCmd.Process != nil {
		_ = a.watchCmd.Process.Kill()
		_ = a.watchCmd.Wait()
		a.watchCmd = nil
	}
}

// GetWatchOutput returns collected watch output.
func (a *Agent) GetWatchOutput() string {
	return a.watchOut.String()
}

// Status runs nd status and returns the output.
func (a *Agent) Status() string {
	result := a.RunCLI("status")
	return result.Stdout
}

// Cleanup runs nd cleanup.
func (a *Agent) Cleanup(hours int, dryRun bool) string {
	args := []string{"cleanup", "--hours", fmt.Sprintf("%d", hours)}
	if dryRun {
		args = append(args, "--dry-run")
	}
	result := a.RunCLI(args...)
	return result.Stdout
}

// CreateFile creates a file in the agent's directory.
func (a *Agent) CreateFile(name, content string) string {
	path := filepath.Join(a.configDir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		a.harness.t.Fatalf("Failed to create file: %v", err)
	}
	return path
}

// Helper to extract correlation ID from output
func extractCorrID(output string) string {
	re := regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	match := re.FindString(output)
	return match
}

// Helper to extract payload ref from output
func extractPayloadRef(output string) string {
	for _, line := range strings.Split(output, "\n") {
		if strings.Contains(line, "Payload:") {
			parts := strings.Split(line, "Payload:")
			if len(parts) > 1 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return ""
}

// ParseJSON parses JSON output into a map.
func ParseJSON(output string) map[string]interface{} {
	var result map[string]interface{}
	_ = json.Unmarshal([]byte(output), &result)
	return result
}
