// Package suggest provides trie-first recipe autocomplete with a DB fallback.
package suggest

import (
	"context"
	"fmt"

	"github.com/michaelginalick/recipe-app/internal/domain"
)

// Suggestion is a recipe autocomplete result.
type Suggestion struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// TrieSearcher returns autocomplete suggestions for a prefix from an in-memory index.
type TrieSearcher interface {
	Search(prefix string) []Suggestion
}

// FallbackSearcher queries persistent storage when the in-memory index is empty.
type FallbackSearcher interface {
	SearchRecipe(ctx context.Context, q string) ([]domain.Recipe, error)
}

// Searcher queries the trie first and falls back to the DB when the trie returns nothing.
type Searcher struct {
	trie     TrieSearcher
	fallback FallbackSearcher
}

// New constructs a Searcher with the given trie and fallback implementations.
func New(t TrieSearcher, f FallbackSearcher) Searcher {
	return Searcher{trie: t, fallback: f}
}

// Search satisfies handler.Suggester.
func (s Searcher) Search(ctx context.Context, prefix string) ([]Suggestion, error) {
	res := s.trie.Search(prefix)
	if len(res) > 0 {
		return res, nil
	}

	recipes, err := s.fallback.SearchRecipe(ctx, prefix)
	if err != nil {
		return nil, fmt.Errorf("fallback search %q: %w", prefix, err)
	}

	return recipesToSuggestions(recipes), nil
}

func recipesToSuggestions(recipes []domain.Recipe) []Suggestion {
	out := make([]Suggestion, len(recipes))
	for i, r := range recipes {
		out[i] = Suggestion{ID: r.ID, Name: r.Name}
	}

	return out
}
