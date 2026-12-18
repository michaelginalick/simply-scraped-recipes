package suggest_test

import (
	"context"
	"errors"
	"testing"

	"github.com/michaelginalick/recipe-app/internal/domain"
	"github.com/michaelginalick/recipe-app/internal/suggest"
)

type stubTrie struct {
	results []domain.Suggestion
}

func (s stubTrie) Search(_ string) []domain.Suggestion {
	return s.results
}

type stubFallback struct {
	recipes []domain.Recipe
	err     error
	called  bool
}

func (s *stubFallback) SearchRecipe(_ context.Context, _ string) ([]domain.Recipe, error) {
	s.called = true
	return s.recipes, s.err
}

func TestSearcher_Search(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name           string
		trieResults    []domain.Suggestion
		fallbackResult []domain.Recipe
		fallbackErr    error
		wantResults    []domain.Suggestion
		wantErr        bool
		wantFallback   bool
	}{
		{
			name: "trie hit returns trie results without calling fallback",
			trieResults: []domain.Suggestion{
				{ID: "1", Name: "Pasta"},
				{ID: "2", Name: "Pasta Primavera"},
			},
			wantResults: []domain.Suggestion{
				{ID: "1", Name: "Pasta"},
				{ID: "2", Name: "Pasta Primavera"},
			},
			wantFallback: false,
		},
		{
			name:        "trie miss falls back to db",
			trieResults: nil,
			fallbackResult: []domain.Recipe{
				{ID: "3", Name: "New Cake"},
			},
			wantResults:  []domain.Suggestion{{ID: "3", Name: "New Cake"}},
			wantFallback: true,
		},
		{
			name:         "trie miss and fallback empty returns empty slice",
			trieResults:  nil,
			wantResults:  []domain.Suggestion{},
			wantFallback: true,
		},
		{
			name:         "trie miss and fallback error propagates error",
			trieResults:  nil,
			fallbackErr:  errors.New("db down"),
			wantErr:      true,
			wantFallback: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fb := &stubFallback{recipes: tc.fallbackResult, err: tc.fallbackErr}
			s := suggest.New(stubTrie{results: tc.trieResults}, fb)

			got, err := s.Search(t.Context(), "prefix")

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if fb.called != tc.wantFallback {
				t.Errorf("fallback called=%v, want %v", fb.called, tc.wantFallback)
			}

			if len(got) != len(tc.wantResults) {
				t.Fatalf("got %d results, want %d", len(got), len(tc.wantResults))
			}

			for i, r := range got {
				if r != tc.wantResults[i] {
					t.Errorf("result[%d] = %+v, want %+v", i, r, tc.wantResults[i])
				}
			}
		})
	}
}
