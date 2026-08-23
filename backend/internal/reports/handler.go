package reports

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// MatchFinder is the interface for finding matches for a report.
// This keeps the handler package free from a direct import of the matching package.
type MatchFinder interface {
	FindMatches(ctx context.Context, reportID string) (interface{}, error)
}

// ReportService is the interface the handler uses to interact with reports.
// Accepting an interface keeps the handler testable without a real database.
type ReportService interface {
	Create(ctx context.Context, req *CreateReportRequest) (Report, *ValidationError, error)
	List(ctx context.Context, reportType string) ([]Report, error)
	GetByID(ctx context.Context, id string) (Report, error)
}

// Handler handles HTTP requests for reports and matches.
type Handler struct {
	service     ReportService
	matchFinder MatchFinder
}

// NewHandler creates a new Handler.
func NewHandler(service ReportService, matchFinder MatchFinder) *Handler {
	return &Handler{
		service:     service,
		matchFinder: matchFinder,
	}
}

// CreateReport handles POST /api/reports.
func (h *Handler) CreateReport(w http.ResponseWriter, r *http.Request) {
	var req CreateReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, NewAPIError("invalid JSON body"))
		return
	}

	rep, ve, err := h.service.Create(r.Context(), &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, NewAPIError("failed to create report"))
		return
	}
	if ve != nil {
		respondError(w, http.StatusBadRequest, NewValidationAPIError(ve))
		return
	}

	respondJSON(w, http.StatusCreated, rep)
}

// ListReports handles GET /api/reports.
func (h *Handler) ListReports(w http.ResponseWriter, r *http.Request) {
	reportType := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("type")))
	if reportType != "" && reportType != "lost" && reportType != "found" {
		respondError(w, http.StatusBadRequest, NewAPIError("type must be 'lost' or 'found'"))
		return
	}

	reps, err := h.service.List(r.Context(), reportType)
	if err != nil {
		respondError(w, http.StatusInternalServerError, NewAPIError("failed to list reports"))
		return
	}

	if reps == nil {
		reps = []Report{}
	}

	respondJSON(w, http.StatusOK, ListResponse{Reports: reps})
}

// GetReport handles GET /api/reports/{id}.
func (h *Handler) GetReport(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !isValidUUID(id) {
		respondError(w, http.StatusBadRequest, NewAPIError("invalid report ID"))
		return
	}

	rep, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			respondError(w, http.StatusNotFound, NewAPIError("report not found"))
			return
		}
		respondError(w, http.StatusInternalServerError, NewAPIError("failed to get report"))
		return
	}

	respondJSON(w, http.StatusOK, rep)
}

// GetMatches handles GET /api/reports/{id}/matches.
func (h *Handler) GetMatches(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !isValidUUID(id) {
		respondError(w, http.StatusBadRequest, NewAPIError("invalid report ID"))
		return
	}

	// Verify the report exists so we can return a proper 404.
	if _, err := h.service.GetByID(r.Context(), id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			respondError(w, http.StatusNotFound, NewAPIError("report not found"))
			return
		}
		respondError(w, http.StatusInternalServerError, NewAPIError("failed to get report"))
		return
	}

	matches, err := h.matchFinder.FindMatches(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, NewAPIError("failed to find matches"))
		return
	}

	respondJSON(w, http.StatusOK, matches)
}

// respondJSON writes a JSON response with the given status code.
func respondJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// respondError writes a JSON error response.
func respondError(w http.ResponseWriter, status int, body APIError) {
	respondJSON(w, status, body)
}

// isValidUUID returns true if s is a valid UUID string.
func isValidUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}
