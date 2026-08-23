package matching

import (
	"fmt"
	"math"
	"strings"
)

// GenerateReasons produces human-readable match explanations from a
// SignalScores value. The reasons are derived from the same signals used to
// compute the weighted score, so they cannot contradict it.
func GenerateReasons(s SignalScores) []string {
	var reasons []string

	// Category reason.
	reasons = append(reasons, categoryReason(s))

	// Location reason.
	reasons = append(reasons, locationReason(s))

	// Color reason.
	if r := colorReason(s); r != "" {
		reasons = append(reasons, r)
	}

	// Time reason.
	reasons = append(reasons, timeReason(s))

	// Text reason.
	reasons = append(reasons, textReason(s))

	// Remove empty strings (defensive — should not occur).
	var filtered []string
	for _, r := range reasons {
		if strings.TrimSpace(r) != "" {
			filtered = append(filtered, r)
		}
	}
	return filtered
}

func categoryReason(s SignalScores) string {
	if s.Category == 1.0 {
		return fmt.Sprintf("Same category: %s", s.SourceCategory)
	}
	if s.SourceCategory == "other" || s.CandCategory == "other" {
		return "Category is 'other' — not used as a matching signal"
	}
	return fmt.Sprintf("Different categories: %s / %s", s.SourceCategory, s.CandCategory)
}

func locationReason(s SignalScores) string {
	switch s.Location {
	case 1.0:
		return fmt.Sprintf("Same location: %s", s.SourceLocation)
	case 0.8:
		return fmt.Sprintf("Location overlaps: %s / %s", s.SourceLocation, s.CandLocation)
	default:
		return fmt.Sprintf("Different locations: %s / %s", s.SourceLocation, s.CandLocation)
	}
}

func colorReason(s SignalScores) string {
	if s.SourceColor == "" || s.CandColor == "" {
		return "" // Missing color — omit from reasons rather than confuse the user.
	}
	if s.Color == 1.0 {
		if s.SourceColor == s.CandColor {
			return fmt.Sprintf("Same color: %s", s.SourceColor)
		}
		return fmt.Sprintf("Similar color: %s / %s", s.SourceColor, s.CandColor)
	}
	return fmt.Sprintf("Different colors: %s / %s", s.SourceColor, s.CandColor)
}

func timeReason(s SignalScores) string {
	delta := s.TimeDeltaHours
	absH := math.Abs(delta)

	if delta >= 0 {
		// Found after lost — normal ordering.
		switch {
		case absH < 1:
			return "Found within the same hour as reported lost"
		case absH <= 6:
			return fmt.Sprintf("Found %.0f hour(s) after reported lost", absH)
		case absH <= 24:
			return fmt.Sprintf("Found %.0f hour(s) after reported lost", absH)
		case absH <= 72:
			days := absH / 24
			return fmt.Sprintf("Found %.0f day(s) after reported lost", days)
		case absH <= 168:
			days := absH / 24
			return fmt.Sprintf("Found %.0f day(s) after reported lost — time score reduced", days)
		default:
			days := absH / 24
			return fmt.Sprintf("Found %.0f day(s) after reported lost — too far apart", days)
		}
	}

	// Found before lost — unusual.
	switch {
	case absH <= 6:
		return fmt.Sprintf("Found %.0f hour(s) before the lost report time — may be an approximation", absH)
	case absH <= 24:
		return fmt.Sprintf("Found %.0f hour(s) before the lost report — time score reduced", absH)
	default:
		days := absH / 24
		return fmt.Sprintf("Found %.0f day(s) before the lost report — time direction is implausible", days)
	}
}

func textReason(s SignalScores) string {
	switch {
	case s.Text >= 0.60:
		return "Title/description text is highly similar"
	case s.Text >= 0.30:
		return "Title/description text is somewhat similar"
	case s.Text > 0.10:
		return "Some text overlap exists"
	default:
		return "Little or no text similarity"
	}
}
