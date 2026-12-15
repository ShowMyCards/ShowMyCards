package api

import (
	"backend/legality"
	"backend/models"
	"backend/services"
	"backend/utils"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	scryfall "github.com/BlueMonday/go-scryfall"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// DeckHandler handles deck endpoints.
type DeckHandler struct {
	db         *gorm.DB
	allocation *services.AllocationService
	settings   *services.SettingsService
}

// NewDeckHandler creates a new deck handler. settings may be nil, in which case
// any-printing items are shown in English.
func NewDeckHandler(db *gorm.DB, settings *services.SettingsService) *DeckHandler {
	return &DeckHandler{
		db:         db,
		allocation: services.NewAllocationService(db),
		settings:   settings,
	}
}

// DeckSummary represents a deck with summary statistics.
//
// AggregateShortfall is the under-owned shortfall — the number of cards the deck
// wants that the user does not physically own (Σ max(0, desired − owned_O) over
// the deck's demand-zone items). It is independent of other decks.
//
// AggregateOverCommitted is the cross-deck signal: the number of distinct cards
// the deck could cover on its own but that are wanted by other decks too, so the
// owned copies cannot satisfy every deck at once. A card that is already
// under-owned counts toward the shortfall instead, never here. Both signals are
// shown to the user; neither picks a winning deck.
// See FR98/IMPLEMENTATION_PLAN.md §2.
//
// tygo:export
type DeckSummary struct {
	ID                     uint   `json:"id"`
	CreatedAt              string `json:"created_at"`
	UpdatedAt              string `json:"updated_at"`
	Name                   string `json:"name"`
	Description            string `json:"description"`
	TotalItems             int    `json:"total_items"`
	TotalCardsDemand       int    `json:"total_cards_demand"`
	AggregateShortfall     int    `json:"aggregate_shortfall"`
	AggregateOverCommitted int    `json:"aggregate_over_committed"`
}

// deckDemandTotals measures a deck's per-Oracle demand against the owned pool and
// the cross-deck allocation. shortfall is Σ max(0, demand − owned) over the
// Oracles; overCommitted lists, sorted, the Oracles the deck covers alone
// (demand ≤ owned) that the allocation service flags as over-committed across
// decks. The two are disjoint, mirroring the per-item under_owned/over_committed
// flags in enrichDeckItems. demandByOracle must contain demand-zone rows only, so
// maybe-board cards never count.
func deckDemandTotals(demandByOracle map[string]int, availability services.AvailabilityMap) (shortfall int, overCommitted []string) {
	for oracleID, demand := range demandByOracle {
		a := availability.OracleAvailabilityFor(oracleID)
		switch {
		case demand > a.Owned:
			shortfall += demand - a.Owned
		case a.OverCommitted:
			overCommitted = append(overCommitted, oracleID)
		}
	}
	slices.Sort(overCommitted)
	return shortfall, overCommitted
}

// List returns all decks with summary statistics.
func (h *DeckHandler) List(c fiber.Ctx) error {
	var decks []models.Deck
	if err := h.db.WithContext(c.RequestCtx()).Preload("Items").Order("created_at DESC").Find(&decks).Error; err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to fetch decks", "database query failed", err)
	}

	// Compute the availability map once and reuse it across every deck rather
	// than running the allocation service per deck in the loop.
	availability, err := h.allocation.ComputeAvailability(c.RequestCtx())
	if err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to compute deck availability", "allocation service failed", err)
	}

	summaries := make([]DeckSummary, len(decks))
	for i, deck := range decks {
		// Roll demand-zone rows up per Oracle before measuring shortfall so a
		// card split across zones (e.g. 3 main + 1 side) is counted once against
		// the owned pool, matching the deck-detail items endpoint. See ListItems.
		// Tokens and other extras (zone other) are items, not cards: they are
		// left out of the card total and the card signals.
		totalDemand := 0
		demandByOracle := make(map[string]int)
		for _, item := range deck.Items {
			if !item.Zone.CountsAsCards() {
				continue
			}
			totalDemand += item.DesiredQuantity
			demandByOracle[item.OracleID] += item.DesiredQuantity
		}

		shortfall, overCommitted := deckDemandTotals(demandByOracle, availability)

		summaries[i] = DeckSummary{
			ID:                     deck.ID,
			CreatedAt:              deck.CreatedAt.Format(time.RFC3339),
			UpdatedAt:              deck.UpdatedAt.Format(time.RFC3339),
			Name:                   deck.Name,
			Description:            deck.Description,
			TotalItems:             len(deck.Items),
			TotalCardsDemand:       totalDemand,
			AggregateShortfall:     shortfall,
			AggregateOverCommitted: len(overCommitted),
		}
	}

	return c.JSON(summaries)
}

// Get returns a single deck by ID.
func (h *DeckHandler) Get(c fiber.Ctx) error {
	id := fiber.Params[int](c, "id")
	if id == 0 {
		return utils.ReturnError(c, fiber.StatusBadRequest, "invalid id")
	}

	var deck models.Deck
	if err := h.db.WithContext(c.RequestCtx()).First(&deck, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.ReturnError(c, fiber.StatusNotFound, "deck not found")
		}
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to fetch deck", "database query failed", err)
	}

	return c.JSON(deck)
}

// CreateDeckRequest represents the request body for creating a deck.
//
// tygo:export
type CreateDeckRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Create creates a new deck.
func (h *DeckHandler) Create(c fiber.Ctx) error {
	var req CreateDeckRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "invalid request body")
	}

	var validationErrors []error
	validationErrors = append(validationErrors, utils.ValidateRequired(req.Name, "name"))
	validationErrors = append(validationErrors, utils.ValidateMaxLength(req.Name, 255, "name"))
	validationErrors = append(validationErrors, utils.ValidateMaxLength(req.Description, 1000, "description"))

	if err := utils.CombineErrors(validationErrors); err != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, err.Error())
	}

	deck := models.Deck{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := h.db.WithContext(c.RequestCtx()).Create(&deck).Error; err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to create deck", "database insert failed", err)
	}

	return c.Status(fiber.StatusCreated).JSON(deck)
}

// UpdateDeckRequest represents the request body for updating a deck.
//
// tygo:export
type UpdateDeckRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Update updates an existing deck.
func (h *DeckHandler) Update(c fiber.Ctx) error {
	id := fiber.Params[int](c, "id")
	if id == 0 {
		return utils.ReturnError(c, fiber.StatusBadRequest, "invalid id")
	}

	var deck models.Deck
	if err := h.db.WithContext(c.RequestCtx()).First(&deck, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.ReturnError(c, fiber.StatusNotFound, "deck not found")
		}
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to fetch deck", "database query failed", err)
	}

	var req UpdateDeckRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "invalid request body")
	}

	var validationErrors []error
	if req.Name != "" {
		validationErrors = append(validationErrors, utils.ValidateMaxLength(req.Name, 255, "name"))
	}
	validationErrors = append(validationErrors, utils.ValidateMaxLength(req.Description, 1000, "description"))
	if err := utils.CombineErrors(validationErrors); err != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, err.Error())
	}

	if req.Name != "" {
		deck.Name = req.Name
	}
	// Allow empty description to clear it.
	deck.Description = req.Description

	if err := h.db.WithContext(c.RequestCtx()).Save(&deck).Error; err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to update deck", "database update failed", err)
	}

	return c.JSON(deck)
}

// Delete deletes a deck and all its items.
func (h *DeckHandler) Delete(c fiber.Ctx) error {
	id := fiber.Params[int](c, "id")
	if id == 0 {
		return utils.ReturnError(c, fiber.StatusBadRequest, "invalid id")
	}

	err := h.db.WithContext(c.RequestCtx()).Transaction(func(tx *gorm.DB) error {
		var deck models.Deck
		if err := tx.First(&deck, id).Error; err != nil {
			return err
		}

		// Delete items explicitly inside the transaction rather than relying
		// on the GORM CASCADE constraint, mirroring the lists pattern.
		if err := tx.Where("deck_id = ?", id).Delete(&models.DeckItem{}).Error; err != nil {
			return err
		}

		return tx.Delete(&deck).Error
	})

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.ReturnError(c, fiber.StatusNotFound, "deck not found")
		}
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to delete deck", "database delete failed", err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// DeckCardUsage describes one deck item that uses a given card, for the card
// detail "in decks" section.
//
// tygo:export
type DeckCardUsage struct {
	DeckID          uint            `json:"deck_id"`
	DeckName        string          `json:"deck_name"`
	Zone            models.DeckZone `json:"zone"`
	DesiredQuantity int             `json:"desired_quantity"`
	ScryfallID      string          `json:"scryfall_id"` // "" = any printing
	Treatment       string          `json:"treatment"`
}

// DecksForCard lists deck items that use the given printing: items of the same
// Oracle that are either any-printing or pinned to exactly this printing. Items
// pinned to a different printing of the same Oracle are excluded, since this
// specific printing does not apply to them.
func (h *DeckHandler) DecksForCard(c fiber.Ctx) error {
	scryfallID := c.Params("scryfall_id")
	if scryfallID == "" {
		return utils.ReturnError(c, fiber.StatusBadRequest, "scryfall_id is required")
	}

	// Resolve the printing's Oracle ID from the local card database.
	cardMap, err := models.GetCardsByIDs(h.db.WithContext(c.RequestCtx()), []string{scryfallID})
	if err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to look up card", "card query failed", err)
	}
	card, ok := cardMap[scryfallID]
	if !ok || card.OracleID == "" {
		return c.JSON([]DeckCardUsage{})
	}

	var usage []DeckCardUsage
	if err := h.db.WithContext(c.RequestCtx()).
		Table("deck_items").
		Select("deck_items.deck_id, decks.name AS deck_name, deck_items.zone, "+
			"deck_items.desired_quantity, deck_items.scryfall_id, deck_items.treatment").
		Joins("JOIN decks ON decks.id = deck_items.deck_id").
		Where("deck_items.oracle_id = ? AND (deck_items.scryfall_id = '' OR deck_items.scryfall_id = ?)",
			card.OracleID, scryfallID).
		Order("decks.name, deck_items.zone").
		Scan(&usage).Error; err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to fetch deck usage", "deck usage query failed", err)
	}

	if usage == nil {
		usage = []DeckCardUsage{}
	}
	return c.JSON(usage)
}

// EnrichedDeckItem represents a deck item enriched with card data and
// availability information.
//
// Owned is the Oracle-level owned count. UnderOwned is true when this item's
// desired quantity exceeds what the user physically owns of the Oracle.
// OverCommitted is the Oracle's cross-deck over-commitment flag (you own enough
// for this deck alone, but not for every deck at once, or a pinned printing is
// over-subscribed). These are two distinct signals — see
// FR98/IMPLEMENTATION_PLAN.md §2 "Two distinct deck-detail signals".
//
// tygo:export
type EnrichedDeckItem struct {
	ID              uint            `json:"id"`
	CreatedAt       string          `json:"created_at"`
	UpdatedAt       string          `json:"updated_at"`
	DeckID          uint            `json:"deck_id"`
	OracleID        string          `json:"oracle_id"`
	ScryfallID      string          `json:"scryfall_id"`
	Treatment       string          `json:"treatment"`
	Zone            models.DeckZone `json:"zone"`
	DesiredQuantity int             `json:"desired_quantity"`
	// Enriched fields (populated from Scryfall card data in 1b).
	Name            string   `json:"name,omitempty"`
	PrintedName     *string  `json:"printed_name,omitempty"`
	Language        string   `json:"language,omitempty"`
	SetName         string   `json:"set_name,omitempty"`
	SetCode         string   `json:"set_code,omitempty"`
	CollectorNumber string   `json:"collector_number,omitempty"`
	Rarity          string   `json:"rarity,omitempty"`
	Finishes        []string `json:"finishes,omitempty"`
	// Display fields for deck-view grouping, sorting and rendering (mana pips /
	// card images). Derived from the same representative card, no extra queries.
	Cmc      float64 `json:"cmc,omitempty"`
	TypeLine string  `json:"type_line,omitempty"`
	ManaCost string  `json:"mana_cost,omitempty"`
	ImageURI string  `json:"image_uri,omitempty"`
	// PrintingID is the Scryfall id of the printing shown for this item — the
	// pinned printing, or a representative printing for any-printing items — used
	// to link to the card detail page.
	PrintingID string `json:"printing_id,omitempty"`
	// Availability (populated by the allocation service in 1b).
	Owned         int  `json:"owned"`
	UnderOwned    bool `json:"under_owned"`
	OverCommitted bool `json:"over_committed"`
}

// AllocationConflict explains one reason a card is over-committed: either the
// decks together want more copies of the card than you own (scryfall_id ""), or
// decks pin one printing more often than you own it. Decks lists every deck
// wanting the card (or pinning the printing), which may include this deck.
//
// tygo:export
type AllocationConflict struct {
	ScryfallID      string         `json:"scryfall_id"` // "" = all printings of the card
	SetCode         string         `json:"set_code,omitempty"`
	CollectorNumber string         `json:"collector_number,omitempty"`
	Lang            string         `json:"lang,omitempty"`
	Owned           int            `json:"owned"`
	Wanted          int            `json:"wanted"`
	Decks           []ConflictDeck `json:"decks"`
}

// ConflictDeck is one deck's share of an AllocationConflict's wanted copies.
//
// tygo:export
type ConflictDeck struct {
	DeckID   uint   `json:"deck_id"`
	DeckName string `json:"deck_name"`
	Quantity int    `json:"quantity"`
}

// SharedCard is a card the deck counts as over-committed (see
// AggregateOverCommitted), with the reasons why.
//
// tygo:export
type SharedCard struct {
	OracleID    string               `json:"oracle_id"`
	Name        string               `json:"name"`
	PrintedName *string              `json:"printed_name,omitempty"`
	Conflicts   []AllocationConflict `json:"conflicts"`
}

// DeckItemsResponse represents the items in a deck, grouped by zone, with
// aggregate availability information.
//
// AggregateShortfall is the deck's under-owned shortfall (Σ max(0, desired −
// owned_O) over card-zone items). AggregateOverCommitted is the number of
// distinct card-zone cards the deck covers alone but that are over-committed
// across decks (see DeckSummary); SharedCards lists those cards, by name, with
// the reasons. Maybe-board items are returned but never contribute to either.
//
// Other holds tokens and other extras. They never count as cards; their
// ownership is reported separately: TokenShortfall and TokenOverCommitted are
// the same two signals computed over the other zone only.
//
// tygo:export
type DeckItemsResponse struct {
	DeckID                 uint               `json:"deck_id"`
	Command                []EnrichedDeckItem `json:"command"`
	Main                   []EnrichedDeckItem `json:"main"`
	Side                   []EnrichedDeckItem `json:"side"`
	Maybe                  []EnrichedDeckItem `json:"maybe"`
	Other                  []EnrichedDeckItem `json:"other"`
	AggregateShortfall     int                `json:"aggregate_shortfall"`
	AggregateOverCommitted int                `json:"aggregate_over_committed"`
	SharedCards            []SharedCard       `json:"shared_cards"`
	TokenShortfall         int                `json:"token_shortfall"`
	TokenOverCommitted     int                `json:"token_over_committed"`
}

// ListItems returns the items in a deck, grouped by zone, enriched with card
// data and availability from the allocation service.
func (h *DeckHandler) ListItems(c fiber.Ctx) error {
	id := fiber.Params[int](c, "id")
	if id == 0 {
		return utils.ReturnError(c, fiber.StatusBadRequest, "invalid id")
	}

	ctx := c.RequestCtx()

	var deck models.Deck
	if err := h.db.WithContext(ctx).First(&deck, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.ReturnError(c, fiber.StatusNotFound, "deck not found")
		}
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to fetch deck", "database query failed", err)
	}

	var items []models.DeckItem
	if err := h.db.WithContext(ctx).
		Where("deck_id = ?", deck.ID).
		Order("created_at ASC").
		Find(&items).Error; err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to fetch deck items", "database query failed", err)
	}

	availability, err := h.allocation.ComputeAvailability(ctx)
	if err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to compute deck availability", "allocation service failed", err)
	}

	// Roll demand-zone rows up per Oracle. A card may legitimately appear in
	// more than one demand zone of a single deck (e.g. 3 maindeck + 1 in the
	// sideboard); those copies are all committed, so under-ownership and the
	// aggregate shortfall must measure the deck's combined demand for an Oracle
	// against what is owned, not each row independently. (The zone is part of
	// the deck_items unique index precisely to allow a card in several zones.)
	//
	// Card and token Oracles never overlap, so the combined map drives the
	// per-row flags while the split maps drive the card and token aggregates.
	deckDemandByOracle := make(map[string]int)
	cardDemandByOracle := make(map[string]int)
	tokenDemandByOracle := make(map[string]int)
	for _, item := range items {
		if item.Zone.CountsAsDemand() {
			deckDemandByOracle[item.OracleID] += item.DesiredQuantity
		}
		switch {
		case item.Zone.CountsAsCards():
			cardDemandByOracle[item.OracleID] += item.DesiredQuantity
		case item.Zone == models.ZoneOther:
			tokenDemandByOracle[item.OracleID] += item.DesiredQuantity
		}
	}

	enriched := h.enrichDeckItems(ctx, items, availability, deckDemandByOracle)

	resp := DeckItemsResponse{
		DeckID:  deck.ID,
		Command: []EnrichedDeckItem{},
		Main:    []EnrichedDeckItem{},
		Side:    []EnrichedDeckItem{},
		Maybe:   []EnrichedDeckItem{},
		Other:   []EnrichedDeckItem{},
	}

	for _, item := range enriched {
		switch item.Zone {
		case models.ZoneCommand:
			resp.Command = append(resp.Command, item)
		case models.ZoneMain:
			resp.Main = append(resp.Main, item)
		case models.ZoneSide:
			resp.Side = append(resp.Side, item)
		case models.ZoneMaybe:
			resp.Maybe = append(resp.Maybe, item)
		case models.ZoneOther:
			resp.Other = append(resp.Other, item)
		}
	}

	// Aggregate shortfall = Σ over distinct card-zone Oracles of
	// max(0, deckDemand − owned); aggregate over-committed counts the Oracles the
	// deck covers alone but other decks want too. Computed per Oracle (not per row)
	// so a card split across zones is counted once against the owned pool. The
	// token signals are the same computation over the other zone.
	shortfall, overCommitted := deckDemandTotals(cardDemandByOracle, availability)
	resp.AggregateShortfall = shortfall
	resp.AggregateOverCommitted = len(overCommitted)
	resp.SharedCards = h.sharedCards(ctx, overCommitted, enriched, availability)
	tokenShortfall, tokenOverCommitted := deckDemandTotals(tokenDemandByOracle, availability)
	resp.TokenShortfall = tokenShortfall
	resp.TokenOverCommitted = len(tokenOverCommitted)

	return c.JSON(resp)
}

// deckCardDisplayName returns the localized printed name when present,
// falling back to the canonical English name.
func deckCardDisplayName(name string, printedName *string) string {
	if printedName != nil && *printedName != "" {
		return *printedName
	}
	return name
}

// sharedCards explains the deck's over-committed Oracles: each card's name (from
// its first card-zone item) and the allocation conflicts behind the flag, with
// set, number and language for pinned printings. Sorted by displayed name; never nil.
func (h *DeckHandler) sharedCards(ctx context.Context, oracleIDs []string, items []EnrichedDeckItem, availability services.AvailabilityMap) []SharedCard {
	type cardNames struct {
		name        string
		printedName *string
	}
	names := make(map[string]cardNames)
	for _, item := range items {
		if _, ok := names[item.OracleID]; !ok && item.Zone.CountsAsCards() {
			names[item.OracleID] = cardNames{name: item.Name, printedName: item.PrintedName}
		}
	}

	conflictsByOracle := make(map[string][]services.Conflict, len(oracleIDs))
	var printingIDs []string
	for _, oracleID := range oracleIDs {
		conflicts := availability.Conflicts(oracleID)
		conflictsByOracle[oracleID] = conflicts
		for _, c := range conflicts {
			if c.ScryfallID != "" {
				printingIDs = append(printingIDs, c.ScryfallID)
			}
		}
	}

	printings := map[string]scryfall.Card{}
	if len(printingIDs) > 0 {
		var err error
		if printings, err = models.GetScryfallCardsByIDs(h.db.WithContext(ctx), printingIDs); err != nil {
			slog.Warn("failed to fetch printings for deck conflicts", "component", "decks", "error", err)
		}
	}

	shared := make([]SharedCard, 0, len(oracleIDs))
	for _, oracleID := range oracleIDs {
		n := names[oracleID]
		card := SharedCard{OracleID: oracleID, Name: n.name, PrintedName: n.printedName, Conflicts: []AllocationConflict{}}
		for _, c := range conflictsByOracle[oracleID] {
			conflict := AllocationConflict{
				ScryfallID: c.ScryfallID,
				Owned:      c.Owned,
				Wanted:     c.Wanted,
				Decks:      make([]ConflictDeck, len(c.Decks)),
			}
			if p, ok := printings[c.ScryfallID]; ok {
				conflict.SetCode = p.Set
				conflict.CollectorNumber = p.CollectorNumber
				conflict.Lang = string(p.Lang)
			}
			for i, d := range c.Decks {
				conflict.Decks[i] = ConflictDeck{DeckID: d.DeckID, DeckName: d.DeckName, Quantity: d.Quantity}
			}
			card.Conflicts = append(card.Conflicts, conflict)
		}
		shared = append(shared, card)
	}
	slices.SortStableFunc(shared, func(a, b SharedCard) int {
		return strings.Compare(deckCardDisplayName(a.Name, a.PrintedName), deckCardDisplayName(b.Name, b.PrintedName))
	})
	return shared
}

// FormatLegality is a deck's verdict for one format. Reasons lists why the deck
// is not legal, one line per kind of violation; it is empty when Legal.
//
// tygo:export
type FormatLegality struct {
	Format  string   `json:"format"` // Scryfall legalities key
	Name    string   `json:"name"`
	Legal   bool     `json:"legal"`
	Reasons []string `json:"reasons"`
}

// Legality checks the deck against every supported format and returns one
// FormatLegality per format, in display order. Maybe-board items are ignored.
func (h *DeckHandler) Legality(c fiber.Ctx) error {
	id := fiber.Params[int](c, "id")
	if id == 0 {
		return utils.ReturnError(c, fiber.StatusBadRequest, "invalid id")
	}

	ctx := c.RequestCtx()
	db := h.db.WithContext(ctx)

	var deck models.Deck
	if err := db.First(&deck, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.ReturnError(c, fiber.StatusNotFound, "deck not found")
		}
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to fetch deck", "database query failed", err)
	}

	var items []models.DeckItem
	if err := db.Where("deck_id = ? AND zone <> ?", deck.ID, models.ZoneMaybe).
		Order("created_at ASC").
		Find(&items).Error; err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to fetch deck items", "database query failed", err)
	}

	cards, resolve, err := h.legalityCards(ctx, items)
	if err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to check deck legality", "card query failed", err)
	}

	results, err := legality.CheckWithResolver(items, cards, resolve)
	if err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to check deck legality", "card query failed", err)
	}

	resp := make([]FormatLegality, len(results))
	for i, r := range results {
		resp[i] = FormatLegality(r)
	}
	return c.JSON(resp)
}

// legalityCards loads one Scryfall card per distinct Oracle in items (ordered
// by created_at ASC so the first item per Oracle wins) and returns a resolver
// for legality.CheckWithResolver. Pinned items with local data use their exact
// printing; unpinned items and pinned items without local data fall back to an
// arbitrary printing via GetAnyCardsByOracle so rules evaluation avoids the
// slower printing-ranking query. The returned resolver upgrades only those
// fallback Oracles to preferred/localized printings when they appear in a
// failing reason.
func (h *DeckHandler) legalityCards(ctx context.Context, items []models.DeckItem) (map[string]scryfall.Card, func([]string) (map[string]scryfall.Card, error), error) {
	db := h.db.WithContext(ctx)

	firstByOracle := make([]models.DeckItem, 0, len(items))
	seen := make(map[string]bool, len(items))
	pinnedIDs := make([]string, 0, len(items))
	for _, item := range items {
		if seen[item.OracleID] {
			continue
		}
		seen[item.OracleID] = true
		firstByOracle = append(firstByOracle, item)
		if item.ScryfallID != "" {
			pinnedIDs = append(pinnedIDs, item.ScryfallID)
		}
	}

	pinnedCards, err := models.GetScryfallCardsByIDs(db, pinnedIDs)
	if err != nil {
		return nil, nil, fmt.Errorf("fetching pinned cards: %w", err)
	}

	cards := make(map[string]scryfall.Card, len(firstByOracle))
	var fallbackIDs []string
	for _, item := range firstByOracle {
		if item.ScryfallID != "" {
			if card, ok := pinnedCards[item.ScryfallID]; ok {
				cards[item.OracleID] = card
				continue
			}
		}
		fallbackIDs = append(fallbackIDs, item.OracleID)
	}

	anyCards, err := models.GetAnyCardsByOracle(db, fallbackIDs)
	if err != nil {
		return nil, nil, fmt.Errorf("fetching fallback cards: %w", err)
	}

	fallback := make(map[string]bool, len(anyCards))
	for oracleID, card := range anyCards {
		cards[oracleID] = card
		fallback[oracleID] = true
	}

	resolve := func(oracleIDs []string) (map[string]scryfall.Card, error) {
		var need []string
		for _, oracleID := range oracleIDs {
			if fallback[oracleID] {
				need = append(need, oracleID)
			}
		}
		if len(need) == 0 {
			return nil, nil
		}
		return h.preferredCardsByOracle(ctx, need)
	}

	return cards, resolve, nil
}

// enrichDeckItems maps deck items to EnrichedDeckItem, adding Scryfall card
// metadata and per-item availability. Pinned items (non-empty scryfall_id) are
// enriched from their exact printing; any-printing items are enriched from a
// representative printing of the Oracle. Missing card data is left empty rather
// than failing the request.
// applyCardDataToDeckItem copies display and identity fields from a representative
// Scryfall card onto an enriched deck item.
func applyCardDataToDeckItem(e *EnrichedDeckItem, card scryfall.Card) {
	e.Name = card.Name
	e.PrintedName = card.PrintedName
	e.Language = string(card.Lang)
	e.SetName = card.SetName
	e.SetCode = card.Set
	e.CollectorNumber = card.CollectorNumber
	e.Rarity = string(card.Rarity)
	e.Finishes = utils.ConvertEnumSliceToStrings(card.Finishes)
	e.PrintingID = card.ID
	e.Cmc = card.CMC
	e.TypeLine = card.TypeLine
	e.ManaCost = card.ManaCost
	// Double-faced cards carry the mana cost on the front face, not the parent.
	if e.ManaCost == "" && len(card.CardFaces) > 0 {
		e.ManaCost = card.CardFaces[0].ManaCost
	}
	if uri := utils.ExtractCardImageURI(card); uri != nil {
		e.ImageURI = *uri
	}
}

func (h *DeckHandler) enrichDeckItems(ctx context.Context, items []models.DeckItem, availability services.AvailabilityMap, deckDemandByOracle map[string]int) []EnrichedDeckItem {
	// Bulk-fetch pinned printings by Scryfall ID.
	pinnedIDs := make([]string, 0, len(items))
	for _, item := range items {
		if item.ScryfallID != "" {
			pinnedIDs = append(pinnedIDs, item.ScryfallID)
		}
	}
	scryfallCardMap, err := models.GetScryfallCardsByIDs(h.db.WithContext(ctx), pinnedIDs)
	if err != nil {
		slog.Warn("failed to fetch card data for deck enrichment", "component", "decks", "error", err)
	}

	// For any-printing items, fetch a representative printing per Oracle ID.
	oracleCardMap := h.representativeCardsByOracle(ctx, items)

	enriched := make([]EnrichedDeckItem, len(items))
	for i, item := range items {
		e := EnrichedDeckItem{
			ID:              item.ID,
			CreatedAt:       item.CreatedAt.Format(time.RFC3339),
			UpdatedAt:       item.UpdatedAt.Format(time.RFC3339),
			DeckID:          item.DeckID,
			OracleID:        item.OracleID,
			ScryfallID:      item.ScryfallID,
			Treatment:       item.Treatment,
			Zone:            item.Zone,
			DesiredQuantity: item.DesiredQuantity,
		}

		if item.ScryfallID != "" {
			if card, ok := scryfallCardMap[item.ScryfallID]; ok {
				applyCardDataToDeckItem(&e, card)
			}
		} else if card, ok := oracleCardMap[item.OracleID]; ok {
			applyCardDataToDeckItem(&e, card)
		}

		// Availability is computed at the Oracle level. Treatment is not part of
		// the M1 over-commitment math (see FR98/IMPLEMENTATION_PLAN.md §2).
		a := availability.OracleAvailabilityFor(item.OracleID)
		e.Owned = a.Owned

		// under_owned reflects the deck's total committed demand for this Oracle
		// (summed across demand zones), not this single row, so a card split
		// across main + side is short only when the combined demand exceeds what
		// is owned. Maybe-board rows are not committed demand, so they fall back
		// to their own desired quantity.
		relevantDesired := item.DesiredQuantity
		if item.Zone.CountsAsDemand() {
			relevantDesired = deckDemandByOracle[item.OracleID]
		}
		e.UnderOwned = relevantDesired > a.Owned
		// over_committed and under_owned are distinct signals: over_committed means
		// "you own enough for this deck alone, but not across all decks". Suppress
		// it when the item is already under-owned so the two are never conflated
		// (FR98/IMPLEMENTATION_PLAN.md §2 "Two distinct deck-detail signals").
		e.OverCommitted = a.OverCommitted && !e.UnderOwned

		enriched[i] = e
	}
	return enriched
}

// preferredCardsByOracle fetches one representative Scryfall card per Oracle ID,
// preferring a printing the user owns, then the configured default search
// language, then English, then the most "default" looking printing.
func (h *DeckHandler) preferredCardsByOracle(ctx context.Context, oracleIDs []string) (map[string]scryfall.Card, error) {
	if len(oracleIDs) == 0 {
		return map[string]scryfall.Card{}, nil
	}

	lang := "en"
	if h.settings != nil {
		if v, err := h.settings.Get(ctx, "scryfall_default_language"); err == nil && v != "" {
			lang = v
		}
	}

	return models.GetPreferredCardsByOracle(h.db.WithContext(ctx), oracleIDs, lang, true)
}

// representativeCardsByOracle returns one Scryfall card per Oracle ID for the
// any-printing items in the slice, so they can be shown with a name, set and
// image even though no specific printing was pinned. It prefers a printing the
// user owns, then the default search language, then the most "default" looking
// printing (see models.GetPreferredCardsByOracle).
func (h *DeckHandler) representativeCardsByOracle(ctx context.Context, items []models.DeckItem) map[string]scryfall.Card {
	oracleIDs := make([]string, 0, len(items))
	seen := make(map[string]bool)
	for _, item := range items {
		if item.ScryfallID == "" && !seen[item.OracleID] {
			seen[item.OracleID] = true
			oracleIDs = append(oracleIDs, item.OracleID)
		}
	}

	cards, err := h.preferredCardsByOracle(ctx, oracleIDs)
	if err != nil {
		slog.Warn("failed to fetch representative cards for deck enrichment", "component", "decks", "error", err)
		return map[string]scryfall.Card{}
	}
	return cards
}

// CreateDeckItemRequest represents a single item to add to a deck.
//
// tygo:export
type CreateDeckItemRequest struct {
	OracleID        string          `json:"oracle_id"`
	ScryfallID      string          `json:"scryfall_id"`
	Treatment       string          `json:"treatment"`
	DesiredQuantity int             `json:"desired_quantity"`
	Zone            models.DeckZone `json:"zone"`
}

// CreateDeckItemsBatchRequest represents the request body for batch adding deck
// items.
//
// tygo:export
type CreateDeckItemsBatchRequest struct {
	Items []CreateDeckItemRequest `json:"items"`
}

// CreateItemsBatch adds multiple items to a deck.
func (h *DeckHandler) CreateItemsBatch(c fiber.Ctx) error {
	id := fiber.Params[int](c, "id")
	if id == 0 {
		return utils.ReturnError(c, fiber.StatusBadRequest, "invalid id")
	}

	// Verify deck exists.
	var deck models.Deck
	if err := h.db.WithContext(c.RequestCtx()).First(&deck, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.ReturnError(c, fiber.StatusNotFound, "deck not found")
		}
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to fetch deck", "database query failed", err)
	}

	var req CreateDeckItemsBatchRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "invalid request body")
	}

	if len(req.Items) == 0 {
		return utils.ReturnError(c, fiber.StatusBadRequest, "no items provided")
	}

	if len(req.Items) > MaxBatchItems {
		return utils.ReturnError(c, fiber.StatusBadRequest,
			fmt.Sprintf("too many items (max %d)", MaxBatchItems))
	}

	// Validate each item up front (oracle non-empty, desired >= 1, zone valid)
	// so bad input is a 400. The model's BeforeCreate hook enforces the same
	// rules, but a hook error surfaces only as a generic insert failure (500).
	items := make([]models.DeckItem, len(req.Items))
	for i, itemReq := range req.Items {
		items[i] = models.DeckItem{
			DeckID:          uint(id),
			OracleID:        itemReq.OracleID,
			ScryfallID:      itemReq.ScryfallID,
			Treatment:       itemReq.Treatment,
			DesiredQuantity: itemReq.DesiredQuantity,
			Zone:            itemReq.Zone,
		}
		if err := items[i].ValidateDeckItem(nil); err != nil {
			return utils.ReturnError(c, fiber.StatusBadRequest,
				fmt.Sprintf("item %d: %s", i, err.Error()))
		}
	}

	items, err := placeDeckExtras(h.db.WithContext(c.RequestCtx()), items)
	if err != nil {
		if isExtraZoneRule(err) {
			return utils.ReturnError(c, fiber.StatusBadRequest, err.Error())
		}
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to classify deck items", "card lookup failed", err)
	}

	err = h.db.WithContext(c.RequestCtx()).Transaction(func(tx *gorm.DB) error {
		toCreate := make([]*models.DeckItem, 0, len(items))
		for i := range items {
			// Extras land in the other zone whatever zone the client asked for,
			// so the client can't spot an existing row to update. Merge into it
			// here instead of conflicting on re-add.
			if items[i].Zone == models.ZoneOther {
				var existing models.DeckItem
				err := tx.Where("deck_id = ? AND oracle_id = ? AND scryfall_id = ? AND treatment = ? AND zone = ?",
					items[i].DeckID, items[i].OracleID, items[i].ScryfallID, items[i].Treatment, models.ZoneOther).
					First(&existing).Error
				if err == nil {
					existing.DesiredQuantity += items[i].DesiredQuantity
					if err := tx.Save(&existing).Error; err != nil {
						return err
					}
					items[i] = existing
					continue
				}
				if !errors.Is(err, gorm.ErrRecordNotFound) {
					return err
				}
			}
			toCreate = append(toCreate, &items[i])
		}
		if len(toCreate) == 0 {
			return nil
		}
		return tx.Create(toCreate).Error
	})
	if err != nil {
		if utils.IsDuplicateKey(err) {
			return utils.ReturnError(c, fiber.StatusConflict,
				"one or more cards already exist in this deck and zone")
		}
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to create deck items", "database insert failed", err)
	}

	return c.Status(fiber.StatusCreated).JSON(items)
}

// UpdateDeckItemRequest represents the request body for updating a deck item.
// All fields are optional; only provided fields are changed. ScryfallID and
// Treatment use pointers so callers can explicitly clear a pin (set to "").
//
// tygo:export
type UpdateDeckItemRequest struct {
	DesiredQuantity *int             `json:"desired_quantity,omitempty"`
	Zone            *models.DeckZone `json:"zone,omitempty"`
	ScryfallID      *string          `json:"scryfall_id,omitempty"`
	Treatment       *string          `json:"treatment,omitempty"`
}

// UpdateItem updates a deck item's quantity, zone, or printing/treatment pin.
func (h *DeckHandler) UpdateItem(c fiber.Ctx) error {
	deckID := fiber.Params[int](c, "id")
	if deckID == 0 {
		return utils.ReturnError(c, fiber.StatusBadRequest, "invalid deck id")
	}

	itemID := fiber.Params[int](c, "item_id")
	if itemID == 0 {
		return utils.ReturnError(c, fiber.StatusBadRequest, "invalid item id")
	}

	var item models.DeckItem
	if err := h.db.WithContext(c.RequestCtx()).Where("id = ? AND deck_id = ?", itemID, deckID).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.ReturnError(c, fiber.StatusNotFound, "deck item not found")
		}
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to fetch deck item", "database query failed", err)
	}

	var req UpdateDeckItemRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "invalid request body")
	}

	if req.DesiredQuantity == nil && req.Zone == nil && req.ScryfallID == nil && req.Treatment == nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "at least one field must be provided for update")
	}

	originalZone := item.Zone
	if req.DesiredQuantity != nil {
		item.DesiredQuantity = *req.DesiredQuantity
	}
	if req.Zone != nil {
		item.Zone = *req.Zone
	}
	if req.ScryfallID != nil {
		item.ScryfallID = *req.ScryfallID
	}
	if req.Treatment != nil {
		item.Treatment = *req.Treatment
	}

	// Validate up front so bad input is a 400 rather than a 500 from the
	// BeforeUpdate hook surfacing as a generic update failure.
	if err := item.ValidateDeckItem(nil); err != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, err.Error())
	}

	if item.Zone != originalZone {
		if err := checkExtraZone(h.db.WithContext(c.RequestCtx()), item, item.Zone); err != nil {
			if isExtraZoneRule(err) {
				return utils.ReturnError(c, fiber.StatusBadRequest, err.Error())
			}
			return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
				"Failed to classify deck item", "card lookup failed", err)
		}
	}

	if err := h.db.WithContext(c.RequestCtx()).Save(&item).Error; err != nil {
		if utils.IsDuplicateKey(err) {
			return utils.ReturnError(c, fiber.StatusConflict,
				"a card with that printing and finish already exists in that zone")
		}
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to update deck item", "database update failed", err)
	}

	return c.JSON(item)
}

// MoveDeckItemRequest represents the request body for moving copies of a deck
// item to another zone.
//
// tygo:export
type MoveDeckItemRequest struct {
	Zone     models.DeckZone `json:"zone"`
	Quantity int             `json:"quantity"`
}

var (
	errMoveItemNotFound    = errors.New("deck item not found")
	errMoveQuantityTooHigh = errors.New("quantity exceeds the item's desired quantity")
)

// MoveItem moves some or all copies of a deck item to another zone in a single
// transaction. If the target zone already holds the same card (oracle, pinned
// printing and finish), the copies merge into that row rather than colliding
// on the unique index; otherwise a row is created, or the item itself is moved
// when every copy goes. The source row is reduced, and deleted when emptied.
// Responds with the resulting target row.
func (h *DeckHandler) MoveItem(c fiber.Ctx) error {
	deckID := fiber.Params[int](c, "id")
	if deckID == 0 {
		return utils.ReturnError(c, fiber.StatusBadRequest, "invalid deck id")
	}

	itemID := fiber.Params[int](c, "item_id")
	if itemID == 0 {
		return utils.ReturnError(c, fiber.StatusBadRequest, "invalid item id")
	}

	var req MoveDeckItemRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "invalid request body")
	}
	if !req.Zone.IsValid() {
		return utils.ReturnError(c, fiber.StatusBadRequest, "zone must be one of main, side, command, maybe, other")
	}
	if req.Quantity < 1 {
		return utils.ReturnError(c, fiber.StatusBadRequest, "quantity must be at least 1")
	}

	var target models.DeckItem
	err := h.db.WithContext(c.RequestCtx()).Transaction(func(tx *gorm.DB) error {
		var source models.DeckItem
		if err := tx.Where("id = ? AND deck_id = ?", itemID, deckID).First(&source).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errMoveItemNotFound
			}
			return err
		}
		if source.Zone == req.Zone {
			target = source
			return nil
		}
		if req.Quantity > source.DesiredQuantity {
			return errMoveQuantityTooHigh
		}
		if err := checkExtraZone(tx, source, req.Zone); err != nil {
			return err
		}

		moved, err := models.MoveDeckItemTx(tx, source, req.Zone, req.Quantity)
		target = moved
		return err
	})

	switch {
	case errors.Is(err, errMoveItemNotFound):
		return utils.ReturnError(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, errMoveQuantityTooHigh), isExtraZoneRule(err):
		return utils.ReturnError(c, fiber.StatusBadRequest, err.Error())
	case err != nil:
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to move deck item", "database move failed", err)
	}

	return c.JSON(target)
}

// DeleteItem removes an item from a deck.
func (h *DeckHandler) DeleteItem(c fiber.Ctx) error {
	deckID := fiber.Params[int](c, "id")
	if deckID == 0 {
		return utils.ReturnError(c, fiber.StatusBadRequest, "invalid deck id")
	}

	itemID := fiber.Params[int](c, "item_id")
	if itemID == 0 {
		return utils.ReturnError(c, fiber.StatusBadRequest, "invalid item id")
	}

	result := h.db.WithContext(c.RequestCtx()).Where("id = ? AND deck_id = ?", itemID, deckID).Delete(&models.DeckItem{})
	if result.Error != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to delete deck item", "database delete failed", result.Error)
	}

	if result.RowsAffected == 0 {
		return utils.ReturnError(c, fiber.StatusNotFound, "deck item not found")
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// placeDeckExtras applies the extras rule to a batch of new deck items: tokens
// and other extras are moved into the other zone (the add UIs don't know a
// card's classification), merging rows the move makes identical, and a real card
// asked into the other zone is rejected. Items without local card data keep
// their requested zone.
func placeDeckExtras(db *gorm.DB, items []models.DeckItem) ([]models.DeckItem, error) {
	extras, err := models.ClassifyDeckItems(db, items)
	if err != nil {
		return nil, err
	}

	placed := make([]models.DeckItem, 0, len(items))
	extraRow := make(map[string]int) // oracle|printing|treatment → index in placed
	for i, item := range items {
		isExtra, known := extras[i]
		switch {
		case !known:
			placed = append(placed, item)
		case !isExtra:
			if err := models.CheckExtraZone(false, item.Zone); err != nil {
				return nil, fmt.Errorf("item %d: %w", i, err)
			}
			placed = append(placed, item)
		default:
			item.Zone = models.ZoneOther
			key := item.OracleID + "|" + item.ScryfallID + "|" + item.Treatment
			if j, ok := extraRow[key]; ok {
				placed[j].DesiredQuantity += item.DesiredQuantity
				continue
			}
			extraRow[key] = len(placed)
			placed = append(placed, item)
		}
	}
	return placed, nil
}

// checkExtraZone checks that item's card may sit in zone: extras only in the
// other zone, real cards never. Items without local card data pass unchecked.
func checkExtraZone(db *gorm.DB, item models.DeckItem, zone models.DeckZone) error {
	extras, err := models.ClassifyDeckItems(db, []models.DeckItem{item})
	if err != nil {
		return err
	}
	if isExtra, ok := extras[0]; ok {
		return models.CheckExtraZone(isExtra, zone)
	}
	return nil
}

// isExtraZoneRule reports whether err is a violation of the extras rule (a
// client error) rather than a lookup failure.
func isExtraZoneRule(err error) bool {
	return errors.Is(err, models.ErrExtraOutsideOther) || errors.Is(err, models.ErrCardInOther)
}
