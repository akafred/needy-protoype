package server

import (
	"log"
	"time"
	
	"github.com/nats-io/nats-server/v2/server"
)

// Server wraps the NATS server
type Server struct {
	ns *server.Server
}

// NewServer creates a new embedded NATS server
func NewServer(port int) (*Server, error) {
	opts := &server.Options{
		Port:     port,
		HTTPPort: 8222, // Monitor port
	}
	
	ns, err := server.NewServer(opts)
	if err != nil {
		return nil, err
	}
	
	// Configure logger
	ns.ConfigureLogger()
	
	return &Server{ns: ns}, nil
}

// Start starts the server and waits for it to be ready
func (s *Server) Start() error {
	go s.ns.Start()
	
	// Wait for server to be ready for connections
	if !s.ns.ReadyForConnections(10 * time.Second) {
		return log.Output(2, "Server failed to start (timed out)")
	}
	
	log.Printf("NATS Server started on %s", s.ns.Addr().String())
	return nil
}

// WaitForShutdown blocks until the server is stopped
func (s *Server) WaitForShutdown() {
	s.ns.WaitForShutdown()
}

// Stop stops the server
func (s *Server) Stop() {
	s.ns.Shutdown()
}
