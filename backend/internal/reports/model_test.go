package reports

import (
	"strings"
	"testing"
	"time"
)

// ----------------------------------------------------------------------------
// normalizeField unit tests
// ----------------------------------------------------------------------------

func TestNormalizeField(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"already normal", "library", "library"},
		{"trims outer spaces", "  library  ", "library"},
		{"converts to lowercase", "LIBRARY", "library"},
		{"collapses inner spaces", "library  entrance", "library entrance"},
		{"trims and collapses", "  Library   Entrance ", "library entrance"},
		{"empty string", "", ""},
		{"only spaces", "   ", ""},
		{"mixed case with collapse", "  BLACK  ", "black"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := normalizeField(tc.input)
			if got != tc.want {
				t.Errorf("normalizeField(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

// ----------------------------------------------------------------------------
// CreateReportRequest.Validate unit tests
// ----------------------------------------------------------------------------

func validRequest() *CreateReportRequest {
	desc := "A black backpack with a laptop charger"
	color := "black"
	return &CreateReportRequest{
		Type:        "lost",
		Title:       "Black backpack",
		Description: &desc,
		Category:    "backpack",
		Color:       &color,
		Location:    "library",
		OccurredAt:  time.Now().Format(time.RFC3339),
	}
}

func TestValidate_ValidRequest(t *testing.T) {
	req := validRequest()
	normalized, ve := req.Validate()
	if ve != nil {
		t.Fatalf("expected no validation error, got %+v", ve.Details)
	}
	if normalized == nil {
		t.Fatal("expected normalized report, got nil")
	}
	if normalized.Type != ReportTypeLost {
		t.Errorf("type: want %q, got %q", ReportTypeLost, normalized.Type)
	}
	if normalized.Category != "backpack" {
		t.Errorf("category: want %q, got %q", "backpack", normalized.Category)
	}
}

func TestValidate_ValidFoundRequest(t *testing.T) {
	req := validRequest()
	req.Type = "found"
	normalized, ve := req.Validate()
	if ve != nil {
		t.Fatalf("unexpected error: %v", ve.Details)
	}
	if normalized.Type != ReportTypeFound {
		t.Errorf("type: want %q, got %q", ReportTypeFound, normalized.Type)
	}
}

func TestValidate_InvalidType(t *testing.T) {
	req := validRequest()
	req.Type = "misplaced"
	_, ve := req.Validate()
	if ve == nil {
		t.Fatal("expected validation error for invalid type")
	}
	if _, ok := ve.Details["type"]; !ok {
		t.Error("expected 'type' in validation details")
	}
}

func TestValidate_RequiredFields(t *testing.T) {
	tests := []struct {
		name        string
		mutate      func(r *CreateReportRequest)
		expectField string
	}{
		{"missing title", func(r *CreateReportRequest) { r.Title = "" }, "title"},
		{"blank title", func(r *CreateReportRequest) { r.Title = "   " }, "title"},
		{"missing category", func(r *CreateReportRequest) { r.Category = "" }, "category"},
		{"blank category", func(r *CreateReportRequest) { r.Category = "  " }, "category"},
		{"missing location", func(r *CreateReportRequest) { r.Location = "" }, "location"},
		{"blank location", func(r *CreateReportRequest) { r.Location = "   " }, "location"},
		{"missing occurred_at", func(r *CreateReportRequest) { r.OccurredAt = "" }, "occurred_at"},
		{"invalid occurred_at", func(r *CreateReportRequest) { r.OccurredAt = "not-a-date" }, "occurred_at"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := validRequest()
			tc.mutate(req)
			_, ve := req.Validate()
			if ve == nil {
				t.Fatalf("expected validation error for field %q", tc.expectField)
			}
			if _, ok := ve.Details[tc.expectField]; !ok {
				t.Errorf("expected field %q in validation errors, got %v", tc.expectField, ve.Details)
			}
		})
	}
}

func TestValidate_NormalizesCategory(t *testing.T) {
	req := validRequest()
	req.Category = "  BACKPACK  "
	normalized, ve := req.Validate()
	if ve != nil {
		t.Fatalf("unexpected error: %v", ve)
	}
	if normalized.Category != "backpack" {
		t.Errorf("expected normalized category %q, got %q", "backpack", normalized.Category)
	}
}

func TestValidate_NormalizesLocation(t *testing.T) {
	req := validRequest()
	req.Location = "  Library   Entrance  "
	normalized, ve := req.Validate()
	if ve != nil {
		t.Fatalf("unexpected error: %v", ve)
	}
	if normalized.Location != "library entrance" {
		t.Errorf("expected normalized location %q, got %q", "library entrance", normalized.Location)
	}
}

func TestValidate_NormalizesColor(t *testing.T) {
	req := validRequest()
	c := "  DARK  "
	req.Color = &c
	normalized, ve := req.Validate()
	if ve != nil {
		t.Fatalf("unexpected error: %v", ve)
	}
	if normalized.Color == nil || *normalized.Color != "dark" {
		t.Errorf("expected normalized color %q, got %v", "dark", normalized.Color)
	}
}

func TestValidate_OptionalFieldsAbsent(t *testing.T) {
	req := validRequest()
	req.Description = nil
	req.Color = nil
	normalized, ve := req.Validate()
	if ve != nil {
		t.Fatalf("unexpected error: %v", ve)
	}
	if normalized.Description != nil {
		t.Error("expected description to be nil")
	}
	if normalized.Color != nil {
		t.Error("expected color to be nil")
	}
}

func TestValidate_TitleLengthLimit(t *testing.T) {
	req := validRequest()
	req.Title = strings.Repeat("a", 201)
	_, ve := req.Validate()
	if ve == nil {
		t.Fatal("expected validation error for title > 200 chars")
	}
	if _, ok := ve.Details["title"]; !ok {
		t.Error("expected 'title' in validation details")
	}
}

func TestValidate_TypeCaseInsensitive(t *testing.T) {
	for _, raw := range []string{"Lost", "LOST", "lost", "Found", "FOUND", "found"} {
		req := validRequest()
		req.Type = raw
		normalized, ve := req.Validate()
		if ve != nil {
			t.Errorf("type %q: unexpected error: %v", raw, ve.Details)
			continue
		}
		expected := ReportType(strings.ToLower(raw))
		if normalized.Type != expected {
			t.Errorf("type %q: want %q, got %q", raw, expected, normalized.Type)
		}
	}
}

func TestReportTypeOpposite(t *testing.T) {
	if ReportTypeLost.Opposite() != ReportTypeFound {
		t.Errorf("lost.Opposite() should be found")
	}
	if ReportTypeFound.Opposite() != ReportTypeLost {
		t.Errorf("found.Opposite() should be lost")
	}
}
