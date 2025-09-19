package websocket

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"

	"chatapp/internal/models"
)

type Client struct {
	hub      *Hub
	conn     *websocket.Conn
	send     chan []byte
	userID   string
	username string
	rooms    map[string]bool
}

type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	rooms      map[string]map[*Client]bool
	typing     map[string]map[string]*models.WSTypingIndicator
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		rooms:      make(map[string]map[*Client]bool),
		typing:     make(map[string]map[string]*models.WSTypingIndicator),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			log.Printf("Client %s connected", client.userID)

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				log.Printf("Client %s disconnected", client.userID)

				// Remove from all rooms
				for room := range client.rooms {
					h.leaveRoom(client, room)
				}
			}

		case message := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
		}
	}
}

func (h *Hub) joinRoom(client *Client, room string) {
	if client.rooms == nil {
		client.rooms = make(map[string]bool)
	}
	client.rooms[room] = true

	if h.rooms[room] == nil {
		h.rooms[room] = make(map[*Client]bool)
	}
	h.rooms[room][client] = true

	// Notify others in the room
	onlineCount := len(h.rooms[room])
	payload := models.WSUserJoinedPayload{
		User: models.UserResponse{
			ID:       client.userID,
			Username: client.username,
		},
		Online: onlineCount,
	}

	msg := models.WSMessage{
		Type:      models.WSMessageTypeUserJoined,
		Payload:   payload,
		Room:      room,
		Timestamp: time.Now().Unix(),
	}

	h.broadcastToRoom(room, msg)
}

func (h *Hub) leaveRoom(client *Client, room string) {
	delete(client.rooms, room)
	delete(h.rooms[room], client)

	if len(h.rooms[room]) == 0 {
		delete(h.rooms, room)
		delete(h.typing, room)
	} else {
		// Notify others in the room
		onlineCount := len(h.rooms[room])
		payload := models.WSUserLeftPayload{
			UserID: client.userID,
			Online: onlineCount,
		}

		msg := models.WSMessage{
			Type:      models.WSMessageTypeUserLeft,
			Payload:   payload,
			Room:      room,
			Timestamp: time.Now().Unix(),
		}

		h.broadcastToRoom(room, msg)
	}
}

func (h *Hub) broadcastToRoom(room string, message models.WSMessage) {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	if roomClients, ok := h.rooms[room]; ok {
		for client := range roomClients {
			select {
			case client.send <- data:
			default:
				close(client.send)
				delete(h.clients, client)
				delete(roomClients, client)
			}
		}
	}
}

func (h *Hub) broadcastToAll(message models.WSMessage) {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	h.broadcast <- data
}

func (h *Hub) handleTyping(room string, userID, username string, isTyping bool) {
	if h.typing[room] == nil {
		h.typing[room] = make(map[string]*models.WSTypingIndicator)
	}

	if isTyping {
		h.typing[room][userID] = &models.WSTypingIndicator{
			UserID:   userID,
			Username: username,
			IsTyping: true,
			Room:     room,
		}
	} else {
		delete(h.typing[room], userID)
	}

	// Broadcast typing indicator to room
	typingList := make([]*models.WSTypingIndicator, 0, len(h.typing[room]))
	for _, indicator := range h.typing[room] {
		typingList = append(typingList, indicator)
	}

	payload := map[string]interface{}{
		"typing": typingList,
		"room":   room,
	}

	msg := models.WSMessage{
		Type:      models.WSMessageTypeTyping,
		Payload:   payload,
		Room:      room,
		Timestamp: time.Now().Unix(),
	}

	h.broadcastToRoom(room, msg)
}

func (h *Hub) GetOnlineCount(room string) int {
	if roomClients, ok := h.rooms[room]; ok {
		return len(roomClients)
	}
	return 0
}
