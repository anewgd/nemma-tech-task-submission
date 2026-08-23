package matching_test

import (
	"testing"
	"time"

	"github.com/anewgd/lostfound/internal/matching"
	"github.com/anewgd/lostfound/internal/reports"
)

// baseTime is a fixed reference point for all time-based tests.
var baseTime = time.Date(2026, 8, 17, 14, 0, 0, 0, time.UTC)

// makeReport is a helper to create a minimal report for testing.
func makeReport(t reports.ReportType, category, location, color string, occurredAt time.Time) reports.Report {
	r := reports.Report{
		ID:         "00000000-0000-0000-0000-000000000001",
		Type:       t,
		Title:      "Test item",
		Category:   category,
		Location:   location,
		OccurredAt: occurredAt,
	}
	if color != "" {
		r.Color = &color
	}
	return r
}

// makeReportWithText creates a report with title and description.
func makeReportWithText(t reports.ReportType, title, desc, category, location, color string, occurredAt time.Time) reports.Report {
	r := reports.Report{
		ID:         "00000000-0000-0000-0000-000000000002",
		Type:       t,
		Title:      title,
		Category:   category,
		Location:   location,
		OccurredAt: occurredAt,
	}
	if desc != "" {
		r.Description = &desc
	}
	if color != "" {
		r.Color = &color
	}
	return r
}

// TestStrongMatch verifies that a backpack lost at the library and found nearby
// 4 hours later scores >= 0.80.
func TestStrongMatch(t *testing.T) {
	lost := makeReportWithText(
		reports.ReportTypeLost,
		"Black backpack",
		"Black backpack containing a laptop charger",
		"backpack", "library", "black",
		baseTime,
	)
	found := makeReportWithText(
		reports.ReportTypeFound,
		"Dark backpack",
		"Dark backpack found near library entrance",
		"backpack", "library entrance", "dark",
		baseTime.Add(4*time.Hour),
	)

	// Use simulated pg_trgm scores (title similarity ~0.5, text similarity ~0.6).
	signals := matching.Score(lost, found, 0.5, 0.6)
	total := matching.WeightedTotal(signals)

	if total < 0.80 {
		t.Errorf("strong match: expected score >= 0.80, got %.4f (signals: %+v)", total, signals)
	}
	if matching.Classify(total) != "strong" {
		t.Errorf("expected confidence 'strong', got %q", matching.Classify(total))
	}
}

// TestWeakOrNonMatch verifies that when location is different, time is far away,
// and text similarity is low, the score falls below the minimum threshold.
//
// Scenario: "black backpack" lost at the library on Monday, but the found report
// is for a different item at a football field two weeks later with low text similarity.
// Even though category and color match, location=0.0 and time=0.0 should bring
// the score below 0.40.
func TestWeakOrNonMatch(t *testing.T) {
	lost := makeReport(reports.ReportTypeLost, "backpack", "library", "black", baseTime)
	// Different location, different colors, far in the future, low text similarity.
	found := makeReport(reports.ReportTypeFound, "backpack", "football field", "red", baseTime.Add(14*24*time.Hour))

	// Use low text similarity (0.05) to simulate a different description.
	signals := matching.Score(lost, found, 0.05, 0.05)
	total := matching.WeightedTotal(signals)

	// category=1.0×0.25 + location=0.0×0.20 + color=0.0×0.15 + time=0.0×0.10 + text=0.05×0.30 = 0.265
	if total >= matching.MinMatchScore {
		t.Errorf("weak/non-match: expected score < %.2f, got %.4f (signals: %+v)", matching.MinMatchScore, total, signals)
	}
}

// TestDifferentCategories verifies that different categories significantly
// reduce the score compared to matching categories.
func TestDifferentCategories(t *testing.T) {
	lost := makeReport(reports.ReportTypeLost, "backpack", "library", "black", baseTime)

	sameCategory := makeReport(reports.ReportTypeFound, "backpack", "library", "black", baseTime.Add(4*time.Hour))
	diffCategory := makeReport(reports.ReportTypeFound, "wallet", "library", "black", baseTime.Add(4*time.Hour))

	sameSig := matching.Score(lost, sameCategory, 0.6, 0.6)
	diffSig := matching.Score(lost, diffCategory, 0.6, 0.6)

	sameTotal := matching.WeightedTotal(sameSig)
	diffTotal := matching.WeightedTotal(diffSig)

	if diffTotal >= sameTotal {
		t.Errorf("different category should score lower: same=%.4f, diff=%.4f", sameTotal, diffTotal)
	}

	// The category weight is 0.25, so the difference should be at least 0.20.
	if sameTotal-diffTotal < 0.20 {
		t.Errorf("category difference should be at least 0.20: same=%.4f, diff=%.4f", sameTotal, diffTotal)
	}
}

// TestPartialLocationMatch verifies that "library" and "library entrance" score
// higher than two completely different locations.
func TestPartialLocationMatch(t *testing.T) {
	lost := makeReport(reports.ReportTypeLost, "backpack", "library", "black", baseTime)

	partialLoc := makeReport(reports.ReportTypeFound, "backpack", "library entrance", "black", baseTime.Add(4*time.Hour))
	diffLoc := makeReport(reports.ReportTypeFound, "backpack", "football field", "black", baseTime.Add(4*time.Hour))

	partialSig := matching.Score(lost, partialLoc, 0.6, 0.6)
	diffSig := matching.Score(lost, diffLoc, 0.6, 0.6)

	if partialSig.Location <= 0 {
		t.Errorf("partial location should score > 0, got %.2f", partialSig.Location)
	}
	if partialSig.Location <= diffSig.Location {
		t.Errorf("partial location (%.2f) should score higher than different location (%.2f)",
			partialSig.Location, diffSig.Location)
	}
}

// TestColorSynonyms verifies that black and dark are treated as equivalent.
func TestColorSynonyms(t *testing.T) {
	tests := []struct {
		name          string
		colorA        string
		colorB        string
		expectedScore float64
	}{
		{"black vs dark", "black", "dark", 1.0},
		{"gray vs grey", "gray", "grey", 1.0},
		{"blue vs navy", "blue", "navy", 1.0},
		{"black vs blue", "black", "blue", 0.0},
		{"red vs green", "red", "green", 0.0},
		{"same color", "black", "black", 1.0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lost := makeReport(reports.ReportTypeLost, "backpack", "library", tc.colorA, baseTime)
			found := makeReport(reports.ReportTypeFound, "backpack", "library", tc.colorB, baseTime.Add(1*time.Hour))
			sig := matching.Score(lost, found, 0.5, 0.5)
			if sig.Color != tc.expectedScore {
				t.Errorf("color %q vs %q: expected %.1f, got %.2f", tc.colorA, tc.colorB, tc.expectedScore, sig.Color)
			}
		})
	}
}

// TestMissingOptionalFields ensures the scorer does not panic or error when
// optional fields (color, description) are absent.
func TestMissingOptionalFields(t *testing.T) {
	// No color, no description on either side.
	lost := makeReport(reports.ReportTypeLost, "backpack", "library", "", baseTime)
	found := makeReport(reports.ReportTypeFound, "backpack", "library", "", baseTime.Add(2*time.Hour))

	// Should not panic.
	signals := matching.Score(lost, found, 0.4, 0.4)
	total := matching.WeightedTotal(signals)

	if total < 0 || total > 1.01 {
		t.Errorf("score with missing fields out of range: %.4f", total)
	}

	// Missing color should contribute 0 to color signal.
	if signals.Color != 0.0 {
		t.Errorf("missing color should contribute 0, got %.2f", signals.Color)
	}
}

// TestTimeScoringDirection verifies that direction-aware time scoring
// gives higher scores when found is after lost.
func TestTimeScoringDirection(t *testing.T) {
	tests := []struct {
		name          string
		deltaHours    float64
		minScore      float64
		maxScore      float64
	}{
		{"same hour",          1,    1.0, 1.0},
		{"4 hours after",      4,    1.0, 1.0},
		{"12 hours after",     12,   0.8, 0.8},
		{"2 days after",       48,   0.5, 0.5},
		{"5 days after",       120,  0.2, 0.2},
		{"10 days after",      240,  0.0, 0.0},
		{"3 hours before",     -3,   0.5, 0.5},
		{"12 hours before",    -12,  0.2, 0.2},
		{"2 days before",      -48,  0.0, 0.0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lost := makeReport(reports.ReportTypeLost, "backpack", "library", "black", baseTime)
			found := makeReport(reports.ReportTypeFound, "backpack", "library", "black",
				baseTime.Add(time.Duration(tc.deltaHours*float64(time.Hour))))

			sig := matching.Score(lost, found, 0.5, 0.5)

			if sig.Time < tc.minScore-0.001 || sig.Time > tc.maxScore+0.001 {
				t.Errorf("delta %.0fh: expected time score in [%.1f, %.1f], got %.2f",
					tc.deltaHours, tc.minScore, tc.maxScore, sig.Time)
			}
		})
	}
}

// TestDirectionality verifies that lost reports only match found reports
// and vice versa (enforced at the repository level, but we test scoring
// does not flip types).
func TestDirectionality(t *testing.T) {
	lost := makeReport(reports.ReportTypeLost, "backpack", "library", "black", baseTime)
	found := makeReport(reports.ReportTypeFound, "backpack", "library", "black", baseTime.Add(4*time.Hour))

	// Score a lost against a found — time delta should be positive (found after lost).
	sig := matching.Score(lost, found, 0.6, 0.6)
	if sig.TimeDeltaHours <= 0 {
		t.Errorf("lost vs found: expected positive time delta, got %.2f", sig.TimeDeltaHours)
	}

	// Score a found against a lost — time delta should also be positive (same pair).
	sig2 := matching.Score(found, lost, 0.6, 0.6)
	if sig2.TimeDeltaHours <= 0 {
		t.Errorf("found vs lost: expected positive time delta, got %.2f", sig2.TimeDeltaHours)
	}

	// The scores should be identical regardless of which is the "source".
	total1 := matching.WeightedTotal(sig)
	total2 := matching.WeightedTotal(sig2)
	if total1 != total2 {
		t.Errorf("score should be symmetric: lost-vs-found=%.4f, found-vs-lost=%.4f", total1, total2)
	}
}

// TestThresholdFiltering verifies that the minimum score threshold is correct.
func TestThresholdFiltering(t *testing.T) {
	if matching.MinMatchScore != 0.40 {
		t.Errorf("MinMatchScore should be 0.40, got %.2f", matching.MinMatchScore)
	}

	// A report with all-zero signals should score 0 and be below threshold.
	lost := makeReport(reports.ReportTypeLost, "backpack", "library", "black", baseTime)
	found := makeReport(reports.ReportTypeFound, "wallet", "football field", "red",
		baseTime.Add(-30*24*time.Hour))

	sig := matching.Score(lost, found, 0.0, 0.0)
	total := matching.WeightedTotal(sig)

	if total >= matching.MinMatchScore {
		t.Errorf("all-zero signals should score < %.2f, got %.4f", matching.MinMatchScore, total)
	}
}

// TestClassify verifies the confidence classification thresholds.
func TestClassify(t *testing.T) {
	tests := []struct {
		score    float64
		expected string
	}{
		{0.95, "strong"},
		{0.80, "strong"},
		{0.79, "possible"},
		{0.60, "possible"},
		{0.59, "weak"},
		{0.40, "weak"},
	}

	for _, tc := range tests {
		got := matching.Classify(tc.score)
		if got != tc.expected {
			t.Errorf("Classify(%.2f) = %q, want %q", tc.score, got, tc.expected)
		}
	}
}

// TestOtherCategoryScoresZero verifies that "other" category contributes 0
// even when both reports share it.
func TestOtherCategoryScoresZero(t *testing.T) {
	lost := makeReport(reports.ReportTypeLost, "other", "library", "black", baseTime)
	found := makeReport(reports.ReportTypeFound, "other", "library", "black", baseTime.Add(2*time.Hour))

	sig := matching.Score(lost, found, 0.5, 0.5)
	if sig.Category != 0.0 {
		t.Errorf("'other' category should score 0, got %.2f", sig.Category)
	}
}
