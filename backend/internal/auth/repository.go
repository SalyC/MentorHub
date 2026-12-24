package auth

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

const (
	queryInsertUser        = `INSERT INTO users (id, email, password_hash, role, is_blocked, created_at, updated_at) VALUES (:id, :email, :password_hash, :role, :is_blocked, :created_at, :updated_at)`
	querySelectUserByEmail = `SELECT * FROM users WHERE email = $1`
	querySelectUserByID    = `SELECT * FROM users WHERE id = $1`
	queryUpdateUserRole    = `UPDATE users SET role = $1, updated_at = NOW() WHERE id = $2`
	queryUpdateUserBlocked = `UPDATE users SET is_blocked = $1, updated_at = NOW() WHERE id = $2`
	queryAdminUsers        = `SELECT id, email, role, is_blocked, created_at, telegram_chat_id IS NOT NULL AS telegram_linked FROM users ORDER BY created_at DESC`
	queryAdminStats        = `SELECT
		(SELECT COUNT(*) FROM users) AS users_count,
		(SELECT COUNT(*) FROM courses) AS courses_count,
		(SELECT COUNT(*) FROM assignments) AS assignments_count,
		(SELECT COUNT(*) FROM submissions) AS submissions_count,
		(SELECT COUNT(*) FROM chat_messages) AS chat_messages_count`
	queryUpdateProfile = `UPDATE users SET first_name = $1, last_name = $2, avatar_url = $3, updated_at = NOW() WHERE id = $4`
	queryProfileStats  = `SELECT
		(SELECT COUNT(*) FROM enrollments WHERE student_id = $1) AS enrolled_courses_count,
		(SELECT COUNT(*)
			FROM enrollments e
			WHERE e.student_id = $1
				AND EXISTS (SELECT 1 FROM assignments a WHERE a.course_id = e.course_id)
				AND NOT EXISTS (
					SELECT 1
					FROM assignments a
					WHERE a.course_id = e.course_id
						AND NOT EXISTS (
							SELECT 1 FROM submissions s
							WHERE s.assignment_id = a.id
								AND s.student_id = e.student_id
								AND s.graded_at IS NOT NULL
						)
				)) AS completed_courses_count,
		(SELECT COUNT(*) FROM courses WHERE mentor_id = $1) AS mentor_courses_count`
	queryUserNotifications = `SELECT id, type, title, body, link, created_at, read_at
		FROM notifications WHERE user_id = $1 ORDER BY created_at DESC LIMIT 100`
	queryMarkNotificationRead = `UPDATE notifications SET read_at = COALESCE(read_at, NOW())
		WHERE id = $1 AND user_id = $2`
)

type PostgresUserRepository struct {
	db *sqlx.DB
}

func NewPostgresUserRepository(db *sqlx.DB) *PostgresUserRepository {
	return &PostgresUserRepository{
		db: db,
	}
}

func (r *PostgresUserRepository) Create(ctx context.Context, user *User) error {
	_, err := r.db.NamedExecContext(ctx, queryInsertUser, user)
	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func (r *PostgresUserRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	err := r.db.GetContext(ctx, &user, querySelectUserByEmail, email)
	if err != nil {
		return nil, fmt.Errorf("select user by email: %w", err)
	}
	return &user, nil
}

func (r *PostgresUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	var user User
	err := r.db.GetContext(ctx, &user, querySelectUserByID, id)
	if err != nil {
		return nil, fmt.Errorf("select user by id: %w", err)
	}
	return &user, nil
}

func (r *PostgresUserRepository) UpdateRole(ctx context.Context, id uuid.UUID, role Role) error {
	result, err := r.db.ExecContext(ctx, queryUpdateUserRole, role, id)
	if err != nil {
		return fmt.Errorf("update user role: %w", err)
	}
	if err := requireUpdatedUser(result); err != nil {
		return fmt.Errorf("update user role: %w", err)
	}
	return nil
}

func (r *PostgresUserRepository) SetBlocked(ctx context.Context, id uuid.UUID, blocked bool) error {
	result, err := r.db.ExecContext(ctx, queryUpdateUserBlocked, blocked, id)
	if err != nil {
		return fmt.Errorf("update user blocked: %w", err)
	}
	if err := requireUpdatedUser(result); err != nil {
		return fmt.Errorf("update user blocked: %w", err)
	}
	return nil
}

func (r *PostgresUserRepository) ListUsers(ctx context.Context) ([]AdminUser, error) {
	users := make([]AdminUser, 0)
	if err := r.db.SelectContext(ctx, &users, queryAdminUsers); err != nil {
		return nil, fmt.Errorf("select admin users: %w", err)
	}
	return users, nil
}

func (r *PostgresUserRepository) GetAdminStats(ctx context.Context) (AdminStats, error) {
	var stats AdminStats
	if err := r.db.GetContext(ctx, &stats, queryAdminStats); err != nil {
		return AdminStats{}, fmt.Errorf("select admin stats: %w", err)
	}
	return stats, nil
}

func (r *PostgresUserRepository) UpdateProfile(ctx context.Context, id uuid.UUID, firstName, lastName, avatarURL string) error {
	result, err := r.db.ExecContext(ctx, queryUpdateProfile, firstName, lastName, avatarURL, id)
	if err != nil {
		return fmt.Errorf("update profile: %w", err)
	}
	if err := requireUpdatedUser(result); err != nil {
		return fmt.Errorf("update profile: %w", err)
	}
	return nil
}

func (r *PostgresUserRepository) GetProfileStats(ctx context.Context, id uuid.UUID) (ProfileStats, error) {
	var stats ProfileStats
	if err := r.db.GetContext(ctx, &stats, queryProfileStats, id); err != nil {
		return ProfileStats{}, fmt.Errorf("select profile stats: %w", err)
	}
	return stats, nil
}

func (r *PostgresUserRepository) GetNotifications(ctx context.Context, userID uuid.UUID) ([]Notification, error) {
	notifications := make([]Notification, 0)
	if err := r.db.SelectContext(ctx, &notifications, queryUserNotifications, userID); err != nil {
		return nil, fmt.Errorf("select user notifications: %w", err)
	}
	return notifications, nil
}

func (r *PostgresUserRepository) MarkNotificationRead(ctx context.Context, userID, notificationID uuid.UUID) error {
	result, err := r.db.ExecContext(ctx, queryMarkNotificationRead, notificationID, userID)
	if err != nil {
		return fmt.Errorf("mark notification read: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get notification update row count: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *PostgresUserRepository) SetTelegramLinkCode(ctx context.Context, userID uuid.UUID, code string) error {
	result, err := r.db.ExecContext(
		ctx,
		`UPDATE users SET telegram_link_code = $1, telegram_link_expires_at = NOW() + INTERVAL '15 minutes' WHERE id = $2 AND telegram_chat_id IS NULL`,
		code,
		userID,
	)
	if err != nil {
		return fmt.Errorf("set telegram link code: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get telegram link update count: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func requireUpdatedUser(result sql.Result) error {
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get updated user row count: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
