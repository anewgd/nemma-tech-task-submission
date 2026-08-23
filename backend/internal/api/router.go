package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/anewgd/lostfound/internal/matching"
	"github.com/anewgd/lostfound/internal/reports"
)

// NewRouter creates the chi router with all routes and middleware registered.
func NewRouter(reportService *reports.Service, matchService *matching.Service) http.Handler {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	r.Use(corsMiddleware)
	r.Use(jsonContentTypeMiddleware)

	// Health check
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// Report and match handlers
	handler := reports.NewHandler(reportService, matchService)

	r.Route("/api/reports", func(r chi.Router) {
		r.Post("/", handler.CreateReport)
		r.Get("/", handler.ListReports)
		r.Get("/{id}", handler.GetReport)
		r.Get("/{id}/matches", handler.GetMatches)
	})

	return r
}
