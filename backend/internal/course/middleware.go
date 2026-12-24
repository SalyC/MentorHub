package course

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/SalyC/mentorhub/backend/internal/auth"
	"github.com/google/uuid"
)

type contextKey = string

const (
	userIDKey   contextKey = "userID"
	userRoleKey contextKey = "userRole"
)

type authUserLookup interface {
	GetByID(context.Context, uuid.UUID) (*auth.User, error)
}

func AuthMiddleware(tm *auth.TokenManager, userLookups ...authUserLookup) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authorization := r.Header.Get("Authorization")
			if !strings.HasPrefix(authorization, "Bearer ") {
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(ErrorResponse{Error: "missing or invalid authorization header"})
				return
			}
			token := strings.TrimPrefix(authorization, "Bearer ")
			claims, err := tm.ValidateToken(token)
			if err != nil {
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid or expired tokken"})
				return
			}
			role := claims.Role
			if len(userLookups) > 0 {
				user, err := userLookups[0].GetByID(r.Context(), claims.UserID)
				if errors.Is(err, sql.ErrNoRows) || (err == nil && user.IsBlocked) {
					w.WriteHeader(http.StatusUnauthorized)
					json.NewEncoder(w).Encode(ErrorResponse{Error: "account is unavailable"})
					return
				}
				if err != nil {
					http.Error(w, "failed to verify account", http.StatusInternalServerError)
					return
				}
				role = user.Role
			}
			ctx := context.WithValue(r.Context(), userIDKey, claims.UserID)
			ctx = context.WithValue(ctx, userRoleKey, role)
			h.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRoles(roles ...auth.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, ok := r.Context().Value(userRoleKey).(auth.Role)
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			for _, allowedRole := range roles {
				if role == allowedRole {
					next.ServeHTTP(w, r)
					return
				}
			}
			http.Error(w, "forbidden", http.StatusForbidden)
		})
	}
}

func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	userID, ok := ctx.Value(userIDKey).(uuid.UUID)
	return userID, ok
}

func UserRoleFromContext(ctx context.Context) (auth.Role, bool) {
	role, ok := ctx.Value(userRoleKey).(auth.Role)
	return role, ok
}
