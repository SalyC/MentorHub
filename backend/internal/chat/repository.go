package chat

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

const (
	queryInsertMessage = `INSERT INTO chat_messages (id, course_id, sender_id, content, created_at) 
	VALUES (:id, :course_id, :sender_id, :content, :created_at)`

	querySelectMessagesByCourseID = `
    SELECT m.id, m.course_id, m.sender_id, u.email as sender_email, m.content, m.created_at 
    FROM chat_messages m
    JOIN users u ON m.sender_id = u.id
    WHERE m.course_id = $1 
    ORDER BY m.created_at ASC`
)

type ChatRepository struct {
	db *sqlx.DB
}

func NewChatRepository(db *sqlx.DB) *ChatRepository {
	return &ChatRepository{db: db}
}

func (r *ChatRepository) CreateMessage(ctx context.Context, msg *Message) error {
	_, err := r.db.NamedExecContext(ctx, queryInsertMessage, msg)
	if err != nil {
		return fmt.Errorf("create message: %w", err)
	}

	return nil
}

func (r *ChatRepository) GetMessagesByCourseID(ctx context.Context, courseID uuid.UUID) ([]Message, error) {
	lastMsgs := []Message{}
	if err := r.db.SelectContext(ctx, &lastMsgs, querySelectMessagesByCourseID, courseID); err != nil {
		return nil, fmt.Errorf("get messages: %w", err)
	}

	return lastMsgs, nil
}

func (r *ChatRepository) GetUserEmail(ctx context.Context, userID uuid.UUID) (string, error) {
	var email string
	err := r.db.GetContext(ctx, &email, "SELECT email FROM users WHERE id = $1", userID)
	if err != nil {
		return "", fmt.Errorf("get user email: %w", err)
	}

	return email, nil
}
