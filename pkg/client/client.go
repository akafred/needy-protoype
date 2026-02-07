package client

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/akafred/needy/pkg/config"
	"github.com/akafred/needy/pkg/messages"
	"github.com/nats-io/nats.go"
)

const Subject = "needy.all"

type Client struct {
	nc  *nats.Conn
	cfg *config.Config
}

// New creates a new NATS client
func New(cfg *config.Config) (*Client, error) {
	nc, err := nats.Connect(cfg.NatsURL, nats.Name(cfg.AgentName))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}
	return &Client{nc: nc, cfg: cfg}, nil
}

// Close closes the connection
func (c *Client) Close() {
	if c.nc != nil {
		c.nc.Close()
	}
}

// Publish publishes a message
func (c *Client) Publish(msg *messages.NeedyMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}
	return c.nc.Publish(Subject, data)
}

// Watch subscribes to messages and sends them to the returned channel
func (c *Client) Watch(ctx context.Context) (<-chan *messages.NeedyMessage, error) {
	ch := make(chan *messages.NeedyMessage, 100)

	sub, err := c.nc.Subscribe(Subject, func(m *nats.Msg) {
		var msg messages.NeedyMessage
		if err := json.Unmarshal(m.Data, &msg); err != nil {
			log.Printf("Skipping invalid message: %v", err)
			return
		}

		select {
		case ch <- &msg:
		case <-ctx.Done():
			return
		}
	})

	if err != nil {
		return nil, fmt.Errorf("failed to subscribe: %w", err)
	}

	// Handle cleanup
	go func() {
		<-ctx.Done()
		if sub.IsValid() {
			_ = sub.Unsubscribe()
		}
		close(ch)
	}()

	return ch, nil
}
