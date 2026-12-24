package course

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

const (
	queryInsertCourse = `INSERT INTO courses (id, mentor_id, title, description, cover_url, created_at, updated_at) 
	VALUES (:id, :mentor_id, :title, :description, :cover_url, :created_at, :updated_at)`
	querySelectCourses    = `SELECT * FROM courses ORDER BY created_at DESC`
	querySelectCourseByID = `SELECT * FROM courses WHERE id = $1`
	queryInsertModule     = `INSERT INTO modules (id, course_id, title, content, order_index, created_at, updated_at)
	VALUES (:id, :course_id, :title, :content, :order_index, :created_at, :updated_at)`
	querySelectModulesByCourseID = `SELECT * FROM modules WHERE course_id = $1 ORDER BY order_index ASC`
	querySelectCourseByMentor    = `SELECT * FROM courses WHERE mentor_id = $1 ORDER BY created_at DESC`
	queryEnroll                  = `INSERT INTO enrollments (course_id, student_id) VALUES ($1, $2) ON CONFLICT (course_id, student_id) DO NOTHING`
	queryEnrolledCourseIDs       = `SELECT course_id FROM enrollments WHERE student_id = $1 ORDER BY enrolled_at DESC`
	queryEnrollmentsByCourseID   = `SELECT course_id, student_id, enrolled_at FROM enrollments WHERE course_id = $1 ORDER BY enrolled_at`
	queryDeleteCourse            = `DELETE FROM courses WHERE id = $1`
	queryUserVerified            = `SELECT is_verified FROM users WHERE id = $1`
	queryIsEnrolled              = `SELECT EXISTS (SELECT 1 FROM enrollments WHERE course_id = $1 AND student_id = $2)`
	queryCourseAnnouncements     = `SELECT id, course_id, author_id, body, created_at FROM course_announcements WHERE course_id = $1 ORDER BY created_at DESC LIMIT 100`
	queryInsertAnnouncement      = `INSERT INTO course_announcements (id, course_id, author_id, body) VALUES ($1, $2, $3, $4)`
	queryUpdateCourse            = `UPDATE courses SET title = $1, description = $2, cover_url = $3, updated_at = NOW() WHERE id = $4`
	querySetCourseMentor         = `UPDATE courses SET mentor_id = $1, updated_at = NOW() WHERE id = $2`
	queryIsMentor                = `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1 AND role = 'mentor' AND is_blocked = FALSE)`
	queryUpdateModule            = `UPDATE modules SET title = $1, content = $2, order_index = $3, updated_at = NOW() WHERE id = $4 AND course_id = $5`
	queryDeleteModule            = `DELETE FROM modules WHERE id = $1 AND course_id = $2`
	querySaveMaterial            = `INSERT INTO course_materials (id, module_id, file_name, mime_type, file_size, content) SELECT $1, $2, $3, $4, $5, $6 WHERE EXISTS (SELECT 1 FROM modules WHERE id = $2 AND course_id = $7)`
	queryModuleMaterials         = `SELECT f.id, f.module_id, f.file_name, f.mime_type, f.file_size, f.created_at FROM course_materials f JOIN modules m ON m.id = f.module_id WHERE m.id = $1 AND m.course_id = $2 ORDER BY f.created_at`
	queryCourseMaterial          = `SELECT f.id, f.module_id, f.file_name, f.mime_type, f.file_size, f.created_at, f.content FROM course_materials f JOIN modules m ON m.id = f.module_id WHERE f.id = $1 AND m.id = $2 AND m.course_id = $3`
)

type CourseRepository struct {
	db *sqlx.DB
}

func NewCourseRepository(db *sqlx.DB) *CourseRepository {
	return &CourseRepository{db: db}
}

func (r *CourseRepository) CreateCourse(ctx context.Context, course *Course) error {
	_, err := r.db.NamedExecContext(ctx, queryInsertCourse, course)
	if err != nil {
		return fmt.Errorf("insert course: %w", err)
	}
	return nil
}

func (r *CourseRepository) UpdateCourse(ctx context.Context, course *Course) error {
	result, err := r.db.ExecContext(ctx, queryUpdateCourse, course.Title, course.Description, course.CoverURL, course.ID)
	if err != nil {
		return fmt.Errorf("update course: %w", err)
	}
	return requireCourseRows(result)
}

func (r *CourseRepository) SetCourseMentor(ctx context.Context, courseID, mentorID uuid.UUID) error {
	result, err := r.db.ExecContext(ctx, querySetCourseMentor, mentorID, courseID)
	if err != nil {
		return fmt.Errorf("assign course mentor: %w", err)
	}
	return requireCourseRows(result)
}

func (r *CourseRepository) IsMentor(ctx context.Context, userID uuid.UUID) (bool, error) {
	var isMentor bool
	if err := r.db.GetContext(ctx, &isMentor, queryIsMentor, userID); err != nil {
		return false, fmt.Errorf("check mentor account: %w", err)
	}
	return isMentor, nil
}
func (r *CourseRepository) GetCourses(ctx context.Context) ([]Course, error) {
	courses := []Course{}
	if err := r.db.SelectContext(ctx, &courses, querySelectCourses); err != nil {
		return nil, fmt.Errorf("select courses: %w", err)
	}
	return courses, nil
}
func (r *CourseRepository) GetCourseByID(ctx context.Context, id uuid.UUID) (*Course, error) {
	var courses Course
	if err := r.db.GetContext(ctx, &courses, querySelectCourseByID, id); err != nil {
		return nil, fmt.Errorf("select course by id: %w", err)
	}
	return &courses, nil
}
func (r *CourseRepository) GetCoursesByMentorID(ctx context.Context, mentorID uuid.UUID) ([]Course, error) {
	courses := []Course{}
	if err := r.db.SelectContext(ctx, &courses, querySelectCourseByMentor, mentorID); err != nil {
		return nil, fmt.Errorf("select course by mentor ID: %w", err)
	}
	return courses, nil
}
func (r *CourseRepository) CreateModule(ctx context.Context, module *Module) error {
	_, err := r.db.NamedExecContext(ctx, queryInsertModule, module)
	if err != nil {
		return fmt.Errorf("insert module: %w", err)
	}
	return nil
}

func (r *CourseRepository) UpdateModule(ctx context.Context, module *Module) error {
	result, err := r.db.ExecContext(ctx, queryUpdateModule, module.Title, module.Content, module.OrderIndex, module.ID, module.CourseID)
	if err != nil {
		return fmt.Errorf("update module: %w", err)
	}
	return requireCourseRows(result)
}

func (r *CourseRepository) DeleteModule(ctx context.Context, courseID, moduleID uuid.UUID) error {
	result, err := r.db.ExecContext(ctx, queryDeleteModule, moduleID, courseID)
	if err != nil {
		return fmt.Errorf("delete module: %w", err)
	}
	return requireCourseRows(result)
}

func (r *CourseRepository) SaveMaterial(ctx context.Context, material *MaterialFile, content []byte, courseID uuid.UUID) error {
	result, err := r.db.ExecContext(ctx, querySaveMaterial, material.ID, material.ModuleID, material.FileName, material.MimeType, material.FileSize, content, courseID)
	if err != nil {
		return fmt.Errorf("save course material: %w", err)
	}
	return requireCourseRows(result)
}

func (r *CourseRepository) GetModuleMaterials(ctx context.Context, courseID, moduleID uuid.UUID) ([]MaterialFile, error) {
	materials := make([]MaterialFile, 0)
	if err := r.db.SelectContext(ctx, &materials, queryModuleMaterials, moduleID, courseID); err != nil {
		return nil, fmt.Errorf("select module materials: %w", err)
	}
	return materials, nil
}

func (r *CourseRepository) GetMaterial(ctx context.Context, courseID, moduleID, materialID uuid.UUID) (*MaterialFile, []byte, error) {
	var material MaterialFile
	var content []byte
	if err := r.db.QueryRowxContext(ctx, queryCourseMaterial, materialID, moduleID, courseID).Scan(
		&material.ID, &material.ModuleID, &material.FileName, &material.MimeType, &material.FileSize, &material.CreatedAt, &content,
	); err != nil {
		return nil, nil, fmt.Errorf("select course material: %w", err)
	}
	return &material, content, nil
}
func (r *CourseRepository) GetModulesByCourseID(ctx context.Context, courseID uuid.UUID) ([]Module, error) {
	var modules []Module
	if err := r.db.SelectContext(ctx, &modules, querySelectModulesByCourseID, courseID); err != nil {
		return nil, fmt.Errorf("select modules: %w", err)
	}
	return modules, nil
}

func (r *CourseRepository) Enroll(ctx context.Context, courseID, studentID uuid.UUID) (bool, error) {
	result, err := r.db.ExecContext(ctx, queryEnroll, courseID, studentID)
	if err != nil {
		return false, fmt.Errorf("insert course enrollment: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("get enrollment row count: %w", err)
	}
	return rowsAffected == 1, nil
}

func (r *CourseRepository) IsUserVerified(ctx context.Context, userID uuid.UUID) (bool, error) {
	var verified bool
	if err := r.db.GetContext(ctx, &verified, queryUserVerified, userID); err != nil {
		return false, fmt.Errorf("check user verification: %w", err)
	}
	return verified, nil
}

func (r *CourseRepository) DeleteCourse(ctx context.Context, courseID uuid.UUID) error {
	result, err := r.db.ExecContext(ctx, queryDeleteCourse, courseID)
	if err != nil {
		return fmt.Errorf("delete course: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get deleted course row count: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *CourseRepository) GetEnrolledCourseIDs(ctx context.Context, studentID uuid.UUID) ([]uuid.UUID, error) {
	courseIDs := make([]uuid.UUID, 0)
	if err := r.db.SelectContext(ctx, &courseIDs, queryEnrolledCourseIDs, studentID); err != nil {
		return nil, fmt.Errorf("select enrolled course IDs: %w", err)
	}
	return courseIDs, nil
}

func (r *CourseRepository) GetEnrollmentsByCourseID(ctx context.Context, courseID uuid.UUID) ([]Enrollment, error) {
	enrollments := make([]Enrollment, 0)
	if err := r.db.SelectContext(ctx, &enrollments, queryEnrollmentsByCourseID, courseID); err != nil {
		return nil, fmt.Errorf("select course enrollments: %w", err)
	}
	return enrollments, nil
}

func (r *CourseRepository) IsEnrolled(ctx context.Context, courseID, studentID uuid.UUID) (bool, error) {
	var enrolled bool
	if err := r.db.GetContext(ctx, &enrolled, queryIsEnrolled, courseID, studentID); err != nil {
		return false, fmt.Errorf("check course enrollment: %w", err)
	}
	return enrolled, nil
}

func (r *CourseRepository) GetAnnouncements(ctx context.Context, courseID uuid.UUID) ([]Announcement, error) {
	announcements := make([]Announcement, 0)
	if err := r.db.SelectContext(ctx, &announcements, queryCourseAnnouncements, courseID); err != nil {
		return nil, fmt.Errorf("select course announcements: %w", err)
	}
	return announcements, nil
}

func (r *CourseRepository) CreateAnnouncement(ctx context.Context, announcement *Announcement, studentIDs []uuid.UUID) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin announcement transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, queryInsertAnnouncement, announcement.ID, announcement.CourseID, announcement.AuthorID, announcement.Body); err != nil {
		return fmt.Errorf("insert announcement: %w", err)
	}
	for _, studentID := range studentIDs {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO notifications (id, user_id, type, title, body, link, reference_id)
			VALUES ($1, $2, 'course_announcement', 'Новое объявление курса', $3, $4, $5)
			ON CONFLICT (user_id, type, reference_id) WHERE reference_id IS NOT NULL DO NOTHING`,
			uuid.New(), studentID, announcement.Body, "/courses/"+announcement.CourseID.String(), announcement.ID,
		); err != nil {
			return fmt.Errorf("create announcement notification: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit announcement transaction: %w", err)
	}
	return nil
}

func (r *CourseRepository) GetEnrolledStudentIDs(ctx context.Context, courseID uuid.UUID) ([]uuid.UUID, error) {
	studentIDs := make([]uuid.UUID, 0)
	if err := r.db.SelectContext(ctx, &studentIDs,
		`SELECT student_id FROM enrollments WHERE course_id = $1`, courseID); err != nil {
		return nil, fmt.Errorf("select enrolled student IDs: %w", err)
	}
	return studentIDs, nil
}

func requireCourseRows(result sql.Result) error {
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get affected row count: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
