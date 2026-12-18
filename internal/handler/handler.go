package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	d "github.com/michaelginalick/recipe-app/internal/domain"
	"github.com/michaelginalick/recipe-app/internal/dto"
)

type RecipeWriter interface {
	Save(ctx context.Context, r d.Recipe) (bool, error)
}

type RecipeReader interface {
	GetRecipe(ctx context.Context, id string) (d.Recipe, error)
	SearchRecipe(ctx context.Context, queryString string) ([]d.Recipe, error)
}

type JobReader interface {
	GetJob(ctx context.Context, id string) (d.Job, error)
}

type JobService interface {
	Submit(ctx context.Context, rawURL string) (id string, err error)
}

// Suggestion is a recipe search result containing its unique ID and display name.
type Suggestion struct {
	// ID is the unique identifier of the recipe.
	ID string `json:"id"`
	// Name is the human-readable display name of the recipe.
	Name string `json:"name"`
}

// Suggester is implemented by any value that can return autocomplete suggestions for a prefix.
type Suggester interface {
	Search(ctx context.Context, prefix string) ([]Suggestion, error)
}

const errMissingQuery = "missing q"

// ftsSpecial matches characters that could alter FTS5 query semantics or cause parse errors.
// e.g. input: `"chocolate" OR *cake^;` → stripped to `chocolate  OR cake `
var ftsSpecial = regexp.MustCompile(`["*^():+\-;]`)

func sanitizeQuery(q string) string {
	return strings.TrimSpace(ftsSpecial.ReplaceAllString(q, " "))
}

func GetHandler(reader RecipeReader) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		if _, err := strconv.ParseInt(id, 10, 64); err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}

		rec, err := reader.GetRecipe(r.Context(), id)
		if err != nil {
			if errors.Is(err, d.ErrNotFound) {
				http.Error(w, "recipe not found", http.StatusNotFound)
				return
			}

			slog.Error("get recipe", "id", id, "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		rr := dto.NewRecipeResponse(id, rec)
		if err := json.NewEncoder(w).Encode(envelope[dto.RecipeResponse]{Data: rr}); err != nil {
			return
		}
	})
}

func CreateHandler(writer RecipeWriter) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req dto.CreateRecipeRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		if err := req.Validate(); err != nil {
			errStr := fmt.Sprintf("%v", err)
			http.Error(w, errStr, http.StatusBadRequest)
			return
		}

		recipe := req.ToDomain()
		recipe.ScrapedAt = time.Now()

		isNew, err := writer.Save(r.Context(), recipe)
		if err != nil {
			if errors.Is(err, d.ErrAlreadyExists) {
				http.Error(w, "recipe already exists", http.StatusConflict)
				return
			}
			slog.Error("create recipe", "name", req.Name, "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		if !isNew {
			http.Error(w, "recipe already exists", http.StatusConflict)
			return
		}

		w.WriteHeader(http.StatusCreated)
	})
}

func SubmitJobHandler(svc JobService) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req dto.SubmitJobRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		if err := req.Validate(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		id, err := svc.Submit(r.Context(), req.URL)
		if err != nil {
			if errors.Is(err, d.ErrJobAlreadyExists) {
				http.Error(w, "job already exists for this url", http.StatusConflict)
				return
			}
			slog.Error("submit job", "url", req.URL, "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(envelope[dto.SubmitJobResponse]{Data: dto.SubmitJobResponse{ID: id}})
	})
}

func GetJobHandler(reader JobReader) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		job, err := reader.GetJob(r.Context(), id)
		if err != nil {
			if errors.Is(err, d.ErrJobNotFound) {
				http.Error(w, "job not found", http.StatusNotFound)
				return
			}
			slog.Error("get job", "id", id, "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		if err := json.NewEncoder(w).Encode(envelope[dto.JobResponse]{Data: dto.NewJobResponse(job)}); err != nil {
			return
		}
	})
}

func SuggestHandler(s Suggester) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")

		if q == "" {
			http.Error(w, errMissingQuery, http.StatusBadRequest)
			return
		}

		results, err := s.Search(r.Context(), sanitizeQuery(q))
		if err != nil {
			slog.Error("suggest search", "query", q, "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		if results == nil {
			results = []Suggestion{}
		}

		if err := json.NewEncoder(w).Encode(envelope[[]Suggestion]{Data: results}); err != nil {
			return
		}
	})
}

func SearchHandler(reader RecipeReader) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := sanitizeQuery(r.URL.Query().Get("q"))

		if q == "" {
			http.Error(w, errMissingQuery, http.StatusBadRequest)
			return
		}

		results, err := reader.SearchRecipe(r.Context(), q)
		if err != nil {
			slog.Error("search recipes", "query", q, "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		resp := dto.NewRecipesResponse(results)

		if err := json.NewEncoder(w).Encode(envelope[[]dto.RecipeResponse]{Data: resp}); err != nil {
			return
		}
	})
}
