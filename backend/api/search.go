package api

import (
	"backend/cardquery"
	"backend/models"
	"backend/scryfall"
	"backend/services"
	"backend/utils"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"

	goscryfall "github.com/BlueMonday/go-scryfall"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// languageClauseRegExp matches a typed language clause. `language:` is the
// local engine's alias (cardquery); the frontend mirrors this pattern in
// frontend/src/lib/utils/language-clause.ts.
var languageClauseRegExp = regexp.MustCompile(`(?i)(^|\s)[-!]?(l|lang|language):`)

// cardSource is the part of the Scryfall client the search handler uses.
type cardSource interface {
	SearchWithOptions(ctx context.Context, query string, opts scryfall.SearchOptions) (scryfall.SearchResult, error)
	GetByID(ctx context.Context, id string) (goscryfall.Card, error)
	Autocomplete(ctx context.Context, query string) ([]string, error)
	FuzzyName(ctx context.Context, name string) (string, error)
}

// SearchHandler handles card search endpoints
type SearchHandler struct {
	client          cardSource
	db              *gorm.DB
	settingsService *services.SettingsService
	allocation      *services.AllocationService
}

// NewSearchHandler creates a new search handler
func NewSearchHandler(client cardSource, db *gorm.DB, settingsService *services.SettingsService) *SearchHandler {
	return &SearchHandler{
		client:          client,
		db:              db,
		settingsService: settingsService,
		allocation:      services.NewAllocationService(db),
	}
}

// SearchResponse wraps search results with pagination metadata. Each result
// carries its inventory data and deck availability: per card, plus the free
// copies of each owned printing (`deck.printings`) for the per-printing badge.
// Warnings holds Scryfall's non-fatal notes about the query (e.g. an invalid
// clause it ignored) and is always present, possibly empty.
// tygo:export
type SearchResponse struct {
	Data       []InventoryCard `json:"data"`
	Page       int             `json:"page"`
	TotalCards int             `json:"total_cards"`
	HasMore    bool            `json:"has_more"`
	Warnings   []string        `json:"warnings"`
}

// CardPrices represents card pricing information
// tygo:export
type CardPrices struct {
	USD       string `json:"usd,omitempty"`
	USDFoil   string `json:"usd_foil,omitempty"`
	USDEtched string `json:"usd_etched,omitempty"`
	EUR       string `json:"eur,omitempty"`
	EURFoil   string `json:"eur_foil,omitempty"`
	Tix       string `json:"tix,omitempty"`
}

// CardLegality is one format in which a card is playable (legal or restricted).
// tygo:export
type CardLegality struct {
	Format     string `json:"format"` // Scryfall legalities key
	Name       string `json:"name"`
	Restricted bool   `json:"restricted,omitempty"`
}

// CardResult represents a card in search results
// tygo:export
type CardResult struct {
	ID          string  `json:"id"`
	OracleID    string  `json:"oracle_id"`
	Name        string  `json:"name"`
	PrintedName *string `json:"printed_name,omitempty"`
	// OracleText is the English Oracle text. Multi-face cards join their faces'
	// text with a "\n//\n" line, in face order.
	OracleText string `json:"oracle_text,omitempty"`
	// PrintedText is the text as printed on a non-English card, in its
	// language, joined across faces like OracleText. Empty for English cards
	// and when Scryfall has no localized text.
	PrintedText     string     `json:"printed_text,omitempty"`
	SetCode         string     `json:"set_code,omitempty"`
	SetName         string     `json:"set_name,omitempty"`
	CollectorNumber string     `json:"collector_number,omitempty"`
	Language        string     `json:"language"`
	ImageURI        *string    `json:"image_uri,omitempty"`
	ColorIdentity   []string   `json:"color_identity"`
	Finishes        []string   `json:"finishes"`
	FrameEffects    []string   `json:"frame_effects,omitempty"`
	PromoTypes      []string   `json:"promo_types,omitempty"`
	EDHRECRank      *int       `json:"edhrec_rank,omitempty"`
	Prices          CardPrices `json:"prices"`
	// Legalities lists the supported paper formats in which the card is
	// playable (legal or restricted), in display order. Nil for deck extras
	// (tokens, emblems, art cards, ...) where format legality does not apply;
	// an empty slice for real cards not legal in any format.
	Legalities []CardLegality `json:"legalities" tstype:"CardLegality[] | null"`
}

// CardInventoryData represents inventory information for a card
// tygo:export
type CardInventoryData struct {
	ThisPrinting   []models.Inventory `json:"this_printing"`
	OtherPrintings []models.Inventory `json:"other_printings"`
	TotalQuantity  int                `json:"total_quantity"`
}

// EnhancedCardResult represents a card with inventory information
// tygo:export
type EnhancedCardResult struct {
	CardResult `tstype:",extends"`
	Inventory  CardInventoryData `json:"inventory"`
}

// Search searches for cards by query string
func (h *SearchHandler) Search(c fiber.Ctx) error {
	q := c.Query("q")
	if q == "" {
		return utils.ReturnError(c, fiber.StatusBadRequest, "query parameter 'q' is required")
	}

	// finish:, qty and free describe your copies; Scryfall can't answer them.
	if keyword := cardquery.CollectionOnlyKeyword(q); keyword != "" {
		return c.Status(fiber.StatusBadRequest).JSON(QueryErrorResponse{
			Error:   fmt.Sprintf("`%s` only works in your collection", keyword),
			Code:    "collection_only",
			Keyword: keyword,
		})
	}

	page := fiber.Query[int](c, "page", 1)
	if page < 1 {
		page = 1
	}

	ctx := c.RequestCtx()
	query := h.scopedQuery(ctx, q, strings.TrimSpace(c.Query("lang")))

	result, err := h.client.SearchWithOptions(ctx, query, scryfall.SearchOptions{
		Page:       page,
		UniqueMode: h.uniqueMode(ctx),
	})
	if err != nil {
		// A search that matches nothing is an empty result, not a failure.
		if notFound, ok := scryfallNotFound(err); ok {
			return c.JSON(SearchResponse{
				Data:     []InventoryCard{},
				Page:     page,
				Warnings: nonNilStrings(notFound.Warnings),
			})
		}
		return utils.HandleScryfallError(c, err, "failed to search cards")
	}

	results, err := h.inventoryCards(ctx, result.Cards, h.inventoryByOracle(ctx, result.Cards))
	if err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to compute deck availability", "allocation service failed", err)
	}

	return c.JSON(SearchResponse{
		Data:       results,
		Page:       result.Page,
		TotalCards: result.TotalCards,
		HasMore:    result.HasMore,
		Warnings:   nonNilStrings(result.Warnings),
	})
}

// scopedQuery appends the saved default search and a language clause to base.
// The language is explicitLang when set, otherwise the saved default (see
// applyLanguage).
func (h *SearchHandler) scopedQuery(ctx context.Context, base, explicitLang string) string {
	defaultSearch, err := h.settingsService.Get(ctx, "scryfall_default_search")
	if err != nil {
		slog.Warn("failed to get scryfall_default_search setting", "component", "search", "error", err)
		defaultSearch = ""
	}

	defaultLang, err := h.settingsService.Get(ctx, "scryfall_default_language")
	if err != nil {
		slog.Warn("failed to get scryfall_default_language setting", "component", "search", "error", err)
		defaultLang = ""
	}

	query := base
	if defaultSearch != "" {
		query = query + " " + defaultSearch
	}
	return applyLanguage(query, explicitLang, defaultLang)
}

// uniqueMode reads the scryfall_unique_mode setting, defaulting to cards.
func (h *SearchHandler) uniqueMode(ctx context.Context) goscryfall.UniqueMode {
	mode, err := h.settingsService.Get(ctx, "scryfall_unique_mode")
	if err != nil {
		slog.Warn("failed to get scryfall_unique_mode setting", "component", "search", "error", err)
		return goscryfall.UniqueModeCards
	}

	switch strings.ToLower(mode) {
	case "cards":
		return goscryfall.UniqueModeCards
	case "art":
		return goscryfall.UniqueModeArt
	case "prints":
		return goscryfall.UniqueModePrints
	default:
		slog.Warn("unknown unique mode, defaulting to cards", "component", "search", "unique_mode", mode)
		return goscryfall.UniqueModeCards
	}
}

// scryfallNotFound reports whether err is Scryfall's not_found error, which
// Scryfall returns for a search that matches nothing.
func scryfallNotFound(err error) (*goscryfall.Error, bool) {
	var scryfallErr *goscryfall.Error
	if errors.As(err, &scryfallErr) && scryfallErr.Code == "not_found" {
		return scryfallErr, true
	}
	return nil, false
}

// inventoryByOracle loads the inventory rows for the cards' Oracle IDs, grouped
// by Oracle ID. A failed lookup is logged and yields no rows, so search results
// still show without inventory.
func (h *SearchHandler) inventoryByOracle(ctx context.Context, cards []goscryfall.Card) map[string][]models.Inventory {
	byOracle := make(map[string][]models.Inventory)
	if len(cards) == 0 {
		return byOracle
	}

	oracleIDs := make([]string, len(cards))
	for i, card := range cards {
		oracleIDs[i] = card.OracleID
	}

	var rows []models.Inventory
	if err := h.db.WithContext(ctx).Preload("StorageLocation").
		Where("oracle_id IN ?", oracleIDs).
		Find(&rows).Error; err != nil {
		slog.Warn("inventory lookup failed", "component", "search", "error", err)
	}

	for _, inv := range rows {
		byOracle[inv.OracleID] = append(byOracle[inv.OracleID], inv)
	}
	return byOracle
}

// inventoryCards turns Scryfall cards into InventoryCard results: each card's
// Oracle inventory split by printing, English price back-fill for non-English
// printings, and per-Oracle deck availability. The result is never nil.
func (h *SearchHandler) inventoryCards(
	ctx context.Context,
	cards []goscryfall.Card,
	inventoryByOracle map[string][]models.Inventory,
) ([]InventoryCard, error) {
	enhanced := make([]EnhancedCardResult, len(cards))
	ptrs := make([]*CardResult, len(cards))
	for i, card := range cards {
		enhanced[i] = EnhancedCardResult{
			CardResult: BuildCardResult(card),
			Inventory:  buildOracleInventoryData(card.ID, inventoryByOracle[card.OracleID]),
		}
		ptrs[i] = &enhanced[i].CardResult
	}
	BackfillEnglishPrices(h.db.WithContext(ctx), ptrs)

	availability, err := h.allocation.ComputeAvailability(ctx)
	if err != nil {
		return nil, fmt.Errorf("computing deck availability: %w", err)
	}

	results := make([]InventoryCard, len(enhanced))
	for i := range enhanced {
		results[i] = InventoryCard{
			EnhancedCardResult: enhanced[i],
			Deck:               deckAvailability(availability, enhanced[i].OracleID),
		}
	}
	return results, nil
}

// GetCard retrieves a single card by Scryfall ID with inventory data
func (h *SearchHandler) GetCard(c fiber.Ctx) error {
	cardID := c.Params("id")

	if cardID == "" {
		return utils.ReturnError(c, fiber.StatusBadRequest, "card ID is required")
	}

	card, err := h.client.GetByID(c.RequestCtx(), cardID)
	if err != nil {
		return utils.HandleScryfallError(c, err, "failed to get card")
	}

	cardResult := BuildCardResult(card)

	var inventory []models.Inventory
	if err := h.db.WithContext(c.RequestCtx()).Preload("StorageLocation").
		Where("oracle_id = ?", card.OracleID).
		Find(&inventory).Error; err != nil {
		slog.Warn("inventory lookup failed", "component", "search", "error", err)
	}

	// Back-fill prices for a non-English printing from its English counterpart.
	BackfillEnglishPrices(h.db.WithContext(c.RequestCtx()), []*CardResult{&cardResult})

	return c.JSON(EnhancedCardResult{
		CardResult: cardResult,
		Inventory:  buildOracleInventoryData(card.ID, inventory),
	})
}

// buildOracleInventoryData splits an oracle's inventory rows into this printing
// versus other printings and sums total quantity across the oracle.
func buildOracleInventoryData(cardID string, oracleInventory []models.Inventory) CardInventoryData {
	inventoryData := CardInventoryData{
		ThisPrinting:   []models.Inventory{},
		OtherPrintings: []models.Inventory{},
		TotalQuantity:  0,
	}
	for _, inv := range oracleInventory {
		inventoryData.TotalQuantity += inv.Quantity
		if inv.ScryfallID == cardID {
			inventoryData.ThisPrinting = append(inventoryData.ThisPrinting, inv)
		} else {
			inventoryData.OtherPrintings = append(inventoryData.OtherPrintings, inv)
		}
	}
	return inventoryData
}

// AutocompleteResponse represents card name autocomplete suggestions
// tygo:export
type AutocompleteResponse struct {
	Suggestions []string `json:"suggestions"`
}

// Autocomplete returns card name autocomplete suggestions from Scryfall
func (h *SearchHandler) Autocomplete(c fiber.Ctx) error {
	query := c.Query("q")

	if query == "" || len(query) < 2 {
		return c.JSON(AutocompleteResponse{Suggestions: []string{}})
	}

	result, err := h.client.Autocomplete(c.RequestCtx(), query)
	if err != nil {
		slog.Warn("autocomplete failed", "component", "search", "error", err)
		return c.JSON(AutocompleteResponse{Suggestions: []string{}})
	}

	// Autocomplete only matches name prefixes, so a typo ("lightnig bolt")
	// yields nothing. Fall back to Scryfall's typo-tolerant fuzzy name match.
	if len(result) == 0 {
		name, err := h.client.FuzzyName(c.RequestCtx(), query)
		if err != nil || name == "" {
			// Usually not_found: no match, an ambiguous name, or a query that
			// isn't a card name at all. No suggestion is the right answer.
			slog.Debug("fuzzy name lookup found no suggestion", "component", "search", "error", err)
			return c.JSON(AutocompleteResponse{Suggestions: []string{}})
		}
		result = []string{name}
	}

	// Limit to 5 suggestions
	suggestions := result
	if len(suggestions) > 5 {
		suggestions = suggestions[:5]
	}

	return c.JSON(AutocompleteResponse{Suggestions: suggestions})
}

// nonNilStrings returns s, or an empty slice when s is nil, so it encodes as
// [] rather than null.
func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func hasLanguageClause(query string) bool {
	return languageClauseRegExp.MatchString(query)
}

// applyLanguage decides which (if any) language clause to append to query.
//   - A typed `l:`/`lang:` clause in the query always wins (no injection).
//   - Otherwise, if explicit is non-empty (per-request override from the
//     query-param), it is appended verbatim — even when "en".
//   - Otherwise the saved default is used, with "en" / empty treated as no-op
//     (Scryfall's own default is English).
func applyLanguage(query, explicit, savedDefault string) string {
	if hasLanguageClause(query) {
		return query
	}

	if explicit != "" {
		return query + " l:" + explicit
	}

	if savedDefault == "" || savedDefault == "en" {
		return query
	}

	return query + " l:" + savedDefault
}

// fiber:context-methods migrated
