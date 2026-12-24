package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/vishal567vicky-ctrl/skillforge-lms/config"
	"github.com/vishal567vicky-ctrl/skillforge-lms/handlers"
	"github.com/vishal567vicky-ctrl/skillforge-lms/middleware"
)

func main() {
	cfg := config.Load()
	if err := config.ConnectDB(); err != nil {
		log.Printf("[DB] Connection warning: %v", err)
	}
	_ = config.ConnectRedis()

	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		handlers.RespondJSON(w, 200, map[string]interface{}{"success": true, "status": "ok"})
	})

	r.Post("/api/auth/register", handlers.Register)
	r.Post("/api/auth/login", handlers.Login)
	r.Post("/api/upload", handlers.UploadImage)

	r.Get("/api/courses", handlers.ListCourses)
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Post("/api/enrollments", handlers.CreateEnrollment)
		r.With(middleware.AdminOnly).Post("/api/courses", handlers.CreateCourse)
		r.With(middleware.AdminOnly).Delete("/api/courses/{id}", handlers.DeleteCourse)
		r.With(middleware.AdminOnly).Put("/api/enrollments/{id}/status", handlers.UpdateEnrollmentStatus)
	})

	log.Printf("SkillForge LMS API running on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
