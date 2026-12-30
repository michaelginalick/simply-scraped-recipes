package links

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/michaelginalick/recipe-app/internal/domain"
)

type fakeParser struct {
	recipe domain.Recipe
}

func (f fakeParser) Parse(_ io.Reader) domain.Recipe { return f.recipe }

func newClientWithParser(t *testing.T, body string, status int, p RecipeParser) *LinkClient {
	t.Helper()
	lc := NewLinkClient(
		WithRoundTripper(roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: status,
				Body:       io.NopCloser(strings.NewReader(body)),
				Header:     make(http.Header),
			}, nil
		})),
		WithParser(p),
	)

	return lc
}

// roundTripFunc lets a plain func satisfy http.RoundTripper.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func newClientServing(t *testing.T, body string, status int) *LinkClient {
	t.Helper()
	lc := NewLinkClient(
		WithRoundTripper(roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: status,
				Body:       io.NopCloser(strings.NewReader(body)),
				Header:     make(http.Header),
			}, nil
		})),
	)

	return lc
}

const recipePage = `<!DOCTYPE html>
<html>
<body>
  <span class="wprm-recipe-name">Chocolate Cake</span>
  <li class="wprm-recipe-ingredient">
    <span class="wprm-recipe-ingredient-amount">2</span>
    <span class="wprm-recipe-ingredient-unit">cups</span>
    <span class="wprm-recipe-ingredient-name">flour</span>
  </li>
  <div class="wprm-recipe-instruction-text">Mix and bake.</div>

  <a href="/chocolate-cake/">Chocolate Cake</a>
  <a href="/banana-bread/">Banana Bread</a>
  <a href="https://other.com/recipe/">External</a>
  <a href="/de/schokoladenkuchen/">German</a>
  <a href="/recipe/comments/1/">Comment</a>
  <a href="/search?q=cake">Has query</a>
</body>
</html>`

func TestExtractRecipeLinks_ParsesRecipe(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, recipePage)
	}))
	defer srv.Close()

	client := NewLinkClient()

	_, recipe, err := client.ExtractRecipeLinks(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("ExtractRecipeLinks: %v", err)
	}

	if recipe.Name != "Chocolate Cake" {
		t.Errorf("got name %q, want %q", recipe.Name, "Chocolate Cake")
	}

	if len(recipe.Ingredients) != 1 {
		t.Errorf("got %d ingredients, want 1", len(recipe.Ingredients))
	}

	if len(recipe.Instructions) != 1 {
		t.Errorf("got %d instructions, want 1", len(recipe.Instructions))
	}
}

func TestExtractRecipeLinks_FiltersLinks(t *testing.T) {
	t.Parallel()
	client := newClientServing(t, recipePage, http.StatusOK)

	urls, _, err := client.ExtractRecipeLinks(context.Background(), "https://example.com/page/")
	if err != nil {
		t.Fatalf("ExtractRecipeLinks: %v", err)
	}

	for _, u := range urls {
		if u.Host != "example.com" {
			t.Errorf("expected only example.com links, got %s", u)
		}

		if strings.Contains(u.Path, "/de/") {
			t.Errorf("should have filtered /de/ path: %s", u)
		}

		if strings.Contains(u.Path, "comments") {
			t.Errorf("should have filtered comments path: %s", u)
		}

		if u.RawQuery != "" {
			t.Errorf("should have filtered links with query params: %s", u)
		}
	}

	if len(urls) != 2 {
		t.Errorf("got %d urls, want 2 (/chocolate-cake/ and /banana-bread/)", len(urls))
	}
}

func TestExtractRecipeLinks_NonOKStatus(t *testing.T) {
	t.Parallel()
	client := newClientServing(t, "", http.StatusForbidden)

	_, _, err := client.ExtractRecipeLinks(context.Background(), "https://example.com/")
	if err == nil {
		t.Error("expected error for non-200 status, got nil")
	}
}

func TestExtractRecipeLinks_EmptyPage(t *testing.T) {
	t.Parallel()
	client := newClientServing(t, `<html><body><p>Nothing here.</p></body></html>`, http.StatusOK)

	urls, recipe, err := client.ExtractRecipeLinks(context.Background(), "https://example.com/")
	if err != nil {
		t.Fatalf("ExtractRecipeLinks: %v", err)
	}

	if len(urls) != 0 {
		t.Errorf("got %d urls, want 0", len(urls))
	}

	if recipe.Name != "" {
		t.Errorf("expected empty recipe name, got %q", recipe.Name)
	}
}

func TestExtractRecipeLinks_SetsUserAgent(t *testing.T) {
	t.Parallel()
	var gotUA string

	client := NewLinkClient(WithRoundTripper(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		gotUA = r.Header.Get("User-Agent")
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`<html><body></body></html>`)),
			Header:     make(http.Header),
		}, nil
	})))

	_, _, err := client.ExtractRecipeLinks(context.Background(), "https://example.com/")
	if err != nil {
		t.Error(fmt.Printf("unexpected error %v", err))
	}

	if gotUA == "" {
		t.Error("expected User-Agent header to be set, got empty string")
	}

	if strings.Contains(gotUA, "Go-http-client") {
		t.Errorf("User-Agent should not be the default Go client, got %q", gotUA)
	}
}

func TestNewLinkClient_DefaultTransport(t *testing.T) {
	t.Parallel()
	lc := NewLinkClient()

	if lc == nil {
		t.Error("expected non-nil LinkClient")
	}
}

func TestExtractRecipeLinks_AdditionalFilters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		href    string
		wantLen int
	}{
		// Fragment filter
		{name: "fragment #comments", href: "/recipe/#comments", wantLen: 0},
		{name: "fragment #respond", href: "/recipe/#respond", wantLen: 0},
		// File extension filter
		{name: "pdf extension", href: "/file.pdf", wantLen: 0},
		{name: "jpg extension", href: "/photo.jpg", wantLen: 0},
		{name: "jpg uppercase extension", href: "/photo.JPG", wantLen: 0},
		{name: "jpeg extension", href: "/photo.jpeg", wantLen: 0},
		{name: "png extension", href: "/photo.png", wantLen: 0},
		{name: "gif extension", href: "/anim.gif", wantLen: 0},
		{name: "webp extension", href: "/img.webp", wantLen: 0},
		{name: "svg extension", href: "/icon.svg", wantLen: 0},
		{name: "xml extension", href: "/feed.xml", wantLen: 0},
		{name: "css extension", href: "/style.css", wantLen: 0},
		{name: "js extension", href: "/app.js", wantLen: 0},
		// Path segment blocklist
		{name: "tag path", href: "/tag/desserts/", wantLen: 0},
		{name: "category path", href: "/category/cakes/", wantLen: 0},
		{name: "author path", href: "/author/john/", wantLen: 0},
		{name: "pagination /page/2/", href: "/page/2/", wantLen: 0},
		{name: "pagination /page/10/", href: "/page/10/", wantLen: 0},
		{name: "search path", href: "/search/", wantLen: 0},
		{name: "shop path", href: "/shop/", wantLen: 0},
		{name: "product path", href: "/product/cake/", wantLen: 0},
		{name: "cart path", href: "/cart/", wantLen: 0},
		{name: "checkout path", href: "/checkout/", wantLen: 0},
		{name: "account path", href: "/account/", wantLen: 0},
		{name: "login path", href: "/login/", wantLen: 0},
		{name: "register path", href: "/register/", wantLen: 0},
		{name: "signup path", href: "/signup/", wantLen: 0},
		{name: "about path", href: "/about/", wantLen: 0},
		{name: "contact path", href: "/contact/", wantLen: 0},
		{name: "privacy path", href: "/privacy-policy/", wantLen: 0},
		{name: "terms path", href: "/terms-of-service/", wantLen: 0},
		{name: "faq path", href: "/faq/", wantLen: 0},
		{name: "disclaimer path", href: "/disclaimer/", wantLen: 0},
		{name: "feed path", href: "/feed/", wantLen: 0},
		{name: "sitemap path", href: "/sitemap-index/", wantLen: 0},
		{name: "wp-admin path", href: "/wp-admin/edit.php", wantLen: 0},
		{name: "wp-json path", href: "/wp-json/wp/v2/posts", wantLen: 0},
		{name: "print path", href: "/print/recipe/", wantLen: 0},
		{name: "subscribe path", href: "/subscribe/", wantLen: 0},
		{name: "newsletter path", href: "/newsletter/", wantLen: 0},
		// Scheme allowlist
		{name: "ftp scheme", href: "ftp://example.com/recipe", wantLen: 0},
		// Self-link filter
		{name: "self link exact", href: "https://example.com/", wantLen: 0},
		// /page/ not followed by digit must pass
		{name: "page slug not filtered", href: "/my-page-title/", wantLen: 1},
		// valid recipe link must pass
		{name: "valid recipe link", href: "/chocolate-cake/", wantLen: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			body := fmt.Sprintf(`<html><body><a href="%s">link</a></body></html>`, tc.href)
			client := newClientServing(t, body, http.StatusOK)
			urls, _, err := client.ExtractRecipeLinks(t.Context(), "https://example.com/")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(urls) != tc.wantLen {
				t.Errorf("got %d urls, want %d; urls: %v", len(urls), tc.wantLen, urls)
			}
		})
	}
}

func TestExtractRecipeLinks_UsesFakeParser(t *testing.T) {
	t.Parallel()
	want := domain.Recipe{Name: "Injected Recipe"}
	client := newClientWithParser(t,
		`<html><body><a href="/page/">link</a></body></html>`,
		http.StatusOK,
		fakeParser{recipe: want},
	)

	_, got, err := client.ExtractRecipeLinks(context.Background(), "https://example.com/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.Name != want.Name {
		t.Errorf("got recipe name %q, want %q", got.Name, want.Name)
	}
}
