package dto

import (
	"testing"
	"time"

	"github.com/michaelginalick/recipe-app/internal/domain"
)

func TestNewRecipeResponse_ExposesSourceURLAndScrapedAt(t *testing.T) {
	t.Parallel()

	scrapedAt := time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)

	cases := []struct {
		name          string
		recipe        domain.Recipe
		wantSourceURL string
		wantScrapedAt *time.Time
	}{
		{
			name: "populates both fields",
			recipe: domain.Recipe{
				Name:      "Pasta",
				SourceURL: "https://example.com/pasta",
				ScrapedAt: scrapedAt,
			},
			wantSourceURL: "https://example.com/pasta",
			wantScrapedAt: &scrapedAt,
		},
		{
			name: "zero scraped_at yields nil",
			recipe: domain.Recipe{
				Name:      "Pasta",
				SourceURL: "https://example.com/pasta",
			},
			wantSourceURL: "https://example.com/pasta",
			wantScrapedAt: nil,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			resp := NewRecipeResponse("42", c.recipe)

			if resp.SourceURL != c.wantSourceURL {
				t.Errorf("SourceURL: got %q, want %q", resp.SourceURL, c.wantSourceURL)
			}

			if c.wantScrapedAt == nil {
				if resp.ScrapedAt != nil {
					t.Errorf("ScrapedAt: got %v, want nil", resp.ScrapedAt)
				}
			} else if resp.ScrapedAt == nil || !resp.ScrapedAt.Equal(*c.wantScrapedAt) {
				t.Errorf("ScrapedAt: got %v, want %v", resp.ScrapedAt, c.wantScrapedAt)
			}
		})
	}
}

func TestSubmitJobRequest_Validate(t *testing.T) {
	cases := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"valid http", "http://example.com/recipe", false},
		{"valid https", "https://example.com/recipe", false},
		{"empty url", "", true},
		{"no scheme", "example.com/recipe", true},
		{"ftp scheme", "ftp://example.com/recipe", true},
		{"no host", "https://", true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := (SubmitJobRequest{URL: c.url}).Validate()
			if (err != nil) != c.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
}
