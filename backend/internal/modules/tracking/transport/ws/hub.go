package ws

import (
	"sync"

	"github.com/gorilla/websocket"
)

type Hub struct {
	mu    sync.Mutex
	rooms map[string]map[*websocket.Conn]bool
}

func NewHub() *Hub {
	return &Hub{
		rooms: make(map[string]map[*websocket.Conn]bool),
	}
}

func (h *Hub) AddClient(
	roomID string,
	client *websocket.Conn,
) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, exists := h.rooms[roomID]; !exists {
		h.rooms[roomID] = make(map[*websocket.Conn]bool)
	}

	h.rooms[roomID][client] = true
}

func (h *Hub) RemoveClient(
	roomID string,
	client *websocket.Conn,
) {
	h.mu.Lock()
	defer h.mu.Unlock()

	clients, exists := h.rooms[roomID]
	if !exists {
		return
	}

	delete(clients, client)

	if len(clients) == 0 {
		delete(h.rooms, roomID)
	}
}

func (h *Hub) Broadcast(
	roomID string,
	message []byte,
) {
	h.mu.Lock()
	defer h.mu.Unlock()

	clients, exists := h.rooms[roomID]
	if !exists {
		return
	}

	for client := range clients {
		err := client.WriteMessage(
			websocket.TextMessage,
			message,
		)
		if err != nil {
			delete(clients, client)
			client.Close()
		}
	}
}
