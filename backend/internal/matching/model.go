package matching

import "github.com/anewgd/lostfound/internal/reports"

// Match is the result of comparing one report against a candidate.
type Match struct {
	Score      float64        `json:"score"`
	Confidence string         `json:"confidence"`
	Reasons    []string       `json:"reasons"`
	Report     reports.Report `json:"report"`
}

// MatchesResponse is the API response for GET /api/reports/{id}/matches.
type MatchesResponse struct {
	Matches []Match `json:"matches"`
}

// SignalScores holds the individual signal scores before weighting.
// Used both for the final weighted sum and for generating reasons.
type SignalScores struct {
	Text     float64
	Category float64
	Location float64
	Color    float64
	Time     float64

	// Human-readable context for reason generation.
	SourceCategory string
	CandCategory   string
	SourceLocation string
	CandLocation   string
	SourceColor    string
	CandColor      string
	TimeDeltaHours float64 // positive = found after lost, negative = found before lost
}
