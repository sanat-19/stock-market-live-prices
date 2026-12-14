package hub

import (
	"sync"

	log "github.com/sirupsen/logrus"
)

// Hub keeps all connected clients and sends a message to all of them.
type Hub struct {
	mu      sync.Mutex
	clients map[*Client]bool
}

func New() *Hub {
	return &Hub{clients: make(map[*Client]bool)}
}

func (h *Hub) Add(c *Client) {
	h.mu.Lock()
	h.clients[c] = true
	h.mu.Unlock()
}

func (h *Hub) Remove(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.send) // tells the client's writeLoop to stop
	}
}

// Broadcast puts the message in every client's queue.
// It never waits: if a client's queue is full, that client is disconnected.
// Its browser reconnects and gets a fresh snapshot, so it never shows stale prices.
func (h *Hub) Broadcast(msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for c := range h.clients {
		select {
		case c.send <- msg:
		default:
			log.Warn("client too slow, disconnecting: ", c.conn.RemoteAddr())
			delete(h.clients, c)
			close(c.send)
			c.conn.Close() // also unblocks a write that is stuck on the network
		}
	}
}

func (h *Hub) Count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients)
}
