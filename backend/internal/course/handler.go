package course

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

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

type AddModuleRequest struct {
	Title      string `json:"title"`
	Content    string `json:"content"`
	OrderIndex int    `json:"order_index"`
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
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
		json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		return
	}
	w.WriteHeader(http.StatusCreated)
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
