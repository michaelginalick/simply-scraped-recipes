package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	d "github.com/michaelginalick/recipe-app/internal/domain"
	"github.com/michaelginalick/recipe-app/internal/dto"
)

type stubReader struct {
	recipe  d.Recipe
	results []d.Recipe
	job     d.Job
	err     error
}

func (s stubReader) GetRecipe(_ context.Context, _ string) (d.Recipe, error) {
	return s.recipe, s.err
}

func (s stubReader) SearchRecipe(_ context.Context, _ string) ([]d.Recipe, error) {
	return s.results, s.err
}

func (s stubReader) GetJob(_ context.Context, _ string) (d.Job, error) {
	return s.job, s.err
}

type stubWriter struct {
	isNew bool
	err   error
}

func (s stubWriter) Save(_ context.Context, _ d.Recipe) (bool, error) {
	return s.isNew, s.err
}

func TestGetHandler_OK(t *testing.T) {
	rec := d.Recipe{
		Name:         "Pasta",
		Ingredients:  []d.Ingredient{{Name: "noodles"}},
		Instructions: []d.Instruction{{Step: "Boil water."}},
	}

	req := httptest.NewRequest(http.MethodGet, "/recipe/1", nil)
	req.SetPathValue("id", "1")
	rr := httptest.NewRecorder()

	GetHandler(stubReader{recipe: rec}).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusOK)
	}

	var body envelope[dto.RecipeResponse]
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if body.Data.Name != "Pasta" {
		t.Errorf("got name %q, want %q", body.Data.Name, "Pasta")
	}
}

func TestGetHandler_InvalidID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/recipe/abc", nil)
	req.SetPathValue("id", "abc")
	rr := httptest.NewRecorder()

	GetHandler(stubReader{}).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusBadRequest)
	}
}

func TestGetHandler_NotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/recipe/99", nil)
	req.SetPathValue("id", "99")
	rr := httptest.NewRecorder()

	GetHandler(stubReader{err: d.ErrNotFound}).ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusNotFound)
	}
}

func TestGetHandler_InternalError(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/recipe/1", nil)
	req.SetPathValue("id", "1")
	rr := httptest.NewRecorder()

	GetHandler(stubReader{err: errors.New("db error")}).ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusInternalServerError)
	}
}

func TestCreateHandler_Created(t *testing.T) {
	body := `{"name":"Pasta","ingredients":[{"name":"noodles"}],"instructions":[{"step":"Boil."}]}`
	req := httptest.NewRequest(http.MethodPost, "/recipe", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	CreateHandler(stubWriter{isNew: true}).ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusCreated)
	}
}

func TestCreateHandler_MissingName(t *testing.T) {
	body := `{"name":""}`
	req := httptest.NewRequest(http.MethodPost, "/recipe", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	CreateHandler(stubWriter{}).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusBadRequest)
	}
}

func TestCreateHandler_AlreadyExists(t *testing.T) {
	body := `{"name":"Pasta"}`
	req := httptest.NewRequest(http.MethodPost, "/recipe", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	CreateHandler(stubWriter{isNew: false}).ServeHTTP(rr, req)

	if rr.Code != http.StatusConflict {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusConflict)
	}
}

func TestCreateHandler_InvalidJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/recipe", strings.NewReader(`{bad json`))
	rr := httptest.NewRecorder()

	CreateHandler(stubWriter{}).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusBadRequest)
	}
}

func TestSearchHandler_OK(t *testing.T) {
	results := []d.Recipe{
		{ID: "1", Name: "Pasta", Ingredients: []d.Ingredient{{Name: "noodles"}}},
	}

	req := httptest.NewRequest(http.MethodGet, "/search?q=pasta", nil)
	rr := httptest.NewRecorder()

	SearchHandler(stubReader{results: results}).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusOK)
	}

	var body envelope[[]dto.RecipeResponse]
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(body.Data) != 1 {
		t.Fatalf("got %d results, want 1", len(body.Data))
	}

	if body.Data[0].Name != "Pasta" {
		t.Errorf("got name %q, want %q", body.Data[0].Name, "Pasta")
	}
}

func TestSearchHandler_MissingQuery(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/search", nil)
	rr := httptest.NewRecorder()

	SearchHandler(stubReader{}).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusBadRequest)
	}
}

func TestSearchHandler_QuerySanitized(t *testing.T) {
	// A query that is entirely special chars becomes empty after sanitization → 400
	req := httptest.NewRequest(http.MethodGet, `/search?q="*;`, nil)
	rr := httptest.NewRecorder()

	SearchHandler(stubReader{}).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusBadRequest)
	}
}

type stubJobService struct {
	id  string
	err error
}

func (s stubJobService) Submit(_ context.Context, _ string) (string, error) {
	return s.id, s.err
}

func TestSubmitJobHandler_Accepted(t *testing.T) {
	body := `{"url":"https://example.com/recipe"}`
	req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	SubmitJobHandler(stubJobService{id: "abc-123"}).ServeHTTP(rr, req)

	if rr.Code != http.StatusAccepted {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusAccepted)
	}

	var body2 envelope[dto.SubmitJobResponse]
	if err := json.NewDecoder(rr.Body).Decode(&body2); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if body2.Data.ID != "abc-123" {
		t.Errorf("got id %q, want %q", body2.Data.ID, "abc-123")
	}
}

func TestSubmitJobHandler_InvalidJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(`{bad`))
	rr := httptest.NewRecorder()

	SubmitJobHandler(stubJobService{}).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusBadRequest)
	}
}

func TestSubmitJobHandler_MissingURL(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(`{"url":""}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	SubmitJobHandler(stubJobService{}).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusBadRequest)
	}
}

func TestSubmitJobHandler_InvalidScheme(t *testing.T) {
	body := `{"url":"ftp://example.com/recipe"}`
	req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	SubmitJobHandler(stubJobService{}).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusBadRequest)
	}
}

func TestSubmitJobHandler_Conflict(t *testing.T) {
	body := `{"url":"https://example.com/recipe"}`
	req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	SubmitJobHandler(stubJobService{err: d.ErrJobAlreadyExists}).ServeHTTP(rr, req)

	if rr.Code != http.StatusConflict {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusConflict)
	}
}

func TestSubmitJobHandler_InternalError(t *testing.T) {
	body := `{"url":"https://example.com/recipe"}`
	req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	SubmitJobHandler(stubJobService{err: errors.New("db error")}).ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusInternalServerError)
	}
}

func TestGetJobHandler_OK(t *testing.T) {
	job := d.Job{
		ID:     "abc-123",
		URL:    "https://example.com/recipe",
		Status: d.JobStatusPending,
	}

	req := httptest.NewRequest(http.MethodGet, "/jobs/abc-123", nil)
	req.SetPathValue("id", "abc-123")
	rr := httptest.NewRecorder()

	GetJobHandler(stubReader{job: job}).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusOK)
	}

	var body envelope[dto.JobResponse]
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if body.Data.ID != "abc-123" {
		t.Errorf("got id %q, want %q", body.Data.ID, "abc-123")
	}

	if body.Data.Status != "pending" {
		t.Errorf("got status %q, want %q", body.Data.Status, "pending")
	}
}

func TestGetJobHandler_NotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/jobs/missing", nil)
	req.SetPathValue("id", "missing")
	rr := httptest.NewRecorder()

	GetJobHandler(stubReader{err: d.ErrJobNotFound}).ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusNotFound)
	}
}

func TestGetJobHandler_InternalError(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/jobs/abc-123", nil)
	req.SetPathValue("id", "abc-123")
	rr := httptest.NewRecorder()

	GetJobHandler(stubReader{err: errors.New("db error")}).ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusInternalServerError)
	}
}

type stubSuggester struct {
	results []d.Suggestion
	err     error
}

func (s stubSuggester) Search(_ context.Context, _ string) ([]d.Suggestion, error) {
	return s.results, s.err
}

func TestSuggestHandler(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		url        string
		stub       stubSuggester
		wantStatus int
		check      func(t *testing.T, body envelope[[]d.Suggestion])
	}{
		{
			name: "OK returns suggestions as JSON",
			url:  "/suggest?q=pas",
			stub: stubSuggester{results: []d.Suggestion{
				{ID: "1", Name: "Pasta"},
				{ID: "2", Name: "Pasta Primavera"},
			}},
			wantStatus: http.StatusOK,
			check: func(t *testing.T, body envelope[[]d.Suggestion]) {
				t.Helper()
				if len(body.Data) != 2 {
					t.Fatalf("got %d results, want 2", len(body.Data))
				}
				if body.Data[0].Name != "Pasta" {
					t.Errorf("got name %q, want %q", body.Data[0].Name, "Pasta")
				}
			},
		},
		{
			name:       "missing q returns 400",
			url:        "/suggest",
			stub:       stubSuggester{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty results returns data array not null",
			url:        "/suggest?q=xyz",
			stub:       stubSuggester{results: nil},
			wantStatus: http.StatusOK,
			check: func(t *testing.T, body envelope[[]d.Suggestion]) {
				t.Helper()
				if body.Data == nil {
					t.Error("got null data, want empty array")
				}
				if len(body.Data) != 0 {
					t.Errorf("got %d results, want 0", len(body.Data))
				}
			},
		},
		{
			name:       "suggester error returns 500",
			url:        "/suggest?q=pasta",
			stub:       stubSuggester{err: errors.New("db error")},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "query of only special chars sanitizes to empty and returns 400",
			url:        `/suggest?q="*;`,
			stub:       stubSuggester{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "trie empty fallback returns results",
			url:  "/suggest?q=new",
			stub: stubSuggester{results: []d.Suggestion{
				{ID: "5", Name: "New Cake"},
			}},
			wantStatus: http.StatusOK,
			check: func(t *testing.T, body envelope[[]d.Suggestion]) {
				t.Helper()
				if len(body.Data) != 1 {
					t.Fatalf("got %d results, want 1", len(body.Data))
				}
				if body.Data[0].Name != "New Cake" {
					t.Errorf("got name %q, want %q", body.Data[0].Name, "New Cake")
				}
			},
		},
		{
			name: "trie has results fallback is never reached",
			url:  "/suggest?q=pasta",
			stub: stubSuggester{results: []d.Suggestion{
				{ID: "1", Name: "Pasta"},
				{ID: "2", Name: "Pasta Primavera"},
			}},
			wantStatus: http.StatusOK,
			check: func(t *testing.T, body envelope[[]d.Suggestion]) {
				t.Helper()
				if len(body.Data) != 2 {
					t.Fatalf("got %d results, want 2", len(body.Data))
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, tc.url, nil)
			rr := httptest.NewRecorder()

			SuggestHandler(tc.stub).ServeHTTP(rr, req)

			if rr.Code != tc.wantStatus {
				t.Errorf("got status %d, want %d", rr.Code, tc.wantStatus)
			}

			if tc.check != nil {
				var body envelope[[]d.Suggestion]
				if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				tc.check(t, body)
			}
		})
	}
}

func TestSanitizeQuery(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{`chocolate`, `chocolate`},
		{`"chocolate"`, `chocolate`},
		{`chocolate*`, `chocolate`},
		{`select from recipes;`, `select from recipes`},
		{`(cake)`, `cake`},
		{`  spaces  `, `spaces`},
	}

	for _, c := range cases {
		got := sanitizeQuery(c.input)
		if got != c.want {
			t.Errorf("sanitizeQuery(%q) = %q, want %q", c.input, got, c.want)
		}
	}
}
