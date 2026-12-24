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
	queryCourseParticipant = `
		SELECT EXISTS (
			SELECT 1
			FROM users u
			WHERE u.id = $2
				AND u.is_blocked = FALSE
				AND (
					u.role = 'admin'
					OR EXISTS (
						SELECT 1 FROM courses c
						WHERE c.id = $1 AND c.mentor_id = u.id
					)
					OR EXISTS (
						SELECT 1 FROM enrollments e
						WHERE e.course_id = $1 AND e.student_id = u.id
					)
				)
		)`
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

func (r *ChatRepository) CanAccessCourse(ctx context.Context, courseID, userID uuid.UUID) (bool, error) {
	var allowed bool
	if err := r.db.GetContext(ctx, &allowed, queryCourseParticipant, courseID, userID); err != nil {
		return false, fmt.Errorf("check course chat participant: %w", err)
	}
	return allowed, nil
}
