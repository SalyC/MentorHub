package course

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/SalyC/mentorhub/backend/internal/auth"
	"github.com/google/uuid"
)

type Service struct {
	repo courseRepository
}

func (s *Service) UploadMaterial(ctx context.Context, courseID, moduleID, actorID uuid.UUID, role auth.Role, fileName string, content []byte) (*MaterialFile, error) {
	if err := s.ensureCourseManager(ctx, courseID, actorID, role); err != nil {
		return nil, err
	}
	if len(content) == 0 || len(content) > 10<<20 || fileName == "" || len(fileName) > 255 {
		return nil, ErrInvalidMaterial
	}
	mimeType := http.DetectContentType(content)
	switch mimeType {
	case "application/pdf", "image/jpeg", "image/png", "image/webp", "text/plain":
	default:
		return nil, ErrInvalidMaterial
	}
	material := &MaterialFile{
		ID: uuid.New(), ModuleID: moduleID, FileName: fileName, MimeType: mimeType,
		FileSize: int64(len(content)), CreatedAt: time.Now(),
	}
	if err := s.repo.SaveMaterial(ctx, material, content, courseID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrModuleNotFound
		}
		return nil, fmt.Errorf("save material: %w", err)
	}
	return material, nil
}

func (s *Service) GetModuleMaterials(ctx context.Context, courseID, moduleID, actorID uuid.UUID, role auth.Role) ([]MaterialFile, error) {
	if err := s.ensureCourseViewer(ctx, courseID, actorID, role); err != nil {
		return nil, err
	}
	materials, err := s.repo.GetModuleMaterials(ctx, courseID, moduleID)
	if err != nil {
		return nil, fmt.Errorf("get module materials: %w", err)
	}
	return materials, nil
}

func (s *Service) GetMaterial(ctx context.Context, courseID, moduleID, materialID, actorID uuid.UUID, role auth.Role) (*MaterialFile, []byte, error) {
	if err := s.ensureCourseViewer(ctx, courseID, actorID, role); err != nil {
		return nil, nil, err
	}
	material, content, err := s.repo.GetMaterial(ctx, courseID, moduleID, materialID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, ErrMaterialNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("get course material: %w", err)
	}
	return material, content, nil
}

func (s *Service) ensureCourseViewer(ctx context.Context, courseID, actorID uuid.UUID, role auth.Role) error {
	parentCourse, err := s.repo.GetCourseByID(ctx, courseID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrCourseNotFound
	}
	if err != nil {
		return fmt.Errorf("get course for access check: %w", err)
	}
	switch role {
	case auth.RoleAdmin:
		return nil
	case auth.RoleMentor:
		if parentCourse.MentorID == actorID {
			return nil
		}
	case auth.RoleStudent:
		enrolled, err := s.repo.IsEnrolled(ctx, courseID, actorID)
		if err != nil {
			return fmt.Errorf("check material access: %w", err)
		}
		if enrolled {
			return nil
		}
	}
	return ErrForbidden
}

func (s *Service) UpdateModule(ctx context.Context, courseID, moduleID, actorID uuid.UUID, role auth.Role, title, content string, orderIndex int) error {
	if err := s.ensureCourseManager(ctx, courseID, actorID, role); err != nil {
		return err
	}
	title, content = strings.TrimSpace(title), strings.TrimSpace(content)
	if title == "" || content == "" || orderIndex < 0 {
		return ErrInvalidModule
	}
	if err := s.repo.UpdateModule(ctx, &Module{
		ID: moduleID, CourseID: courseID, Title: title, Content: content, OrderIndex: orderIndex,
	}); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrModuleNotFound
		}
		return fmt.Errorf("update module: %w", err)
	}
	return nil
}

func (s *Service) DeleteModule(ctx context.Context, courseID, moduleID, actorID uuid.UUID, role auth.Role) error {
	if err := s.ensureCourseManager(ctx, courseID, actorID, role); err != nil {
		return err
	}
	if err := s.repo.DeleteModule(ctx, courseID, moduleID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrModuleNotFound
		}
		return fmt.Errorf("delete module: %w", err)
	}
	return nil
}

type courseRepository interface {
	CreateCourse(context.Context, *Course) error
	UpdateCourse(context.Context, *Course) error
	SetCourseMentor(context.Context, uuid.UUID, uuid.UUID) error
	IsMentor(context.Context, uuid.UUID) (bool, error)
	GetCourses(context.Context) ([]Course, error)
	GetCourseByID(context.Context, uuid.UUID) (*Course, error)
	GetCoursesByMentorID(context.Context, uuid.UUID) ([]Course, error)
	CreateModule(context.Context, *Module) error
	UpdateModule(context.Context, *Module) error
	DeleteModule(context.Context, uuid.UUID, uuid.UUID) error
	GetModulesByCourseID(context.Context, uuid.UUID) ([]Module, error)
	Enroll(context.Context, uuid.UUID, uuid.UUID) (bool, error)
	GetEnrolledCourseIDs(context.Context, uuid.UUID) ([]uuid.UUID, error)
	GetEnrollmentsByCourseID(context.Context, uuid.UUID) ([]Enrollment, error)
	IsUserVerified(context.Context, uuid.UUID) (bool, error)
	DeleteCourse(context.Context, uuid.UUID) error
	IsEnrolled(context.Context, uuid.UUID, uuid.UUID) (bool, error)
	GetAnnouncements(context.Context, uuid.UUID) ([]Announcement, error)
	CreateAnnouncement(context.Context, *Announcement, []uuid.UUID) error
	GetEnrolledStudentIDs(context.Context, uuid.UUID) ([]uuid.UUID, error)
	SaveMaterial(context.Context, *MaterialFile, []byte, uuid.UUID) error
	GetModuleMaterials(context.Context, uuid.UUID, uuid.UUID) ([]MaterialFile, error)
	GetMaterial(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (*MaterialFile, []byte, error)
}

var (
	ErrCourseNotFound      = errors.New("course not found")
	ErrAlreadyEnrolled     = errors.New("already enrolled in this course")
	ErrForbidden           = errors.New("user cannot view course enrollments")
	ErrNotVerified         = errors.New("telegram verification is required to enroll")
	ErrCourseForbidden     = errors.New("only the course mentor or an admin can delete this course")
	ErrInvalidAnnouncement = errors.New("announcement must contain 1 to 10000 characters")
	ErrInvalidCourse       = errors.New("course title and description are required")
	ErrInvalidModule       = errors.New("module title and content are required")
	ErrInvalidMentor       = errors.New("selected account is not an active mentor")
	ErrModuleNotFound      = errors.New("module not found")
	ErrInvalidMaterial     = errors.New("material must be a supported file under 10 MB")
	ErrMaterialNotFound    = errors.New("material not found")
)

func NewService(repo courseRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateCourse(ctx context.Context, mentorID uuid.UUID, title, description, coverURL string) (*Course, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	coverURL = strings.TrimSpace(coverURL)
	if title == "" || description == "" {
		return nil, ErrInvalidCourse
	}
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

func (s *Service) UpdateCourse(ctx context.Context, courseID, actorID uuid.UUID, role auth.Role, title, description, coverURL string) (*Course, error) {
	if err := s.ensureCourseManager(ctx, courseID, actorID, role); err != nil {
		return nil, err
	}
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	coverURL = strings.TrimSpace(coverURL)
	if title == "" || description == "" {
		return nil, ErrInvalidCourse
	}
	course, err := s.repo.GetCourseByID(ctx, courseID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCourseNotFound
		}
		return nil, fmt.Errorf("get course for update: %w", err)
	}
	course.Title, course.Description, course.CoverURL = title, description, coverURL
	if err := s.repo.UpdateCourse(ctx, course); err != nil {
		return nil, fmt.Errorf("update course: %w", err)
	}
	return course, nil
}

func (s *Service) AssignCourseMentor(ctx context.Context, courseID, mentorID uuid.UUID, role auth.Role) error {
	if role != auth.RoleAdmin {
		return ErrCourseForbidden
	}
	if _, err := s.repo.GetCourseByID(ctx, courseID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrCourseNotFound
		}
		return fmt.Errorf("get course before assigning mentor: %w", err)
	}
	isMentor, err := s.repo.IsMentor(ctx, mentorID)
	if err != nil {
		return fmt.Errorf("check assigned mentor: %w", err)
	}
	if !isMentor {
		return ErrInvalidMentor
	}
	if err := s.repo.SetCourseMentor(ctx, courseID, mentorID); err != nil {
		return fmt.Errorf("assign course mentor: %w", err)
	}
	return nil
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

func (s *Service) ensureCourseManager(ctx context.Context, courseID, actorID uuid.UUID, role auth.Role) error {
	parentCourse, err := s.repo.GetCourseByID(ctx, courseID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrCourseNotFound
	}
	if err != nil {
		return fmt.Errorf("get course for access check: %w", err)
	}
	if role != auth.RoleAdmin && (role != auth.RoleMentor || parentCourse.MentorID != actorID) {
		return ErrCourseForbidden
	}
	return nil
}

func (s *Service) AddModule(ctx context.Context, courseID uuid.UUID, title, content string, orderIndex int) (*Module, error) {
	title = strings.TrimSpace(title)
	content = strings.TrimSpace(content)
	if title == "" || content == "" || orderIndex < 0 {
		return nil, ErrInvalidModule
	}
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
	verified, err := s.repo.IsUserVerified(ctx, studentID)
	if err != nil {
		return fmt.Errorf("check student verification: %w", err)
	}
	if !verified {
		return ErrNotVerified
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

func (s *Service) DeleteCourse(ctx context.Context, courseID, actorID uuid.UUID, role auth.Role) error {
	parentCourse, err := s.repo.GetCourseByID(ctx, courseID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrCourseNotFound
	}
	if err != nil {
		return fmt.Errorf("get course before deletion: %w", err)
	}
	if role != auth.RoleAdmin && (role != auth.RoleMentor || parentCourse.MentorID != actorID) {
		return ErrCourseForbidden
	}
	if err := s.repo.DeleteCourse(ctx, courseID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrCourseNotFound
		}
		return fmt.Errorf("delete course: %w", err)
	}
	return nil
}

func (s *Service) GetAnnouncements(ctx context.Context, courseID, actorID uuid.UUID, role auth.Role) ([]Announcement, error) {
	parentCourse, err := s.repo.GetCourseByID(ctx, courseID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCourseNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get course for announcements: %w", err)
	}
	switch role {
	case auth.RoleAdmin:
	case auth.RoleMentor:
		if parentCourse.MentorID != actorID {
			return nil, ErrForbidden
		}
	case auth.RoleStudent:
		enrolled, err := s.repo.IsEnrolled(ctx, courseID, actorID)
		if err != nil {
			return nil, fmt.Errorf("check announcement access: %w", err)
		}
		if !enrolled {
			return nil, ErrForbidden
		}
	default:
		return nil, ErrForbidden
	}
	announcements, err := s.repo.GetAnnouncements(ctx, courseID)
	if err != nil {
		return nil, fmt.Errorf("get course announcements: %w", err)
	}
	return announcements, nil
}

func (s *Service) CreateAnnouncement(ctx context.Context, courseID, authorID uuid.UUID, role auth.Role, body string) (*Announcement, error) {
	parentCourse, err := s.repo.GetCourseByID(ctx, courseID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCourseNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get course for new announcement: %w", err)
	}
	if role != auth.RoleAdmin && (role != auth.RoleMentor || parentCourse.MentorID != authorID) {
		return nil, ErrForbidden
	}
	body = strings.TrimSpace(body)
	if body == "" || len(body) > 10000 {
		return nil, ErrInvalidAnnouncement
	}
	studentIDs, err := s.repo.GetEnrolledStudentIDs(ctx, courseID)
	if err != nil {
		return nil, fmt.Errorf("get enrolled students for announcement: %w", err)
	}
	announcement := &Announcement{
		ID: uuid.New(), CourseID: courseID, AuthorID: authorID, Body: body, CreatedAt: time.Now(),
	}
	if err := s.repo.CreateAnnouncement(ctx, announcement, studentIDs); err != nil {
		return nil, fmt.Errorf("create announcement: %w", err)
	}
	return announcement, nil
}
