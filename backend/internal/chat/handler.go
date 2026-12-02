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
	hub  *Hub
	repo *ChatRepository
	tm   *auth.TokenManager
}

func NewHandler(hub *Hub, repo *ChatRepository, tm *auth.TokenManager) *Handler {
	return &Handler{hub: hub, repo: repo, tm: tm}
}

func (h *Handler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	var upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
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

	email, err := h.repo.GetUserEmail(r.Context(), claims.UserID)
	if err != nil {
		email = "Unknown User"
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}

	client := &Client{
		hub:       h.hub,
		conn:      conn,
		send:      make(chan *Message),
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

	msgs, err := h.repo.GetMessagesByCourseID(r.Context(), courseID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(msgs)
}
