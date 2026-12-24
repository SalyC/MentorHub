package chat

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	maxMessageBytes = 4096
	pongWait        = 60 * time.Second
	pingPeriod      = 54 * time.Second
	writeWait       = 10 * time.Second
)

type Client struct {
	hub       *Hub
	conn      *websocket.Conn
	send      chan *SocketEvent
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

	c.conn.SetReadLimit(maxMessageBytes)
	if err := c.conn.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
		log.Printf("set chat read deadline: %v", err)
		return
	}
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		var incomingMsg struct {
			Content string `json:"content"`
		}
		err := c.conn.ReadJSON(&incomingMsg)
		if err != nil {
			break
		}
		content := strings.TrimSpace(incomingMsg.Content)
		if content == "" {
			continue
		}
		if len(content) > maxMessageBytes {
			c.sendError("Сообщение слишком длинное.")
			continue
		}

		msg := &Message{
			ID:          uuid.New(),
			CourseID:    c.courseID,
			SenderID:    c.userID,
			SenderEmail: c.userEmail,
			Content:     content,
			CreatedAt:   time.Now(),
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = c.repo.CreateMessage(ctx, msg)
		cancel()
		if err != nil {
			log.Printf("persist chat message %s: %v", msg.ID, err)
			c.sendError("Не удалось сохранить сообщение. Попробуйте ещё раз.")
			continue
		}

		c.hub.broadcast <- &SocketEvent{
			Type:     "message",
			Message:  msg,
			CourseID: msg.CourseID,
		}
	}
}

func (c *Client) sendError(message string) {
	c.hub.broadcast <- &SocketEvent{
		Type:   "error",
		Error:  message,
		Target: c,
	}
}

func (c *Client) WritePump() {
	defer c.conn.Close()

	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()

	for {
		select {
		case msg, ok := <-c.send:
			if err := c.conn.SetWriteDeadline(time.Now().Add(writeWait)); err != nil {
				return
			}
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteJSON(msg); err != nil {
				return
			}
		case <-ticker.C:
			if err := c.conn.WriteControl(
				websocket.PingMessage,
				nil,
				time.Now().Add(writeWait),
			); err != nil {
				return
			}
		}
	}
}
