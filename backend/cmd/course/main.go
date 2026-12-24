package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/SalyC/mentorhub/backend/internal/auth"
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
	addr := fmt.Sprintf(":%d", cfg.App.CoursePort)

	dbConn, err := db.New(ctx, cfg.DB)
	if err != nil {
		log.Fatalf("db load failed: %v", err)
	}
	defer dbConn.Close()

	tm := auth.NewTokenManager(cfg.JWT.Secret, cfg.JWT.AccessTTL, cfg.JWT.RefreshTTL)
	userRepo := auth.NewPostgresUserRepository(dbConn)

	repo := course.NewCourseRepository(dbConn)
	svc := course.NewService(repo)
	handler := course.NewHandler(svc)
	mux := http.NewServeMux()

	//TODO:! ЗАЩИЩЕННЫЕ МАРШРУТЫ (онли авторизованные)
	authenticated := course.AuthMiddleware(tm, userRepo)
	mentorOrAdmin := course.RequireRoles(auth.RoleMentor, auth.RoleAdmin)
	student := course.RequireRoles(auth.RoleStudent)
	allRoles := course.RequireRoles(auth.RoleStudent, auth.RoleMentor, auth.RoleAdmin)
	mux.Handle("POST /courses", authenticated(mentorOrAdmin(http.HandlerFunc(handler.CreateCourse))))
	mux.Handle("PUT /courses/{courseID}", authenticated(mentorOrAdmin(http.HandlerFunc(handler.UpdateCourse))))
	mux.Handle("POST /courses/{courseID}/modules", authenticated(mentorOrAdmin(http.HandlerFunc(handler.AddModule))))
	mux.Handle("PUT /courses/{courseID}/modules/{moduleID}", authenticated(mentorOrAdmin(http.HandlerFunc(handler.UpdateModule))))
	mux.Handle("DELETE /courses/{courseID}/modules/{moduleID}", authenticated(mentorOrAdmin(http.HandlerFunc(handler.DeleteModule))))
	mux.Handle("POST /courses/{courseID}/modules/{moduleID}/materials", authenticated(mentorOrAdmin(http.HandlerFunc(handler.UploadMaterial))))
	mux.Handle("GET /courses/{courseID}/modules/{moduleID}/materials", authenticated(allRoles(http.HandlerFunc(handler.GetModuleMaterials))))
	mux.Handle("GET /courses/{courseID}/modules/{moduleID}/materials/{materialID}", authenticated(allRoles(http.HandlerFunc(handler.DownloadMaterial))))
	mux.Handle("PUT /courses/{courseID}/mentor", authenticated(course.RequireRoles(auth.RoleAdmin)(http.HandlerFunc(handler.AssignCourseMentor))))
	mux.Handle("POST /courses/{courseID}/enroll", authenticated(student(http.HandlerFunc(handler.Enroll))))
	mux.Handle("GET /courses/enrollments/mine", authenticated(student(http.HandlerFunc(handler.GetMyEnrollments))))
	mux.Handle("GET /courses/{courseID}/enrollments", authenticated(mentorOrAdmin(http.HandlerFunc(handler.GetCourseEnrollments))))
	mux.Handle("DELETE /courses/{courseID}", authenticated(mentorOrAdmin(http.HandlerFunc(handler.DeleteCourse))))
	mux.Handle("POST /courses/{courseID}/announcements", authenticated(mentorOrAdmin(http.HandlerFunc(handler.CreateAnnouncement))))
	mux.Handle("GET /courses/{courseID}/announcements", authenticated(allRoles(http.HandlerFunc(handler.GetAnnouncements))))

	//TODO:! ПУБЛИЧНЫЕ МАРШРУТЫ (абсолютли все имеют доступ)
	mux.HandleFunc("GET /courses", handler.GetCourses)
	mux.HandleFunc("GET /courses/{courseID}", handler.GetCourseByID)
	mux.HandleFunc("GET /courses/{courseID}/modules", handler.GetModules)

	log.Printf("Starting Course Service on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
