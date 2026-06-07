package client

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"

	"github.com/gorilla/websocket"
)

type WSClient struct {
	config *Config
	conn   *websocket.Conn
	mu     sync.Mutex
	Jobs   chan map[string]interface{}
}

func NewWSClient(c *Config) *WSClient {
	return &WSClient{
		config: c,
		Jobs:   make(chan map[string]interface{}, 100),
	}
}

func (c *WSClient) Connect(ctx context.Context) error {
	wsURL := strings.Replace(c.config.ServerURL, "http", "ws", 1) + "/_ws"
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, wsURL, nil)
	if err != nil {
		return err
	}
	c.conn = conn

	// Send Auth
	authMsg := map[string]interface{}{
		"type":  "auth",
		"token": c.config.AgentToken,
	}
	if err := c.Send(authMsg); err != nil {
		return err
	}

	go c.readPump(ctx)
	return nil
}

func (c *WSClient) Send(v interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return fmt.Errorf("no connection")
	}
	return c.conn.WriteJSON(v)
}

func (c *WSClient) readPump(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			var msg map[string]interface{}
			err := c.conn.ReadJSON(&msg)
			if err != nil {
				log.Printf("WS read error: %v", err)
				// Handle reconnect here in a real scenario
				return
			}

			if t, ok := msg["type"].(string); ok && t == "job" {
				c.Jobs <- msg
			}
		}
	}
}

func (c *WSClient) Close() {
	if c.conn != nil {
		c.conn.Close()
	}
}
