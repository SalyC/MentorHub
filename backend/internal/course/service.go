package course

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/SalyC/mentorhub/backend/internal/auth"
	"github.com/google/uuid"
)

type Service struct {
	repo courseRepository
}

type courseRepository interface {
	CreateCourse(context.Context, *Course) error
	GetCourses(context.Context) ([]Course, error)
	GetCourseByID(context.Context, uuid.UUID) (*Course, error)
	GetCoursesByMentorID(context.Context, uuid.UUID) ([]Course, error)
	CreateModule(context.Context, *Module) error
	GetModulesByCourseID(context.Context, uuid.UUID) ([]Module, error)
	Enroll(context.Context, uuid.UUID, uuid.UUID) (bool, error)
	GetEnrolledCourseIDs(context.Context, uuid.UUID) ([]uuid.UUID, error)
	GetEnrollmentsByCourseID(context.Context, uuid.UUID) ([]Enrollment, error)
}

var (
	ErrCourseNotFound  = errors.New("course not found")
	ErrAlreadyEnrolled = errors.New("already enrolled in this course")
	ErrForbidden       = errors.New("user cannot view course enrollments")
)

func NewService(repo courseRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateCourse(ctx context.Context, mentorID uuid.UUID, title, description, coverURL string) (*Course, error) {
	now := time.Now()
	course := &Course{
		ID:          uuid.New(),
		MentorID:    mentorID,
		Title:       title,
		Description: description,
		CoverURL:    coverURL,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.CreateCourse(ctx, course); err != nil {
		return nil, fmt.Errorf("create course: %w", err)
	}

	return course, nil
}

func (s *Service) GetCourses(ctx context.Context, mentorID *uuid.UUID) ([]Course, error) {
	var courses []Course
	var err error

	if mentorID != nil {
		courses, err = s.repo.GetCoursesByMentorID(ctx, *mentorID)
	} else {
		courses, err = s.repo.GetCourses(ctx)
	}

	if err != nil {
		return nil, fmt.Errorf("get courses: %w", err)
	}
	return courses, nil
}

func (s *Service) GetCourseByID(ctx context.Context, id uuid.UUID) (*Course, error) {
	course, err := s.repo.GetCourseByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get course by id: %w", err)
	}
	return course, nil
}

func (s *Service) AddModule(ctx context.Context, courseID uuid.UUID, title, content string, orderIndex int) (*Module, error) {
	now := time.Now()
	module := &Module{
		ID:         uuid.New(),
		CourseID:   courseID,
		Title:      title,
		Content:    content,
		OrderIndex: orderIndex,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := s.repo.CreateModule(ctx, module); err != nil {
		return nil, fmt.Errorf("create module: %w", err)
	}

	return module, nil
}

func (s *Service) GetModulesByCourseID(ctx context.Context, courseID uuid.UUID) ([]Module, error) {
	mdl, err := s.repo.GetModulesByCourseID(ctx, courseID)
	if err != nil {
		return nil, fmt.Errorf("get modules: %w", err)
	}
	return mdl, nil
}

func (s *Service) Enroll(ctx context.Context, courseID, studentID uuid.UUID) error {
	if _, err := s.repo.GetCourseByID(ctx, courseID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrCourseNotFound
		}
		return fmt.Errorf("get course for enrollment: %w", err)
	}
	enrolled, err := s.repo.Enroll(ctx, courseID, studentID)
	if err != nil {
		return fmt.Errorf("enroll student: %w", err)
	}
	if !enrolled {
		return ErrAlreadyEnrolled
	}
	return nil
}

func (s *Service) GetEnrolledCourseIDs(ctx context.Context, studentID uuid.UUID) ([]uuid.UUID, error) {
	courseIDs, err := s.repo.GetEnrolledCourseIDs(ctx, studentID)
	if err != nil {
		return nil, fmt.Errorf("get student enrollments: %w", err)
	}
	return courseIDs, nil
}

func (s *Service) GetCourseEnrollments(ctx context.Context, courseID, actorID uuid.UUID, role auth.Role) ([]Enrollment, error) {
	parentCourse, err := s.repo.GetCourseByID(ctx, courseID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCourseNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get course for enrollment list: %w", err)
	}
	if role != auth.RoleAdmin && (role != auth.RoleMentor || parentCourse.MentorID != actorID) {
		return nil, ErrForbidden
	}
	enrollments, err := s.repo.GetEnrollmentsByCourseID(ctx, courseID)
	if err != nil {
		return nil, fmt.Errorf("get course enrollments: %w", err)
	}
	return enrollments, nil
}
