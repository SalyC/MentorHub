package chat

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type Client struct {
	hub       *Hub
	conn      *websocket.Conn
	send      chan *Message
	courseID  uuid.UUID
	userID    uuid.UUID
	userEmail string
	repo      *ChatRepository
}

func (c *Client) ReadPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		var incomingMsg struct {
			Content string `json:"content"`
		}
		err := c.conn.ReadJSON(&incomingMsg)
		if err != nil {
			break
		}

		msg := &Message{
			ID:          uuid.New(),
			CourseID:    c.courseID,
			SenderID:    c.userID,
			SenderEmail: c.userEmail,
			Content:     incomingMsg.Content,
			CreatedAt:   time.Now(),
		}

		c.repo.CreateMessage(context.Background(), msg)

		c.hub.broadcast <- msg
	}
}

func (c *Client) WritePump() {
	defer c.conn.Close()

	for msg := range c.send {
		err := c.conn.WriteJSON(msg)
		if err != nil {
			break
		}
	}
}
