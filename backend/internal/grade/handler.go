package grade

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/SalyC/mentorhub/backend/internal/course"
	"github.com/google/uuid"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type CreateAssignmentRequest struct {
	CourseID    uuid.UUID `json:"course_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	MaxScore    int       `json:"max_score"`
	Deadline    time.Time `json:"deadline"`
}

type SubmitRequest struct {
	AssignmentID uuid.UUID `json:"assignment_id"`
	Content      string    `json:"content"`
}

type GradeSubmission struct {
	Score    int    `json:"score"`
	Feedback string `json:"feedback"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) CreateAssignment(w http.ResponseWriter, r *http.Request) {
	var req CreateAssignmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid request body"})
		return
	}
	userID, ok := course.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	role, ok := course.UserRoleFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	assignment, err := h.service.CreateAssignment(r.Context(), req.CourseID, userID, role, req.Title, req.Description, req.MaxScore, req.Deadline)
	if err != nil {
		if errors.Is(err, ErrForbidden) {
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
		if errors.Is(err, ErrCourseNotFound) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
		if errors.Is(err, ErrInvalidMaxScore) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "failed to create assignment"})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(assignment)
}

func (h *Handler) SubmitAssignment(w http.ResponseWriter, r *http.Request) {
	var req SubmitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid request body"})
		return
	}
	userID, ok := course.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	subm, err := h.service.SubmitAssignment(r.Context(), req.AssignmentID, userID, req.Content)
	if err != nil {
		switch {
		case errors.Is(err, ErrAssignmentNotFound):
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		case errors.Is(err, ErrNotEnrolled):
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		case errors.Is(err, ErrDeadlinePassed):
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		default:
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "failed to submit assignment"})
		}
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(subm)
}

func (h *Handler) GetMySubmissions(w http.ResponseWriter, r *http.Request) {
	studentID, ok := course.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	submissions, err := h.service.GetStudentSubmissions(r.Context(), studentID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "failed to get your submissions"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(submissions); err != nil {
		http.Error(w, "failed to encode submissions", http.StatusInternalServerError)
	}
}

func (h *Handler) GetPendingSubmissions(w http.ResponseWriter, r *http.Request) {
	mentorID, ok := course.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	submissions, err := h.service.GetPendingSubmissions(r.Context(), mentorID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "failed to get pending submissions"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(submissions); err != nil {
		http.Error(w, "failed to encode pending submissions", http.StatusInternalServerError)
	}
}

func (h *Handler) GradeSubmission(w http.ResponseWriter, r *http.Request) {
	var req GradeSubmission
	submIDStr := r.PathValue("submissionID")
	submID, err := uuid.Parse(submIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid request body"})
		return
	}

	userID, ok := course.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	role, ok := course.UserRoleFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	if err := h.service.GradeSubmission(r.Context(), submID, userID, role, req.Score, req.Feedback); err != nil {
		if errors.Is(err, ErrInvalidScore) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
		if errors.Is(err, ErrSubmissionNotFound) || errors.Is(err, ErrForbidden) {
			status := http.StatusNotFound
			if errors.Is(err, ErrForbidden) {
				status = http.StatusForbidden
			}
			w.WriteHeader(status)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "failed to grade submission"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "graded"})
}

func (h *Handler) GetAssignments(w http.ResponseWriter, r *http.Request) {
	assignmentIDStr := r.URL.Query().Get("course_id")
	assignmentID, err := uuid.Parse(assignmentIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid assignment ID format"})
		return
	}

	courseID, err := h.service.GetAssignments(r.Context(), assignmentID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(courseID)
}
func (h *Handler) GetSubmissions(w http.ResponseWriter, r *http.Request) {
	assignmentIDStr := r.URL.Query().Get("assignment_id")
	assignmentID, err := uuid.Parse(assignmentIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "status unauthorizated"})
		return
	}

	userID, ok := course.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	role, ok := course.UserRoleFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	submJSON, err := h.service.GetSubmissions(r.Context(), assignmentID, userID, role)
	if err != nil {
		if errors.Is(err, ErrForbidden) {
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
		if errors.Is(err, ErrAssignmentNotFound) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(submJSON)
}
