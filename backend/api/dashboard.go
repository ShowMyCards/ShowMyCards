package api

import (
	"backend/models"
	"backend/services"
	"backend/utils"
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	scryfall "github.com/BlueMonday/go-scryfall"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

const (
	dashboardTopDecksLimit = 5
	dashboardTopListsLimit = 5
	dashboardTopCardsLimit = 5
)

// DashboardHandler handles dashboard endpoints.
type DashboardHandler struct {
	db         *gorm.DB
	allocation *services.AllocationService
	settings   *services.SettingsService
}

// NewDashboardHandler creates a new dashboard handler. settings may be nil, in
// which case task health fields report defaults.
func NewDashboardHandler(db *gorm.DB, settings *services.SettingsService) *DashboardHandler {
	return &DashboardHandler{
		db:         db,
		allocation: services.NewAllocationService(db),
		settings:   settings,
	}
}

type currencyValues struct {
	usd float64
	eur float64
}

// DashboardStats represents the legacy statistics returned by GET /api/dashboard/stats.
// tygo:export
type DashboardStats struct {
	TotalInventoryCards         int64   `json:"total_inventory_cards"`           // Sum of inventory.quantity
	TotalWishlistCards          int64   `json:"total_wishlist_cards"`            // Sum of list_item.collected_quantity
	TotalCollectionValue        float64 `json:"total_collection_value"`          // USD value from inventory
	TotalCollectedFromLists     float64 `json:"total_collected_from_lists"`      // USD value of cards collected from lists
	TotalRemainingListsValue    float64 `json:"total_remaining_lists_value"`     // USD value of cards still needed from lists
	TotalCollectionValueEUR     float64 `json:"total_collection_value_eur"`      // EUR value from inventory
	TotalCollectedFromListsEUR  float64 `json:"total_collected_from_lists_eur"`  // EUR value of cards collected from lists
	TotalRemainingListsValueEUR float64 `json:"total_remaining_lists_value_eur"` // EUR value of cards still needed from lists
	TotalStorageLocations       int64   `json:"total_storage_locations"`
	TotalLists                  int64   `json:"total_lists"`
	UnassignedCards             int64   `json:"unassigned_cards"`
}

// DashboardSummary holds the headline collection, deck, and list metrics for the dashboard KPIs.
// tygo:export
type DashboardSummary struct {
	TotalInventoryCards         int64   `json:"total_inventory_cards"`
	UniqueCards                 int64   `json:"unique_cards"`
	TotalCollectionValue        float64 `json:"total_collection_value"`
	TotalCollectionValueEUR     float64 `json:"total_collection_value_eur"`
	TotalStorageLocations       int64   `json:"total_storage_locations"`
	TotalDecks                  int     `json:"total_decks"`
	ReadyDecks                  int     `json:"ready_decks"`
	TotalDeckShortfall          int     `json:"total_deck_shortfall"`
	TotalLists                  int     `json:"total_lists"`
	TotalListCardsWanted        int     `json:"total_list_cards_wanted"`
	TotalListCardsCollected     int     `json:"total_list_cards_collected"`
	ListsCompletionPercentage   int     `json:"lists_completion_percentage"`
	TotalRemainingListsValue    float64 `json:"total_remaining_lists_value"`
	TotalRemainingListsValueEUR float64 `json:"total_remaining_lists_value_eur"`
}

// DashboardAttention holds actionable items that warrant user review.
// tygo:export
type DashboardAttention struct {
	UnassignedCards  int64 `json:"unassigned_cards"`
	SharedDecksCount int   `json:"shared_decks_count"`
	SharedDeckID     *uint `json:"shared_deck_id,omitempty"`
	BackupFailed     bool  `json:"backup_failed"`
}

// DashboardDeckItem represents a deck row in the dashboard's Active Decks section.
// tygo:export
type DashboardDeckItem struct {
	ID                     uint   `json:"id"`
	Name                   string `json:"name"`
	TotalCardsDemand       int    `json:"total_cards_demand"`
	AggregateShortfall     int    `json:"aggregate_shortfall"`
	AggregateOverCommitted int    `json:"aggregate_over_committed"`
	LastActivityAt         string `json:"last_activity_at"`
}

// DashboardListItem represents a list row in the dashboard's Lists Progress section.
// tygo:export
type DashboardListItem struct {
	ID                   uint    `json:"id"`
	Name                 string  `json:"name"`
	TotalCardsWanted     int     `json:"total_cards_wanted"`
	TotalCardsCollected  int     `json:"total_cards_collected"`
	CompletionPercentage int     `json:"completion_percentage"`
	RemainingValue       float64 `json:"remaining_value"`
	RemainingValueEUR    float64 `json:"remaining_value_eur"`
	LastActivityAt       string  `json:"last_activity_at"`
}

// DashboardTopCard represents a grouped inventory card ranked by single-copy unit price.
// tygo:export
type DashboardTopCard struct {
	ScryfallID       string   `json:"scryfall_id"`
	Name             string   `json:"name"`
	PrintedName      *string  `json:"printed_name,omitempty"`
	Language         string   `json:"language"`
	SetCode          string   `json:"set_code"`
	SetName          string   `json:"set_name"`
	Rarity           string   `json:"rarity"`
	Treatment        string   `json:"treatment"`
	Finishes         []string `json:"finishes"`
	FrameEffects     []string `json:"frame_effects"`
	PromoTypes       []string `json:"promo_types"`
	ImageURI         *string  `json:"image_uri,omitempty"`
	Quantity         int      `json:"quantity"`
	StorageLocations []string `json:"storage_locations"`
	HasUnassigned    bool     `json:"has_unassigned"`
	UnitPriceUSD     float64  `json:"unit_price_usd"`
	UnitPriceEUR     float64  `json:"unit_price_eur"`
}

// DashboardTaskHealth summarizes the schedule state and freshness of a background task.
// tygo:export
type DashboardTaskHealth struct {
	Enabled    bool    `json:"enabled"`
	LastRun    *string `json:"last_run,omitempty"`
	LastStatus string  `json:"last_status"`
}

// DashboardHealth summarizes backup and Scryfall data sync freshness.
// tygo:export
type DashboardHealth struct {
	Backup    DashboardTaskHealth `json:"backup"`
	CardSync  DashboardTaskHealth `json:"card_sync"`
	PriceData DashboardTaskHealth `json:"price_data"`
}

// DashboardResponse is the aggregated payload returned by GET /api/dashboard.
// tygo:export
type DashboardResponse struct {
	Stats       DashboardSummary    `json:"stats"`
	Attention   DashboardAttention  `json:"attention"`
	Decks       []DashboardDeckItem `json:"decks"`
	Lists       []DashboardListItem `json:"lists"`
	TopCardsUSD []DashboardTopCard  `json:"top_cards_usd"`
	TopCardsEUR []DashboardTopCard  `json:"top_cards_eur"`
	Health      DashboardHealth     `json:"health"`
}

// calculateInventoryValue computes treatment-aware USD and EUR inventory totals,
// applying English-printing price fallback for non-English cards.
func calculateInventoryValue(db *gorm.DB, items []models.Inventory) currencyValues {
	if len(items) == 0 {
		return currencyValues{}
	}

	scryfallIDs := collectUniqueScryfallIDs(len(items), func(i int) string { return items[i].ScryfallID })

	// The legacy stats endpoint degrades to a zero value rather than failing.
	_, resolvedPrices, err := resolveCardPrices(db, scryfallIDs)
	if err != nil {
		slog.Warn("failed to fetch cards for inventory value calculation", "component", "dashboard", "error", err)
		return currencyValues{}
	}

	var totalValue currencyValues
	for _, item := range items {
		if prices, ok := resolvedPrices[item.ScryfallID]; ok {
			totalValue.add(itemValue(prices, item.Treatment, item.Quantity))
		}
	}
	return totalValue
}

// add accumulates other into v.
func (v *currencyValues) add(other currencyValues) {
	v.usd += other.usd
	v.eur += other.eur
}

// itemValue returns the USD and EUR value of qty copies of a card with the
// given prices and treatment.
func itemValue(prices scryfall.Prices, treatment string, qty int) currencyValues {
	return currencyValues{
		usd: utils.ParsePriceFromScryfall(prices, treatment) * float64(qty),
		eur: utils.ParseEURPriceFromScryfall(prices, treatment) * float64(qty),
	}
}

// resolveCardPrices loads card metadata for the given Scryfall IDs and resolves
// prices, falling back to the English printing for non-English cards. Callers
// decide whether a failure is fatal. Both maps are non-nil on success.
func resolveCardPrices(db *gorm.DB, ids []string) (map[string]scryfall.Card, map[string]scryfall.Prices, error) {
	if len(ids) == 0 {
		return map[string]scryfall.Card{}, map[string]scryfall.Prices{}, nil
	}
	cards, err := models.GetScryfallCardsByIDs(db, ids)
	if err != nil {
		return nil, nil, fmt.Errorf("fetching card metadata: %w", err)
	}
	return cards, ResolveEnglishPrices(db, cards), nil
}

// listValueResult holds the computed collected and remaining values for lists.
type listValueResult struct {
	collected currencyValues
	remaining currencyValues
}

// calculateListValues computes the total collected and remaining values for all list items,
// applying English-printing price fallback for non-English cards.
func calculateListValues(db *gorm.DB, listItems []models.ListItem) listValueResult {
	if len(listItems) == 0 {
		return listValueResult{}
	}

	scryfallIDs := collectUniqueScryfallIDs(len(listItems), func(i int) string { return listItems[i].ScryfallID })

	// The legacy stats endpoint degrades to zero values rather than failing.
	_, resolvedPrices, err := resolveCardPrices(db, scryfallIDs)
	if err != nil {
		slog.Warn("failed to fetch cards for list value calculation", "component", "dashboard", "error", err)
		return listValueResult{}
	}

	var result listValueResult
	for _, item := range listItems {
		if prices, ok := resolvedPrices[item.ScryfallID]; ok {
			result.collected.add(itemValue(prices, item.Treatment, item.CollectedQuantity))
			if remaining := item.DesiredQuantity - item.CollectedQuantity; remaining > 0 {
				result.remaining.add(itemValue(prices, item.Treatment, remaining))
			}
		}
	}

	return result
}

func collectUniqueScryfallIDs(n int, at func(int) string) []string {
	ids := make([]string, 0, n)
	seen := make(map[string]struct{}, n)
	for i := range n {
		id := at(i)
		if id == "" {
			continue
		}
		if _, exists := seen[id]; !exists {
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	return ids
}

// GetStats returns comprehensive statistics for the dashboard.
//
// This endpoint aggregates data from multiple tables:
// - Storage location count
// - List count
// - Total inventory cards (sum of quantities)
// - Total wishlist cards (sum of collected quantities from list items)
// - Total inventory value (calculated from card prices)
// - Total collected from lists value (value of cards already collected from lists)
// - Total remaining lists value (value of cards still needed to complete lists)
// - Unassigned card count (inventory items without storage location)
func (h *DashboardHandler) GetStats(c fiber.Ctx) error {
	db := h.db.WithContext(c.RequestCtx())
	var stats DashboardStats

	var storageCount int64
	if err := db.Model(&models.StorageLocation{}).Count(&storageCount).Error; err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to count storage locations", "database query failed", err)
	}
	stats.TotalStorageLocations = storageCount

	var listsCount int64
	if err := db.Model(&models.List{}).Count(&listsCount).Error; err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to count lists", "database query failed", err)
	}
	stats.TotalLists = listsCount

	var inventoryCards int64
	if err := db.Model(&models.Inventory{}).
		Select("COALESCE(SUM(quantity), 0)").
		Scan(&inventoryCards).Error; err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to sum card quantities", "database query failed", err)
	}
	stats.TotalInventoryCards = inventoryCards

	var listCards int64
	if err := db.Model(&models.ListItem{}).
		Select("COALESCE(SUM(collected_quantity), 0)").
		Scan(&listCards).Error; err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to sum list card quantities", "database query failed", err)
	}
	stats.TotalWishlistCards = listCards

	var unassignedCount int64
	if err := db.Model(&models.Inventory{}).
		Where("storage_location_id IS NULL").
		Select("COALESCE(SUM(quantity), 0)").
		Scan(&unassignedCount).Error; err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to count unassigned cards", "database query failed", err)
	}
	stats.UnassignedCards = unassignedCount

	var inventoryItems []models.Inventory
	if err := db.Find(&inventoryItems).Error; err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to calculate collection value", "database query failed", err)
	}
	inventoryValues := calculateInventoryValue(db, inventoryItems)
	stats.TotalCollectionValue = inventoryValues.usd
	stats.TotalCollectionValueEUR = inventoryValues.eur

	var listItems []models.ListItem
	if err := db.Find(&listItems).Error; err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to fetch list items", "database query failed", err)
	}

	listValues := calculateListValues(db, listItems)
	stats.TotalCollectedFromLists = listValues.collected.usd
	stats.TotalRemainingListsValue = listValues.remaining.usd
	stats.TotalCollectedFromListsEUR = listValues.collected.eur
	stats.TotalRemainingListsValueEUR = listValues.remaining.eur

	return c.JSON(stats)
}

// GetDashboard returns the aggregated dashboard payload in a single request.
func (h *DashboardHandler) GetDashboard(c fiber.Ctx) error {
	ctx := c.RequestCtx()
	db := h.db.WithContext(ctx)

	var storageCount int64
	if err := db.Model(&models.StorageLocation{}).Count(&storageCount).Error; err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to load dashboard data", "failed to count storage locations", err)
	}

	invMetrics, err := h.loadInventoryMetrics(db)
	if err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to load dashboard data", "failed to load inventory metrics", err)
	}

	deckMetrics, err := h.loadDeckMetrics(ctx, db)
	if err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to load dashboard data", "failed to load deck metrics", err)
	}

	listMetrics, err := h.loadListMetrics(db)
	if err != nil {
		return utils.LogAndReturnError(c, fiber.StatusInternalServerError,
			"Failed to load dashboard data", "failed to load list metrics", err)
	}

	health := h.loadHealthMetrics(ctx, db)

	resp := DashboardResponse{
		Stats: DashboardSummary{
			TotalInventoryCards:         invMetrics.totalCopies,
			UniqueCards:                 invMetrics.uniqueCards,
			TotalCollectionValue:        invMetrics.totalValue.usd,
			TotalCollectionValueEUR:     invMetrics.totalValue.eur,
			TotalStorageLocations:       storageCount,
			TotalDecks:                  deckMetrics.totalDecks,
			ReadyDecks:                  deckMetrics.readyDecks,
			TotalDeckShortfall:          deckMetrics.totalShortfall,
			TotalLists:                  listMetrics.totalLists,
			TotalListCardsWanted:        listMetrics.totalWanted,
			TotalListCardsCollected:     listMetrics.totalCollected,
			ListsCompletionPercentage:   listMetrics.completionPercentage,
			TotalRemainingListsValue:    listMetrics.totalRemaining.usd,
			TotalRemainingListsValueEUR: listMetrics.totalRemaining.eur,
		},
		Attention: DashboardAttention{
			UnassignedCards:  invMetrics.unassignedCards,
			SharedDecksCount: deckMetrics.sharedDecksCount,
			SharedDeckID:     deckMetrics.sharedDeckID,
			BackupFailed:     health.Backup.LastStatus == services.TaskStatusFailed,
		},
		Decks:       deckMetrics.topDecks,
		Lists:       listMetrics.topLists,
		TopCardsUSD: invMetrics.topCardsUSD,
		TopCardsEUR: invMetrics.topCardsEUR,
		Health:      health,
	}

	return c.JSON(resp)
}

type inventoryMetrics struct {
	totalCopies     int64
	uniqueCards     int64
	unassignedCards int64
	totalValue      currencyValues
	topCardsUSD     []DashboardTopCard
	topCardsEUR     []DashboardTopCard
}

type topCardGroupKey struct {
	scryfallID string
	treatment  string
}

type topCardAccumulator struct {
	scryfallID    string
	treatment     string
	quantity      int
	locations     map[uint]models.StorageLocation
	hasUnassigned bool
}

func (h *DashboardHandler) loadInventoryMetrics(db *gorm.DB) (inventoryMetrics, error) {
	result := inventoryMetrics{
		topCardsUSD: []DashboardTopCard{},
		topCardsEUR: []DashboardTopCard{},
	}

	var items []models.Inventory
	if err := db.Preload("StorageLocation").Where("quantity > 0").Find(&items).Error; err != nil {
		return result, fmt.Errorf("querying inventory items: %w", err)
	}
	if len(items) == 0 {
		return result, nil
	}

	uniqueKeys := make(map[string]struct{}, len(items))
	groups := make(map[topCardGroupKey]*topCardAccumulator, len(items))

	for _, item := range items {
		result.totalCopies += int64(item.Quantity)
		if item.StorageLocationID == nil {
			result.unassignedCards += int64(item.Quantity)
		}

		uniqueKey := item.OracleID
		if uniqueKey == "" {
			uniqueKey = item.ScryfallID
		}
		uniqueKeys[uniqueKey] = struct{}{}

		treatment := item.Treatment
		if treatment == "" {
			treatment = "nonfoil"
		}
		key := topCardGroupKey{scryfallID: item.ScryfallID, treatment: treatment}
		acc, exists := groups[key]
		if !exists {
			acc = &topCardAccumulator{
				scryfallID: item.ScryfallID,
				treatment:  treatment,
				locations:  make(map[uint]models.StorageLocation),
			}
			groups[key] = acc
		}
		acc.quantity += item.Quantity
		if item.StorageLocation != nil {
			acc.locations[item.StorageLocation.ID] = *item.StorageLocation
		} else {
			acc.hasUnassigned = true
		}
	}
	result.uniqueCards = int64(len(uniqueKeys))

	scryfallIDs := collectUniqueScryfallIDs(len(items), func(i int) string { return items[i].ScryfallID })
	scryfallCardMap, resolvedPrices, err := resolveCardPrices(db, scryfallIDs)
	if err != nil {
		return result, fmt.Errorf("resolving inventory prices: %w", err)
	}

	candidates := make([]DashboardTopCard, 0, len(groups))
	for _, acc := range groups {
		card, ok := scryfallCardMap[acc.scryfallID]
		if !ok {
			continue
		}
		unit := itemValue(resolvedPrices[acc.scryfallID], acc.treatment, 1)
		result.totalValue.add(itemValue(resolvedPrices[acc.scryfallID], acc.treatment, acc.quantity))

		if unit.usd <= 0 && unit.eur <= 0 {
			continue
		}
		candidates = append(candidates, buildDashboardTopCard(card, acc, unit.usd, unit.eur))
	}

	result.topCardsUSD = rankTopCards(candidates, func(c DashboardTopCard) float64 { return c.UnitPriceUSD })
	result.topCardsEUR = rankTopCards(candidates, func(c DashboardTopCard) float64 { return c.UnitPriceEUR })

	return result, nil
}

func buildDashboardTopCard(card scryfall.Card, acc *topCardAccumulator, unitUSD, unitEUR float64) DashboardTopCard {
	locs := make([]models.StorageLocation, 0, len(acc.locations))
	for _, loc := range acc.locations {
		locs = append(locs, loc)
	}
	slices.SortFunc(locs, func(a, b models.StorageLocation) int {
		if c := cmp.Compare(a.SortOrder, b.SortOrder); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})

	locationNames := make([]string, len(locs))
	for i, loc := range locs {
		locationNames[i] = loc.Name
	}

	// Always serialise as [] rather than null.
	promoTypes := card.PromoTypes
	if promoTypes == nil {
		promoTypes = []string{}
	}

	return DashboardTopCard{
		ScryfallID:       card.ID,
		Name:             card.Name,
		PrintedName:      card.PrintedName,
		Language:         string(card.Lang),
		SetCode:          card.Set,
		SetName:          card.SetName,
		Rarity:           card.Rarity,
		Treatment:        acc.treatment,
		Finishes:         utils.ConvertEnumSliceToStrings(card.Finishes),
		FrameEffects:     utils.ConvertEnumSliceToStrings(card.FrameEffects),
		PromoTypes:       promoTypes,
		ImageURI:         utils.ExtractCardImageURI(card),
		Quantity:         acc.quantity,
		StorageLocations: locationNames,
		HasUnassigned:    acc.hasUnassigned,
		UnitPriceUSD:     unitUSD,
		UnitPriceEUR:     unitEUR,
	}
}

func rankTopCards(candidates []DashboardTopCard, priceOf func(DashboardTopCard) float64) []DashboardTopCard {
	filtered := make([]DashboardTopCard, 0, len(candidates))
	for _, card := range candidates {
		if priceOf(card) > 0 {
			filtered = append(filtered, card)
		}
	}

	slices.SortFunc(filtered, func(a, b DashboardTopCard) int {
		if c := cmp.Compare(priceOf(b), priceOf(a)); c != 0 {
			return c
		}
		if c := cmp.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		if c := cmp.Compare(a.ScryfallID, b.ScryfallID); c != 0 {
			return c
		}
		return cmp.Compare(a.Treatment, b.Treatment)
	})

	if len(filtered) > dashboardTopCardsLimit {
		filtered = filtered[:dashboardTopCardsLimit]
	}
	return filtered
}

type deckMetrics struct {
	totalDecks       int
	readyDecks       int
	totalShortfall   int
	sharedDecksCount int
	sharedDeckID     *uint
	topDecks         []DashboardDeckItem
}

// rankedDeck is a dashboard deck row plus the fields used to rank it.
type rankedDeck struct {
	item         DashboardDeckItem
	lastActivity time.Time
	needsAction  bool
	ready        bool
}

func (h *DashboardHandler) loadDeckMetrics(ctx context.Context, db *gorm.DB) (deckMetrics, error) {
	result := deckMetrics{
		topDecks: []DashboardDeckItem{},
	}

	var decks []models.Deck
	if err := db.Preload("Items").Find(&decks).Error; err != nil {
		return result, fmt.Errorf("querying decks: %w", err)
	}
	result.totalDecks = len(decks)
	if len(decks) == 0 {
		return result, nil
	}

	availability, err := h.allocation.ComputeAvailability(ctx)
	if err != nil {
		return result, fmt.Errorf("computing deck availability: %w", err)
	}

	ranked := make([]rankedDeck, 0, len(decks))
	var firstSharedDeckID uint
	for _, deck := range decks {
		row := summariseDeck(deck, availability)
		result.totalShortfall += row.item.AggregateShortfall
		if row.ready {
			result.readyDecks++
		}
		if row.item.AggregateOverCommitted > 0 {
			result.sharedDecksCount++
			if result.sharedDecksCount == 1 {
				firstSharedDeckID = deck.ID
			}
		}
		ranked = append(ranked, row)
	}

	if result.sharedDecksCount == 1 {
		id := firstSharedDeckID
		result.sharedDeckID = &id
	}

	slices.SortFunc(ranked, compareRankedDecks)

	limit := min(len(ranked), dashboardTopDecksLimit)
	result.topDecks = make([]DashboardDeckItem, limit)
	for i := range limit {
		result.topDecks[i] = ranked[i].item
	}

	return result, nil
}

// summariseDeck computes a deck's dashboard row from its items and the
// collection-wide availability. Only zones that count as cards contribute
// demand; any item's update counts as deck activity.
func summariseDeck(deck models.Deck, availability services.AvailabilityMap) rankedDeck {
	totalDemand := 0
	demandByOracle := make(map[string]int)
	lastActivity := deck.UpdatedAt

	for _, item := range deck.Items {
		if item.UpdatedAt.After(lastActivity) {
			lastActivity = item.UpdatedAt
		}
		if !item.Zone.CountsAsCards() {
			continue
		}
		totalDemand += item.DesiredQuantity
		demandByOracle[item.OracleID] += item.DesiredQuantity
	}

	shortfall, overCommitted := deckDemandTotals(demandByOracle, availability)

	return rankedDeck{
		item: DashboardDeckItem{
			ID:                     deck.ID,
			Name:                   deck.Name,
			TotalCardsDemand:       totalDemand,
			AggregateShortfall:     shortfall,
			AggregateOverCommitted: len(overCommitted),
			LastActivityAt:         lastActivity.UTC().Format(time.RFC3339),
		},
		lastActivity: lastActivity,
		needsAction:  shortfall > 0 || len(overCommitted) > 0,
		ready:        totalDemand > 0 && shortfall == 0 && len(overCommitted) == 0,
	}
}

// compareRankedDecks orders decks needing action first, then most recently
// active, then newest ID.
func compareRankedDecks(a, b rankedDeck) int {
	if a.needsAction != b.needsAction {
		if a.needsAction {
			return -1
		}
		return 1
	}
	if c := b.lastActivity.Compare(a.lastActivity); c != 0 {
		return c
	}
	return cmp.Compare(b.item.ID, a.item.ID)
}

type listMetrics struct {
	totalLists           int
	totalWanted          int
	totalCollected       int
	completionPercentage int
	totalRemaining       currencyValues
	topLists             []DashboardListItem
}

// List ranking tiers: incomplete lists first, then empty ones, then completed.
const (
	listTierIncomplete = iota
	listTierEmpty
	listTierComplete
)

// rankedList is a dashboard list row plus the fields used to rank it.
type rankedList struct {
	item         DashboardListItem
	lastActivity time.Time
	tier         int
}

func (h *DashboardHandler) loadListMetrics(db *gorm.DB) (listMetrics, error) {
	result := listMetrics{
		topLists: []DashboardListItem{},
	}

	var lists []models.List
	if err := db.Preload("Items").Find(&lists).Error; err != nil {
		return result, fmt.Errorf("querying lists: %w", err)
	}
	result.totalLists = len(lists)
	if len(lists) == 0 {
		return result, nil
	}

	allItems := make([]models.ListItem, 0)
	for _, list := range lists {
		allItems = append(allItems, list.Items...)
	}
	scryfallIDs := collectUniqueScryfallIDs(len(allItems), func(i int) string { return allItems[i].ScryfallID })
	_, resolvedPrices, err := resolveCardPrices(db, scryfallIDs)
	if err != nil {
		return result, fmt.Errorf("resolving list prices: %w", err)
	}

	ranked := make([]rankedList, 0, len(lists))
	for _, list := range lists {
		row := summariseList(list, resolvedPrices)
		result.totalWanted += row.item.TotalCardsWanted
		result.totalCollected += row.item.TotalCardsCollected
		result.totalRemaining.add(currencyValues{usd: row.item.RemainingValue, eur: row.item.RemainingValueEUR})
		ranked = append(ranked, row)
	}

	if result.totalWanted > 0 {
		result.completionPercentage = (result.totalCollected * 100) / result.totalWanted
	}

	slices.SortFunc(ranked, compareRankedLists)

	limit := min(len(ranked), dashboardTopListsLimit)
	result.topLists = make([]DashboardListItem, limit)
	for i := range limit {
		result.topLists[i] = ranked[i].item
	}

	return result, nil
}

// summariseList computes a list's dashboard row: wanted/collected counts,
// completion, the value of copies still needed, and its ranking tier. Items
// without a resolved price contribute counts but no value.
func summariseList(list models.List, prices map[string]scryfall.Prices) rankedList {
	wanted := 0
	collected := 0
	var remaining currencyValues
	lastActivity := list.UpdatedAt

	for _, item := range list.Items {
		if item.UpdatedAt.After(lastActivity) {
			lastActivity = item.UpdatedAt
		}
		wanted += item.DesiredQuantity
		collected += item.CollectedQuantity

		if need := item.DesiredQuantity - item.CollectedQuantity; need > 0 {
			if p, ok := prices[item.ScryfallID]; ok {
				remaining.add(itemValue(p, item.Treatment, need))
			}
		}
	}

	pct := 0
	if wanted > 0 {
		pct = (collected * 100) / wanted
	}

	tier := listTierEmpty
	switch {
	case wanted > 0 && collected < wanted:
		tier = listTierIncomplete
	case wanted > 0:
		tier = listTierComplete
	}

	return rankedList{
		item: DashboardListItem{
			ID:                   list.ID,
			Name:                 list.Name,
			TotalCardsWanted:     wanted,
			TotalCardsCollected:  collected,
			CompletionPercentage: pct,
			RemainingValue:       remaining.usd,
			RemainingValueEUR:    remaining.eur,
			LastActivityAt:       lastActivity.UTC().Format(time.RFC3339),
		},
		lastActivity: lastActivity,
		tier:         tier,
	}
}

// compareRankedLists orders lists by tier, then most recently active, then
// newest ID.
func compareRankedLists(a, b rankedList) int {
	if c := cmp.Compare(a.tier, b.tier); c != 0 {
		return c
	}
	if c := b.lastActivity.Compare(a.lastActivity); c != 0 {
		return c
	}
	return cmp.Compare(b.item.ID, a.item.ID)
}

func (h *DashboardHandler) loadHealthMetrics(ctx context.Context, db *gorm.DB) DashboardHealth {
	if h.settings == nil {
		return DashboardHealth{}
	}

	allSettings, err := h.settings.GetAll(ctx)
	if err != nil {
		slog.Warn("failed to load settings for dashboard health", "component", "dashboard", "error", err)
		return DashboardHealth{}
	}

	incremental := readTaskHealth(allSettings, "incremental_card_sync")
	priceData := readTaskHealth(allSettings, "bulk_data_update")

	return DashboardHealth{
		Backup:    readTaskHealth(allSettings, "data_backup"),
		CardSync:  mergeCardSyncHealth(db, incremental, priceData),
		PriceData: priceData,
	}
}

// mergeCardSyncHealth combines incremental card sync and full bulk data update
// into a single card-sync freshness view, since a full bulk update refreshes
// all card data as well.
func mergeCardSyncHealth(db *gorm.DB, incremental, full DashboardTaskHealth) DashboardTaskHealth {
	lastRun, fullIsNewer := pickNewerLastRun(incremental.LastRun, full.LastRun)

	return DashboardTaskHealth{
		Enabled:    incremental.Enabled || full.Enabled,
		LastRun:    lastRun,
		LastStatus: resolveCardSyncStatus(db, incremental.LastStatus, full.LastStatus, fullIsNewer),
	}
}

// pickNewerLastRun returns the more recent of the incremental and full sync
// run times, and whether the full bulk update is the newer one. The scheduler
// only writes *_last_run on success (see services/scheduler.go), so both
// inputs are last-successful run times. An unparseable timestamp loses to a
// parseable one.
func pickNewerLastRun(incRun, fullRun *string) (*string, bool) {
	if incRun == nil && fullRun == nil {
		return nil, false
	}
	if incRun == nil {
		return fullRun, true
	}
	if fullRun == nil {
		return incRun, false
	}

	incTime, incErr := time.Parse(time.RFC3339, *incRun)
	fullTime, fullErr := time.Parse(time.RFC3339, *fullRun)
	switch {
	case incErr != nil && fullErr == nil:
		return fullRun, true
	case fullErr != nil && incErr == nil:
		return incRun, false
	case fullTime.After(incTime):
		return fullRun, true
	default:
		return incRun, false
	}
}

func resolveCardSyncStatus(db *gorm.DB, incStatus, fullStatus string, fullIsNewer bool) string {
	if incStatus == services.TaskStatusInProgress || fullStatus == services.TaskStatusInProgress {
		return services.TaskStatusInProgress
	}
	if incStatus == services.TaskStatusFailed && fullStatus == services.TaskStatusFailed {
		return services.TaskStatusFailed
	}
	if incStatus == services.TaskStatusFailed || fullStatus == services.TaskStatusFailed {
		// One task failed while the other succeeded or never ran. When one
		// succeeded, check the latest card-sync job record to tell whether the
		// failure happened before or after that successful run.
		if incStatus == services.TaskStatusSuccess || fullStatus == services.TaskStatusSuccess {
			if status, ok := latestCardSyncJobStatus(db); ok {
				return status
			}
			if fullIsNewer {
				return fullStatus
			}
			return incStatus
		}
		return services.TaskStatusFailed
	}
	if incStatus == services.TaskStatusSuccess || fullStatus == services.TaskStatusSuccess {
		return services.TaskStatusSuccess
	}
	return ""
}

func latestCardSyncJobStatus(db *gorm.DB) (string, bool) {
	if db == nil {
		return "", false
	}
	var job models.Job
	err := db.Where("type IN ?", []models.JobType{
		models.JobTypeIncrementalCardSync,
		models.JobTypeBulkDataImport,
	}).Order("id DESC").Limit(1).Find(&job).Error
	if err != nil {
		slog.Warn("failed to load latest card sync job", "component", "dashboard", "error", err)
		return "", false
	}
	if job.ID == 0 {
		return "", false
	}
	switch job.Status {
	case models.JobStatusPending, models.JobStatusInProgress:
		return services.TaskStatusInProgress, true
	case models.JobStatusFailed:
		return services.TaskStatusFailed, true
	case models.JobStatusCompleted:
		return services.TaskStatusSuccess, true
	default:
		return "", false
	}
}

func readTaskHealth(allSettings map[string]string, prefix string) DashboardTaskHealth {
	health := DashboardTaskHealth{
		Enabled:    allSettings[prefix+"_enabled"] == "true",
		LastStatus: allSettings[prefix+"_last_status"],
	}
	if lastRun := allSettings[prefix+"_last_run"]; lastRun != "" {
		health.LastRun = &lastRun
	}
	return health
}
