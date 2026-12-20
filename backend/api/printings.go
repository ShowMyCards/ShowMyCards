package api

import (
	"backend/models"
	"backend/scryfall"
	"backend/utils"
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	goscryfall "github.com/BlueMonday/go-scryfall"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// Printings returns all printings of a card (by oracle_id), combining every
// owned printing across all languages with the language-filtered Scryfall
// printings. Owned printings appear first, sorted newest-release first.
func (h *SearchHandler) Printings(c fiber.Ctx) error {
	oracleID := strings.TrimSpace(c.Params("oracle_id"))
	if oracleID == "" {
		return utils.ReturnError(c, fiber.StatusBadRequest, "oracle_id is required")
	}

	ctx := c.RequestCtx()
	query := h.scopedQuery(ctx, "oracleid:"+oracleID, strings.TrimSpace(c.Query("lang")))
	catalogCards, scryfallOK := h.catalogPrintings(ctx, oracleID, query)

	db := h.db.WithContext(ctx)
	var allInventory []models.Inventory
	if err := db.Preload("StorageLocation").Where("oracle_id = ?", oracleID).Find(&allInventory).Error; err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to fetch inventory items", "inventory lookup failed", err)
	}

	merged, err := h.mergeOwnedPrintings(ctx, db, oracleID, catalogCards, allInventory, scryfallOK)
	if err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to load owned printings", "owned printings lookup failed", err)
	}
	for i := range merged {
		if merged[i].OracleID == "" {
			merged[i].OracleID = oracleID
		}
	}

	results, err := h.inventoryCards(ctx, merged, map[string][]models.Inventory{oracleID: allInventory})
	if err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to compute deck availability", "allocation service failed", err)
	}

	return c.JSON(results)
}

// catalogPrintings runs the printings search for oracleID. A search that
// matches nothing yields no cards and ok. Any other failure is logged and
// yields !ok: the caller then uses only local data and skips per-card Scryfall
// lookups.
func (h *SearchHandler) catalogPrintings(ctx context.Context, oracleID, query string) (cards []goscryfall.Card, ok bool) {
	res, err := h.client.SearchWithOptions(ctx, query, scryfall.SearchOptions{
		Page:       1,
		UniqueMode: goscryfall.UniqueModePrints,
	})
	if err == nil {
		return res.Cards, true
	}
	if _, notFound := scryfallNotFound(err); notFound {
		return nil, true
	}
	slog.Warn("scryfall printings search failed; falling back to local inventory",
		"component", "search", "oracle_id", oracleID, "query", query, "error", err)
	return nil, false
}

// mergeOwnedPrintings places every owned printing (quantity > 0) ahead of
// catalogCards and deduplicates by Scryfall ID.
func (h *SearchHandler) mergeOwnedPrintings(
	ctx context.Context,
	db *gorm.DB,
	oracleID string,
	catalogCards []goscryfall.Card,
	allInventory []models.Inventory,
	allowScryfallFallback bool,
) ([]goscryfall.Card, error) {
	catalogByID := make(map[string]goscryfall.Card, len(catalogCards))
	for _, card := range catalogCards {
		catalogByID[card.ID] = card
	}

	seenOwned := make(map[string]bool)
	var ownedIDs []string
	var missingIDs []string
	for _, inv := range allInventory {
		if inv.Quantity <= 0 || seenOwned[inv.ScryfallID] {
			continue
		}
		seenOwned[inv.ScryfallID] = true
		ownedIDs = append(ownedIDs, inv.ScryfallID)
		if _, ok := catalogByID[inv.ScryfallID]; !ok {
			missingIDs = append(missingIDs, inv.ScryfallID)
		}
	}

	var localCards map[string]goscryfall.Card
	if len(missingIDs) > 0 {
		var err error
		localCards, err = models.GetScryfallCardsByIDs(db, missingIDs)
		if err != nil {
			return nil, fmt.Errorf("fetching local cards: %w", err)
		}
	}

	ownedCards := make([]goscryfall.Card, 0, len(ownedIDs))
	for _, id := range ownedIDs {
		if card, ok := catalogByID[id]; ok {
			ownedCards = append(ownedCards, card)
			continue
		}
		if card, ok := localCards[id]; ok {
			ownedCards = append(ownedCards, card)
			continue
		}
		if !allowScryfallFallback {
			continue
		}
		card, err := h.client.GetByID(ctx, id)
		if err != nil {
			slog.Warn("failed to fetch owned printing", "component", "search",
				"oracle_id", oracleID, "scryfall_id", id, "error", err)
			continue
		}
		ownedCards = append(ownedCards, card)
	}

	slices.SortFunc(ownedCards, func(a, b goscryfall.Card) int {
		return cmp.Or(
			cmp.Compare(b.ReleasedAt.String(), a.ReleasedAt.String()),
			cmp.Compare(a.Set, b.Set),
			cmp.Compare(a.CollectorNumber, b.CollectorNumber),
			cmp.Compare(string(a.Lang), string(b.Lang)),
			cmp.Compare(a.ID, b.ID),
		)
	})

	emitted := make(map[string]bool)
	var merged []goscryfall.Card
	for _, card := range ownedCards {
		if emitted[card.ID] {
			continue
		}
		emitted[card.ID] = true
		merged = append(merged, card)
	}
	for _, card := range catalogCards {
		if emitted[card.ID] {
			continue
		}
		emitted[card.ID] = true
		merged = append(merged, card)
	}
	return merged, nil
}
