package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/vishal567vicky-ctrl/hireflow-jobs/config"
	"github.com/vishal567vicky-ctrl/hireflow-jobs/handlers"
	"github.com/vishal567vicky-ctrl/hireflow-jobs/middleware"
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

	r.Get("/api/jobs", handlers.ListJobs)
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Post("/api/applications", handlers.CreateApplication)
		r.With(middleware.AdminOnly).Post("/api/jobs", handlers.CreateJob)
		r.With(middleware.AdminOnly).Delete("/api/jobs/{id}", handlers.DeleteJob)
		r.With(middleware.AdminOnly).Put("/api/applications/{id}/status", handlers.UpdateApplicationStatus)
	})

	log.Printf("HireFlow Jobs & ATS API running on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
