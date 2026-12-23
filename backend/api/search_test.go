package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"

	"backend/models"
	"backend/scryfall"
	"backend/services"
	"backend/utils"

	goscryfall "github.com/BlueMonday/go-scryfall"
	"github.com/gofiber/fiber/v3"
)

// searchCardSource is a cardSource fake whose search behaviour is set per test.
type searchCardSource struct {
	search       func(query string, opts scryfall.SearchOptions) (scryfall.SearchResult, error)
	autocomplete func(query string) ([]string, error)
	fuzzyName    func(name string) (string, error)
	lastQuery    string
	lastOpts     scryfall.SearchOptions
	fuzzyCalls   int
}

func (s *searchCardSource) SearchWithOptions(_ context.Context, query string, opts scryfall.SearchOptions) (scryfall.SearchResult, error) {
	s.lastQuery = query
	s.lastOpts = opts
	if s.search == nil {
		return scryfall.SearchResult{Page: opts.Page}, nil
	}
	return s.search(query, opts)
}

func (s *searchCardSource) GetByID(context.Context, string) (goscryfall.Card, error) {
	return goscryfall.Card{}, errors.New("not implemented")
}

func (s *searchCardSource) Autocomplete(_ context.Context, query string) ([]string, error) {
	if s.autocomplete == nil {
		return nil, nil
	}
	return s.autocomplete(query)
}

func (s *searchCardSource) FuzzyName(_ context.Context, name string) (string, error) {
	s.fuzzyCalls++
	if s.fuzzyName == nil {
		return "", &goscryfall.Error{Status: http.StatusNotFound, Code: "not_found"}
	}
	return s.fuzzyName(name)
}

// setupSearchTestApp wires the real SearchHandler to an in-memory database and
// the given fake card source.
func setupSearchTestApp(t *testing.T, source cardSource) *fiber.App {
	t.Helper()
	app, _ := setupSearchTestAppWithSettings(t, source)
	return app
}

// setupSearchTestAppWithSettings is setupSearchTestApp, also returning the
// settings service so a test can change saved search settings.
func setupSearchTestAppWithSettings(t *testing.T, source cardSource) (*fiber.App, *services.SettingsService) {
	t.Helper()
	s := setupCollectionSearch(t)
	if err := s.db.AutoMigrate(&models.Setting{}); err != nil {
		t.Fatalf("failed to migrate settings: %v", err)
	}
	settings := services.NewSettingsService(s.db)
	handler := NewSearchHandler(source, s.db, settings)
	app := fiber.New()
	app.Get("/api/search", handler.Search)
	app.Get("/api/search/autocomplete", handler.Autocomplete)
	return app, settings
}

func doSearch(t *testing.T, app *fiber.App, target string) *http.Response {
	t.Helper()
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, target, nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

func decodeJSON[T any](t *testing.T, resp *http.Response) T {
	t.Helper()
	var v T
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	return v
}

func TestSearch_Success(t *testing.T) {
	source := &searchCardSource{
		search: func(_ string, opts scryfall.SearchOptions) (scryfall.SearchResult, error) {
			return scryfall.SearchResult{
				Cards: []goscryfall.Card{
					{ID: "card-1", OracleID: "oracle-123", Name: "Lightning Bolt"},
					{ID: "card-2", OracleID: "oracle-123", Name: "Lightning Bolt", SetName: "Alpha"},
				},
				TotalCards: 50,
				HasMore:    true,
				Page:       opts.Page,
			}, nil
		},
	}
	app := setupSearchTestApp(t, source)

	resp := doSearch(t, app, "/api/search?q=lightning+bolt")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	result := decodeJSON[SearchResponse](t, resp)

	// The saved default search (game:paper) is appended to the user's query.
	if source.lastQuery != "lightning bolt game:paper" {
		t.Errorf("unexpected query sent to Scryfall: %q", source.lastQuery)
	}
	if len(result.Data) != 2 {
		t.Fatalf("expected 2 cards, got %d", len(result.Data))
	}
	if result.Data[0].OracleID != "oracle-123" {
		t.Errorf("expected oracle_id 'oracle-123', got %q", result.Data[0].OracleID)
	}
	if result.TotalCards != 50 || !result.HasMore || result.Page != 1 {
		t.Errorf("unexpected pagination: total=%d has_more=%v page=%d", result.TotalCards, result.HasMore, result.Page)
	}
	if result.Warnings == nil || len(result.Warnings) != 0 {
		t.Errorf("expected empty, non-nil warnings, got %#v", result.Warnings)
	}
}

func TestSearch_PassesThroughWarnings(t *testing.T) {
	warning := "Invalid expression “c:wc” was ignored. A card cannot be both colored and colorless."
	source := &searchCardSource{
		search: func(_ string, opts scryfall.SearchOptions) (scryfall.SearchResult, error) {
			return scryfall.SearchResult{
				Cards:      []goscryfall.Card{{ID: "card-1", OracleID: "oracle-1", Name: "Test Card"}},
				TotalCards: 1,
				Page:       opts.Page,
				Warnings:   []string{warning},
			}, nil
		},
	}
	app := setupSearchTestApp(t, source)

	resp := doSearch(t, app, "/api/search?q=c:wc")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	result := decodeJSON[SearchResponse](t, resp)
	if !slices.Equal(result.Warnings, []string{warning}) {
		t.Errorf("expected warnings %q, got %q", []string{warning}, result.Warnings)
	}
}

func TestSearch_NoMatchesReturnsEmptyResult(t *testing.T) {
	source := &searchCardSource{
		search: func(string, scryfall.SearchOptions) (scryfall.SearchResult, error) {
			return scryfall.SearchResult{}, &goscryfall.Error{
				Status:  http.StatusNotFound,
				Code:    "not_found",
				Details: "Your query didn’t match any cards.",
			}
		},
	}
	app := setupSearchTestApp(t, source)

	resp := doSearch(t, app, "/api/search?q=lightnig+bolt&page=2")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	// Decode loosely so a null data array would be caught.
	raw := decodeJSON[map[string]json.RawMessage](t, resp)
	if string(raw["data"]) != "[]" {
		t.Errorf("expected data to be [], got %s", raw["data"])
	}
	if string(raw["warnings"]) != "[]" {
		t.Errorf("expected warnings to be [], got %s", raw["warnings"])
	}
	if string(raw["total_cards"]) != "0" || string(raw["has_more"]) != "false" || string(raw["page"]) != "2" {
		t.Errorf("unexpected pagination: total_cards=%s has_more=%s page=%s", raw["total_cards"], raw["has_more"], raw["page"])
	}
}

func TestSearch_ScryfallErrorsPassThrough(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
		wantWarns  []string
	}{
		{
			name: "bad request keeps its warnings",
			err: &goscryfall.Error{
				Status:   http.StatusBadRequest,
				Code:     "bad_request",
				Details:  "All of your terms were ignored.",
				Warnings: []string{"Invalid expression “c:wc” was ignored."},
			},
			wantStatus: http.StatusBadRequest,
			wantCode:   "bad_request",
			wantWarns:  []string{"Invalid expression “c:wc” was ignored."},
		},
		{
			name:       "rate limited",
			err:        &goscryfall.Error{Status: http.StatusTooManyRequests, Code: "rate_limited"},
			wantStatus: http.StatusTooManyRequests,
			wantCode:   "rate_limited",
		},
		{
			name:       "upstream outage",
			err:        &goscryfall.Error{Status: http.StatusInternalServerError, Code: "internal"},
			wantStatus: http.StatusServiceUnavailable,
			wantCode:   "internal",
		},
		{
			name:       "non-Scryfall error",
			err:        errors.New("connection refused"),
			wantStatus: http.StatusInternalServerError,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := &searchCardSource{
				search: func(string, scryfall.SearchOptions) (scryfall.SearchResult, error) {
					return scryfall.SearchResult{}, tc.err
				},
			}
			app := setupSearchTestApp(t, source)

			resp := doSearch(t, app, "/api/search?q=test")
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("expected status %d, got %d", tc.wantStatus, resp.StatusCode)
			}
			body := decodeJSON[utils.EnhancedErrorResponse](t, resp)
			if body.Error != "failed to search cards" {
				t.Errorf("unexpected error message: %q", body.Error)
			}
			if body.Code != tc.wantCode {
				t.Errorf("expected code %q, got %q", tc.wantCode, body.Code)
			}
			if !slices.Equal(body.Warnings, tc.wantWarns) {
				t.Errorf("expected warnings %q, got %q", tc.wantWarns, body.Warnings)
			}
		})
	}
}

func TestSearch_MissingQuery(t *testing.T) {
	app := setupSearchTestApp(t, &searchCardSource{})

	resp := doSearch(t, app, "/api/search")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
	body := decodeJSON[map[string]string](t, resp)
	if body["error"] != "query parameter 'q' is required" {
		t.Errorf("unexpected error message: %s", body["error"])
	}
}

func TestSearch_Pagination(t *testing.T) {
	source := &searchCardSource{}
	app := setupSearchTestApp(t, source)

	resp := doSearch(t, app, "/api/search?q=test&page=3")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	if source.lastOpts.Page != 3 {
		t.Errorf("expected page 3 sent to Scryfall, got %d", source.lastOpts.Page)
	}
	if result := decodeJSON[SearchResponse](t, resp); result.Page != 3 {
		t.Errorf("expected Page 3, got %d", result.Page)
	}
}

func TestSearch_InvalidPage(t *testing.T) {
	source := &searchCardSource{}
	app := setupSearchTestApp(t, source)

	resp := doSearch(t, app, "/api/search?q=test&page=-5")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	if source.lastOpts.Page != 1 {
		t.Errorf("expected page to be normalized to 1, got %d", source.lastOpts.Page)
	}
}

func TestSearch_CardImage(t *testing.T) {
	imageURL := "https://example.com/grid/card.webp"
	source := &searchCardSource{
		search: func(_ string, opts scryfall.SearchOptions) (scryfall.SearchResult, error) {
			return scryfall.SearchResult{
				Cards: []goscryfall.Card{
					{
						ID: "with-image", OracleID: "oracle-1", Name: "Test Card",
						ImageURIs: &goscryfall.ImageURIs{Grid: imageURL, PNG: "https://example.com/png/card.png"},
					},
					{ID: "without-image", OracleID: "oracle-2", Name: "Other Card"},
				},
				TotalCards: 2,
				Page:       opts.Page,
			}, nil
		},
	}
	app := setupSearchTestApp(t, source)

	result := decodeJSON[SearchResponse](t, doSearch(t, app, "/api/search?q=test"))
	if len(result.Data) != 2 {
		t.Fatalf("expected 2 cards, got %d", len(result.Data))
	}
	if got := result.Data[0].ImageURI; got == nil || *got != imageURL {
		t.Errorf("expected ImageURI %q, got %v", imageURL, got)
	}
	if result.Data[1].ImageURI != nil {
		t.Error("expected ImageURI to be nil for card without image")
	}
}

func TestHasLanguageClause(t *testing.T) {
	cases := []struct {
		name  string
		query string
		want  bool
	}{
		{"short form", "l:de", true},
		{"long form", "lang:german", true},
		{"engine alias", "language:ja", true},
		{"negated alias", "-language:en", true},
		{"uppercase", "L:EN", true},
		{"mixed case lang", "LaNg:fr", true},
		{"negated short", "-l:en", true},
		{"negated long", "-lang:en", true},
		{"bang negated", "!l:en", true},
		{"with surrounding terms", "name:foo l:de set:lea", true},
		{"trailing", "lightning bolt l:de", true},
		{"leading whitespace", "  l:de", true},

		{"empty", "", false},
		{"plain text", "lightning bolt", false},
		{"legal: not a language", "legal:standard", false},
		{"loyalty: not a language", "loyalty:3", false},
		{"layout: not a language", "layout:normal", false},
		{"name with l in it", "name:lightning", false},
		{"colon in text", "foo:bar", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := hasLanguageClause(tc.query); got != tc.want {
				t.Errorf("hasLanguageClause(%q) = %v, want %v", tc.query, got, tc.want)
			}
		})
	}
}

func TestApplyLanguage(t *testing.T) {
	cases := []struct {
		name         string
		query        string
		explicit     string
		savedDefault string
		want         string
	}{
		// Saved-default fallback (no explicit override)
		{"no explicit, empty default is no-op", "lightning bolt", "", "", "lightning bolt"},
		{"no explicit, english default is no-op", "lightning bolt", "", "en", "lightning bolt"},
		{"no explicit, german default appended", "lightning bolt", "", "de", "lightning bolt l:de"},
		{"no explicit, french default appended", "lightning bolt", "", "fr", "lightning bolt l:fr"},

		// Explicit override (per-request dropdown choice)
		{"explicit english is appended (no longer a no-op)", "lightning bolt", "en", "de", "lightning bolt l:en"},
		{"explicit german wins over english default", "lightning bolt", "de", "en", "lightning bolt l:de"},
		{"explicit french wins over german default", "lightning bolt", "fr", "de", "lightning bolt l:fr"},
		{"explicit english appended even with empty default", "lightning bolt", "en", "", "lightning bolt l:en"},

		// Typed clause in query always wins
		{"existing l: clause beats explicit", "lightning bolt l:en", "de", "fr", "lightning bolt l:en"},
		{"existing lang: clause beats explicit", "lightning bolt lang:german", "fr", "en", "lightning bolt lang:german"},
		{"negated language clause beats explicit", "lightning bolt -l:en", "de", "fr", "lightning bolt -l:en"},

		// Non-language clauses don't false-match
		{"loyalty does not look like a language clause", "loyalty:3", "", "de", "loyalty:3 l:de"},
		{"legal does not look like a language clause", "legal:standard", "fr", "", "legal:standard l:fr"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := applyLanguage(tc.query, tc.explicit, tc.savedDefault); got != tc.want {
				t.Errorf("applyLanguage(%q, %q, %q) = %q, want %q",
					tc.query, tc.explicit, tc.savedDefault, got, tc.want)
			}
		})
	}
}

// fiber:context-methods migrated

func setSearchSettings(t *testing.T, settings *services.SettingsService, kv map[string]string) {
	t.Helper()
	for k, v := range kv {
		if err := settings.Set(context.Background(), k, v); err != nil {
			t.Fatalf("failed to set %s: %v", k, err)
		}
	}
}

func TestSearch_UsesSettingsDefaults(t *testing.T) {
	cases := []struct {
		name   string
		target string
		want   string
	}{
		{name: "saved defaults", target: "/api/search?q=bolt", want: "bolt -is:digital l:ja"},
		{name: "explicit lang overrides saved default", target: "/api/search?q=bolt&lang=en", want: "bolt -is:digital l:en"},
		{name: "typed lang clause wins", target: "/api/search?q=bolt+lang:de", want: "bolt lang:de -is:digital"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := &searchCardSource{}
			app, settings := setupSearchTestAppWithSettings(t, source)
			setSearchSettings(t, settings, map[string]string{
				"scryfall_default_search":   "-is:digital",
				"scryfall_default_language": "ja",
			})

			resp := doSearch(t, app, tc.target)
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
			}
			if source.lastQuery != tc.want {
				t.Errorf("query = %q, want %q", source.lastQuery, tc.want)
			}
		})
	}
}

func TestSearch_UniqueMode(t *testing.T) {
	cases := []struct {
		setting string
		want    goscryfall.UniqueMode
	}{
		{setting: "cards", want: goscryfall.UniqueModeCards},
		{setting: "art", want: goscryfall.UniqueModeArt},
		{setting: "Prints", want: goscryfall.UniqueModePrints},
		{setting: "bogus", want: goscryfall.UniqueModeCards},
	}
	for _, tc := range cases {
		t.Run(tc.setting, func(t *testing.T) {
			source := &searchCardSource{}
			app, settings := setupSearchTestAppWithSettings(t, source)
			setSearchSettings(t, settings, map[string]string{"scryfall_unique_mode": tc.setting})

			resp := doSearch(t, app, "/api/search?q=bolt")
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
			}
			if source.lastOpts.UniqueMode != tc.want {
				t.Errorf("unique mode = %q, want %q", source.lastOpts.UniqueMode, tc.want)
			}
		})
	}
}

func TestAutocomplete(t *testing.T) {
	notFound := &goscryfall.Error{Status: http.StatusNotFound, Code: "not_found"}
	cases := []struct {
		name           string
		query          string
		autocomplete   func(string) ([]string, error)
		fuzzyName      func(string) (string, error)
		want           []string
		wantFuzzyCalls int
	}{
		{
			name:         "prefix matches skip the fuzzy lookup and are capped at five",
			query:        "lightning",
			autocomplete: func(string) ([]string, error) { return []string{"a", "b", "c", "d", "e", "f"}, nil },
			want:         []string{"a", "b", "c", "d", "e"},
		},
		{
			name:           "a typo falls back to the fuzzy name match",
			query:          "lightnig bolt",
			autocomplete:   func(string) ([]string, error) { return []string{}, nil },
			fuzzyName:      func(string) (string, error) { return "Lightning Bolt", nil },
			want:           []string{"Lightning Bolt"},
			wantFuzzyCalls: 1,
		},
		{
			name:           "no fuzzy match gives no suggestions",
			query:          "t:dragon c:r",
			autocomplete:   func(string) ([]string, error) { return nil, nil },
			fuzzyName:      func(string) (string, error) { return "", notFound },
			want:           []string{},
			wantFuzzyCalls: 1,
		},
		{
			name:         "an autocomplete failure skips the fuzzy lookup",
			query:        "bolt",
			autocomplete: func(string) ([]string, error) { return nil, errors.New("upstream down") },
			want:         []string{},
		},
		{
			name:  "queries under two characters are not looked up",
			query: "l",
			want:  []string{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := &searchCardSource{autocomplete: tc.autocomplete, fuzzyName: tc.fuzzyName}
			app := setupSearchTestApp(t, source)

			resp := doSearch(t, app, "/api/search/autocomplete?q="+url.QueryEscape(tc.query))
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
			}
			body := decodeJSON[AutocompleteResponse](t, resp)
			if body.Suggestions == nil || !slices.Equal(body.Suggestions, tc.want) {
				t.Errorf("expected suggestions %q, got %#v", tc.want, body.Suggestions)
			}
			if source.fuzzyCalls != tc.wantFuzzyCalls {
				t.Errorf("expected %d fuzzy lookups, got %d", tc.wantFuzzyCalls, source.fuzzyCalls)
			}
		})
	}
}
