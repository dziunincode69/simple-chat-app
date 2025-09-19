package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Message struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	SenderID   string             `bson:"senderId" json:"senderId"`
	SenderName string             `bson:"senderName" json:"senderName"`
	Content    string             `bson:"content" json:"content" validate:"required,max=1000"`
	Room       string             `bson:"room" json:"room"`
	CreatedAt  time.Time          `bson:"createdAt" json:"createdAt"`
}

type MessageRequest struct {
	Content string `json:"content" validate:"required,max=1000"`
	Room    string `json:"room" validate:"required"`
}

type MessageResponse struct {
	ID         string    `json:"id"`
	SenderID   string    `json:"senderId"`
	SenderName string    `json:"senderName"`
	Content    string    `json:"content"`
	Room       string    `json:"room"`
	CreatedAt  time.Time `json:"createdAt"`
}

type MessagesQuery struct {
	Room   string `form:"room" validate:"required"`
	Limit  int    `form:"limit,default=50" validate:"min=1,max=100"`
	Before string `form:"before"`
}
