package reports_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/go-chi/chi/v5"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/anewgd/lostfound/internal/reports"
	"github.com/jackc/pgx/v5"
)

// ----------------------------------------------------------------------------
// Mock implementations
// ----------------------------------------------------------------------------

// mockReportService satisfies reports.ReportService.
type mockReportService struct {
	createFn  func(ctx context.Context, req *reports.CreateReportRequest) (reports.Report, *reports.ValidationError, error)
	listFn    func(ctx context.Context, reportType string) ([]reports.Report, error)
	getByIDFn func(ctx context.Context, id string) (reports.Report, error)
}

func (m *mockReportService) Create(ctx context.Context, req *reports.CreateReportRequest) (reports.Report, *reports.ValidationError, error) {
	return m.createFn(ctx, req)
}
func (m *mockReportService) List(ctx context.Context, reportType string) ([]reports.Report, error) {
	return m.listFn(ctx, reportType)
}
func (m *mockReportService) GetByID(ctx context.Context, id string) (reports.Report, error) {
	return m.getByIDFn(ctx, id)
}

// mockMatchFinder satisfies reports.MatchFinder.
type mockMatchFinder struct {
	findFn func(ctx context.Context, id string) (interface{}, error)
}

func (m *mockMatchFinder) FindMatches(ctx context.Context, id string) (interface{}, error) {
	return m.findFn(ctx, id)
}

// ----------------------------------------------------------------------------
// Helpers
// ----------------------------------------------------------------------------

const validUUID = "11111111-1111-1111-1111-111111111111"

func sampleReport() reports.Report {
	desc := "A black backpack"
	color := "black"
	return reports.Report{
		ID:          validUUID,
		Type:        reports.ReportTypeLost,
		Title:       "Black backpack",
		Description: &desc,
		Category:    "backpack",
		Color:       &color,
		Location:    "library",
		OccurredAt:  time.Now(),
		CreatedAt:   time.Now(),
	}
}

// buildHandler wires a Handler with the given mocks and mounts it on a chi router,
// mirroring the production routing.
func buildHandler(svc reports.ReportService, mf reports.MatchFinder) http.Handler {
	h := reports.NewHandler(svc, mf)
	r := chi.NewRouter()
	r.Post("/api/reports", h.CreateReport)
	r.Get("/api/reports", h.ListReports)
	r.Get("/api/reports/{id}", h.GetReport)
	r.Get("/api/reports/{id}/matches", h.GetMatches)
	return r
}

func postJSON(router http.Handler, path string, body interface{}) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func getJSON(router http.Handler, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

// ----------------------------------------------------------------------------
// BDD specs
// ----------------------------------------------------------------------------

var _ = Describe("Reports HTTP Handler", func() {

	var (
		svc    *mockReportService
		finder *mockMatchFinder
		router http.Handler
	)

	BeforeEach(func() {
		svc = &mockReportService{}
		finder = &mockMatchFinder{}
		router = buildHandler(svc, finder)
	})

	// --------------------------------------------------------------------------
	Describe("POST /api/reports", func() {

		Context("with a valid lost-report payload", func() {
			BeforeEach(func() {
				svc.createFn = func(_ context.Context, _ *reports.CreateReportRequest) (reports.Report, *reports.ValidationError, error) {
					return sampleReport(), nil, nil
				}
			})

			It("returns 201 Created", func() {
				w := postJSON(router, "/api/reports", map[string]interface{}{
					"type":        "lost",
					"title":       "Black backpack",
					"category":    "backpack",
					"location":    "library",
					"occurred_at": time.Now().Format(time.RFC3339),
				})
				Expect(w.Code).To(Equal(http.StatusCreated))
			})

			It("returns the created report as JSON", func() {
				w := postJSON(router, "/api/reports", map[string]interface{}{
					"type":        "lost",
					"title":       "Black backpack",
					"category":    "backpack",
					"location":    "library",
					"occurred_at": time.Now().Format(time.RFC3339),
				})
				var rep reports.Report
				Expect(json.NewDecoder(w.Body).Decode(&rep)).To(Succeed())
				Expect(rep.ID).To(Equal(validUUID))
				Expect(string(rep.Type)).To(Equal("lost"))
			})
		})

		Context("with a malformed JSON body", func() {
			It("returns 400 Bad Request", func() {
				req := httptest.NewRequest(http.MethodPost, "/api/reports", bytes.NewBufferString("not json {{{"))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)
				Expect(w.Code).To(Equal(http.StatusBadRequest))
			})
		})

		Context("when the service returns a validation error", func() {
			BeforeEach(func() {
				svc.createFn = func(_ context.Context, _ *reports.CreateReportRequest) (reports.Report, *reports.ValidationError, error) {
					return reports.Report{}, &reports.ValidationError{
						Details: map[string]string{"title": "title is required"},
					}, nil
				}
			})

			It("returns 400 Bad Request", func() {
				w := postJSON(router, "/api/reports", map[string]interface{}{})
				Expect(w.Code).To(Equal(http.StatusBadRequest))
			})

			It("returns a JSON error body with field details", func() {
				w := postJSON(router, "/api/reports", map[string]interface{}{})
				var body reports.APIError
				Expect(json.NewDecoder(w.Body).Decode(&body)).To(Succeed())
				Expect(body.Error.Message).To(Equal("validation failed"))
				Expect(body.Error.Details).To(HaveKey("title"))
			})
		})
	})

	// --------------------------------------------------------------------------
	Describe("GET /api/reports", func() {

		Context("when reports exist", func() {
			BeforeEach(func() {
				svc.listFn = func(_ context.Context, _ string) ([]reports.Report, error) {
					return []reports.Report{sampleReport()}, nil
				}
			})

			It("returns 200 OK", func() {
				Expect(getJSON(router, "/api/reports").Code).To(Equal(http.StatusOK))
			})

			It("returns a reports array", func() {
				w := getJSON(router, "/api/reports")
				var body reports.ListResponse
				Expect(json.NewDecoder(w.Body).Decode(&body)).To(Succeed())
				Expect(body.Reports).To(HaveLen(1))
				Expect(body.Reports[0].ID).To(Equal(validUUID))
			})
		})

		Context("when no reports exist", func() {
			BeforeEach(func() {
				svc.listFn = func(_ context.Context, _ string) ([]reports.Report, error) {
					return nil, nil
				}
			})

			It("returns an empty array (not null)", func() {
				w := getJSON(router, "/api/reports")
				var body reports.ListResponse
				Expect(json.NewDecoder(w.Body).Decode(&body)).To(Succeed())
				Expect(body.Reports).NotTo(BeNil())
				Expect(body.Reports).To(BeEmpty())
			})
		})

		Context("with an invalid type filter", func() {
			It("returns 400 Bad Request", func() {
				w := getJSON(router, "/api/reports?type=invalid")
				Expect(w.Code).To(Equal(http.StatusBadRequest))
			})
		})
	})

	// --------------------------------------------------------------------------
	Describe("GET /api/reports/{id}", func() {

		Context("when the report exists", func() {
			BeforeEach(func() {
				svc.getByIDFn = func(_ context.Context, _ string) (reports.Report, error) {
					return sampleReport(), nil
				}
			})

			It("returns 200 OK", func() {
				w := getJSON(router, "/api/reports/"+validUUID)
				Expect(w.Code).To(Equal(http.StatusOK))
			})

			It("returns the report as JSON", func() {
				w := getJSON(router, "/api/reports/"+validUUID)
				var rep reports.Report
				Expect(json.NewDecoder(w.Body).Decode(&rep)).To(Succeed())
				Expect(rep.ID).To(Equal(validUUID))
			})
		})

		Context("when the report does not exist", func() {
			BeforeEach(func() {
				svc.getByIDFn = func(_ context.Context, _ string) (reports.Report, error) {
					return reports.Report{}, pgx.ErrNoRows
				}
			})

			It("returns 404 Not Found", func() {
				w := getJSON(router, "/api/reports/"+validUUID)
				Expect(w.Code).To(Equal(http.StatusNotFound))
			})
		})

		Context("with a malformed (non-UUID) ID", func() {
			It("returns 400 Bad Request", func() {
				w := getJSON(router, "/api/reports/not-a-uuid")
				Expect(w.Code).To(Equal(http.StatusBadRequest))
			})
		})
	})

	// --------------------------------------------------------------------------
	Describe("GET /api/reports/{id}/matches", func() {

		type matchesBody struct {
			Matches []interface{} `json:"matches"`
		}

		Context("when matches are found", func() {
			BeforeEach(func() {
				svc.getByIDFn = func(_ context.Context, _ string) (reports.Report, error) {
					return sampleReport(), nil
				}
				finder.findFn = func(_ context.Context, _ string) (interface{}, error) {
					return matchesBody{Matches: []interface{}{"match1"}}, nil
				}
			})

			It("returns 200 OK", func() {
				w := getJSON(router, "/api/reports/"+validUUID+"/matches")
				Expect(w.Code).To(Equal(http.StatusOK))
			})
		})

		Context("when the source report does not exist", func() {
			BeforeEach(func() {
				svc.getByIDFn = func(_ context.Context, _ string) (reports.Report, error) {
					return reports.Report{}, pgx.ErrNoRows
				}
			})

			It("returns 404 Not Found before calling the match finder", func() {
				called := false
				finder.findFn = func(_ context.Context, _ string) (interface{}, error) {
					called = true
					return nil, nil
				}
				w := getJSON(router, "/api/reports/"+validUUID+"/matches")
				Expect(w.Code).To(Equal(http.StatusNotFound))
				Expect(called).To(BeFalse(), "match finder should not be called when report is not found")
			})
		})

		Context("with a malformed ID", func() {
			It("returns 400 Bad Request", func() {
				w := getJSON(router, "/api/reports/bad-id/matches")
				Expect(w.Code).To(Equal(http.StatusBadRequest))
			})
		})

		Context("when the response Content-Type is set", func() {
			BeforeEach(func() {
				svc.getByIDFn = func(_ context.Context, _ string) (reports.Report, error) {
					return sampleReport(), nil
				}
				finder.findFn = func(_ context.Context, _ string) (interface{}, error) {
					return matchesBody{}, nil
				}
			})

			It("is application/json", func() {
				w := getJSON(router, "/api/reports/"+validUUID+"/matches")
				Expect(w.Header().Get("Content-Type")).To(ContainSubstring("application/json"))
			})
		})
	})
})
