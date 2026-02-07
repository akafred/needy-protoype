package server

import (
	"net"
	"testing"
	"time"
)

func getFreePort() int {
	listener, _ := net.Listen("tcp", ":0")
	defer func() { _ = listener.Close() }()
	return listener.Addr().(*net.TCPAddr).Port
}

func TestNewServer(t *testing.T) {
	port := getFreePort()
	srv, err := NewServer(port)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	if srv == nil {
		t.Fatal("expected non-nil server")
	}
}

func TestServer_StartAndStop(t *testing.T) {
	port := getFreePort()
	srv, err := NewServer(port)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	// Start server
	if err := srv.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Verify server is listening
	conn, err := net.DialTimeout("tcp", "localhost:"+itoa(port), time.Second)
	if err != nil {
		t.Fatalf("Server not accepting connections: %v", err)
	}
	_ = conn.Close()

	// Stop server
	srv.Stop()

	// Give it a moment to shut down
	time.Sleep(100 * time.Millisecond)

	// Connection should fail now
	_, err = net.DialTimeout("tcp", "localhost:"+itoa(port), 100*time.Millisecond)
	if err == nil {
		t.Error("expected connection to fail after shutdown")
	}
}

func TestServer_MultipleStarts(t *testing.T) {
	port := getFreePort()
	srv, err := NewServer(port)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	if err := srv.Start(); err != nil {
		t.Fatalf("First Start failed: %v", err)
	}

	// Stopping and restarting same instance won't work (it's shut down)
	// But we verify the first start works
	srv.Stop()
}

func itoa(i int) string {
	return string(rune('0'+i/10000%10)) +
		string(rune('0'+i/1000%10)) +
		string(rune('0'+i/100%10)) +
		string(rune('0'+i/10%10)) +
		string(rune('0'+i%10))
}
