package reports

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/anewgd/lostfound/internal/database/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CandidateRow holds a candidate report along with its pg_trgm similarity
// scores against the source report's text. The final scoring happens in Go.
type CandidateRow struct {
	Report
	TitleSimilarity float64
	TextSimilarity  float64
}

// Repository handles all database operations for reports using sqlc-generated queries.
type Repository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

// NewRepository creates a new Repository backed by sqlc and a pgxpool.Pool.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		pool:    pool,
		queries: sqlc.New(pool),
	}
}

// Insert stores a new report and returns the created record.
func (r *Repository) Insert(ctx context.Context, nr *NormalizedReport) (Report, error) {
	row, err := r.queries.CreateReport(ctx, sqlc.CreateReportParams{
		Type:        sqlc.ReportType(nr.Type),
		Title:       nr.Title,
		Description: ptrToText(nr.Description),
		Category:    nr.Category,
		Color:       ptrToText(nr.Color),
		Location:    nr.Location,
		OccurredAt:  timeToTimestamptz(nr.OccurredAt),
	})
	if err != nil {
		return Report{}, fmt.Errorf("insert report: %w", err)
	}

	return Report{
		ID:          row.ID.String(),
		Type:        ReportType(row.Type),
		Title:       row.Title,
		Description: textToPtr(row.Description),
		Category:    row.Category,
		Color:       textToPtr(row.Color),
		Location:    row.Location,
		OccurredAt:  timestamptzToTime(row.OccurredAt),
		CreatedAt:   timestamptzToTime(row.CreatedAt),
	}, nil
}

// List returns all non-deleted reports. If reportType is non-empty, it filters
// by type.
func (r *Repository) List(ctx context.Context, reportType string) ([]Report, error) {
	if reportType != "" {
		rows, err := r.queries.ListReportsByType(ctx, sqlc.ReportType(reportType))
		if err != nil {
			return nil, fmt.Errorf("list reports by type: %w", err)
		}
		result := make([]Report, len(rows))
		for i, row := range rows {
			result[i] = Report{
				ID:          row.ID.String(),
				Type:        ReportType(row.Type),
				Title:       row.Title,
				Description: textToPtr(row.Description),
				Category:    row.Category,
				Color:       textToPtr(row.Color),
				Location:    row.Location,
				OccurredAt:  timestamptzToTime(row.OccurredAt),
				CreatedAt:   timestamptzToTime(row.CreatedAt),
			}
		}
		return result, nil
	}

	rows, err := r.queries.ListReports(ctx)
	if err != nil {
		return nil, fmt.Errorf("list reports: %w", err)
	}
	result := make([]Report, len(rows))
	for i, row := range rows {
		result[i] = Report{
			ID:          row.ID.String(),
			Type:        ReportType(row.Type),
			Title:       row.Title,
			Description: textToPtr(row.Description),
			Category:    row.Category,
			Color:       textToPtr(row.Color),
			Location:    row.Location,
			OccurredAt:  timestamptzToTime(row.OccurredAt),
			CreatedAt:   timestamptzToTime(row.CreatedAt),
		}
	}
	return result, nil
}

// GetByID returns a single non-deleted report by UUID.
// Returns pgx.ErrNoRows if not found.
func (r *Repository) GetByID(ctx context.Context, id string) (Report, error) {
	parsedUUID, err := uuid.Parse(id)
	if err != nil {
		return Report{}, pgx.ErrNoRows
	}

	row, err := r.queries.GetReportByID(ctx, parsedUUID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Report{}, pgx.ErrNoRows
		}
		return Report{}, fmt.Errorf("get report by id: %w", err)
	}

	return Report{
		ID:          row.ID.String(),
		Type:        ReportType(row.Type),
		Title:       row.Title,
		Description: textToPtr(row.Description),
		Category:    row.Category,
		Color:       textToPtr(row.Color),
		Location:    row.Location,
		OccurredAt:  timestamptzToTime(row.OccurredAt),
		CreatedAt:   timestamptzToTime(row.CreatedAt),
	}, nil
}

// GetCandidates returns candidate reports of the opposite type within the
// direction-aware time window, along with their pg_trgm similarity scores
// against the source report's title and combined text.
func (r *Repository) GetCandidates(ctx context.Context, source Report) ([]CandidateRow, error) {
	var windowStart, windowEnd time.Time

	if source.Type == ReportTypeLost {
		windowStart = source.OccurredAt.Add(-24 * time.Hour)
		windowEnd = source.OccurredAt.Add(7 * 24 * time.Hour)
	} else {
		windowStart = source.OccurredAt.Add(-7 * 24 * time.Hour)
		windowEnd = source.OccurredAt.Add(24 * time.Hour)
	}

	sourceFullText := source.Title
	if source.Description != nil {
		sourceFullText += " " + *source.Description
	}

	rows, err := r.queries.GetCandidates(ctx, sqlc.GetCandidatesParams{
		SourceTitle: source.Title,
		SourceText:  sourceFullText,
		Type:        sqlc.ReportType(source.Type.Opposite()),
		WindowStart: timeToTimestamptz(windowStart),
		WindowEnd:   timeToTimestamptz(windowEnd),
	})
	if err != nil {
		return nil, fmt.Errorf("get candidates: %w", err)
	}

	candidates := make([]CandidateRow, len(rows))
	for i, row := range rows {
		candidates[i] = CandidateRow{
			Report: Report{
				ID:          row.ID.String(),
				Type:        ReportType(row.Type),
				Title:       row.Title,
				Description: textToPtr(row.Description),
				Category:    row.Category,
				Color:       textToPtr(row.Color),
				Location:    row.Location,
				OccurredAt:  timestamptzToTime(row.OccurredAt),
				CreatedAt:   timestamptzToTime(row.CreatedAt),
			},
			TitleSimilarity: row.TitleSim,
			TextSimilarity:  row.TextSim,
		}
	}

	return candidates, nil
}

// IsEmpty returns true if the reports table contains no rows.
func (r *Repository) IsEmpty(ctx context.Context) (bool, error) {
	count, err := r.queries.CountReports(ctx)
	if err != nil {
		return false, fmt.Errorf("count reports: %w", err)
	}
	return count == 0, nil
}

// ----------------------------------------------------------------------------
// Type conversion helpers
// ----------------------------------------------------------------------------

func textToPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func ptrToText(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func timestamptzToTime(t pgtype.Timestamptz) time.Time {
	return t.Time
}

func timeToTimestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}
