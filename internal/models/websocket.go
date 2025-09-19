package models

type WSMessageType string

const (
	WSMessageTypeJoin       WSMessageType = "JOIN"
	WSMessageTypeMessage    WSMessageType = "MESSAGE"
	WSMessageTypeTyping     WSMessageType = "TYPING"
	WSMessageTypePing       WSMessageType = "PING"
	WSMessageTypePong       WSMessageType = "PONG"
	WSMessageTypeUserJoined WSMessageType = "USER_JOINED"
	WSMessageTypeUserLeft   WSMessageType = "USER_LEFT"
	WSMessageTypeError      WSMessageType = "ERROR"
)

type WSMessage struct {
	Type      WSMessageType `json:"type"`
	Payload   interface{}   `json:"payload,omitempty"`
	Room      string        `json:"room,omitempty"`
	Timestamp int64         `json:"timestamp"`
}

type WSJoinPayload struct {
	Room string `json:"room"`
}

type WSMessagePayload struct {
	Content string `json:"content"`
	Room    string `json:"room"`
}

type WSTypingPayload struct {
	Room     string `json:"room"`
	IsTyping bool   `json:"isTyping"`
}

type WSUserJoinedPayload struct {
	User   UserResponse `json:"user"`
	Online int          `json:"online"`
}

type WSUserLeftPayload struct {
	UserID string `json:"userId"`
	Online int    `json:"online"`
}

type WSTypingIndicator struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	IsTyping bool   `json:"isTyping"`
	Room     string `json:"room"`
}

type WSErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
