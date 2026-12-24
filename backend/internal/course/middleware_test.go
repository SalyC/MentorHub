package course

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/SalyC/mentorhub/backend/internal/auth"
	"github.com/google/uuid"
)

func TestAuthMiddlewareSetsStringContextValues(t *testing.T) {
	tokenManager := auth.NewTokenManager("test-secret", time.Minute, time.Hour)
	userID := uuid.New()
	token, _, err := tokenManager.GenerateTokenPair(userID, auth.RoleStudent)
	if err != nil {
		t.Fatalf("GenerateTokenPair() error = %v", err)
	}

	handler := AuthMiddleware(tokenManager)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, ok := r.Context().Value("userID").(uuid.UUID); !ok || got != userID {
			t.Errorf("context userID = (%v, %t), want (%v, true)", got, ok, userID)
		}
		if got, ok := r.Context().Value("userRole").(auth.Role); !ok || got != auth.RoleStudent {
			t.Errorf("context userRole = (%v, %t), want (%v, true)", got, ok, auth.RoleStudent)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	request := httptest.NewRequest(http.MethodGet, "/auth/telegram/link", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
}
