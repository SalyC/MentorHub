package course

import (
	"time"

	"github.com/google/uuid"
)

type Course struct {
	ID          uuid.UUID `db:"id" json:"id"`
	MentorID    uuid.UUID `db:"mentor_id" json:"mentor_id"`
	Title       string    `db:"title" json:"title"`
	Description string    `db:"description" json:"description"`
	CoverURL    string    `db:"cover_url" json:"cover_url"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}
type Module struct {
	ID         uuid.UUID `db:"id" json:"id"`
	CourseID   uuid.UUID `db:"course_id" json:"course_id"`
	Title      string    `db:"title" json:"title"`
	Content    string    `db:"content" json:"content"`
	OrderIndex int       `db:"order_index" json:"order_index"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time `db:"updated_at" json:"updated_at"`
}

type Enrollment struct {
	CourseID   uuid.UUID `db:"course_id" json:"course_id"`
	StudentID  uuid.UUID `db:"student_id" json:"student_id"`
	EnrolledAt time.Time `db:"enrolled_at" json:"enrolled_at"`
}

type Announcement struct {
	ID        uuid.UUID `db:"id" json:"id"`
	CourseID  uuid.UUID `db:"course_id" json:"course_id"`
	AuthorID  uuid.UUID `db:"author_id" json:"author_id"`
	Body      string    `db:"body" json:"body"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type MaterialFile struct {
	ID        uuid.UUID `db:"id" json:"id"`
	ModuleID  uuid.UUID `db:"module_id" json:"module_id"`
	FileName  string    `db:"file_name" json:"file_name"`
	MimeType  string    `db:"mime_type" json:"mime_type"`
	FileSize  int64     `db:"file_size" json:"file_size"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}
