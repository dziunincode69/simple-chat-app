package websocket

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	"chatapp/internal/auth"
	"chatapp/internal/models"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for now, configure properly in production
	},
}

type WebSocketHandler struct {
	authService *auth.Service
	hub         *Hub
	db          *mongo.Database
}

func NewWebSocketHandler(authService *auth.Service, hub *Hub, db *mongo.Database) *WebSocketHandler {
	return &WebSocketHandler{
		authService: authService,
		hub:         hub,
		db:          db,
	}
}

func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	// Get token from query parameter or header
	token := c.Query("token")
	if token == "" {
		token = c.GetHeader("Authorization")
		if token != "" && len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}
	}

	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": gin.H{
				"code":    "UNAUTHORIZED",
				"message": "Token is required for WebSocket connection",
			},
		})
		return
	}

	// Validate token
	userID, err := h.authService.ValidateToken(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": gin.H{
				"code":    "UNAUTHORIZED",
				"message": "Invalid or expired token",
			},
		})
		return
	}

	// Get user details
	user, err := h.authService.GetUserByID(context.Background(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"code":    "INTERNAL_ERROR",
				"message": "Failed to get user details",
			},
		})
		return
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	client := &Client{
		hub:      h.hub,
		conn:     conn,
		send:     make(chan []byte, 256),
		userID:   userID,
		username: user.Username,
		rooms:    make(map[string]bool),
	}

	h.hub.register <- client

	// Start goroutines for reading and writing
	go client.writePump()
	go client.readPump(h)
}

func (c *Client) readPump(h *WebSocketHandler) {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(512)
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		var wsMessage models.WSMessage
		if err := json.Unmarshal(message, &wsMessage); err != nil {
			log.Printf("Error unmarshaling message: %v", err)
			continue
		}

		h.handleMessage(c, wsMessage)
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (h *WebSocketHandler) handleMessage(client *Client, msg models.WSMessage) {
	switch msg.Type {
	case models.WSMessageTypeJoin:
		if msg.Payload == nil {
			log.Printf("Join payload is nil")
			return
		}
		payloadBytes, err := json.Marshal(msg.Payload)
		if err != nil {
			log.Printf("Error marshaling join payload: %v", err)
			return
		}
		var payload models.WSJoinPayload
		if err := json.Unmarshal(payloadBytes, &payload); err != nil {
			log.Printf("Error unmarshaling join payload: %v", err)
			return
		}
		client.hub.joinRoom(client, payload.Room)

	case models.WSMessageTypeMessage:
		if msg.Payload == nil {
			log.Printf("Message payload is nil")
			return
		}
		payloadBytes, err := json.Marshal(msg.Payload)
		if err != nil {
			log.Printf("Error marshaling message payload: %v", err)
			return
		}
		var payload models.WSMessagePayload
		if err := json.Unmarshal(payloadBytes, &payload); err != nil {
			log.Printf("Error unmarshaling message payload: %v", err)
			return
		}
		h.handleChatMessage(client, payload)

	case models.WSMessageTypeTyping:
		if msg.Payload == nil {
			log.Printf("Typing payload is nil")
			return
		}
		payloadBytes, err := json.Marshal(msg.Payload)
		if err != nil {
			log.Printf("Error marshaling typing payload: %v", err)
			return
		}
		var payload models.WSTypingPayload
		if err := json.Unmarshal(payloadBytes, &payload); err != nil {
			log.Printf("Error unmarshaling typing payload: %v", err)
			return
		}
		client.hub.handleTyping(payload.Room, client.userID, client.username, payload.IsTyping)

	case models.WSMessageTypePing:
		// Respond with pong
		pongMsg := models.WSMessage{
			Type:      models.WSMessageTypePong,
			Timestamp: time.Now().Unix(),
		}
		data, _ := json.Marshal(pongMsg)
		client.send <- data

	default:
		log.Printf("Unknown message type: %s", msg.Type)
	}
}

func (h *WebSocketHandler) handleChatMessage(client *Client, payload models.WSMessagePayload) {
	// Validate message content
	if len(payload.Content) == 0 || len(payload.Content) > 1000 {
		errorMsg := models.WSMessage{
			Type: models.WSMessageTypeError,
			Payload: models.WSErrorPayload{
				Code:    "INVALID_MESSAGE",
				Message: "Message content is required and must be less than 1000 characters",
			},
			Timestamp: time.Now().Unix(),
		}
		data, _ := json.Marshal(errorMsg)
		client.send <- data
		return
	}

	// Create message
	message := models.Message{
		ID:         primitive.NewObjectID(),
		SenderID:   client.userID,
		SenderName: client.username,
		Content:    payload.Content,
		Room:       payload.Room,
		CreatedAt:  time.Now(),
	}

	// Save to database
	collection := h.db.Collection("messages")
	_, err := collection.InsertOne(context.Background(), message)
	if err != nil {
		log.Printf("Error saving message to database: %v", err)
		errorMsg := models.WSMessage{
			Type: models.WSMessageTypeError,
			Payload: models.WSErrorPayload{
				Code:    "DATABASE_ERROR",
				Message: "Failed to save message",
			},
			Timestamp: time.Now().Unix(),
		}
		data, _ := json.Marshal(errorMsg)
		client.send <- data
		return
	}

	// Broadcast to room
	response := models.MessageResponse{
		ID:         message.ID.Hex(),
		SenderID:   message.SenderID,
		SenderName: message.SenderName,
		Content:    message.Content,
		Room:       message.Room,
		CreatedAt:  message.CreatedAt,
	}

	msg := models.WSMessage{
		Type:      models.WSMessageTypeMessage,
		Payload:   response,
		Room:      payload.Room,
		Timestamp: time.Now().Unix(),
	}

	client.hub.broadcastToRoom(payload.Room, msg)
}
