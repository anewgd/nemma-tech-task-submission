// Package matching implements the deterministic weighted scoring algorithm
// used to identify potential matches between lost and found reports.
//
// Weights (centralized here):
//
//	Text similarity   30%
//	Category          25%
//	Location          20%
//	Color             15%
//	Time proximity    10%
//
// Score thresholds:
//
//	>= 0.80  Strong match
//	>= 0.60  Possible match
//	>= 0.40  Weak match
//	<  0.40  Do not show
package matching

import (
	"math"
	"strings"
	"time"

	"github.com/anewgd/lostfound/internal/reports"
)

// Weights — centralized so they can be changed in one place.
const (
	WeightText     = 0.30
	WeightCategory = 0.25
	WeightLocation = 0.20
	WeightColor    = 0.15
	WeightTime     = 0.10
)

// Score thresholds for match classification.
const (
	MinMatchScore     = 0.40
	PossibleThreshold = 0.60
	StrongThreshold   = 0.80
)

// colorSynonyms maps a normalized color to the group it belongs to.
// Colors in the same group are considered equivalent.
// Keep this list small and documented.
var colorSynonyms = map[string]string{
	"black": "black",
	"dark":  "black",
	"gray":  "gray",
	"grey":  "gray",
	"blue":  "blue",
	"navy":  "blue",
}

// Classify returns the confidence label for a score.
func Classify(score float64) string {
	switch {
	case score >= StrongThreshold:
		return "strong"
	case score >= PossibleThreshold:
		return "possible"
	default:
		return "weak"
	}
}

// Score computes the weighted match score and signal breakdown between a
// source report and a candidate.
//
// titleSim and textSim are the pg_trgm similarity values returned by the
// database query. The final weighted score is computed here in Go so all
// business logic is readable and testable without a database.
func Score(source, candidate reports.Report, titleSim, textSim float64) SignalScores {
	s := SignalScores{}

	// --- Text score ---
	// Use the greater of title-only similarity and full text similarity.
	// This prevents a short or different description from drowning out a
	// highly similar title.
	s.Text = math.Max(titleSim, textSim)

	// --- Category score ---
	s.SourceCategory = source.Category
	s.CandCategory = candidate.Category
	s.Category = scoreCategory(source.Category, candidate.Category)

	// --- Location score ---
	s.SourceLocation = source.Location
	s.CandLocation = candidate.Location
	s.Location = scoreLocation(source.Location, candidate.Location)

	// --- Color score ---
	srcColor := ""
	if source.Color != nil {
		srcColor = *source.Color
	}
	candColor := ""
	if candidate.Color != nil {
		candColor = *candidate.Color
	}
	s.SourceColor = srcColor
	s.CandColor = candColor
	s.Color = scoreColor(srcColor, candColor)

	// --- Time score ---
	// delta is positive when the found report is after the lost report.
	// Always compute as found_at - lost_at regardless of which is the source.
	var lostAt, foundAt time.Time
	if source.Type == reports.ReportTypeLost {
		lostAt = source.OccurredAt
		foundAt = candidate.OccurredAt
	} else {
		foundAt = source.OccurredAt
		lostAt = candidate.OccurredAt
	}
	deltaHours := foundAt.Sub(lostAt).Hours()
	s.TimeDeltaHours = deltaHours
	s.Time = scoreTime(deltaHours)

	return s
}

// WeightedTotal computes the final weighted score from signal scores.
func WeightedTotal(s SignalScores) float64 {
	return s.Text*WeightText +
		s.Category*WeightCategory +
		s.Location*WeightLocation +
		s.Color*WeightColor +
		s.Time*WeightTime
}

// scoreCategory returns 1.0 for same normalized category, 0.0 otherwise.
// The "other" category scores 0.0 even when both reports use it, because
// "other" carries no useful matching signal.
func scoreCategory(a, b string) float64 {
	if a == "other" || b == "other" {
		return 0.0
	}
	if a == b {
		return 1.0
	}
	return 0.0
}

// scoreLocation returns:
//
//	1.0 — exact match after normalization
//	0.8 — one location contains the other (and the shorter is >= 3 chars)
//	0.0 — otherwise
func scoreLocation(a, b string) float64 {
	if a == b {
		return 1.0
	}
	// Contains check — only when the shorter string is meaningful.
	shorter, longer := a, b
	if len(a) > len(b) {
		shorter, longer = b, a
	}
	if len(shorter) >= 3 && strings.Contains(longer, shorter) {
		return 0.8
	}
	return 0.0
}

// scoreColor returns 1.0 if the two colors are in the same synonym group,
// 0.0 if either is missing or they are in different groups.
func scoreColor(a, b string) float64 {
	if a == "" || b == "" {
		return 0.0
	}
	groupA, okA := colorSynonyms[a]
	groupB, okB := colorSynonyms[b]
	if !okA || !okB {
		// Fall back to exact match for colors not in the synonym table.
		if a == b {
			return 1.0
		}
		return 0.0
	}
	if groupA == groupB {
		return 1.0
	}
	return 0.0
}

// scoreTime applies direction-aware time scoring.
//
//	deltaHours = found_at - lost_at
//
// Positive delta (found after lost — expected ordering):
//
//	<= 6 hours   → 1.0
//	<= 24 hours  → 0.8
//	<= 3 days    → 0.5
//	<= 7 days    → 0.2
//	>  7 days    → 0.0
//
// Negative delta (found before lost — allows small errors):
//
//	>= -6 hours  → 0.5  (likely timezone/approximation error)
//	>= -24 hours → 0.2
//	<  -24 hours → 0.0
func scoreTime(deltaHours float64) float64 {
	if deltaHours >= 0 {
		switch {
		case deltaHours <= 6:
			return 1.0
		case deltaHours <= 24:
			return 0.8
		case deltaHours <= 72: // 3 days
			return 0.5
		case deltaHours <= 168: // 7 days
			return 0.2
		default:
			return 0.0
		}
	}
	// Found before lost.
	absDelta := -deltaHours
	switch {
	case absDelta <= 6:
		return 0.5
	case absDelta <= 24:
		return 0.2
	default:
		return 0.0
	}
}
