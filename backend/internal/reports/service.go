package reports

import (
	"context"
	"fmt"
)

// Service orchestrates report operations on top of the Repository.
// It is intentionally thin — the domain logic lives in the repository and
// matching packages. This layer exists so handlers do not depend directly
// on database types.
type Service struct {
	repo *Repository
}

// NewService creates a new Service.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Create validates, normalizes, and stores a new report.
func (s *Service) Create(ctx context.Context, req *CreateReportRequest) (Report, *ValidationError, error) {
	normalized, ve := req.Validate()
	if ve != nil {
		return Report{}, ve, nil
	}

	rep, err := s.repo.Insert(ctx, normalized)
	if err != nil {
		return Report{}, nil, fmt.Errorf("insert report: %w", err)
	}

	return rep, nil, nil
}

// List returns all non-deleted reports, optionally filtered by type.
func (s *Service) List(ctx context.Context, reportType string) ([]Report, error) {
	return s.repo.List(ctx, reportType)
}

// GetByID returns a single report by UUID.
func (s *Service) GetByID(ctx context.Context, id string) (Report, error) {
	return s.repo.GetByID(ctx, id)
}

// GetCandidates returns candidate reports for the matching algorithm.
func (s *Service) GetCandidates(ctx context.Context, source Report) ([]CandidateRow, error) {
	return s.repo.GetCandidates(ctx, source)
}
