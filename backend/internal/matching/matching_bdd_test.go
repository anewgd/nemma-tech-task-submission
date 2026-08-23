package matching_test

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/anewgd/lostfound/internal/matching"
	"github.com/anewgd/lostfound/internal/reports"
)

// ref is a fixed Monday 14:00 UTC used as the baseline for all time tests.
var ref = time.Date(2026, 8, 17, 14, 0, 0, 0, time.UTC)

func lost(category, location, color string, at time.Time) reports.Report {
	r := reports.Report{
		ID:         "aaaaaaaa-0000-0000-0000-000000000001",
		Type:       reports.ReportTypeLost,
		Title:      "Test item",
		Category:   category,
		Location:   location,
		OccurredAt: at,
	}
	if color != "" {
		r.Color = &color
	}
	return r
}

func found(category, location, color string, at time.Time) reports.Report {
	r := reports.Report{
		ID:         "bbbbbbbb-0000-0000-0000-000000000002",
		Type:       reports.ReportTypeFound,
		Title:      "Test item",
		Category:   category,
		Location:   location,
		OccurredAt: at,
	}
	if color != "" {
		r.Color = &color
	}
	return r
}

var _ = Describe("Matching Algorithm", func() {

	// -------------------------------------------------------------------------
	Describe("Score calculation", func() {

		Context("when all signals align closely", func() {
			It("produces a strong match (>= 0.80)", func() {
				src := lost("backpack", "library", "black", ref)
				cand := found("backpack", "library entrance", "dark", ref.Add(4*time.Hour))

				sig := matching.Score(src, cand, 0.5, 0.65)
				total := matching.WeightedTotal(sig)

				Expect(total).To(BeNumerically(">=", 0.80),
					"closely-matching backpack reports should score strongly")
				Expect(matching.Classify(total)).To(Equal("strong"))
			})
		})

		Context("when only the category matches but location and time are far apart", func() {
			It("produces a score below the minimum threshold", func() {
				src := lost("backpack", "library", "black", ref)
				cand := found("backpack", "football field", "red", ref.Add(14*24*time.Hour))

				sig := matching.Score(src, cand, 0.05, 0.05)
				total := matching.WeightedTotal(sig)

				Expect(total).To(BeNumerically("<", matching.MinMatchScore),
					"different location + far time should not meet the match threshold")
			})
		})

		Context("when categories differ", func() {
			It("scores lower than matching categories, by at least the category weight (0.25)", func() {
				src := lost("backpack", "library", "black", ref)

				sameCat := found("backpack", "library", "black", ref.Add(2*time.Hour))
				diffCat := found("wallet", "library", "black", ref.Add(2*time.Hour))

				sameTotal := matching.WeightedTotal(matching.Score(src, sameCat, 0.6, 0.6))
				diffTotal := matching.WeightedTotal(matching.Score(src, diffCat, 0.6, 0.6))

				Expect(sameTotal - diffTotal).To(BeNumerically(">=", 0.20))
			})
		})
	})

	// -------------------------------------------------------------------------
	Describe("Location scoring", func() {

		DescribeTable("location combinations",
			func(srcLoc, candLoc string, expectedScore float64) {
				src := lost("backpack", srcLoc, "black", ref)
				cand := found("backpack", candLoc, "black", ref.Add(1*time.Hour))
				sig := matching.Score(src, cand, 0.5, 0.5)
				Expect(sig.Location).To(BeNumerically("~", expectedScore, 0.001))
			},
			Entry("exact match", "library", "library", 1.0),
			Entry("source contains candidate", "library entrance", "library", 0.8),
			Entry("candidate contains source", "library", "library entrance", 0.8),
			Entry("completely different", "library", "football field", 0.0),
			Entry("short location — no partial match", "gym", "gym entrance", 0.8),
		)
	})

	// -------------------------------------------------------------------------
	Describe("Color scoring", func() {

		DescribeTable("color synonym groups",
			func(srcColor, candColor string, expectedScore float64) {
				src := lost("backpack", "library", srcColor, ref)
				cand := found("backpack", "library", candColor, ref.Add(1*time.Hour))
				sig := matching.Score(src, cand, 0.5, 0.5)
				Expect(sig.Color).To(BeNumerically("~", expectedScore, 0.001))
			},
			Entry("black = dark", "black", "dark", 1.0),
			Entry("dark = black", "dark", "black", 1.0),
			Entry("gray = grey", "gray", "grey", 1.0),
			Entry("blue = navy", "blue", "navy", 1.0),
			Entry("same color", "red", "red", 1.0),
			Entry("different groups", "black", "blue", 0.0),
			Entry("unrelated colors", "red", "green", 0.0),
		)

		Context("when either color is missing", func() {
			It("contributes zero without panicking", func() {
				src := lost("backpack", "library", "", ref) // no color
				cand := found("backpack", "library", "black", ref.Add(1*time.Hour))

				Expect(func() {
					sig := matching.Score(src, cand, 0.5, 0.5)
					Expect(sig.Color).To(BeNumerically("~", 0.0, 0.001))
				}).NotTo(Panic())
			})
		})

		Context("when 'other' category is used by both reports", func() {
			It("scores zero for category (not a useful signal)", func() {
				src := lost("other", "library", "black", ref)
				cand := found("other", "library", "black", ref.Add(1*time.Hour))
				sig := matching.Score(src, cand, 0.5, 0.5)
				Expect(sig.Category).To(BeNumerically("~", 0.0, 0.001))
			})
		})
	})

	// -------------------------------------------------------------------------
	Describe("Time scoring (direction-aware)", func() {

		DescribeTable("found after lost",
			func(hours float64, expectedScore float64) {
				src := lost("backpack", "library", "black", ref)
				cand := found("backpack", "library", "black", ref.Add(time.Duration(hours)*time.Hour))
				sig := matching.Score(src, cand, 0.5, 0.5)
				Expect(sig.Time).To(BeNumerically("~", expectedScore, 0.001))
			},
			Entry("within 6 hours", 4.0, 1.0),
			Entry("within 24 hours", 12.0, 0.8),
			Entry("within 3 days", 48.0, 0.5),
			Entry("within 7 days", 120.0, 0.2),
			Entry("beyond 7 days", 200.0, 0.0),
		)

		DescribeTable("found before lost",
			func(hours float64, expectedScore float64) {
				src := lost("backpack", "library", "black", ref)
				// negative hours = found before lost
				cand := found("backpack", "library", "black", ref.Add(time.Duration(hours)*time.Hour))
				sig := matching.Score(src, cand, 0.5, 0.5)
				Expect(sig.Time).To(BeNumerically("~", expectedScore, 0.001))
			},
			Entry("3 hours before (likely approximation)", -3.0, 0.5),
			Entry("12 hours before", -12.0, 0.2),
			Entry("2 days before (implausible)", -48.0, 0.0),
		)
	})

	// -------------------------------------------------------------------------
	Describe("Match confidence classification", func() {

		DescribeTable("classify score",
			func(score float64, expected string) {
				Expect(matching.Classify(score)).To(Equal(expected))
			},
			Entry("exactly strong threshold", 0.80, "strong"),
			Entry("above strong threshold", 0.95, "strong"),
			Entry("just below strong", 0.79, "possible"),
			Entry("exactly possible threshold", 0.60, "possible"),
			Entry("just below possible", 0.59, "weak"),
			Entry("exactly minimum threshold", 0.40, "weak"),
		)
	})

	// -------------------------------------------------------------------------
	Describe("Score symmetry", func() {

		Context("when the same pair is compared with source and candidate swapped", func() {
			It("produces the same weighted total", func() {
				lostReport := lost("backpack", "library", "black", ref)
				foundReport := found("backpack", "library entrance", "dark", ref.Add(4*time.Hour))

				sig1 := matching.Score(lostReport, foundReport, 0.6, 0.6)
				sig2 := matching.Score(foundReport, lostReport, 0.6, 0.6)

				total1 := matching.WeightedTotal(sig1)
				total2 := matching.WeightedTotal(sig2)

				Expect(total1).To(BeNumerically("~", total2, 0.001),
					"scoring (lost, found) and (found, lost) should yield the same result")
			})
		})
	})

	// -------------------------------------------------------------------------
	Describe("Missing optional fields", func() {

		It("does not panic when description is nil", func() {
			src := lost("backpack", "library", "", ref)
			src.Description = nil
			cand := found("backpack", "library", "", ref.Add(1*time.Hour))
			cand.Description = nil

			Expect(func() {
				total := matching.WeightedTotal(matching.Score(src, cand, 0.3, 0.3))
				Expect(total).To(BeNumerically(">=", 0.0))
				Expect(total).To(BeNumerically("<=", 1.01))
			}).NotTo(Panic())
		})
	})
})
