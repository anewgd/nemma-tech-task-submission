package matching_test

import (
	"strings"
	"testing"

	"github.com/anewgd/lostfound/internal/matching"
)

// ----------------------------------------------------------------------------
// GenerateReasons unit tests
// All tests verify that reason text is derived from the same signal values
// used for scoring (i.e. reasons cannot contradict the score).
// ----------------------------------------------------------------------------

func TestReasons_SameCategory(t *testing.T) {
	sig := matching.SignalScores{
		Category:       1.0,
		SourceCategory: "backpack",
		CandCategory:   "backpack",
	}
	reasons := matching.GenerateReasons(sig)
	assertContains(t, reasons, "Same category: backpack")
}

func TestReasons_DifferentCategory(t *testing.T) {
	sig := matching.SignalScores{
		Category:       0.0,
		SourceCategory: "backpack",
		CandCategory:   "wallet",
	}
	reasons := matching.GenerateReasons(sig)
	assertContains(t, reasons, "Different categories: backpack / wallet")
}

func TestReasons_OtherCategory(t *testing.T) {
	sig := matching.SignalScores{
		Category:       0.0,
		SourceCategory: "other",
		CandCategory:   "other",
	}
	reasons := matching.GenerateReasons(sig)
	assertContainsSubstring(t, reasons, "other")
}

func TestReasons_SameLocation(t *testing.T) {
	sig := matching.SignalScores{
		Location:       1.0,
		SourceLocation: "library",
		CandLocation:   "library",
	}
	reasons := matching.GenerateReasons(sig)
	assertContains(t, reasons, "Same location: library")
}

func TestReasons_PartialLocation(t *testing.T) {
	sig := matching.SignalScores{
		Location:       0.8,
		SourceLocation: "library",
		CandLocation:   "library entrance",
	}
	reasons := matching.GenerateReasons(sig)
	assertContainsSubstring(t, reasons, "overlaps")
}

func TestReasons_DifferentLocation(t *testing.T) {
	sig := matching.SignalScores{
		Location:       0.0,
		SourceLocation: "library",
		CandLocation:   "football field",
	}
	reasons := matching.GenerateReasons(sig)
	assertContainsSubstring(t, reasons, "Different locations")
}

func TestReasons_SameColor(t *testing.T) {
	sig := matching.SignalScores{
		Color:       1.0,
		SourceColor: "black",
		CandColor:   "black",
	}
	reasons := matching.GenerateReasons(sig)
	assertContainsSubstring(t, reasons, "Same color: black")
}

func TestReasons_SynonymColor(t *testing.T) {
	sig := matching.SignalScores{
		Color:       1.0,
		SourceColor: "black",
		CandColor:   "dark",
	}
	reasons := matching.GenerateReasons(sig)
	assertContainsSubstring(t, reasons, "Similar color")
}

func TestReasons_MissingColor(t *testing.T) {
	sig := matching.SignalScores{
		Color:       0.0,
		SourceColor: "",
		CandColor:   "",
	}
	reasons := matching.GenerateReasons(sig)
	// Missing color should be omitted from reasons entirely, not shown as "Different"
	for _, r := range reasons {
		if strings.Contains(strings.ToLower(r), "color") {
			t.Errorf("missing color should not appear in reasons, got: %q", r)
		}
	}
}

func TestReasons_HighTextSimilarity(t *testing.T) {
	sig := matching.SignalScores{Text: 0.75}
	reasons := matching.GenerateReasons(sig)
	assertContainsSubstring(t, reasons, "highly similar")
}

func TestReasons_MediumTextSimilarity(t *testing.T) {
	sig := matching.SignalScores{Text: 0.40}
	reasons := matching.GenerateReasons(sig)
	assertContainsSubstring(t, reasons, "somewhat similar")
}

func TestReasons_LowTextSimilarity(t *testing.T) {
	sig := matching.SignalScores{Text: 0.15}
	reasons := matching.GenerateReasons(sig)
	assertContainsSubstring(t, reasons, "overlap")
}

func TestReasons_TimeFoundAfter(t *testing.T) {
	sig := matching.SignalScores{Time: 1.0, TimeDeltaHours: 4}
	reasons := matching.GenerateReasons(sig)
	assertContainsSubstring(t, reasons, "after")
}

func TestReasons_TimeFoundBefore(t *testing.T) {
	sig := matching.SignalScores{Time: 0.5, TimeDeltaHours: -3}
	reasons := matching.GenerateReasons(sig)
	assertContainsSubstring(t, reasons, "before")
}

func TestReasons_NeverEmpty(t *testing.T) {
	// Even an all-zero signal set should produce some reasons.
	sig := matching.SignalScores{}
	reasons := matching.GenerateReasons(sig)
	if len(reasons) == 0 {
		t.Error("GenerateReasons should never return an empty slice")
	}
}

// ----------------------------------------------------------------------------
// Helpers
// ----------------------------------------------------------------------------

func assertContains(t *testing.T, reasons []string, want string) {
	t.Helper()
	for _, r := range reasons {
		if r == want {
			return
		}
	}
	t.Errorf("reasons %v do not contain %q", reasons, want)
}

func assertContainsSubstring(t *testing.T, reasons []string, substr string) {
	t.Helper()
	for _, r := range reasons {
		if strings.Contains(r, substr) {
			return
		}
	}
	t.Errorf("no reason in %v contains substring %q", reasons, substr)
}
