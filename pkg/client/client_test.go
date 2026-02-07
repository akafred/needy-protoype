package client

import (
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/akafred/needy/internal/server"
	"github.com/akafred/needy/pkg/config"
	"github.com/akafred/needy/pkg/messages"
)

func getFreePort() int {
	listener, _ := net.Listen("tcp", ":0")
	defer func() { _ = listener.Close() }()
	return listener.Addr().(*net.TCPAddr).Port
}

func startTestServer(t *testing.T) (*server.Server, int) {
	port := getFreePort()
	srv, err := server.NewServer(port, 0)
	if err != nil {
		t.Fatalf("failed to create server: %v", err)
	}
	if err := srv.Start(); err != nil {
		t.Fatalf("failed to start server: %v", err)
	}
	return srv, port
}

func TestNew_ConnectsToServer(t *testing.T) {
	srv, port := startTestServer(t)
	defer srv.Stop()

	cfg := &config.Config{
		AgentName: "test-agent",
		NatsURL:   fmt.Sprintf("nats://localhost:%d", port),
	}

	client, err := New(cfg)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	defer client.Close()
}

func TestNew_FailsWithoutServer(t *testing.T) {
	cfg := &config.Config{
		AgentName: "test-agent",
		NatsURL:   "nats://localhost:59999", // No server
	}

	_, err := New(cfg)
	if err == nil {
		t.Error("expected error when server not available")
	}
}

func TestClient_PublishAndWatch(t *testing.T) {
	srv, port := startTestServer(t)
	defer srv.Stop()

	natsURL := fmt.Sprintf("nats://localhost:%d", port)

	// Create publisher
	pubCfg := &config.Config{AgentName: "publisher", NatsURL: natsURL}
	pub, err := New(pubCfg)
	if err != nil {
		t.Fatalf("failed to create publisher: %v", err)
	}
	defer pub.Close()

	// Create subscriber
	subCfg := &config.Config{AgentName: "subscriber", NatsURL: natsURL}
	sub, err := New(subCfg)
	if err != nil {
		t.Fatalf("failed to create subscriber: %v", err)
	}
	defer sub.Close()

	// Start watching
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ch, err := sub.Watch(ctx)
	if err != nil {
		t.Fatalf("Watch failed: %v", err)
	}

	// Give subscription time to set up
	time.Sleep(100 * time.Millisecond)

	// Publish message
	msg := messages.New("publisher", messages.TypeNeed, messages.IntentOffers, "test message", "corr-123")
	if err := pub.Publish(msg); err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	// Receive message
	select {
	case received := <-ch:
		if received.Content != "test message" {
			t.Errorf("expected content 'test message', got '%s'", received.Content)
		}
		if received.From != "publisher" {
			t.Errorf("expected from 'publisher', got '%s'", received.From)
		}
	case <-ctx.Done():
		t.Fatal("timeout waiting for message")
	}
}

func TestClient_Close(t *testing.T) {
	srv, port := startTestServer(t)
	defer srv.Stop()

	cfg := &config.Config{
		AgentName: "test",
		NatsURL:   fmt.Sprintf("nats://localhost:%d", port),
	}

	client, err := New(cfg)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	// Close should not panic
	client.Close()

	// Double close should not panic
	client.Close()
}

func TestClient_PublishMultiple(t *testing.T) {
	srv, port := startTestServer(t)
	defer srv.Stop()

	cfg := &config.Config{
		AgentName: "test",
		NatsURL:   fmt.Sprintf("nats://localhost:%d", port),
	}

	client, err := New(cfg)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	defer client.Close()

	// Publish multiple messages
	for i := 0; i < 10; i++ {
		msg := messages.New("test", messages.TypeNeed, messages.IntentOffers,
			fmt.Sprintf("message %d", i), "")
		if err := client.Publish(msg); err != nil {
			t.Errorf("Publish %d failed: %v", i, err)
		}
	}
}

func TestSubject_Constant(t *testing.T) {
	if Subject != "needy.all" {
		t.Errorf("expected Subject='needy.all', got '%s'", Subject)
	}
}
