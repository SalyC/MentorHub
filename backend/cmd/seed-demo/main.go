package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/SalyC/mentorhub/backend/internal/auth"
	"github.com/SalyC/mentorhub/backend/internal/config"
	"github.com/SalyC/mentorhub/backend/internal/db"
	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	demoAdminID      = "11111111-1111-4111-8111-111111111111"
	demoMentorID     = "22222222-2222-4222-8222-222222222222"
	demoStudentID    = "33333333-3333-4333-8333-333333333333"
	demoCourseID     = "44444444-4444-4444-8444-444444444444"
	demoModuleID     = "55555555-5555-4555-8555-555555555555"
	demoAssignmentID = "66666666-6666-4666-8666-666666666666"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	adminPassword, err := requiredDemoPassword("DEMO_ADMIN_PASSWORD")
	if err != nil {
		return err
	}
	mentorPassword, err := requiredDemoPassword("DEMO_MENTOR_PASSWORD")
	if err != nil {
		return err
	}
	studentPassword, err := requiredDemoPassword("DEMO_STUDENT_PASSWORD")
	if err != nil {
		return err
	}

	var telegramChatID sql.NullInt64
	if rawChatID := os.Getenv("DEMO_TELEGRAM_CHAT_ID"); rawChatID != "" {
		chatID, err := strconv.ParseInt(rawChatID, 10, 64)
		if err != nil || chatID <= 0 {
			return errors.New("DEMO_TELEGRAM_CHAT_ID must be a positive personal Telegram chat ID")
		}
		if cfg.Telegram.BotToken == "" {
			return errors.New("configure TELEGRAM_BOT_TOKEN before seeding a Telegram-linked student")
		}
		telegramChatID = sql.NullInt64{Int64: chatID, Valid: true}
	}

	passwords := []struct {
		name     string
		password string
	}{
		{name: "admin", password: adminPassword},
		{name: "mentor", password: mentorPassword},
		{name: "student", password: studentPassword},
	}
	hashes := make([]string, len(passwords))
	for i, entry := range passwords {
		hashes[i], err = auth.HashPassword(entry.password)
		if err != nil {
			return fmt.Errorf("hash %s demo password: %w", entry.name, err)
		}
	}

	dbConn, err := db.New(ctx, cfg.DB)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer dbConn.Close()

	tx, err := dbConn.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin demo seed transaction: %w", err)
	}
	defer tx.Rollback()

	var hasUsers bool
	if err := tx.GetContext(ctx, &hasUsers, `SELECT EXISTS (SELECT 1 FROM users)`); err != nil {
		return fmt.Errorf("check whether database is empty: %w", err)
	}
	if hasUsers {
		return errors.New("refusing to seed: users already exist; use a fresh local database (docker compose down -v deletes all project volumes)")
	}

	users := []struct {
		id        string
		email     string
		password  string
		role      string
		firstName string
		lastName  string
		verified  bool
		chatID    sql.NullInt64
	}{
		{demoAdminID, "admin@gmail.com", hashes[0], "admin", "Алексей", "Администратор", false, sql.NullInt64{}},
		{demoMentorID, "mentor@example.com", hashes[1], "mentor", "Мария", "Ментор", false, sql.NullInt64{}},
		{demoStudentID, "student@example.com", hashes[2], "student", "Иван", "Студент", telegramChatID.Valid, telegramChatID},
	}
	for _, user := range users {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO users (
				id, email, password_hash, role, is_blocked, first_name, last_name,
				avatar_url, is_verified, telegram_chat_id, created_at, updated_at
			) VALUES ($1, $2, $3, $4, FALSE, $5, $6, '', $7, $8, NOW(), NOW())`,
			mustUUID(user.id), user.email, user.password, user.role, user.firstName,
			user.lastName, user.verified, nullableChatID(user.chatID),
		); err != nil {
			return fmt.Errorf("insert demo %s account: %w", user.role, err)
		}
	}

	courseID := mustUUID(demoCourseID)
	moduleID := mustUUID(demoModuleID)
	assignmentID := mustUUID(demoAssignmentID)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO courses (id, mentor_id, title, description, cover_url, created_at, updated_at)
		VALUES ($1, $2, 'Основы Go', 'Демонстрационный курс MentorHub', '', NOW(), NOW())`,
		courseID, mustUUID(demoMentorID),
	); err != nil {
		return fmt.Errorf("insert demo course: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO modules (id, course_id, title, content, order_index, created_at, updated_at)
		VALUES ($1, $2, 'Первый модуль', 'Изучите основы Go и подготовьте решение задания.', 0, NOW(), NOW())`,
		moduleID, courseID,
	); err != nil {
		return fmt.Errorf("insert demo module: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO assignments (id, course_id, title, description, max_score, deadline, created_at, updated_at)
		VALUES ($1, $2, 'Демонстрационное задание', 'Напишите небольшую программу на Go и отправьте решение.', 100, $3, NOW(), NOW())`,
		assignmentID, courseID, time.Now().Add(6*time.Hour),
	); err != nil {
		return fmt.Errorf("insert demo assignment: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit demo seed: %w", err)
	}

	log.Println("Demo data created: admin@gmail.com, mentor@example.com, student@example.com; course, module, and assignment are ready.")
	if !telegramChatID.Valid {
		log.Println("The demo student is intentionally unverified. Link Telegram through the profile before enrolling.")
	} else {
		log.Println("The demo student was marked verified using the explicitly supplied local DEMO_TELEGRAM_CHAT_ID.")
	}
	return nil
}

func requiredDemoPassword(name string) (string, error) {
	password, exists := os.LookupEnv(name)
	if !exists || len([]byte(password)) < 12 || len([]byte(password)) > 72 {
		return "", fmt.Errorf("%s must be set to a password between 12 and 72 bytes", name)
	}
	return password, nil
}

func nullableChatID(chatID sql.NullInt64) any {
	if !chatID.Valid {
		return nil
	}
	return chatID.Int64
}

func mustUUID(value string) uuid.UUID {
	return uuid.MustParse(value)
}
