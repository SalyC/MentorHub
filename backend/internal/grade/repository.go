package grade

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type GradeRepository struct {
	db *sqlx.DB
}

func NewGradeRepository(db *sqlx.DB) *GradeRepository {
	return &GradeRepository{db: db}
}

const (
	queryInsertAssignment            = `INSERT INTO assignments (id, course_id, title, description, max_score, deadline, created_at, updated_at) VALUES (:id, :course_id, :title, :description, :max_score, :deadline, :created_at, :updated_at)`
	querySelectAssignmentsByCourseID = `SELECT * FROM assignments WHERE course_id = $1 ORDER BY created_at DESC`

	queryInsertSubmission = `INSERT INTO submissions (id, assignment_id, student_id, content, submitted_at) VALUES (:id, :assignment_id, :student_id, :content, :submitted_at)`

	querySelectSubmissionsByAssignmentID    = `SELECT * FROM submissions WHERE assignment_id = $1 ORDER BY submitted_at ASC`
	querySelectPendingSubmissionsByMentorID = `SELECT s.*, a.title AS assignment_title, a.max_score, a.deadline,
		c.id AS course_id, c.title AS course_title
		FROM submissions s
		JOIN assignments a ON a.id = s.assignment_id
		JOIN courses c ON c.id = a.course_id
		WHERE c.mentor_id = $1 AND s.score IS NULL
		ORDER BY s.submitted_at ASC`
	querySelectStudentSubmissions = `SELECT s.*, a.title AS assignment_title, a.max_score, a.deadline, c.title AS course_title
		FROM submissions s
		JOIN assignments a ON a.id = s.assignment_id
		JOIN courses c ON c.id = a.course_id
		WHERE s.student_id = $1
		ORDER BY s.submitted_at DESC`
	querySelectAssignmentByID = `SELECT * FROM assignments WHERE id = $1`
	queryAssignmentCourseID   = `SELECT course_id FROM assignments WHERE id = $1`
	queryStudentEnrolled      = `SELECT EXISTS (SELECT 1 FROM enrollments WHERE course_id = $1 AND student_id = $2)`
	querySubmissionGradeInfo  = `SELECT a.max_score, c.mentor_id FROM submissions s JOIN assignments a ON a.id = s.assignment_id JOIN courses c ON c.id = a.course_id WHERE s.id = $1`
	queryAssignmentMentorID   = `SELECT c.mentor_id FROM assignments a JOIN courses c ON c.id = a.course_id WHERE a.id = $1`
	queryCourseMentorID       = `SELECT mentor_id FROM courses WHERE id = $1`
	queryGradeSubmission      = `UPDATE submissions s SET score = $1, feedback = $2, graded_at = NOW() FROM assignments a WHERE s.id = $3 AND a.id = s.assignment_id AND $1 BETWEEN 0 AND a.max_score`
)

type SubmissionGradeInfo struct {
	MaxScore int       `db:"max_score"`
	MentorID uuid.UUID `db:"mentor_id"`
}

func (r *GradeRepository) CreateAssignment(ctx context.Context, assignment *Assignment) error {
	_, err := r.db.NamedExecContext(ctx, queryInsertAssignment, assignment)
	if err != nil {
		return fmt.Errorf("insert assignment: %w", err)
	}
	return nil
}

func (r *GradeRepository) GetAssignmentsByCourseID(ctx context.Context, courseID uuid.UUID) ([]Assignment, error) {
	assignments := []Assignment{}
	if err := r.db.SelectContext(ctx, &assignments, querySelectAssignmentsByCourseID, courseID); err != nil {
		return nil, fmt.Errorf("select assignment: %w", err)
	}
	return assignments, nil
}

func (r *GradeRepository) GetAssignmentByID(ctx context.Context, assignmentID uuid.UUID) (*Assignment, error) {
	var assignment Assignment
	if err := r.db.GetContext(ctx, &assignment, querySelectAssignmentByID, assignmentID); err != nil {
		return nil, fmt.Errorf("select assignment by ID: %w", err)
	}
	return &assignment, nil
}

func (r *GradeRepository) GetAssignmentCourseID(ctx context.Context, assignmentID uuid.UUID) (uuid.UUID, error) {
	var courseID uuid.UUID
	if err := r.db.GetContext(ctx, &courseID, queryAssignmentCourseID, assignmentID); err != nil {
		return uuid.Nil, fmt.Errorf("get assignment course ID: %w", err)
	}
	return courseID, nil
}

func (r *GradeRepository) IsStudentEnrolled(ctx context.Context, courseID, studentID uuid.UUID) (bool, error) {
	var enrolled bool
	if err := r.db.GetContext(ctx, &enrolled, queryStudentEnrolled, courseID, studentID); err != nil {
		return false, fmt.Errorf("check student enrollment: %w", err)
	}
	return enrolled, nil
}

func (r *GradeRepository) CreateSubmission(ctx context.Context, submission *Submission) error {
	_, err := r.db.NamedExecContext(ctx, queryInsertSubmission, submission)
	if err != nil {
		return fmt.Errorf("insert submission: %w", err)
	}
	return nil
}

func (r *GradeRepository) GetSubmissionsByAssignmentID(ctx context.Context, assignmentID uuid.UUID) ([]Submission, error) {
	submission := []Submission{}
	if err := r.db.SelectContext(ctx, &submission, querySelectSubmissionsByAssignmentID, assignmentID); err != nil {
		return nil, fmt.Errorf("select submissions: %w", err)
	}
	return submission, nil
}

func (r *GradeRepository) GetPendingSubmissionsByMentorID(ctx context.Context, mentorID uuid.UUID) ([]Submission, error) {
	submissions := make([]Submission, 0)
	if err := r.db.SelectContext(ctx, &submissions, querySelectPendingSubmissionsByMentorID, mentorID); err != nil {
		return nil, fmt.Errorf("select pending submissions: %w", err)
	}
	return submissions, nil
}

func (r *GradeRepository) GetSubmissionsByStudentID(ctx context.Context, studentID uuid.UUID) ([]Submission, error) {
	submissions := make([]Submission, 0)
	if err := r.db.SelectContext(ctx, &submissions, querySelectStudentSubmissions, studentID); err != nil {
		return nil, fmt.Errorf("select student submissions: %w", err)
	}
	return submissions, nil
}

func (r *GradeRepository) GetSubmissionGradeInfo(ctx context.Context, submissionID uuid.UUID) (SubmissionGradeInfo, error) {
	var info SubmissionGradeInfo
	if err := r.db.GetContext(ctx, &info, querySubmissionGradeInfo, submissionID); err != nil {
		return SubmissionGradeInfo{}, fmt.Errorf("get submission grade info: %w", err)
	}
	return info, nil
}

func (r *GradeRepository) GetAssignmentMentorID(ctx context.Context, assignmentID uuid.UUID) (uuid.UUID, error) {
	var mentorID uuid.UUID
	if err := r.db.GetContext(ctx, &mentorID, queryAssignmentMentorID, assignmentID); err != nil {
		return uuid.Nil, fmt.Errorf("get assignment mentor: %w", err)
	}
	return mentorID, nil
}

func (r *GradeRepository) GetCourseMentorID(ctx context.Context, courseID uuid.UUID) (uuid.UUID, error) {
	var mentorID uuid.UUID
	if err := r.db.GetContext(ctx, &mentorID, queryCourseMentorID, courseID); err != nil {
		return uuid.Nil, fmt.Errorf("get course mentor: %w", err)
	}
	return mentorID, nil
}

func (r *GradeRepository) GradeSubmission(ctx context.Context, submissionID uuid.UUID, score int, feedback string) error {
	result, err := r.db.ExecContext(ctx, queryGradeSubmission, score, feedback, submissionID)
	if err != nil {
		return fmt.Errorf("grade submission: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get graded row count: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
