package grade

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

type submissionTestRepository struct {
	courseID   uuid.UUID
	err        error
	enrolled   bool
	created    bool
	deadline   time.Time
	pending    []Submission
	pendingErr error
}

func (r *submissionTestRepository) CreateAssignment(context.Context, *Assignment) error { return nil }
func (r *submissionTestRepository) GetAssignmentsByCourseID(context.Context, uuid.UUID) ([]Assignment, error) {
	return nil, nil
}
func (r *submissionTestRepository) GetAssignmentByID(context.Context, uuid.UUID) (*Assignment, error) {
	if r.err != nil {
		return nil, r.err
	}
	deadline := r.deadline
	if deadline.IsZero() {
		deadline = time.Now().Add(time.Hour)
	}
	return &Assignment{ID: uuid.New(), CourseID: r.courseID, Deadline: deadline}, nil
}
func (r *submissionTestRepository) GetAssignmentCourseID(context.Context, uuid.UUID) (uuid.UUID, error) {
	return r.courseID, r.err
}
func (r *submissionTestRepository) IsStudentEnrolled(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return r.enrolled, nil
}
func (r *submissionTestRepository) CreateSubmission(context.Context, *Submission) error {
	r.created = true
	return nil
}
func (r *submissionTestRepository) GetSubmissionsByAssignmentID(context.Context, uuid.UUID) ([]Submission, error) {
	return nil, nil
}
func (r *submissionTestRepository) GetPendingSubmissionsByMentorID(context.Context, uuid.UUID) ([]Submission, error) {
	return r.pending, r.pendingErr
}
func (r *submissionTestRepository) GetSubmissionsByStudentID(context.Context, uuid.UUID) ([]Submission, error) {
	return nil, nil
}
func (r *submissionTestRepository) GetSubmissionGradeInfo(context.Context, uuid.UUID) (SubmissionGradeInfo, error) {
	return SubmissionGradeInfo{}, nil
}
func (r *submissionTestRepository) GetAssignmentMentorID(context.Context, uuid.UUID) (uuid.UUID, error) {
	return uuid.Nil, nil
}
func (r *submissionTestRepository) GetCourseMentorID(context.Context, uuid.UUID) (uuid.UUID, error) {
	return uuid.Nil, nil
}
func (r *submissionTestRepository) GradeSubmission(context.Context, uuid.UUID, int, string) error {
	return nil
}

func TestSubmitAssignmentRequiresEnrollment(t *testing.T) {
	repo := &submissionTestRepository{courseID: uuid.New()}
	service := NewService(repo, nil)

	_, err := service.SubmitAssignment(context.Background(), uuid.New(), uuid.New(), "solution")
	if !errors.Is(err, ErrNotEnrolled) {
		t.Fatalf("SubmitAssignment() error = %v, want %v", err, ErrNotEnrolled)
	}
	if repo.created {
		t.Fatal("submission was persisted for a student who is not enrolled")
	}
}

func TestSubmitAssignmentReturnsNotFoundForMissingAssignment(t *testing.T) {
	repo := &submissionTestRepository{err: sql.ErrNoRows}
	service := NewService(repo, nil)

	_, err := service.SubmitAssignment(context.Background(), uuid.New(), uuid.New(), "solution")
	if !errors.Is(err, ErrAssignmentNotFound) {
		t.Fatalf("SubmitAssignment() error = %v, want %v", err, ErrAssignmentNotFound)
	}
}

func TestSubmitAssignmentRejectsAfterDeadline(t *testing.T) {
	repo := &submissionTestRepository{
		courseID: uuid.New(),
		enrolled: true,
		deadline: time.Now().Add(-time.Minute),
	}
	service := NewService(repo, nil)

	_, err := service.SubmitAssignment(context.Background(), uuid.New(), uuid.New(), "solution")
	if !errors.Is(err, ErrDeadlinePassed) {
		t.Fatalf("SubmitAssignment() error = %v, want %v", err, ErrDeadlinePassed)
	}
	if repo.created {
		t.Fatal("late submission was persisted")
	}
}

func TestGetPendingSubmissions(t *testing.T) {
	want := []Submission{{ID: uuid.New()}}
	service := NewService(&submissionTestRepository{pending: want}, nil)

	got, err := service.GetPendingSubmissions(context.Background(), uuid.New())
	if err != nil {
		t.Fatalf("GetPendingSubmissions() error = %v, want nil", err)
	}
	if len(got) != 1 || got[0].ID != want[0].ID {
		t.Fatalf("GetPendingSubmissions() = %v, want %v", got, want)
	}
}

func TestValidateScore(t *testing.T) {
	tests := []struct {
		name     string
		score    int
		maxScore int
		wantErr  bool
	}{
		{name: "negative score", score: -1, maxScore: 100, wantErr: true},
		{name: "zero is allowed", score: 0, maxScore: 100},
		{name: "maximum is allowed", score: 100, maxScore: 100},
		{name: "above maximum", score: 101, maxScore: 100, wantErr: true},
		{name: "zero maximum", score: 0, maxScore: 0, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateScore(tt.score, tt.maxScore)
			if tt.wantErr && !errors.Is(err, ErrInvalidScore) {
				t.Fatalf("ValidateScore() error = %v, want %v", err, ErrInvalidScore)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("ValidateScore() error = %v, want nil", err)
			}
		})
	}
}
