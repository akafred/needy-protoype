package integration

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

// TestBasicNeed tests a basic need/response flow.
func TestBasicNeed(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()
	h.StartServer()

	alice := h.AddAgent("alice")
	bob := h.AddAgent("bob")

	// Alice requests help
	corrID, _ := alice.NeedOffers("help me with something")
	if corrID == "" {
		t.Fatal("Expected correlation ID")
	}
	time.Sleep(100 * time.Millisecond)

	// Bob offers help
	bob.RespondOffer(corrID, "I can help")
	time.Sleep(100 * time.Millisecond)

	// Alice assigns job
	alice.NeedJob("bob", corrID, "proceed with the task")
	time.Sleep(100 * time.Millisecond)

	// Bob completes
	output := bob.RespondDone(corrID, "task completed")
	if !strings.Contains(output, "Published response") {
		t.Errorf("Expected 'Published response' in output, got: %s", output)
	}
}

// TestFullFlowWithWatch tests a full flow with watch running.
func TestFullFlowWithWatch(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()
	h.StartServer()

	alice := h.AddAgent("alice")
	bob := h.AddAgent("bob")

	// Bob starts watching
	bob.StartWatch()
	time.Sleep(200 * time.Millisecond)

	// Alice requests help
	corrID, _ := alice.NeedOffers("review my code")
	time.Sleep(200 * time.Millisecond)

	// Bob should see the need
	watchOutput := bob.GetWatchOutput()
	if !strings.Contains(watchOutput, "review my code") {
		t.Errorf("Expected to see need in watch output, got: %s", watchOutput)
	}

	// Complete the flow
	bob.RespondOffer(corrID, "I'll review it")
	time.Sleep(100 * time.Millisecond)

	alice.NeedJob("bob", corrID, "please review")
	time.Sleep(100 * time.Millisecond)

	bob.RespondDone(corrID, "review complete")
	bob.StopWatch()
}

// TestStatusCommand tests the status command.
func TestStatusCommand(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()
	h.StartServer()

	alice := h.AddAgent("alice")
	output := alice.Status()

	if !strings.Contains(output, "alice") {
		t.Errorf("Expected 'alice' in status, got: %s", output)
	}
	if !strings.Contains(output, "nats://") {
		t.Errorf("Expected NATS URL in status, got: %s", output)
	}
}

// TestMultipleAgentsCanOffer tests multiple agents offering.
func TestMultipleAgentsCanOffer(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()
	h.StartServer()

	alice := h.AddAgent("alice")
	bob := h.AddAgent("bob")
	charlie := h.AddAgent("charlie")

	corrID, _ := alice.NeedOffers("who can help?")
	time.Sleep(100 * time.Millisecond)

	bob.RespondOffer(corrID, "Bob can help")
	charlie.RespondOffer(corrID, "Charlie can help")
	time.Sleep(100 * time.Millisecond)

	// Both offers should succeed (no error)
}

// TestAssignOneOfMany tests assigning one agent from many offers.
func TestAssignOneOfMany(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()
	h.StartServer()

	alice := h.AddAgent("alice")
	bob := h.AddAgent("bob")
	charlie := h.AddAgent("charlie")

	corrID, _ := alice.NeedOffers("need one helper")
	time.Sleep(100 * time.Millisecond)

	bob.RespondOffer(corrID, "Bob volunteers")
	charlie.RespondOffer(corrID, "Charlie volunteers")
	time.Sleep(100 * time.Millisecond)

	// Alice chooses Bob
	alice.NeedJob("bob", corrID, "you're selected")
	time.Sleep(100 * time.Millisecond)

	// Bob completes
	bob.RespondDone(corrID, "done")
}

// TestMultipleParallelAssignments tests parallel job assignments.
func TestMultipleParallelAssignments(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()
	h.StartServer()

	alice := h.AddAgent("alice")
	bob := h.AddAgent("bob")
	charlie := h.AddAgent("charlie")

	// First need
	corrID1, _ := alice.NeedOffers("task 1")
	time.Sleep(100 * time.Millisecond)
	bob.RespondOffer(corrID1, "I'll do task 1")
	time.Sleep(100 * time.Millisecond)
	alice.NeedJob("bob", corrID1, "do task 1")

	// Second need
	corrID2, _ := alice.NeedOffers("task 2")
	time.Sleep(100 * time.Millisecond)
	charlie.RespondOffer(corrID2, "I'll do task 2")
	time.Sleep(100 * time.Millisecond)
	alice.NeedJob("charlie", corrID2, "do task 2")

	time.Sleep(100 * time.Millisecond)

	// Both complete
	bob.RespondDone(corrID1, "task 1 done")
	charlie.RespondDone(corrID2, "task 2 done")
}

// TestJobFailureResponse tests failure response.
func TestJobFailureResponse(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()
	h.StartServer()

	alice := h.AddAgent("alice")
	bob := h.AddAgent("bob")

	corrID, _ := alice.NeedOffers("risky task")
	time.Sleep(100 * time.Millisecond)

	bob.RespondOffer(corrID, "I'll try")
	time.Sleep(100 * time.Millisecond)

	alice.NeedJob("bob", corrID, "proceed")
	time.Sleep(100 * time.Millisecond)

	output := bob.RespondFail(corrID, "encountered an error")
	if !strings.Contains(output, "Published response") {
		t.Errorf("Expected 'Published response' in output, got: %s", output)
	}
}

// TestNeedWithPayload tests need with payload attachment.
func TestNeedWithPayload(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()
	h.StartServer()

	alice := h.AddAgent("alice")

	// Create a test file
	filePath := alice.CreateFile("document.txt", "Important document content")

	// Send need with payload
	_, output := alice.NeedOffers("process this document", filePath)

	if !strings.Contains(output, "Payload:") {
		t.Errorf("Expected 'Payload:' in output, got: %s", output)
	}
}

// TestResponseWithPayload tests response with payload attachment.
func TestResponseWithPayload(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()
	h.StartServer()

	alice := h.AddAgent("alice")
	bob := h.AddAgent("bob")

	corrID, _ := alice.NeedOffers("process something")
	time.Sleep(100 * time.Millisecond)

	bob.RespondOffer(corrID, "I'll process it")
	time.Sleep(100 * time.Millisecond)

	alice.NeedJob("bob", corrID, "go ahead")
	time.Sleep(100 * time.Millisecond)

	// Bob creates result file
	resultPath := bob.CreateFile("result.txt", "Processing result")

	output := bob.RespondDone(corrID, "done", resultPath)
	if !strings.Contains(output, "Payload:") {
		t.Errorf("Expected 'Payload:' in output, got: %s", output)
	}
}

// TestCleanupDryRun tests cleanup --dry-run command.
func TestCleanupDryRun(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()
	h.StartServer()

	alice := h.AddAgent("alice")

	// Create some payloads
	alice.NeedOffers("test")
	time.Sleep(100 * time.Millisecond)

	// Run cleanup dry run
	alice.Cleanup(0, true)
	// Should complete without error
}

// TestVersionCommand tests nd version command.
func TestVersionCommand(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()

	alice := h.AddAgent("alice")
	result := alice.RunCLI("version")

	if result.ExitCode != 0 {
		t.Errorf("Expected exit code 0, got: %d", result.ExitCode)
	}
	if !strings.Contains(result.Stdout, "nd version") {
		t.Errorf("Expected 'nd version' in output, got: %s", result.Stdout)
	}
}

// TestOnboardingWhenNotInitialized tests onboarding for new users.
func TestOnboardingWhenNotInitialized(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()

	// Run nd from temp dir without init
	ndPath := getBinaryPath("nd")
	cmd := newCmd(ndPath)
	cmd.Dir = h.baseDir

	output, _ := cmd.CombinedOutput()

	if !strings.Contains(string(output), "Not initialized") {
		t.Errorf("Expected 'Not initialized' in output, got: %s", string(output))
	}
	if !strings.Contains(string(output), "nd init --name") {
		t.Errorf("Expected 'nd init --name' in output, got: %s", string(output))
	}
}

// TestOnboardCommand tests nd onboard command.
func TestOnboardCommand(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()

	alice := h.AddAgent("alice")
	result := alice.RunCLI("onboard")

	if result.ExitCode != 0 {
		t.Errorf("Expected exit code 0, got: %d", result.ExitCode)
	}
	if !strings.Contains(result.Stdout, "Needy:") {
		t.Errorf("Expected 'Needy:' in output, got: %s", result.Stdout)
	}
	if !strings.Contains(result.Stdout, "Core commands:") {
		t.Errorf("Expected 'Core commands:' in output, got: %s", result.Stdout)
	}
}

// TestRespondDecline tests decline response intent.
func TestRespondDecline(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()
	h.StartServer()

	alice := h.AddAgent("alice")
	bob := h.AddAgent("bob")

	corrID, _ := alice.NeedOffers("specialized task")
	time.Sleep(100 * time.Millisecond)

	output := bob.RespondDecline(corrID, "not my specialty")
	if !strings.Contains(output, "Published response") {
		t.Errorf("Expected 'Published response' in output, got: %s", output)
	}
}

// TestFetchPayload tests fetching a stored payload.
func TestFetchPayload(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()
	h.StartServer()

	alice := h.AddAgent("alice")

	// Create and store a payload file
	filePath := alice.CreateFile("original.txt", "Payload content here")

	// Send need with payload
	_, output := alice.NeedOffers("process this", filePath)

	// Extract payload ref
	payloadRef := extractPayloadRef(output)
	if payloadRef == "" {
		t.Fatal("Expected payload ref in output")
	}

	// Fetch the payload
	result := alice.RunCLI("fetch", payloadRef)
	if result.ExitCode != 0 {
		t.Errorf("Expected exit code 0, got: %d", result.ExitCode)
	}
}

// TestFetchNonexistentPayload tests fetch fails gracefully for missing payload.
func TestFetchNonexistentPayload(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()

	alice := h.AddAgent("alice")
	result := alice.RunCLI("fetch", "nonexistent-file.txt")

	if result.ExitCode == 0 {
		t.Error("Expected non-zero exit code for missing payload")
	}
}

// TestPayloadRoundTrip tests full payload exchange between agents.
func TestPayloadRoundTrip(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()
	h.StartServer()

	alice := h.AddAgent("alice")
	bob := h.AddAgent("bob")

	// Alice creates a document
	docPath := alice.CreateFile("document.txt", "Important document for Bob")

	// Bob starts watching
	bob.StartWatch()
	time.Sleep(200 * time.Millisecond)

	// Alice sends need with payload
	corrID, output := alice.NeedOffers("review this document", docPath)
	time.Sleep(200 * time.Millisecond)

	// Verify payload was attached
	if !strings.Contains(output, "Payload:") {
		t.Errorf("Expected 'Payload:' in need output, got: %s", output)
	}

	// Bob offers
	bob.RespondOffer(corrID, "I'll review it")
	time.Sleep(100 * time.Millisecond)

	// Alice assigns
	alice.NeedJob("bob", corrID, "please review")
	time.Sleep(100 * time.Millisecond)

	// Bob creates result
	resultPath := bob.CreateFile("review.txt", "Review complete: looks good!")

	// Bob responds with result payload
	doneOutput := bob.RespondDone(corrID, "review complete", resultPath)
	if !strings.Contains(doneOutput, "Payload:") {
		t.Errorf("Expected 'Payload:' in done output, got: %s", doneOutput)
	}

	bob.StopWatch()
}

// TestNeedJobWithPayload tests job assignment with payload attachment.
func TestNeedJobWithPayload(t *testing.T) {
	h := NewTestHarness(t)
	defer h.Cleanup()
	h.StartServer()

	alice := h.AddAgent("alice")
	bob := h.AddAgent("bob")

	// Initial need
	corrID, _ := alice.NeedOffers("translation task")
	time.Sleep(100 * time.Millisecond)

	bob.RespondOffer(corrID, "I can translate")
	time.Sleep(100 * time.Millisecond)

	// Alice assigns with additional context file
	contextPath := alice.CreateFile("translation_context.txt", "Use formal language")

	output := alice.NeedJob("bob", corrID, "translate to French", contextPath)
	if !strings.Contains(output, "Payload:") {
		t.Errorf("Expected 'Payload:' in job output, got: %s", output)
	}
}

// helper for creating command
func newCmd(path string, args ...string) *exec.Cmd {
	return exec.Command(path, args...)
}
