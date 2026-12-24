package course

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/SalyC/mentorhub/backend/internal/auth"
	"github.com/google/uuid"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// ! надо запомнить, что это и есть DTO ! //
type CreateCourseRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	CoverURL    string `json:"cover_url"`
}

type AssignMentorRequest struct {
	MentorID uuid.UUID `json:"mentor_id"`
}

type AddModuleRequest struct {
	Title      string `json:"title"`
	Content    string `json:"content"`
	OrderIndex int    `json:"order_index"`
}

type CreateAnnouncementRequest struct {
	Body string `json:"body"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) CreateCourse(w http.ResponseWriter, r *http.Request) {
	var req CreateCourseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid request body"})
		return
	}
	mentorUUID, ok := UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	course, err := h.service.CreateCourse(r.Context(), mentorUUID, req.Title, req.Description, req.CoverURL)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "failed to create course"})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(course)
}

func (h *Handler) UpdateCourse(w http.ResponseWriter, r *http.Request) {
	courseID, err := uuid.Parse(r.PathValue("courseID"))
	if err != nil {
		http.Error(w, "invalid course ID format", http.StatusBadRequest)
		return
	}
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	role, ok := UserRoleFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req CreateCourseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	course, err := h.service.UpdateCourse(r.Context(), courseID, userID, role, req.Title, req.Description, req.CoverURL)
	if err != nil {
		writeCourseServiceError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(course); err != nil {
		http.Error(w, "failed to encode course", http.StatusInternalServerError)
	}
}

func (h *Handler) AssignCourseMentor(w http.ResponseWriter, r *http.Request) {
	courseID, err := uuid.Parse(r.PathValue("courseID"))
	if err != nil {
		http.Error(w, "invalid course ID format", http.StatusBadRequest)
		return
	}
	role, ok := UserRoleFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req AssignMentorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.MentorID == uuid.Nil {
		http.Error(w, "valid mentor_id is required", http.StatusBadRequest)
		return
	}
	if err := h.service.AssignCourseMentor(r.Context(), courseID, req.MentorID, role); err != nil {
		writeCourseServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetCourses(w http.ResponseWriter, r *http.Request) {
	var mentorID *uuid.UUID
	mentorIDStr := r.URL.Query().Get("mentor_id")
	if mentorIDStr != "" {
		parsedUUID, err := uuid.Parse(mentorIDStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "Failed to parse mentor ID"})
			return
		}
		mentorID = &parsedUUID
	}
	courses, err := h.service.GetCourses(r.Context(), mentorID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(courses)
}

func (h *Handler) AddModule(w http.ResponseWriter, r *http.Request) {
	var req AddModuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid body request"})
		return
	}
	courseIDStr := r.PathValue("courseID")
	courseUUID, err := uuid.Parse(courseIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid course ID format"})
		return
	}

	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	role, ok := UserRoleFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	parentCourse, err := h.service.GetCourseByID(r.Context(), courseUUID)
	if errors.Is(err, sql.ErrNoRows) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "course not found"})
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "failed to get course"})
		return
	}
	if role != auth.RoleAdmin && parentCourse.MentorID != userID {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "only the course mentor or an admin can add modules"})
		return
	}

	course, err := h.service.AddModule(r.Context(), courseUUID, req.Title, req.Content, req.OrderIndex)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "failed to create module"})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(course)
}

func (h *Handler) UpdateModule(w http.ResponseWriter, r *http.Request) {
	courseID, moduleID, ok := parseCourseModuleIDs(w, r)
	if !ok {
		return
	}
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	role, ok := UserRoleFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req AddModuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if err := h.service.UpdateModule(r.Context(), courseID, moduleID, userID, role, req.Title, req.Content, req.OrderIndex); err != nil {
		writeCourseServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteModule(w http.ResponseWriter, r *http.Request) {
	courseID, moduleID, ok := parseCourseModuleIDs(w, r)
	if !ok {
		return
	}
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	role, ok := UserRoleFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if err := h.service.DeleteModule(r.Context(), courseID, moduleID, userID, role); err != nil {
		writeCourseServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetCourseByID(w http.ResponseWriter, r *http.Request) {
	courseIDStr := r.PathValue("courseID")
	courseUUID, err := uuid.Parse(courseIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid course ID format"})
		return
	}
	course, err := h.service.GetCourseByID(r.Context(), courseUUID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "failed to get course"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(course)
}

func (h *Handler) GetModules(w http.ResponseWriter, r *http.Request) {
	courseIDStr := r.PathValue("courseID")
	courseUUID, err := uuid.Parse(courseIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "status bad request: invalid course ID format"})
		return
	}
	modules, err := h.service.GetModulesByCourseID(r.Context(), courseUUID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "failed to get modules"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(modules)
}

func (h *Handler) Enroll(w http.ResponseWriter, r *http.Request) {
	courseID, err := uuid.Parse(r.PathValue("courseID"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid course ID format"})
		return
	}
	studentID, ok := UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if err := h.service.Enroll(r.Context(), courseID, studentID); err != nil {
		switch {
		case errors.Is(err, ErrCourseNotFound):
			w.WriteHeader(http.StatusNotFound)
		case errors.Is(err, ErrAlreadyEnrolled):
			w.WriteHeader(http.StatusConflict)
		case errors.Is(err, ErrNotVerified):
			w.WriteHeader(http.StatusForbidden)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
		json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetMyEnrollments(w http.ResponseWriter, r *http.Request) {
	studentID, ok := UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	courseIDs, err := h.service.GetEnrolledCourseIDs(r.Context(), studentID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "failed to get enrollments"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(courseIDs)
}

func (h *Handler) GetCourseEnrollments(w http.ResponseWriter, r *http.Request) {
	courseID, err := uuid.Parse(r.PathValue("courseID"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid course ID format"})
		return
	}
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	role, ok := UserRoleFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	enrollments, err := h.service.GetCourseEnrollments(r.Context(), courseID, userID, role)
	if err != nil {
		switch {
		case errors.Is(err, ErrCourseNotFound):
			w.WriteHeader(http.StatusNotFound)
		case errors.Is(err, ErrForbidden):
			w.WriteHeader(http.StatusForbidden)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
		json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(enrollments)
}

func (h *Handler) DeleteCourse(w http.ResponseWriter, r *http.Request) {
	courseID, err := uuid.Parse(r.PathValue("courseID"))
	if err != nil {
		http.Error(w, "invalid course ID format", http.StatusBadRequest)
		return
	}
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	role, ok := UserRoleFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if err := h.service.DeleteCourse(r.Context(), courseID, userID, role); err != nil {
		switch {
		case errors.Is(err, ErrCourseNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, ErrCourseForbidden):
			http.Error(w, err.Error(), http.StatusForbidden)
		default:
			http.Error(w, "failed to delete course", http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetAnnouncements(w http.ResponseWriter, r *http.Request) {
	courseID, err := uuid.Parse(r.PathValue("courseID"))
	if err != nil {
		http.Error(w, "invalid course ID format", http.StatusBadRequest)
		return
	}
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	role, ok := UserRoleFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	announcements, err := h.service.GetAnnouncements(r.Context(), courseID, userID, role)
	if err != nil {
		switch {
		case errors.Is(err, ErrCourseNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, ErrForbidden):
			http.Error(w, err.Error(), http.StatusForbidden)
		default:
			http.Error(w, "failed to get announcements", http.StatusInternalServerError)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(announcements); err != nil {
		http.Error(w, "failed to encode announcements", http.StatusInternalServerError)
	}
}

func (h *Handler) CreateAnnouncement(w http.ResponseWriter, r *http.Request) {
	courseID, err := uuid.Parse(r.PathValue("courseID"))
	if err != nil {
		http.Error(w, "invalid course ID format", http.StatusBadRequest)
		return
	}
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	role, ok := UserRoleFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req CreateAnnouncementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	announcement, err := h.service.CreateAnnouncement(r.Context(), courseID, userID, role, req.Body)
	if err != nil {
		switch {
		case errors.Is(err, ErrCourseNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, ErrForbidden):
			http.Error(w, err.Error(), http.StatusForbidden)
		case errors.Is(err, ErrInvalidAnnouncement):
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			http.Error(w, "failed to create announcement", http.StatusInternalServerError)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(announcement); err != nil {
		http.Error(w, "failed to encode announcement", http.StatusInternalServerError)
	}
}

func (h *Handler) UploadMaterial(w http.ResponseWriter, r *http.Request) {
	courseID, moduleID, ok := parseCourseModuleIDs(w, r)
	if !ok {
		return
	}
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	role, ok := UserRoleFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 11<<20)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		http.Error(w, "invalid or too large multipart request", http.StatusBadRequest)
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file field is required", http.StatusBadRequest)
		return
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, (10<<20)+1))
	if err != nil {
		http.Error(w, "failed to read uploaded file", http.StatusBadRequest)
		return
	}
	fileName := path.Base(strings.ReplaceAll(strings.TrimSpace(header.Filename), `\`, `/`))
	if fileName == "." || fileName == ".." {
		http.Error(w, "invalid file name", http.StatusBadRequest)
		return
	}
	material, err := h.service.UploadMaterial(r.Context(), courseID, moduleID, userID, role, fileName, content)
	if err != nil {
		writeCourseServiceError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(material); err != nil {
		http.Error(w, "failed to encode material", http.StatusInternalServerError)
	}
}

func (h *Handler) GetModuleMaterials(w http.ResponseWriter, r *http.Request) {
	courseID, moduleID, ok := parseCourseModuleIDs(w, r)
	if !ok {
		return
	}
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	role, ok := UserRoleFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	materials, err := h.service.GetModuleMaterials(r.Context(), courseID, moduleID, userID, role)
	if err != nil {
		writeCourseServiceError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(materials); err != nil {
		http.Error(w, "failed to encode materials", http.StatusInternalServerError)
	}
}

func (h *Handler) DownloadMaterial(w http.ResponseWriter, r *http.Request) {
	courseID, moduleID, ok := parseCourseModuleIDs(w, r)
	if !ok {
		return
	}
	materialID, err := uuid.Parse(r.PathValue("materialID"))
	if err != nil {
		http.Error(w, "invalid material ID", http.StatusBadRequest)
		return
	}
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	role, ok := UserRoleFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	material, content, err := h.service.GetMaterial(r.Context(), courseID, moduleID, materialID, userID, role)
	if err != nil {
		writeCourseServiceError(w, err)
		return
	}
	w.Header().Set("Content-Type", material.MimeType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": material.FileName}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(content)))
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(content); err != nil {
		http.Error(w, "failed to write material", http.StatusInternalServerError)
	}
}

func parseCourseModuleIDs(w http.ResponseWriter, r *http.Request) (uuid.UUID, uuid.UUID, bool) {
	courseID, err := uuid.Parse(r.PathValue("courseID"))
	if err != nil {
		http.Error(w, "invalid course ID format", http.StatusBadRequest)
		return uuid.Nil, uuid.Nil, false
	}
	moduleID, err := uuid.Parse(r.PathValue("moduleID"))
	if err != nil {
		http.Error(w, "invalid module ID", http.StatusBadRequest)
		return uuid.Nil, uuid.Nil, false
	}
	return courseID, moduleID, true
}

func writeCourseServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrCourseNotFound), errors.Is(err, ErrModuleNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, ErrCourseForbidden), errors.Is(err, ErrForbidden):
		http.Error(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, ErrInvalidCourse), errors.Is(err, ErrInvalidModule),
		errors.Is(err, ErrInvalidAnnouncement), errors.Is(err, ErrInvalidMentor),
		errors.Is(err, ErrInvalidMaterial):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, "course operation failed", http.StatusInternalServerError)
	}
}
