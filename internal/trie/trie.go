package trie

import (
	"fmt"
	"sort"
	"unicode"
)

const (
	// DefaultResultCap is the maximum number of results Search returns.
	DefaultResultCap = 100
	// DefaultOneTierThreshold is the minimum prefix length at which one edit is
	// tolerated; prefixes shorter than this require an exact match.
	DefaultOneTierThreshold = 4
	// DefaultTwoTierThreshold is the maximum prefix length at which one edit is
	// tolerated; prefixes longer than this allow two edits.
	DefaultTwoTierThreshold = 7
)

// Option configures a Trie constructed by New.
type Option func(*Trie)

// WithResultCap sets the maximum number of results returned by Search.
func WithResultCap(n int) Option {
	return func(t *Trie) { t.resultCap = n }
}

// WithOneTierThreshold sets the minimum prefix length at which one edit is
// tolerated. Prefix lengths below this require an exact match.
func WithOneTierThreshold(n int) Option {
	return func(t *Trie) { t.oneTierThreshold = n }
}

// WithTwoTierThreshold sets the maximum prefix length at which one edit is
// tolerated. Prefix lengths above this allow two edits.
func WithTwoTierThreshold(n int) Option {
	return func(t *Trie) { t.twoTierThreshold = n }
}

// Suggestion is a recipe search result containing its unique ID and display name.
type Suggestion struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type node struct {
	children    map[rune]*node
	suggestions []*Suggestion
}

func newNode() *node {
	return &node{children: make(map[rune]*node)}
}

// Trie is an in-memory prefix index with fuzzy (Levenshtein) search.
// Construct with New; the zero value is not valid.
type Trie struct {
	root             *node
	resultCap        int
	oneTierThreshold int
	twoTierThreshold int
}

// New returns an empty Trie. Pass Option values to override the default
// tolerances or the result cap. Returns an error if any option produces a
// non-positive value.
func New(opts ...Option) (*Trie, error) {
	t := &Trie{
		root:             newNode(),
		resultCap:        DefaultResultCap,
		oneTierThreshold: DefaultOneTierThreshold,
		twoTierThreshold: DefaultTwoTierThreshold,
	}
	for _, opt := range opts {
		opt(t)
	}
	if t.resultCap <= 0 {
		return nil, fmt.Errorf("trie: resultCap must be > 0, got %d", t.resultCap)
	}
	if t.oneTierThreshold <= 0 {
		return nil, fmt.Errorf("trie: oneTierThreshold must be > 0, got %d", t.oneTierThreshold)
	}
	if t.twoTierThreshold <= 0 {
		return nil, fmt.Errorf("trie: twoTierThreshold must be > 0, got %d", t.twoTierThreshold)
	}
	return t, nil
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

func (t *Trie) insert(id, indexText, displayName string) {
	s := &Suggestion{ID: id, Name: displayName}

	for _, word := range tokenize(indexText) {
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

// Insert indexes every word in name under id. Words are split on
// non-letter/non-digit boundaries and stored lowercased. Calling Insert
// multiple times with the same id (e.g. once for the recipe name and once
// for ingredient words) is the intended way to broaden search coverage;
// Search deduplicates by id, keeping the lowest edit distance across all
// indexed words.
// func (t *Trie) Insert(id, name string) {
// 	t.insert(id, name, name)
// }

// InsertAs indexes every word in indexText under id, storing displayName
// as the human-readable label in returned Suggestions. Use when the indexed
// text (e.g. an ingredient name) differs from what should appear in results.
func (t *Trie) InsertAs(id, indexText, displayName string) {
	t.insert(id, indexText, displayName)
}

func (t *Trie) maxEdits(prefixLen int) int {
	switch {
	case prefixLen < t.oneTierThreshold:
		return 0
	case prefixLen <= t.twoTierThreshold:
		return 1
	default:
		return 2
	}
}

// Search returns suggestions whose indexed words have a prefix within
// Levenshtein tolerance of prefix. Tolerance tiers are governed by
// DefaultOneTierThreshold and DefaultTwoTierThreshold (overridable via
// WithOneTierThreshold/WithTwoTierThreshold). Results are deduplicated by
// ID (keeping the entry with the lowest edit distance), ordered by edit
// distance ascending with name as a tie-breaker, and capped at
// DefaultResultCap (overridable via WithResultCap). Empty prefix returns
// an empty slice.
func (t *Trie) Search(prefix string) []Suggestion {
	if t.root == nil || prefix == "" {
		return []Suggestion{}
	}

	runes := []rune(prefix)
	for i, r := range runes {
		runes[i] = unicode.ToLower(r)
	}

	maxDist := t.maxEdits(len(runes))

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

	if len(results) > t.resultCap {
		results = results[:t.resultCap]
	}

	out := make([]Suggestion, len(results))
	for i, e := range results {
		out[i] = *e.s
	}

	return out
}
