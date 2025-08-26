package server

import (
	"net"
	"sync"
	"time"

	"github.com/artiden/tcp-chat/internal/protocol"
)

// Client represents a connected client.
type Client struct {
	ID     string
	Conn   net.Conn
	SendCh chan protocol.Message
}

// Hub manages connected clients and routing.
type Hub struct {
	mu      sync.RWMutex
	clients map[string]*Client
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[string]*Client),
	}
}

func (h *Hub) Add(c *Client) {
	h.mu.Lock()
	h.clients[c.ID] = c
	h.mu.Unlock()
}

func (h *Hub) Remove(id string) {
	h.mu.Lock()
	if c, ok := h.clients[id]; ok {
		close(c.SendCh)
		_ = c.Conn.Close()
		delete(h.clients, id)
	}
	h.mu.Unlock()
}

func (h *Hub) Broadcast(from string, body string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	msg := protocol.Message{
		Type: protocol.TypeBroadcast,
		From: from,
		Body: body,
	}
	for _, c := range h.clients {
		select {
		case c.SendCh <- msg:
		default:
		}
	}
}

func (h *Hub) SendTo(from string, to []string, body string) error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	// Validate all recipients exist; if any missing, return error.
	for _, id := range to {
		if _, ok := h.clients[id]; !ok {
			return protocol.ErrClientNotFound
		}
	}
	msg := protocol.Message{
		Type: protocol.TypeDirect,
		From: from,
		To:   append([]string(nil), to...),
		Body: body,
	}
	for _, id := range to {
		if c, ok := h.clients[id]; ok {
			select {
			case c.SendCh <- msg:
			default:
			}
		}
	}
	return nil
}

func (h *Hub) ListIDs() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	ids := make([]string, 0, len(h.clients))
	for id := range h.clients {
		ids = append(ids, id)
	}
	return ids
}

func StartClientWriter(c *Client) {
	bw := NewBufferedWriter(c.Conn)
	for msg := range c.SendCh {
		_ = protocol.Encode(bw, &msg)
		_ = bw.Flush()
		time.Sleep(0)
	}
}
