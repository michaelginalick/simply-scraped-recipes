package dto

import (
	"testing"
	"time"

	"github.com/michaelginalick/recipe-app/internal/domain"
)

func TestNewRecipeResponse_ExposesSourceURLAndScrapedAt(t *testing.T) {
	scrapedAt := time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)
	rec := domain.Recipe{
		Name:      "Pasta",
		SourceURL: "https://example.com/pasta",
		ScrapedAt: scrapedAt,
	}

	resp := NewRecipeResponse("42", rec)

	if resp.SourceURL != "https://example.com/pasta" {
		t.Errorf("SourceURL: got %q, want %q", resp.SourceURL, "https://example.com/pasta")
	}

	if !resp.ScrapedAt.Equal(scrapedAt) {
		t.Errorf("ScrapedAt: got %v, want %v", resp.ScrapedAt, scrapedAt)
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
