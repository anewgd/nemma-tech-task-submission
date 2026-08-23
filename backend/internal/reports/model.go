package reports

import (
	"errors"
	"strings"
	"time"
	"unicode"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// ReportType represents whether a report is for a lost or found item.
type ReportType string

const (
	ReportTypeLost  ReportType = "lost"
	ReportTypeFound ReportType = "found"
)

// Opposite returns the opposite report type, used for candidate selection.
func (t ReportType) Opposite() ReportType {
	if t == ReportTypeLost {
		return ReportTypeFound
	}
	return ReportTypeLost
}

// Report is the domain model returned by all API endpoints.
type Report struct {
	ID          string     `json:"id"`
	Type        ReportType `json:"type"`
	Title       string     `json:"title"`
	Description *string    `json:"description,omitempty"`
	Category    string     `json:"category"`
	Color       *string    `json:"color,omitempty"`
	Location    string     `json:"location"`
	OccurredAt  time.Time  `json:"occurred_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// CreateReportRequest is the payload accepted by POST /api/reports.
type CreateReportRequest struct {
	Type        string  `json:"type"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
	Category    string  `json:"category"`
	Color       *string `json:"color"`
	Location    string  `json:"location"`
	OccurredAt  string  `json:"occurred_at"` // RFC3339
}

// ValidationError holds per-field validation messages.
type ValidationError struct {
	Details map[string]string `json:"details"`
}

func (e *ValidationError) Error() string {
	return "validation failed"
}

// Validate validates and normalizes the request using ozzo-validation.
// Returns a ValidationError if any required fields are missing or invalid.
func (r *CreateReportRequest) Validate() (*NormalizedReport, *ValidationError) {
	err := validation.ValidateStruct(r,
		validation.Field(&r.Type,
			validation.Required.Error("type is required"),
			validation.By(func(value interface{}) error {
				s, _ := value.(string)
				norm := strings.ToLower(strings.TrimSpace(s))
				if norm != string(ReportTypeLost) && norm != string(ReportTypeFound) {
					return errors.New("must be 'lost' or 'found'")
				}
				return nil
			}),
		),
		validation.Field(&r.Title,
			validation.Required.Error("title is required"),
			validation.By(func(value interface{}) error {
				s, _ := value.(string)
				if strings.TrimSpace(s) == "" {
					return errors.New("title is required")
				}
				if len(s) > 200 {
					return errors.New("title must be 200 characters or fewer")
				}
				return nil
			}),
		),
		validation.Field(&r.Category,
			validation.Required.Error("category is required"),
			validation.By(func(value interface{}) error {
				s, _ := value.(string)
				norm := normalizeField(s)
				if norm == "" {
					return errors.New("category is required")
				}
				if len(norm) > 100 {
					return errors.New("category must be 100 characters or fewer")
				}
				return nil
			}),
		),
		validation.Field(&r.Location,
			validation.Required.Error("location is required"),
			validation.By(func(value interface{}) error {
				s, _ := value.(string)
				norm := normalizeField(s)
				if norm == "" {
					return errors.New("location is required")
				}
				if len(norm) > 200 {
					return errors.New("location must be 200 characters or fewer")
				}
				return nil
			}),
		),
		validation.Field(&r.OccurredAt,
			validation.Required.Error("occurred_at is required"),
			validation.By(func(value interface{}) error {
				s, _ := value.(string)
				if strings.TrimSpace(s) == "" {
					return errors.New("occurred_at is required")
				}
				if _, parseErr := time.Parse(time.RFC3339, s); parseErr != nil {
					return errors.New("occurred_at must be a valid RFC3339 timestamp")
				}
				return nil
			}),
		),
		validation.Field(&r.Description,
			validation.By(func(value interface{}) error {
				s, ok := value.(*string)
				if !ok || s == nil {
					return nil
				}
				trimmed := strings.TrimSpace(*s)
				if len(trimmed) > 2000 {
					return errors.New("description must be 2000 characters or fewer")
				}
				return nil
			}),
		),
		validation.Field(&r.Color,
			validation.By(func(value interface{}) error {
				s, ok := value.(*string)
				if !ok || s == nil {
					return nil
				}
				norm := normalizeField(*s)
				if len(norm) > 100 {
					return errors.New("color must be 100 characters or fewer")
				}
				return nil
			}),
		),
	)

	if err != nil {
		if vErrs, ok := err.(validation.Errors); ok {
			details := make(map[string]string, len(vErrs))
			for field, fErr := range vErrs {
				details[field] = fErr.Error()
			}
			return nil, &ValidationError{Details: details}
		}
		return nil, &ValidationError{Details: map[string]string{"general": err.Error()}}
	}

	rtype := ReportType(strings.ToLower(strings.TrimSpace(r.Type)))
	title := strings.TrimSpace(r.Title)
	category := normalizeField(r.Category)
	location := normalizeField(r.Location)
	occurredAt, _ := time.Parse(time.RFC3339, r.OccurredAt)

	var description *string
	if r.Description != nil {
		d := strings.TrimSpace(*r.Description)
		if d != "" {
			description = &d
		}
	}

	var color *string
	if r.Color != nil {
		c := normalizeField(*r.Color)
		if c != "" {
			color = &c
		}
	}

	return &NormalizedReport{
		Type:        rtype,
		Title:       title,
		Description: description,
		Category:    category,
		Color:       color,
		Location:    location,
		OccurredAt:  occurredAt,
	}, nil
}

// NormalizedReport is a validated and normalized report ready for storage.
type NormalizedReport struct {
	Type        ReportType
	Title       string
	Description *string
	Category    string
	Color       *string
	Location    string
	OccurredAt  time.Time
}

// normalizeField trims whitespace, converts to lowercase, and collapses
// multiple spaces into one. Used for category, color, and location.
func normalizeField(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ToLower(s)
	// Collapse multiple whitespace characters into a single space.
	var b strings.Builder
	prevSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !prevSpace {
				b.WriteRune(' ')
			}
			prevSpace = true
		} else {
			b.WriteRune(r)
			prevSpace = false
		}
	}
	return b.String()
}

// APIError is the standard error response body.
type APIError struct {
	Error APIErrorBody `json:"error"`
}

// APIErrorBody carries a message and optional field-level details.
type APIErrorBody struct {
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

// NewValidationAPIError builds an APIError from a ValidationError.
func NewValidationAPIError(ve *ValidationError) APIError {
	return APIError{
		Error: APIErrorBody{
			Message: "validation failed",
			Details: ve.Details,
		},
	}
}

// NewAPIError builds a simple APIError with just a message.
func NewAPIError(msg string) APIError {
	return APIError{
		Error: APIErrorBody{Message: msg},
	}
}

// ListResponse wraps a slice of reports for the GET /api/reports endpoint.
type ListResponse struct {
	Reports []Report `json:"reports"`
}
