package notification

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

const deadlineReminderInterval = time.Hour

type deadlineReminder struct {
	AssignmentID   uuid.UUID     `db:"assignment_id"`
	StudentID      uuid.UUID     `db:"student_id"`
	CourseID       uuid.UUID     `db:"course_id"`
	AssignmentName string        `db:"assignment_title"`
	Deadline       time.Time     `db:"deadline"`
	ChatID         sql.NullInt64 `db:"telegram_chat_id"`
	NotifiedAt     sql.NullTime  `db:"notification_created_at"`
	TelegramSentAt sql.NullTime  `db:"telegram_sent_at"`
}

func RunDeadlineReminders(ctx context.Context, db *sqlx.DB, token string) error {
	if db == nil {
		return fmt.Errorf("deadline reminder database is nil")
	}
	client := &http.Client{Timeout: 10 * time.Second}
	if err := processDeadlineReminders(ctx, db, client, token); err != nil {
		log.Printf("process deadline reminders: %v", err)
	}

	ticker := time.NewTicker(deadlineReminderInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := processDeadlineReminders(ctx, db, client, token); err != nil {
				log.Printf("process deadline reminders: %v", err)
			}
		}
	}
}

func processDeadlineReminders(ctx context.Context, db *sqlx.DB, client *http.Client, token string) error {
	reminders := make([]deadlineReminder, 0)
	err := db.SelectContext(ctx, &reminders, `
		SELECT a.id AS assignment_id, e.student_id, a.course_id, a.title AS assignment_title,
			a.deadline, u.telegram_chat_id, dr.notification_created_at, dr.telegram_sent_at
		FROM assignments a
		JOIN enrollments e ON e.course_id = a.course_id
		JOIN users u ON u.id = e.student_id AND u.is_blocked = FALSE
		LEFT JOIN deadline_reminders dr
			ON dr.assignment_id = a.id AND dr.student_id = e.student_id
		WHERE a.deadline > NOW() AND a.deadline <= NOW() + INTERVAL '24 hours'
			AND NOT EXISTS (
				SELECT 1 FROM submissions s
				WHERE s.assignment_id = a.id AND s.student_id = e.student_id
			)
			AND (
				dr.assignment_id IS NULL
				OR dr.notification_created_at IS NULL
				OR (u.telegram_chat_id IS NOT NULL AND dr.telegram_sent_at IS NULL)
			)
	`)
	if err != nil {
		return fmt.Errorf("select upcoming assignment reminders: %w", err)
	}

	for _, reminder := range reminders {
		if err := processDeadlineReminder(ctx, db, client, token, reminder); err != nil {
			log.Printf("process reminder for assignment %s and student %s: %v", reminder.AssignmentID, reminder.StudentID, err)
		}
	}
	return nil
}

func processDeadlineReminder(ctx context.Context, db *sqlx.DB, client *http.Client, token string, reminder deadlineReminder) error {
	if _, err := db.ExecContext(ctx,
		`INSERT INTO deadline_reminders (assignment_id, student_id) VALUES ($1, $2)
		ON CONFLICT (assignment_id, student_id) DO NOTHING`,
		reminder.AssignmentID, reminder.StudentID,
	); err != nil {
		return fmt.Errorf("create reminder state: %w", err)
	}

	body := fmt.Sprintf("%q: срок сдачи истекает %s", reminder.AssignmentName, reminder.Deadline.Format("02.01.2006 15:04 MST"))
	if !reminder.NotifiedAt.Valid {
		if _, err := db.ExecContext(ctx,
			`INSERT INTO notifications (id, user_id, type, title, body, link, reference_id)
			VALUES ($1, $2, 'deadline_reminder', 'Скоро дедлайн', $3, $4, $5)
			ON CONFLICT (user_id, type, reference_id) WHERE reference_id IS NOT NULL DO NOTHING`,
			uuid.New(), reminder.StudentID, body, "/courses/"+reminder.CourseID.String(), reminder.AssignmentID,
		); err != nil {
			return fmt.Errorf("save in-app deadline notification: %w", err)
		}
		if _, err := db.ExecContext(ctx,
			`UPDATE deadline_reminders SET notification_created_at = COALESCE(notification_created_at, NOW())
			WHERE assignment_id = $1 AND student_id = $2`,
			reminder.AssignmentID, reminder.StudentID,
		); err != nil {
			return fmt.Errorf("mark in-app deadline notification created: %w", err)
		}
	}

	if reminder.ChatID.Valid && !reminder.TelegramSentAt.Valid && token != "" {
		if err := sendTelegramMessage(ctx, client, telegramAPIDefaultURL, token, reminder.ChatID.Int64, body); err != nil {
			return fmt.Errorf("send Telegram deadline reminder: %w", err)
		}
		if _, err := db.ExecContext(ctx,
			`UPDATE deadline_reminders SET telegram_sent_at = NOW()
			WHERE assignment_id = $1 AND student_id = $2`,
			reminder.AssignmentID, reminder.StudentID,
		); err != nil {
			return fmt.Errorf("mark Telegram deadline reminder sent: %w", err)
		}
	}
	return nil
}
