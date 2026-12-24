package auth

import (
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleStudent Role = "student"
	RoleMentor  Role = "mentor"
	RoleAdmin   Role = "admin"
)

type User struct {
	ID                    uuid.UUID  `db:"id" json:"id"`
	Email                 string     `db:"email" json:"email"`
	PasswordHash          string     `db:"password_hash" json:"-"`
	Role                  Role       `db:"role" json:"role"`
	IsBlocked             bool       `db:"is_blocked" json:"is_blocked"`
	FirstName             string     `db:"first_name" json:"first_name"`
	LastName              string     `db:"last_name" json:"last_name"`
	AvatarURL             string     `db:"avatar_url" json:"avatar_url"`
	IsVerified            bool       `db:"is_verified" json:"is_verified"`
	CreatedAt             time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt             time.Time  `db:"updated_at" json:"updated_at"`
	TelegramChatID        *int64     `db:"telegram_chat_id" json:"telegram_chat_id"`
	TelegramLinkCode      *string    `db:"telegram_link_code" json:"-"`
	TelegramLinkExpiresAt *time.Time `db:"telegram_link_expires_at" json:"-"`
}

type AdminUser struct {
	ID             uuid.UUID `db:"id" json:"id"`
	Email          string    `db:"email" json:"email"`
	Role           Role      `db:"role" json:"role"`
	IsBlocked      bool      `db:"is_blocked" json:"is_blocked"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
	TelegramLinked bool      `db:"telegram_linked" json:"telegram_linked"`
}

type AdminStats struct {
	UsersCount        int64 `db:"users_count" json:"users_count"`
	CoursesCount      int64 `db:"courses_count" json:"courses_count"`
	AssignmentsCount  int64 `db:"assignments_count" json:"assignments_count"`
	SubmissionsCount  int64 `db:"submissions_count" json:"submissions_count"`
	ChatMessagesCount int64 `db:"chat_messages_count" json:"chat_messages_count"`
}

type ProfileStats struct {
	EnrolledCoursesCount  int64 `db:"enrolled_courses_count" json:"enrolled_courses_count"`
	CompletedCoursesCount int64 `db:"completed_courses_count" json:"completed_courses_count"`
	MentorCoursesCount    int64 `db:"mentor_courses_count" json:"mentor_courses_count"`
}

type Notification struct {
	ID        uuid.UUID  `db:"id" json:"id"`
	Type      string     `db:"type" json:"type"`
	Title     string     `db:"title" json:"title"`
	Body      string     `db:"body" json:"body"`
	Link      string     `db:"link" json:"link"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
	ReadAt    *time.Time `db:"read_at" json:"read_at"`
}
