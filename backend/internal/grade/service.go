package grade

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/SalyC/mentorhub/backend/internal/auth"
	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

var (
	ErrInvalidScore       = errors.New("score must be between zero and the assignment maximum")
	ErrSubmissionNotFound = errors.New("submission not found")
	ErrAssignmentNotFound = errors.New("assignment not found")
	ErrCourseNotFound     = errors.New("course not found")
	ErrInvalidMaxScore    = errors.New("assignment maximum score must be greater than zero")
	ErrForbidden          = errors.New("user cannot manage this course")
	ErrNotEnrolled        = errors.New("student is not enrolled in this course")
	ErrDeadlinePassed     = errors.New("assignment deadline has passed")
)

type SubmissionGradedEvent struct {
	SubmissionID uuid.UUID `json:"submission_id"`
	Score        int       `json:"score"`
	Feedback     string    `json:"feedback"`
}
type Service struct {
	repo     gradeRepository
	producer EventProducer
}

type gradeRepository interface {
	CreateAssignment(context.Context, *Assignment) error
	GetAssignmentsByCourseID(context.Context, uuid.UUID) ([]Assignment, error)
	GetAssignmentByID(context.Context, uuid.UUID) (*Assignment, error)
	GetAssignmentCourseID(context.Context, uuid.UUID) (uuid.UUID, error)
	IsStudentEnrolled(context.Context, uuid.UUID, uuid.UUID) (bool, error)
	CreateSubmission(context.Context, *Submission) error
	GetSubmissionsByAssignmentID(context.Context, uuid.UUID) ([]Submission, error)
	GetPendingSubmissionsByMentorID(context.Context, uuid.UUID) ([]Submission, error)
	GetSubmissionsByStudentID(context.Context, uuid.UUID) ([]Submission, error)
	GetSubmissionGradeInfo(context.Context, uuid.UUID) (SubmissionGradeInfo, error)
	GetAssignmentMentorID(context.Context, uuid.UUID) (uuid.UUID, error)
	GetCourseMentorID(context.Context, uuid.UUID) (uuid.UUID, error)
	GradeSubmission(context.Context, uuid.UUID, int, string) error
}

func NewService(repo gradeRepository, producer EventProducer) *Service {
	return &Service{repo: repo, producer: producer}
}

type EventProducer interface {
	WriteMessages(ctx context.Context, msgs ...kafka.Message) error
}

func (s *Service) CreateAssignment(ctx context.Context, courseID, userID uuid.UUID, role auth.Role, title, description string, maxScore int, deadline time.Time) (*Assignment, error) {
	if err := s.ensureCourseManager(ctx, courseID, userID, role); err != nil {
		return nil, err
	}
	if maxScore <= 0 {
		return nil, ErrInvalidMaxScore
	}

	assignment := Assignment{
		ID:          uuid.New(),
		CourseID:    courseID,
		Title:       title,
		Description: description,
		MaxScore:    maxScore,
		Deadline:    deadline,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.CreateAssignment(ctx, &assignment); err != nil {
		return nil, fmt.Errorf("create assignment: %w", err)
	}

	return &assignment, nil
}

func (s *Service) GetAssignments(ctx context.Context, courseID uuid.UUID) ([]Assignment, error) {
	assig, err := s.repo.GetAssignmentsByCourseID(ctx, courseID)
	if err != nil {
		return nil, fmt.Errorf("get assignments: %w", err)
	}

	return assig, nil
}

func (s *Service) SubmitAssignment(ctx context.Context, assignmentID, studentID uuid.UUID, content string) (*Submission, error) {
	assignment, err := s.repo.GetAssignmentByID(ctx, assignmentID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrAssignmentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get assignment for submission: %w", err)
	}
	if time.Now().After(assignment.Deadline) {
		return nil, ErrDeadlinePassed
	}
	enrolled, err := s.repo.IsStudentEnrolled(ctx, assignment.CourseID, studentID)
	if err != nil {
		return nil, fmt.Errorf("check enrollment for submission: %w", err)
	}
	if !enrolled {
		return nil, ErrNotEnrolled
	}

	subm := Submission{
		ID:           uuid.New(),
		AssignmentID: assignmentID,
		StudentID:    studentID,
		Content:      content,
		SubmittedAt:  time.Now(),
	}

	if err := s.repo.CreateSubmission(ctx, &subm); err != nil {
		return nil, fmt.Errorf("create submissions: %w", err)
	}
	return &subm, nil
}

func (s *Service) GetStudentSubmissions(ctx context.Context, studentID uuid.UUID) ([]Submission, error) {
	submissions, err := s.repo.GetSubmissionsByStudentID(ctx, studentID)
	if err != nil {
		return nil, fmt.Errorf("get student submissions: %w", err)
	}
	return submissions, nil
}

func (s *Service) GetPendingSubmissions(ctx context.Context, mentorID uuid.UUID) ([]Submission, error) {
	submissions, err := s.repo.GetPendingSubmissionsByMentorID(ctx, mentorID)
	if err != nil {
		return nil, fmt.Errorf("get pending submissions: %w", err)
	}
	return submissions, nil
}

func (s *Service) GetSubmissions(ctx context.Context, assignmentID, userID uuid.UUID, role auth.Role) ([]Submission, error) {
	if err := s.ensureAssignmentManager(ctx, assignmentID, userID, role); err != nil {
		return nil, err
	}
	subm, err := s.repo.GetSubmissionsByAssignmentID(ctx, assignmentID)
	if err != nil {
		return nil, fmt.Errorf("get submissions: %w", err)
	}
	return subm, nil
}

func (s *Service) GradeSubmission(ctx context.Context, submissionID, userID uuid.UUID, role auth.Role, score int, feedback string) error {
	info, err := s.repo.GetSubmissionGradeInfo(ctx, submissionID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrSubmissionNotFound
	}
	if err != nil {
		return fmt.Errorf("get submission grade info: %w", err)
	}
	if role != auth.RoleAdmin && (role != auth.RoleMentor || info.MentorID != userID) {
		return ErrForbidden
	}
	if err := ValidateScore(score, info.MaxScore); err != nil {
		return err
	}

	if err := s.repo.GradeSubmission(ctx, submissionID, score, feedback); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrSubmissionNotFound
		}
		return fmt.Errorf("grade submissions: %w", err)
	}

	submGradeEvent := SubmissionGradedEvent{
		SubmissionID: submissionID,
		Score:        score,
		Feedback:     feedback,
	}

	payload, err := json.Marshal(submGradeEvent)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	if err := s.producer.WriteMessages(ctx, kafka.Message{
		Topic: "submission.graded",
		Value: payload,
	}); err != nil {
		return fmt.Errorf("publish submission.graded: %w", err)
	}

	return nil
}

func (s *Service) ensureCourseManager(ctx context.Context, courseID, userID uuid.UUID, role auth.Role) error {
	mentorID, err := s.repo.GetCourseMentorID(ctx, courseID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrCourseNotFound
	}
	if err != nil {
		return fmt.Errorf("get course mentor: %w", err)
	}
	if role != auth.RoleAdmin && (role != auth.RoleMentor || mentorID != userID) {
		return ErrForbidden
	}
	return nil
}

func (s *Service) ensureAssignmentManager(ctx context.Context, assignmentID, userID uuid.UUID, role auth.Role) error {
	mentorID, err := s.repo.GetAssignmentMentorID(ctx, assignmentID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrAssignmentNotFound
	}
	if err != nil {
		return fmt.Errorf("get assignment mentor: %w", err)
	}
	if role != auth.RoleAdmin && (role != auth.RoleMentor || mentorID != userID) {
		return ErrForbidden
	}
	return nil
}

func ValidateScore(score, maxScore int) error {
	if maxScore <= 0 || score < 0 || score > maxScore {
		return fmt.Errorf("%w: allowed range is 0..%d", ErrInvalidScore, maxScore)
	}
	return nil
}
