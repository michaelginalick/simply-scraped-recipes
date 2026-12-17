package trie_test

import (
	"fmt"
	"testing"

	"github.com/michaelginalick/recipe-app/internal/trie"
)

// TestSearch_Behavior covers single-recipe cases: exact prefix, word-boundary,
// 1-edit and 2-edit fuzzy, and below-tolerance rejection.
func TestSearch_Behavior(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		insertID   string
		insertName string
		query      string
		wantLen    int
		wantID     string
	}{
		{
			name:       "exact prefix match",
			insertID:   "1",
			insertName: "Chocolate Cake",
			query:      "choc",
			wantLen:    1,
			wantID:     "1",
		},
		{
			// "chi" (len=3, maxEdits=0) finds the recipe via the word "chip".
			name:       "word boundary match",
			insertID:   "1",
			insertName: "Chocolate Chip Cookies",
			query:      "chi",
			wantLen:    1,
			wantID:     "1",
		},
		{
			// "chop" (len=4, maxEdits=1): 1 substitution i→o in "chip".
			name:       "1-edit typo tier",
			insertID:   "1",
			insertName: "Chip Dip",
			query:      "chop",
			wantLen:    1,
			wantID:     "1",
		},
		{
			// "chocalyte" (len=9, maxEdits=2): 2 subs (a→o, y→a) in "chocolate".
			name:       "2-edit typo tier",
			insertID:   "1",
			insertName: "Chocolate Cake",
			query:      "chocalyte",
			wantLen:    1,
			wantID:     "1",
		},
		{
			// len=3 → maxEdits=0; 1 typo must return nothing.
			name:       "below tolerance returns nothing",
			insertID:   "1",
			insertName: "Chip Dip",
			query:      "chx",
			wantLen:    0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tr, err := trie.New()
			if err != nil {
				t.Fatal(err)
			}

			tr.Insert(tc.insertID, tc.insertName)
			got := tr.Search(tc.query)

			if len(got) != tc.wantLen {
				t.Fatalf("want %d results, got %v", tc.wantLen, got)
			}

			if tc.wantLen > 0 && got[0].ID != tc.wantID {
				t.Fatalf("want ID %q, got %q", tc.wantID, got[0].ID)
			}
		})
	}
}

func TestSearch_EmptyPrefix(t *testing.T) {
	t.Parallel()
	tr, err := trie.New()
	if err != nil {
		t.Fatal(err)
	}

	tr.Insert("1", "Chocolate Cake")
	got := tr.Search("")
	if len(got) != 0 {
		t.Fatalf("want empty slice, got %v", got)
	}
}

// Same recipe reachable via two indexed words must appear exactly once.
func TestSearch_Deduplication(t *testing.T) {
	t.Parallel()
	tr, err := trie.New()
	if err != nil {
		t.Fatal(err)
	}

	// "chip" and "chips" share the c→h→i→p path; both point to recipe 1.
	tr.Insert("1", "Chip Chips")
	got := tr.Search("chip")
	if len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("want exactly one result for recipe 1, got %v", got)
	}
}

// A recipe indexed via both its name and ingredient words (two Insert calls
// with the same id) must appear once in results.
func TestSearch_DeduplicationAcrossInserts(t *testing.T) {
	t.Parallel()
	tr, err := trie.New()
	if err != nil {
		t.Fatal(err)
	}

	tr.Insert("1", "Pasta Bake")   // indexes "pasta", "bake"
	tr.Insert("1", "tomato basil") // indexes "tomato", "basil" under same id
	got := tr.Search("basi")       // matches "basil" (exact prefix)
	if len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("want exactly one result for recipe 1, got %v", got)
	}
}

// WithResultCap must limit results to the requested count.
func TestNew_WithResultCap(t *testing.T) {
	t.Parallel()
	tr, err := trie.New(trie.WithResultCap(5))
	if err != nil {
		t.Fatal(err)
	}

	for i := range 20 {
		tr.Insert(fmt.Sprintf("%d", i), fmt.Sprintf("Apple %d Recipe", i))
	}
	got := tr.Search("apple")
	if len(got) != 5 {
		t.Fatalf("want 5 results with custom cap, got %d", len(got))
	}
}

// WithOneTierThreshold raises the boundary so a 4-char query requires exact match.
func TestNew_WithOneTierThreshold(t *testing.T) {
	t.Parallel()
	tr, err := trie.New(trie.WithOneTierThreshold(6))
	if err != nil {
		t.Fatal(err)
	}

	tr.Insert("1", "Chip Dip")
	// "chop" is len=4, which is below the new threshold of 6 → 0 edits allowed.
	got := tr.Search("chop")
	if len(got) != 0 {
		t.Fatalf("want no results when threshold raised to 6, got %v", got)
	}
}

// WithTwoTierThreshold lowers the boundary so a prefix that would normally be
// in the 1-edit tier is promoted to 2-edit tolerance.
func TestNew_WithTwoTierThreshold(t *testing.T) {
	t.Parallel()
	// Lower threshold to 4: prefix len=5 falls into the 2-edit tier.
	// With the default of 7, len=5 is a 1-edit tier so "cxops" (2 subs from
	// "chips": x≠h, o≠i) would not match.
	tr, err := trie.New(trie.WithTwoTierThreshold(4))
	if err != nil {
		t.Fatal(err)
	}

	tr.Insert("1", "Chips")
	got := tr.Search("cxops")
	if len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("want recipe 1 with lowered two-tier threshold, got %v", got)
	}
}

// New must reject non-positive option values.
func TestNew_InvalidOptions(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		opts []trie.Option
	}{
		{"zero result cap", []trie.Option{trie.WithResultCap(0)}},
		{"negative result cap", []trie.Option{trie.WithResultCap(-1)}},
		{"zero one-tier threshold", []trie.Option{trie.WithOneTierThreshold(0)}},
		{"zero two-tier threshold", []trie.Option{trie.WithTwoTierThreshold(0)}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := trie.New(tc.opts...)
			if err == nil {
				t.Fatal("want error for invalid option, got nil")
			}
		})
	}
}

// Exact match (dist=0) must come before 1-edit match in results.
func TestSearch_EditDistanceOrdering(t *testing.T) {
	t.Parallel()
	tr, err := trie.New()
	if err != nil {
		t.Fatal(err)
	}

	tr.Insert("exact", "Chip Salad") // "chip" — exact for query "chip"
	tr.Insert("fuzzy", "Chop Salad") // "chop" — 1 edit from "chip"
	got := tr.Search("chip")
	if len(got) < 2 {
		t.Fatalf("want 2 results, got %v", got)
	}
	if got[0].ID != "exact" || got[1].ID != "fuzzy" {
		t.Fatalf("want [exact, fuzzy] order, got %v", got)
	}
}

// Results must be capped at 100 even when more matches exist.
func TestSearch_CapAt100(t *testing.T) {
	t.Parallel()
	tr, err := trie.New()
	if err != nil {
		t.Fatal(err)
	}

	for i := range 150 {
		tr.Insert(fmt.Sprintf("%d", i), fmt.Sprintf("Apple %d Recipe", i))
	}
	got := tr.Search("apple")
	if len(got) != 100 {
		t.Fatalf("want 100 results, got %d", len(got))
	}
}
