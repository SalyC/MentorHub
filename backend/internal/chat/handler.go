package chat

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/SalyC/mentorhub/backend/internal/auth"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type Handler struct {
	hub            *Hub
	repo           *ChatRepository
	tm             *auth.TokenManager
	allowedOrigins []string
}

func NewHandler(hub *Hub, repo *ChatRepository, tm *auth.TokenManager, allowedOrigins []string) *Handler {
	return &Handler{hub: hub, repo: repo, tm: tm, allowedOrigins: allowedOrigins}
}

func (h *Handler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	var upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			if origin == "" {
				return true
			}
			for _, allowedOrigin := range h.allowedOrigins {
				if origin == allowedOrigin {
					return true
				}
			}
			return false
		},
	}

	courseIDStr := r.PathValue("courseID")
	courseID, err := uuid.Parse(courseIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	token := r.URL.Query().Get("token")
	if token == "" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	claims, err := h.tm.ValidateToken(token)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	allowed, err := h.repo.CanAccessCourse(r.Context(), courseID, claims.UserID)
	if err != nil {
		http.Error(w, "failed to verify course access", http.StatusInternalServerError)
		return
	}
	if !allowed {
		http.Error(w, "only course participants can access this chat", http.StatusForbidden)
		return
	}

	email, err := h.repo.GetUserEmail(r.Context(), claims.UserID)
	if err != nil {
		http.Error(w, "user not found", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}

	client := &Client{
		hub:       h.hub,
		conn:      conn,
		send:      make(chan *SocketEvent, 32),
		courseID:  courseID,
		userID:    claims.UserID,
		userEmail: email,
		repo:      h.repo,
	}

	h.hub.register <- client
	go client.WritePump()
	client.ReadPump()
}

func (h *Handler) GetHistory(w http.ResponseWriter, r *http.Request) {
	courseIDStr := r.PathValue("courseID")
	courseID, err := uuid.Parse(courseIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	allowed, err := h.repo.CanAccessCourse(r.Context(), courseID, userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if !allowed {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]string{"error": "only course participants can access this chat"})
		return
	}

	msgs, err := h.repo.GetMessagesByCourseID(r.Context(), courseID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(msgs)
}
