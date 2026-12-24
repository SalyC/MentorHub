package chat

import (
	"time"

	"github.com/google/uuid"
)

type Message struct {
	ID          uuid.UUID `db:"id" json:"id"`
	CourseID    uuid.UUID `db:"course_id" json:"course_id"`
	SenderID    uuid.UUID `db:"sender_id" json:"sender_id"`
	SenderEmail string    `db:"sender_email" json:"sender_email"`
	Content     string    `db:"content" json:"content"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

type SocketEvent struct {
	Type     string    `json:"type"`
	Message  *Message  `json:"message,omitempty"`
	Error    string    `json:"error,omitempty"`
	CourseID uuid.UUID `json:"-"`
	Target   *Client   `json:"-"`
}
