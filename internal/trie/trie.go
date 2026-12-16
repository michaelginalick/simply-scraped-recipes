package trie

import (
	"sort"
	"unicode"
)

// Suggestion is a recipe search result containing its unique ID and display name.
type Suggestion struct {
	// ID is the unique identifier of the recipe.
	ID string
	// Name is the human-readable display name of the recipe.
	Name string
}

type node struct {
	children    map[rune]*node
	suggestions []*Suggestion
}

func newNode() *node {
	return &node{children: make(map[rune]*node)}
}

// Trie is an in-memory prefix index with fuzzy (Levenshtein) search.
// Its zero value is safe to use; New is provided as a convenience constructor.
type Trie struct {
	root *node
}

// New returns an empty Trie ready for Insert and Search calls.
func New() *Trie {
	return &Trie{root: newNode()}
}

func tokenize(name string) []string {
	var words []string
	var buf []rune

	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			buf = append(buf, unicode.ToLower(r))
		} else if len(buf) > 0 {
			words = append(words, string(buf))
			buf = buf[:0]
		}
	}

	if len(buf) > 0 {
		words = append(words, string(buf))
	}

	return words
}

// Insert indexes every word in name under id. Words are split on
// non-letter/non-digit boundaries and stored lowercased. Calling Insert
// multiple times with the same id (e.g. once for the recipe name and once
// for ingredient words) is the intended way to broaden search coverage;
// Search deduplicates by id, keeping the lowest edit distance across all
// indexed words.
func (t *Trie) Insert(id, name string) {
	if t.root == nil {
		t.root = newNode()
	}

	s := &Suggestion{ID: id, Name: name}

	for _, word := range tokenize(name) {
		cur := t.root
		for _, r := range word {
			if cur.children[r] == nil {
				cur.children[r] = newNode()
			}
			cur = cur.children[r]
		}
		cur.suggestions = append(cur.suggestions, s)
	}
}

func maxEdits(prefixLen int) int {
	switch {
	case prefixLen < 4:
		return 0
	case prefixLen <= 7:
		return 1
	default:
		return 2
	}
}

// Search returns suggestions whose indexed words have a prefix within
// Levenshtein tolerance of prefix: len<4 → 0 edits, len 4-7 → 1 edit,
// len ≥8 → 2 edits. Results are deduplicated by ID (keeping the entry
// with the lowest edit distance), ordered by edit distance ascending with
// name as a tie-breaker, and capped at 100. Empty prefix returns an empty
// slice.
func (t *Trie) Search(prefix string) []Suggestion {
	if t.root == nil || prefix == "" {
		return []Suggestion{}
	}

	runes := []rune(prefix)
	for i, r := range runes {
		runes[i] = unicode.ToLower(r)
	}

	maxDist := maxEdits(len(runes))

	// initialRow[i] = dp[i][0] = i: cost of deleting i query chars vs empty path
	initialRow := make([]int, len(runes)+1)
	for i := range initialRow {
		initialRow[i] = i
	}

	type entry struct {
		s    *Suggestion
		dist int
	}
	byID := make(map[string]entry)

	// collectAll gathers every Suggestion in the subtree rooted at n, recording
	// dist as the prefix edit distance for all of them.
	var collectAll func(n *node, dist int)
	collectAll = func(n *node, dist int) {
		for _, s := range n.suggestions {
			if e, ok := byID[s.ID]; !ok || dist < e.dist {
				byID[s.ID] = entry{s: s, dist: dist}
			}
		}
		for _, child := range n.children {
			collectAll(child, dist)
		}
	}

	var dfs func(n *node, row []int, depth int)
	dfs = func(n *node, row []int, depth int) {
		if depth >= len(runes) {
			if row[len(runes)] <= maxDist {
				collectAll(n, row[len(runes)])
			}
			return
		}

		// Prune: if no position in the row can reach maxDist, abandon this branch.
		minVal := row[0]
		for _, v := range row[1:] {
			if v < minVal {
				minVal = v
			}
		}

		if minVal > maxDist {
			return
		}

		for c, child := range n.children {
			newRow := make([]int, len(runes)+1)
			newRow[0] = depth + 1
			for j := 1; j <= len(runes); j++ {
				cost := 1
				if runes[j-1] == c {
					cost = 0
				}
				newRow[j] = min(row[j]+1, newRow[j-1]+1, row[j-1]+cost)
			}
			dfs(child, newRow, depth+1)
		}
	}

	dfs(t.root, initialRow, 0)

	results := make([]entry, 0, len(byID))
	for _, e := range byID {
		results = append(results, e)
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].dist != results[j].dist {
			return results[i].dist < results[j].dist
		}
		return results[i].s.Name < results[j].s.Name
	})

	if len(results) > 100 {
		results = results[:100]
	}

	out := make([]Suggestion, len(results))
	for i, e := range results {
		out[i] = *e.s
	}

	return out
}
