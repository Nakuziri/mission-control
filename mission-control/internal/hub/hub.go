package hub

import (
	"encoding/json"
	"net/http"
	"sync"

	"mission-control/internal/models"
)

type Hub struct {
	clients    map[http.ResponseWriter]bool
	broadcast  chan models.Heartbeat
	register   chan http.ResponseWriter
	unregister chan http.ResponseWriter
	mu         sync.Mutex
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[http.ResponseWriter]bool),
		broadcast:  make(chan models.Heartbeat),
		register:   make(chan http.ResponseWriter),
		unregister: make(chan http.ResponseWriter),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case rw := <-h.register:
			h.mu.Lock()
			h.clients[rw] = true
			h.mu.Unlock()
		case rw := <-h.unregister:
			h.mu.Lock()
			delete(h.clients, rw)
			h.mu.Unlock()
		case hb := <-h.broadcast:
			h.mu.Lock()
			data, _ := json.Marshal(hb)
			for rw := range h.clients {
				_, _ = rw.Write([]byte("data: "))
				_, _ = rw.Write(data)
				_, _ = rw.Write([]byte("\n\n"))
				if flusher, ok := rw.(http.Flusher); ok {
					flusher.Flush()
				}
			}
			h.mu.Unlock()
		}
	}
}

func (h *Hub) Broadcast(hb models.Heartbeat) {
	h.broadcast <- hb
}

func (h *Hub) Register(rw http.ResponseWriter) {
	h.register <- rw
}

func (h *Hub) Unregister(rw http.ResponseWriter) {
	h.unregister <- rw
}
