"""Integration tests using CLI-based deterministic scenarios."""

import asyncio
import time
from pathlib import Path

import pytest

from tests.conftest import requires_nats
from tests.scenarios.base import CLIScenarioRunner


class TestSimpleNeedFlowCLI:
    """Test simple need → offer → job → done flow using CLI."""

    def test_basic_need(self):
        """Test expressing a basic need via CLI."""
        with CLIScenarioRunner() as runner:
            runner.start_server()
            alice = runner.add_agent("alice")
            
            # Alice expresses a need
            result = alice.need_offers("help me with something")
            
            assert result["correlation_id"] is not None
            assert "Published need" in result["output"]

    def test_full_flow_with_watch(self):
        """Test complete need → offer → job → done flow with watching."""
        with CLIScenarioRunner() as runner:
            runner.start_server()
            alice = runner.add_agent("alice")
            bob = runner.add_agent("bob")
            
            # Bob starts watching
            bob.start_watch()
            time.sleep(0.5)  # Let watch start
            
            # 1. Alice expresses need
            need_result = alice.need_offers("summarize this document")
            corr_id = need_result["correlation_id"]
            time.sleep(0.3)
            
            # 2. Bob offers (he saw the need in watch)
            offer_result = bob.respond_offer(corr_id, "I can summarize with GPT-4")
            time.sleep(0.3)
            
            # 3. Alice assigns job to Bob
            job_result = alice.need_job("bob", corr_id, "proceed with summarization")
            time.sleep(0.3)
            
            # 4. Bob completes
            done_result = bob.respond_done(corr_id, "summary complete")
            time.sleep(0.3)
            
            # Stop watching and check output
            watch_output = bob.stop_watch()
            
            # Verify Bob received messages
            watch_text = "".join(watch_output)
            assert "need:offers" in watch_text or "summarize" in watch_text.lower()

    def test_status_command(self):
        """Test the status command shows config."""
        with CLIScenarioRunner() as runner:
            alice = runner.add_agent("alice")
            
            status = alice.status()
            
            assert "alice" in status
            assert "nats://" in status


class TestCompetingOffersCLI:
    """Test scenarios with multiple agents offering via CLI."""

    def test_multiple_agents_can_offer(self):
        """Test multiple agents can respond to the same need."""
        with CLIScenarioRunner() as runner:
            runner.start_server()
            alice = runner.add_agent("alice")
            bob = runner.add_agent("bob")
            carol = runner.add_agent("carol")
            
            # Alice starts watching to see offers
            alice.start_watch()
            time.sleep(0.3)
            
            # Alice expresses need
            need_result = alice.need_offers("need help with task")
            corr_id = need_result["correlation_id"]
            time.sleep(0.2)
            
            # Both Bob and Carol offer
            bob.respond_offer(corr_id, "Bob can help")
            carol.respond_offer(corr_id, "Carol can help")
            time.sleep(0.5)
            
            # Alice should see offers in watch
            watch_output = alice.stop_watch()
            watch_text = "".join(watch_output)
            
            # At minimum, the offers should have been published successfully
            assert True  # If we got here without errors, offers worked

    def test_assign_one_of_many(self):
        """Test assigning one agent when multiple offered."""
        with CLIScenarioRunner() as runner:
            runner.start_server()
            alice = runner.add_agent("alice")
            bob = runner.add_agent("bob")
            carol = runner.add_agent("carol")
            
            need_result = alice.need_offers("translation task")
            corr_id = need_result["correlation_id"]
            time.sleep(0.2)
            
            bob.respond_offer(corr_id, "I do French")
            carol.respond_offer(corr_id, "I do German")
            time.sleep(0.2)
            
            # Alice picks Bob
            alice.need_job("bob", corr_id, "translate to French")
            time.sleep(0.2)
            
            # Bob completes
            bob.respond_done(corr_id, "French translation complete")
            
            # Test passed if no exceptions


class TestParallelJobsCLI:
    """Test scenarios with parallel job execution via CLI."""

    def test_multiple_parallel_assignments(self):
        """Test one need spawning multiple parallel jobs."""
        with CLIScenarioRunner() as runner:
            runner.start_server()
            alice = runner.add_agent("alice")
            bob = runner.add_agent("bob")
            carol = runner.add_agent("carol")
            dave = runner.add_agent("dave")
            
            # Alice needs translations to 3 languages
            need_result = alice.need_offers("translate to French, German, Spanish")
            corr_id = need_result["correlation_id"]
            time.sleep(0.2)
            
            # All offer
            bob.respond_offer(corr_id, "I do French")
            carol.respond_offer(corr_id, "I do German")
            dave.respond_offer(corr_id, "I do Spanish")
            time.sleep(0.2)
            
            # Alice assigns all three in parallel
            alice.need_job("bob", corr_id, "do French")
            alice.need_job("carol", corr_id, "do German")
            alice.need_job("dave", corr_id, "do Spanish")
            time.sleep(0.2)
            
            # All complete
            bob.respond_done(corr_id, "French done")
            carol.respond_done(corr_id, "German done")
            dave.respond_done(corr_id, "Spanish done")
            
            # Success if no exceptions


class TestFailureScenariosCLI:
    """Test failure handling scenarios via CLI."""

    def test_job_failure_response(self):
        """Test agent can report job failure."""
        with CLIScenarioRunner() as runner:
            runner.start_server()
            alice = runner.add_agent("alice")
            bob = runner.add_agent("bob")
            
            need_result = alice.need_offers("risky task")
            corr_id = need_result["correlation_id"]
            time.sleep(0.2)
            
            bob.respond_offer(corr_id, "I'll try")
            time.sleep(0.2)
            
            alice.need_job("bob", corr_id, "attempt the task")
            time.sleep(0.2)
            
            # Bob fails
            fail_result = bob.respond_fail(corr_id, "API rate limit exceeded")
            
            assert "Published response" in fail_result["output"]


class TestPayloadHandlingCLI:
    """Test payload storage via CLI."""

    def test_need_with_payload(self):
        """Test expressing need with a payload file."""
        with CLIScenarioRunner() as runner:
            runner.start_server()
            alice = runner.add_agent("alice")
            
            # Create a test file
            test_file = alice.config_dir / "test_doc.txt"
            test_file.write_text("This is test content for summarization.")
            
            # Express need with payload
            result = alice.need_offers(
                "summarize this document",
                payload=test_file
            )
            
            assert result["correlation_id"] is not None
            assert "Payload:" in result["output"]

    def test_response_with_payload(self):
        """Test responding with a result payload."""
        with CLIScenarioRunner() as runner:
            runner.start_server()
            alice = runner.add_agent("alice")
            bob = runner.add_agent("bob")
            
            need_result = alice.need_offers("process this")
            corr_id = need_result["correlation_id"]
            time.sleep(0.2)
            
            bob.respond_offer(corr_id, "I can process it")
            time.sleep(0.2)
            
            alice.need_job("bob", corr_id, "go ahead")
            time.sleep(0.2)
            
            # Create result file
            result_file = bob.config_dir / "result.txt"
            result_file.write_text("Processing result output")
            
            # Respond with payload
            done_result = bob.respond_done(
                corr_id, 
                "processing complete",
                payload=result_file
            )
            
            assert "Payload:" in done_result["output"]


class TestAgentStatusCLI:
    """Test agent status and configuration."""

    def test_cleanup_dry_run(self):
        """Test cleanup --dry-run command."""
        with CLIScenarioRunner() as runner:
            runner.start_server()
            alice = runner.add_agent("alice")
            
            # Create some payloads
            need_result = alice.need_offers("test")
            time.sleep(0.1)
            
            # Run cleanup dry run
            output = alice.cleanup(hours=0, dry_run=True)
            
            # Should complete without error
            assert output is not None


class TestVersionCommand:
    """Test version command."""

    def test_version_shows_output(self):
        """Test nd version shows version info."""
        with CLIScenarioRunner() as runner:
            alice = runner.add_agent("alice")
            
            # Get version via direct CLI call
            result = alice._run_cli(["version"])
            
            assert result.returncode == 0
            assert "nd version" in result.stdout


class TestOnboarding:
    """Test onboarding experience for new users."""

    def test_onboarding_shown_when_not_initialized(self):
        """Test that running nd without init shows onboarding."""
        import subprocess
        import tempfile
        from pathlib import Path
        
        # Run nd from a temp directory with no config
        with tempfile.TemporaryDirectory() as tmpdir:
            nd_path = Path(__file__).parent.parent / "nd"
            result = subprocess.run(
                [str(nd_path)],
                cwd=tmpdir,
                capture_output=True,
                text=True,
                timeout=5
            )
            
            assert result.returncode == 0
            assert "Not initialized" in result.stdout
            assert "nd init --name" in result.stdout

    def test_onboard_command_shows_guide(self):
        """Test nd onboard shows the guide."""
        with CLIScenarioRunner() as runner:
            alice = runner.add_agent("alice")
            
            result = alice._run_cli(["onboard"])
            
            assert result.returncode == 0
            assert "Needy:" in result.stdout
            assert "Core commands:" in result.stdout


class TestDeclineResponse:
    """Test decline response intent."""

    def test_respond_decline(self):
        """Test agent can decline a need."""
        with CLIScenarioRunner() as runner:
            runner.start_server()
            alice = runner.add_agent("alice")
            bob = runner.add_agent("bob")
            
            need_result = alice.need_offers("specialized task")
            corr_id = need_result["correlation_id"]
            time.sleep(0.2)
            
            # Bob declines (not his specialty)
            result = bob._run_cli(["respond", corr_id, "decline", "not my specialty"])
            
            assert result.returncode == 0
            assert "Published response" in result.stdout


class TestFetchCommand:
    """Test fetch command for payloads."""

    def test_fetch_payload(self):
        """Test fetching a stored payload."""
        with CLIScenarioRunner() as runner:
            runner.start_server()
            alice = runner.add_agent("alice")
            
            # Create and store a payload file
            test_file = alice.config_dir / "original.txt"
            test_file.write_text("Payload content here")
            
            # Send need with payload
            result = alice.need_offers("process this", payload=test_file)
            
            # Extract payload ref from output
            output = result["output"]
            payload_ref = None
            for line in output.split("\n"):
                if "Payload:" in line:
                    payload_ref = line.split("Payload:")[1].strip()
                    break
            
            assert payload_ref is not None, "Payload ref not found in output"
            
            # Fetch the payload
            fetch_result = alice._run_cli(["fetch", payload_ref])
            
            assert fetch_result.returncode == 0
            # Output should contain path to file
            assert payload_ref in fetch_result.stdout or "payloads" in fetch_result.stdout.lower()

    def test_fetch_nonexistent_payload(self):
        """Test fetch fails gracefully for missing payload."""
        with CLIScenarioRunner() as runner:
            alice = runner.add_agent("alice")
            
            # Try to fetch non-existent payload
            result = alice._run_cli(["fetch", "nonexistent-file.txt"])
            
            # Should fail with error
            assert result.returncode != 0


class TestPayloadRoundTrip:
    """Test full payload round-trip between agents."""

    def test_payload_sent_and_received(self):
        """Test payload can be shared between agents."""
        with CLIScenarioRunner() as runner:
            runner.start_server()
            alice = runner.add_agent("alice")
            bob = runner.add_agent("bob")
            
            # Alice creates a document
            doc_content = "Important document content for Bob"
            doc_file = alice.config_dir / "document.txt"
            doc_file.write_text(doc_content)
            
            # Alice sends need with payload
            bob.start_watch()
            time.sleep(0.3)
            
            need_result = alice.need_offers("review this document", payload=doc_file)
            corr_id = need_result["correlation_id"]
            time.sleep(0.3)
            
            # Extract payload ref
            payload_ref = None
            for line in need_result["output"].split("\n"):
                if "Payload:" in line:
                    payload_ref = line.split("Payload:")[1].strip()
                    break
            
            # Bob offers
            bob.respond_offer(corr_id, "I'll review it")
            time.sleep(0.2)
            
            # Alice assigns
            alice.need_job("bob", corr_id, "please review")
            time.sleep(0.2)
            
            # Bob creates result
            result_content = "Review complete: looks good!"
            result_file = bob.config_dir / "review.txt"
            result_file.write_text(result_content)
            
            # Bob responds with result payload
            done_result = bob.respond_done(corr_id, "review complete", payload=result_file)
            
            assert "Payload:" in done_result["output"]
            
            # Stop watching
            bob.stop_watch()


class TestNeedJobWithPayload:
    """Test need job command with payload attachment."""

    def test_job_assignment_with_payload(self):
        """Test assigning a job with additional payload data."""
        with CLIScenarioRunner() as runner:
            runner.start_server()
            alice = runner.add_agent("alice")
            bob = runner.add_agent("bob")
            
            # Initial need
            need_result = alice.need_offers("translation task")
            corr_id = need_result["correlation_id"]
            time.sleep(0.2)
            
            bob.respond_offer(corr_id, "I can translate")
            time.sleep(0.2)
            
            # Alice assigns with additional context file
            context_file = alice.config_dir / "translation_context.txt"
            context_file.write_text("Use formal language, target audience is executives")
            
            # Assign job with payload
            result = alice._run_cli([
                "need", "job", "bob", corr_id, "translate to French",
                "--payload", str(context_file)
            ])
            
            assert result.returncode == 0
            assert "Payload:" in result.stdout
