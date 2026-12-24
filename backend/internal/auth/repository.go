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
