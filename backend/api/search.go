package api

import (
	"backend/models"
	"backend/scryfall"
	"backend/services"
	"backend/utils"
	"context"
	"errors"
	"log/slog"
	"regexp"
	"strings"

	goscryfall "github.com/BlueMonday/go-scryfall"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

var languageClauseRegExp = regexp.MustCompile(`(?i)(^|\s)[-!]?(l|lang):`)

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
// carries its inventory data and per-Oracle deck availability. Warnings holds
// Scryfall's non-fatal notes about the query (e.g. an invalid clause it
// ignored) and is always present, possibly empty.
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

// CardResult represents a card in search results
// tygo:export
type CardResult struct {
	ID              string     `json:"id"`
	OracleID        string     `json:"oracle_id"`
	Name            string     `json:"name"`
	PrintedName     *string    `json:"printed_name,omitempty"`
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
	query := c.Query("q")

	if query == "" {
		return utils.ReturnError(c, fiber.StatusBadRequest, "query parameter 'q' is required")
	}

	page := fiber.Query[int](c, "page", 1)
	if page < 1 {
		page = 1
	}

	// Get search settings
	defaultSearch, err := h.settingsService.Get(c.RequestCtx(), "scryfall_default_search")
	if err != nil {
		slog.Warn("failed to get scryfall_default_search setting", "component", "search", "error", err)
		defaultSearch = ""
	}

	uniqueModeStr, err := h.settingsService.Get(c.RequestCtx(), "scryfall_unique_mode")
	if err != nil {
		slog.Warn("failed to get scryfall_unique_mode setting", "component", "search", "error", err)
		uniqueModeStr = "cards"
	}

	defaultLang, err := h.settingsService.Get(c.RequestCtx(), "scryfall_default_language")
	if err != nil {
		slog.Warn("failed to get scryfall_default_language setting", "component", "search", "error", err)
		defaultLang = ""
	}

	explicitLang := strings.TrimSpace(c.Query("lang"))

	// Append default search string to query
	if defaultSearch != "" {
		query = query + " " + defaultSearch
	}

	query = applyLanguage(query, explicitLang, defaultLang)

	// Map unique mode string to scryfall.UniqueMode
	var uniqueMode goscryfall.UniqueMode
	switch strings.ToLower(uniqueModeStr) {
	case "cards":
		uniqueMode = goscryfall.UniqueModeCards
	case "art":
		uniqueMode = goscryfall.UniqueModeArt
	case "prints":
		uniqueMode = goscryfall.UniqueModePrints
	default:
		slog.Warn("unknown unique mode, defaulting to cards", "component", "search", "unique_mode", uniqueModeStr)
		uniqueMode = goscryfall.UniqueModeCards // default to cards
	}

	// Search with options
	result, err := h.client.SearchWithOptions(c.RequestCtx(), query, scryfall.SearchOptions{
		Page:       page,
		UniqueMode: uniqueMode,
	})
	if err != nil {
		// Scryfall answers a search that matches nothing with a 404
		// not_found error. To us that is an empty result, not a failure.
		var scryfallErr *goscryfall.Error
		if errors.As(err, &scryfallErr) && scryfallErr.Code == "not_found" {
			return c.JSON(SearchResponse{
				Data:     []InventoryCard{},
				Page:     page,
				Warnings: nonNilStrings(scryfallErr.Warnings),
			})
		}
		return utils.HandleScryfallError(c, err, "failed to search cards")
	}

	// Collect all oracle_ids from search results
	oracleIDs := make([]string, len(result.Cards))
	for i, card := range result.Cards {
		oracleIDs[i] = card.OracleID
	}

	// Query all inventory items matching these oracle_ids
	var allInventory []models.Inventory
	if len(oracleIDs) > 0 {
		if err := h.db.WithContext(c.RequestCtx()).Preload("StorageLocation").
			Where("oracle_id IN ?", oracleIDs).
			Find(&allInventory).Error; err != nil {
			slog.Warn("inventory lookup failed", "component", "search", "error", err)
		}
	}

	// Build a map of oracle_id -> inventory items for quick lookup
	inventoryByOracle := make(map[string][]models.Inventory)
	for _, inv := range allInventory {
		inventoryByOracle[inv.OracleID] = append(inventoryByOracle[inv.OracleID], inv)
	}

	// Build enhanced results
	cards := make([]EnhancedCardResult, len(result.Cards))
	for i, card := range result.Cards {
		cards[i] = EnhancedCardResult{
			CardResult: BuildCardResult(card),
			Inventory:  buildOracleInventoryData(card.ID, inventoryByOracle[card.OracleID]),
		}
	}

	// Back-fill prices for non-English printings from their English counterpart.
	ptrs := make([]*CardResult, len(cards))
	for i := range cards {
		ptrs[i] = &cards[i].CardResult
	}
	BackfillEnglishPrices(h.db.WithContext(c.RequestCtx()), ptrs)

	// Attach per-Oracle deck availability (owned / decked / free) to every card.
	availability, err := h.allocation.ComputeAvailability(c.RequestCtx())
	if err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to compute deck availability", "allocation service failed", err)
	}
	results := make([]InventoryCard, len(cards))
	for i := range cards {
		results[i] = InventoryCard{
			EnhancedCardResult: cards[i],
			Deck:               newDeckAvailability(availability.OracleAvailabilityFor(cards[i].OracleID)),
		}
	}

	response := SearchResponse{
		Data:       results,
		Page:       result.Page,
		TotalCards: result.TotalCards,
		HasMore:    result.HasMore,
		Warnings:   nonNilStrings(result.Warnings),
	}

	return c.JSON(response)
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
