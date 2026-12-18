package main

import (
	"context"
	"errors"
	"testing"

	"github.com/michaelginalick/recipe-app/internal/domain"
	"github.com/michaelginalick/recipe-app/internal/trie"
)

type stubRecipeSearcher struct {
	results []domain.Recipe
	err     error
}

func (s stubRecipeSearcher) SearchRecipe(_ context.Context, _ string) ([]domain.Recipe, error) {
	return s.results, s.err
}

func TestRecipeSuggesterSearch(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		trieInserts []struct{ id, name string }
		prefix      string
		stubDB      stubRecipeSearcher
		wantLen     int
		wantErr     bool
	}{
		{
			name: "trie has results - DB not called",
			trieInserts: []struct{ id, name string }{
				{"1", "Pasta"},
				{"2", "Pasta Primavera"},
			},
			prefix: "past",
			// DB returns an error; if it were called the test would fail.
			stubDB:  stubRecipeSearcher{err: errors.New("should not be called")},
			wantLen: 2,
		},
		{
			name:   "trie empty - returns DB results",
			prefix: "cake",
			stubDB: stubRecipeSearcher{results: []domain.Recipe{
				{ID: "5", Name: "Chocolate Cake"},
			}},
			wantLen: 1,
		},
		{
			name:    "trie empty - DB error returned",
			prefix:  "cake",
			stubDB:  stubRecipeSearcher{err: errors.New("db failure")},
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			tr, err := trie.New()
			if err != nil {
				t.Fatalf("create trie: %v", err)
			}

			for _, ins := range tc.trieInserts {
				tr.Insert(ins.id, ins.name)
			}

			s := recipeSuggester{trie: tr, searcher: tc.stubDB}
			got, err := s.Search(context.Background(), tc.prefix)

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(got) != tc.wantLen {
				t.Errorf("got %d suggestions, want %d", len(got), tc.wantLen)
			}
		})
	}
}
