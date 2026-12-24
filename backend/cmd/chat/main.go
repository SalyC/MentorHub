package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/SalyC/mentorhub/backend/internal/auth"
	"github.com/SalyC/mentorhub/backend/internal/chat"
	"github.com/SalyC/mentorhub/backend/internal/config"
	"github.com/SalyC/mentorhub/backend/internal/course"
	"github.com/SalyC/mentorhub/backend/internal/db"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("cfg load failed: %v", err)
	}
	ctx := context.Background()
	addr := fmt.Sprintf(":%d", cfg.App.ChatPort)

	dbConn, err := db.New(ctx, cfg.DB)
	if err != nil {
		log.Fatalf("db load failed: %v", err)
	}
	defer dbConn.Close()

	tm := auth.NewTokenManager(cfg.JWT.Secret, cfg.JWT.AccessTTL, cfg.JWT.RefreshTTL)
	userRepo := auth.NewPostgresUserRepository(dbConn)

	hub := chat.NewHub()
	go hub.Run(ctx)
	repo := chat.NewChatRepository(dbConn)
	handler := chat.NewHandler(hub, repo, tm, cfg.App.AllowedOrigins)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /ws/chat/{courseID}", handler.HandleWebSocket)
	mux.Handle(
		"GET /ws/chat/{courseID}/history",
		course.AuthMiddleware(tm, userRepo)(http.HandlerFunc(handler.GetHistory)),
	)

	log.Printf("Starting Chat Service on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
