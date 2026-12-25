package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/mantrastra-567/skillforge-lms/config"
	"github.com/mantrastra-567/skillforge-lms/handlers"
	"github.com/mantrastra-567/skillforge-lms/middleware"
	"github.com/mantrastra-567/skillforge-lms/seed"
)

func main() {
	cfg := config.Load()
	if err := config.ConnectDB(); err != nil {
		log.Fatalf("[SETUP ERROR] %v", err)
	}
	_ = config.ConnectRedis()

	seedCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	if err := seed.EnsureSeeded(seedCtx, config.MongoDB); err != nil {
		log.Printf("[Seed] Warning: %v", err)
	}
	cancel()

	_ = os.MkdirAll("uploads", 0755)

	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	r.Handle("/samples/*", http.StripPrefix("/samples/", http.FileServer(http.Dir("assets/samples"))))
	r.Handle("/uploads/*", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))

	r.Get("/api/health", handlers.Health)
	r.Post("/api/auth/register", handlers.Register)
	r.Post("/api/auth/login", handlers.Login)
	r.Post("/api/upload", handlers.UploadImage)

	r.Get("/api/courses", handlers.ListItems)
	r.Get("/api/courses/trending", handlers.GetTrending)
	r.Get("/api/courses/{id}", handlers.GetItem)

	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Get("/api/auth/me", handlers.GetMe)
		r.Post("/api/enrollments", handlers.CreateRecord)
		r.Get("/api/enrollments/my", handlers.ListMyRecords)
		r.Get("/api/enrollments/{id}", handlers.GetRecordByID)
		r.Put("/api/enrollments/{id}/cancel", handlers.CancelRecord)
		r.Post("/api/enrollments/{id}/complete-lesson", handlers.CompleteLesson)
		r.Post("/api/enrollments/{id}/quiz", handlers.SubmitLessonQuiz)

		r.With(middleware.AdminOnly).Get("/api/admin/stats", handlers.AdminStats)
		r.With(middleware.AdminOnly).Post("/api/courses", handlers.CreateItem)
		r.With(middleware.AdminOnly).Put("/api/courses/{id}", handlers.UpdateItem)
		r.With(middleware.AdminOnly).Delete("/api/courses/{id}", handlers.DeleteItem)
		r.With(middleware.AdminOnly).Get("/api/admin/records", handlers.AdminListRecords)
		r.With(middleware.AdminOnly).Put("/api/enrollments/{id}/status", handlers.UpdateRecordStatus)
		r.With(middleware.AdminOnly).Get("/api/admin/users", handlers.ListAdminUsers)
		r.With(middleware.AdminOnly).Post("/api/admin/users/{id}/reset-password", handlers.ResetUserPassword)
		r.With(middleware.AdminOnly).Get("/api/admin/audit", handlers.GetAuditLogs)
		r.With(middleware.SuperAdminOnly).Post("/api/admin/admins", handlers.CreateAdminUser)
		r.With(middleware.SuperAdminOnly).Delete("/api/admin/admins/{id}", handlers.DeleteAdminUser)
	})

	log.Printf("SkillForge API listening on http://localhost:%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}