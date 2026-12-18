package domain

import (
	"errors"
	"time"
)

var (
	ErrNotFound         = errors.New("recipe not found")
	ErrAlreadyExists    = errors.New("recipe already exists")
	ErrJobNotFound      = errors.New("job not found")
	ErrJobAlreadyExists = errors.New("job already exists for this url")
	ErrProbeTimeout     = errors.New("probe timed out")
	ErrTooManyRequests  = errors.New("too many requests 429")
)

// Suggestion is a recipe autocomplete result.
type Suggestion struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Recipe struct {
	ID           string
	Name         string
	Ingredients  []Ingredient
	Instructions []Instruction
	// SourceURL is the URL from which this recipe was scraped.
	SourceURL string
	// ScrapedAt is the time at which this recipe was scraped.
	ScrapedAt time.Time
}

type Ingredient struct {
	Name string
}

type Instruction struct {
	Step string
}
