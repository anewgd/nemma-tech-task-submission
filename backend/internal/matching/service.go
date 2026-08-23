package matching

import (
	"context"
	"fmt"
	"sort"

	"github.com/anewgd/lostfound/internal/reports"
)

// reportProvider is the subset of the reports service used by the matching service.
type reportProvider interface {
	GetByID(ctx context.Context, id string) (reports.Report, error)
	GetCandidates(ctx context.Context, source reports.Report) ([]reports.CandidateRow, error)
}

// Service calculates potential matches for a given report.
type Service struct {
	reports reportProvider
}

// NewService creates a new matching Service.
func NewService(reports reportProvider) *Service {
	return &Service{reports: reports}
}

// FindMatches implements the reports.MatchFinder interface.
// It returns (interface{}, error) so the handler package does not need to
// import the matching package (which would create a circular dependency).
func (s *Service) FindMatches(ctx context.Context, reportID string) (interface{}, error) {
	matches, err := s.findMatches(ctx, reportID)
	if err != nil {
		return nil, err
	}
	if matches == nil {
		matches = []Match{}
	}
	return MatchesResponse{Matches: matches}, nil
}

// findMatches performs the actual matching logic and returns typed results.
func (s *Service) findMatches(ctx context.Context, reportID string) ([]Match, error) {
	source, err := s.reports.GetByID(ctx, reportID)
	if err != nil {
		return nil, fmt.Errorf("get source report: %w", err)
	}

	candidates, err := s.reports.GetCandidates(ctx, source)
	if err != nil {
		return nil, fmt.Errorf("get candidates: %w", err)
	}

	var matches []Match
	for _, c := range candidates {
		signals := Score(source, c.Report, c.TitleSimilarity, c.TextSimilarity)
		total := WeightedTotal(signals)

		if total < MinMatchScore {
			continue
		}

		matches = append(matches, Match{
			Score:      roundScore(total),
			Confidence: Classify(total),
			Reasons:    GenerateReasons(signals),
			Report:     c.Report,
		})
	}

	// Sort by score descending.
	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Score > matches[j].Score
	})

	return matches, nil
}

// roundScore rounds a score to 2 decimal places for consistent display.
func roundScore(s float64) float64 {
	return float64(int(s*100+0.5)) / 100
}
