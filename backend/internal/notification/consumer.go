package notification

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/SalyC/mentorhub/backend/internal/config"
	"github.com/SalyC/mentorhub/backend/internal/kafkaclient"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/segmentio/kafka-go"
)

type SubmissionGradedEvent struct {
	SubmissionID string `json:"submission_id"`
	Score        int    `json:"score"`
	Feedback     string `json:"feedback"`
}

type Consumer struct {
	reader *kafka.Reader
	db     *sqlx.DB
	token  string
}

func NewConsumer(brokers []string, db *sqlx.DB, token string) *Consumer {
	reader := kafkaclient.NewConsumer(
		config.KafkaConfig{Brokers: brokers},
		"notification-service",
		"submission.graded",
	)
	return &Consumer{
		reader: reader,
		db:     db,
		token:  token,
	}
}

func (c *Consumer) Start(ctx context.Context) error {
	if c.reader == nil {
		return errors.New("Kafka reader is nil")
	}
	defer func() {
		if err := c.reader.Close(); err != nil {
			log.Printf("close notification Kafka reader: %v", err)
		}
	}()
	if c.db == nil {
		return errors.New("notification database is nil")
	}

	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			log.Printf("read submission.graded event: %v", err)
			if !waitForRetry(ctx) {
				return nil
			}
			continue
		}

		var event SubmissionGradedEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Printf("decode submission.graded event at offset %d: %v", msg.Offset, err)
			continue
		}

		if err := c.notifyStudent(ctx, event); err != nil {
			log.Printf("process submission.graded event at offset %d: %v", msg.Offset, err)
		}
	}
}

func (c *Consumer) notifyStudent(ctx context.Context, event SubmissionGradedEvent) error {
	submissionID, err := uuid.Parse(event.SubmissionID)
	if err != nil {
		return fmt.Errorf("parse submission ID %q: %w", event.SubmissionID, err)
	}

	var studentID uuid.UUID
	err = c.db.GetContext(ctx, &studentID,
		`SELECT student_id FROM submissions WHERE id = $1`,
		submissionID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		log.Printf("submission %s not found; skipping Telegram notification", event.SubmissionID)
		return nil
	}
	if err != nil {
		return fmt.Errorf("find student for submission %s: %w", event.SubmissionID, err)
	}

	var chatID int64
	err = c.db.GetContext(ctx, &chatID,
		`SELECT telegram_chat_id FROM users WHERE id = $1 AND telegram_chat_id IS NOT NULL`,
		studentID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		log.Printf("у студента для работы %s нет привязанного Telegram; уведомление пропущено", event.SubmissionID)
		return nil
	}
	if err != nil {
		return fmt.Errorf("find Telegram chat for student %s: %w", studentID, err)
	}

	if err := SendMessageContext(ctx, c.token, chatID, formatGradedNotification(event)); err != nil {
		return fmt.Errorf("send grade notification for submission %s: %w", event.SubmissionID, err)
	}
	return nil
}

func formatGradedNotification(event SubmissionGradedEvent) string {
	return fmt.Sprintf("Ваша работа оценена!\nБалл: %d\nКомментарий: %s", event.Score, event.Feedback)
}
