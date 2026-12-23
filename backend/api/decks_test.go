package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"backend/models"

	scryfall "github.com/BlueMonday/go-scryfall"
	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupDeckTestApp(t *testing.T) (*fiber.App, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{TranslateError: true})
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}

	db.Exec("PRAGMA foreign_keys = ON")

	if err := db.AutoMigrate(
		&models.Deck{},
		&models.DeckItem{},
		&models.Inventory{},
		&models.Card{},
		&models.Set{},
	); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	app := fiber.New()
	handler := NewDeckHandler(db, nil)

	app.Get("/api/decks", handler.List)
	app.Get("/api/decks/for-card/:scryfall_id", handler.DecksForCard)
	app.Get("/api/decks/:id", handler.Get)
	app.Get("/api/decks/:id/legality", handler.Legality)
	app.Post("/api/decks", handler.Create)
	app.Put("/api/decks/:id", handler.Update)
	app.Delete("/api/decks/:id", handler.Delete)
	app.Get("/api/decks/:id/items", handler.ListItems)
	app.Post("/api/decks/:id/items/batch", handler.CreateItemsBatch)
	app.Put("/api/decks/:id/items/:item_id", handler.UpdateItem)
	app.Post("/api/decks/:id/items/:item_id/move", handler.MoveItem)
	app.Delete("/api/decks/:id/items/:item_id", handler.DeleteItem)

	return app, db
}

// createDeckTestCard inserts a minimal Card row so deck-item enrichment can
// resolve a name/set for the printing.
func createDeckTestCard(t *testing.T, db *gorm.DB, scryfallID, oracleID, name, set, rarity string) {
	t.Helper()
	rawJSON := fmt.Sprintf(`{
		"id": "%s", "oracle_id": "%s", "name": "%s", "set": "%s", "set_name": "%s Set",
		"collector_number": "1", "rarity": "%s", "finishes": ["nonfoil"],
		"prices": {"usd": "1.00"}, "lang": "en", "layout": "normal", "released_at": "2020-01-01"
	}`, scryfallID, oracleID, name, set, set, rarity)
	card := models.Card{ScryfallID: scryfallID, OracleID: oracleID, RawJSON: rawJSON}
	if err := db.Create(&card).Error; err != nil {
		t.Fatalf("failed to create test card: %v", err)
	}
}

// addDeckInventory inserts an inventory row for the allocation service.
func addDeckInventory(t *testing.T, db *gorm.DB, oracleID, scryfallID string, qty int) {
	t.Helper()
	inv := models.Inventory{OracleID: oracleID, ScryfallID: scryfallID, Treatment: "nonfoil", Quantity: qty}
	if err := db.Create(&inv).Error; err != nil {
		t.Fatalf("failed to create test inventory: %v", err)
	}
}

func createTestDeck(t *testing.T, db *gorm.DB, name string) models.Deck {
	t.Helper()
	deck := models.Deck{
		Name:        name,
		Description: "Test deck",
	}
	if err := db.Create(&deck).Error; err != nil {
		t.Fatalf("failed to create test deck: %v", err)
	}
	return deck
}

// addDeckItemDemand adds a main-zone, any-printing demand for a card to a deck.
func addDeckItemDemand(t *testing.T, db *gorm.DB, deckID uint, oracleID string, qty int) {
	t.Helper()
	item := models.DeckItem{
		DeckID:          deckID,
		OracleID:        oracleID,
		DesiredQuantity: qty,
		Zone:            models.ZoneMain,
	}
	if err := db.Create(&item).Error; err != nil {
		t.Fatalf("failed to create deck item: %v", err)
	}
}

// List endpoint tests

func TestDeckList_Empty(t *testing.T) {
	app, _ := setupDeckTestApp(t)

	req := httptest.NewRequest(http.MethodGet, "/api/decks", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var result []DeckSummary
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected 0 decks, got %d", len(result))
	}
}

func TestDeckList_DemandCountsExcludeMaybe(t *testing.T) {
	app, db := setupDeckTestApp(t)

	deck := createTestDeck(t, db, "Atraxa")
	// Two main-board cards count as demand.
	if err := db.Create(&models.DeckItem{
		DeckID: deck.ID, OracleID: "oracle-1", Zone: models.ZoneMain, DesiredQuantity: 4,
	}).Error; err != nil {
		t.Fatalf("create item failed: %v", err)
	}
	if err := db.Create(&models.DeckItem{
		DeckID: deck.ID, OracleID: "oracle-2", Zone: models.ZoneSide, DesiredQuantity: 2,
	}).Error; err != nil {
		t.Fatalf("create item failed: %v", err)
	}
	// Maybeboard must NOT contribute to demand totals.
	if err := db.Create(&models.DeckItem{
		DeckID: deck.ID, OracleID: "oracle-3", Zone: models.ZoneMaybe, DesiredQuantity: 99,
	}).Error; err != nil {
		t.Fatalf("create item failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/decks", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	var result []DeckSummary
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 deck, got %d", len(result))
	}
	got := result[0]
	if got.TotalItems != 3 {
		t.Errorf("expected total_items=3, got %d", got.TotalItems)
	}
	if got.TotalCardsDemand != 6 {
		t.Errorf("expected total_cards_demand=6 (4+2, excluding maybe), got %d", got.TotalCardsDemand)
	}
}

// The summary shortfall must use the same per-Oracle rollup as the items
// endpoint so the two never disagree for a card split across demand zones.
func TestDeckList_ShortfallRollsUpSplitZones(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Split")

	addDeckInventory(t, db, "oracle-bolt", "scry-bolt", 3) // own 3
	// 3 maindeck + 1 sideboard of the same Oracle -> combined demand 4.
	if err := db.Create(&models.DeckItem{
		DeckID: deck.ID, OracleID: "oracle-bolt", Zone: models.ZoneMain, DesiredQuantity: 3,
	}).Error; err != nil {
		t.Fatalf("create main item failed: %v", err)
	}
	if err := db.Create(&models.DeckItem{
		DeckID: deck.ID, OracleID: "oracle-bolt", Zone: models.ZoneSide, DesiredQuantity: 1,
	}).Error; err != nil {
		t.Fatalf("create side item failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/decks", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	var result []DeckSummary
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 deck, got %d", len(result))
	}
	// Combined demand 4 > owned 3 -> short exactly 1 (not 0 from per-row math).
	if result[0].AggregateShortfall != 1 {
		t.Errorf("expected aggregate_shortfall=1, got %d", result[0].AggregateShortfall)
	}
}

// Get endpoint tests

func TestDeckGet_Found(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Burn")

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/decks/%d", deck.ID), nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	var got models.Deck
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got.Name != "Burn" {
		t.Errorf("expected name %q, got %q", "Burn", got.Name)
	}
}

func TestDeckGet_NotFound(t *testing.T) {
	app, _ := setupDeckTestApp(t)

	req := httptest.NewRequest(http.MethodGet, "/api/decks/999", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

// Create endpoint tests

func TestDeckCreate_HappyPath(t *testing.T) {
	app, _ := setupDeckTestApp(t)

	body, _ := json.Marshal(CreateDeckRequest{Name: "Modern Burn", Description: "Aggressive red"})
	req := httptest.NewRequest(http.MethodPost, "/api/decks", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, resp.StatusCode)
	}
	var got models.Deck
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got.ID == 0 {
		t.Error("expected non-zero deck ID")
	}
	if got.Name != "Modern Burn" {
		t.Errorf("expected name %q, got %q", "Modern Burn", got.Name)
	}
}

func TestDeckCreate_ValidationErrors(t *testing.T) {
	app, _ := setupDeckTestApp(t)

	tests := []struct {
		name string
		req  CreateDeckRequest
	}{
		{name: "empty name", req: CreateDeckRequest{Name: ""}},
		{name: "name too long", req: CreateDeckRequest{Name: strings.Repeat("a", 256)}},
		{name: "description too long", req: CreateDeckRequest{Name: "ok", Description: strings.Repeat("a", 1001)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.req)
			req := httptest.NewRequest(http.MethodPost, "/api/decks", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
			}
		})
	}
}

// Update endpoint tests

func TestDeckUpdate_HappyPath(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Original")

	body, _ := json.Marshal(UpdateDeckRequest{Name: "Renamed", Description: "New description"})
	req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/decks/%d", deck.ID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	var got models.Deck
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got.Name != "Renamed" {
		t.Errorf("expected name %q, got %q", "Renamed", got.Name)
	}
	if got.Description != "New description" {
		t.Errorf("expected description %q, got %q", "New description", got.Description)
	}
}

func TestDeckUpdate_ClearsDescription(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Original") // creates with Description "Test deck"

	body, _ := json.Marshal(UpdateDeckRequest{Description: ""})
	req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/decks/%d", deck.ID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	var got models.Deck
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got.Description != "" {
		t.Errorf("expected description to be cleared, got %q", got.Description)
	}
}

func TestDeckUpdate_NotFound(t *testing.T) {
	app, _ := setupDeckTestApp(t)

	body, _ := json.Marshal(UpdateDeckRequest{Name: "Renamed"})
	req := httptest.NewRequest(http.MethodPut, "/api/decks/999", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

// Delete endpoint tests

func TestDeckDelete_CascadesItems(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Doomed")
	if err := db.Create(&models.DeckItem{
		DeckID: deck.ID, OracleID: "oracle-1", Zone: models.ZoneMain, DesiredQuantity: 1,
	}).Error; err != nil {
		t.Fatalf("create item failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/decks/%d", deck.ID), nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("expected status %d, got %d", http.StatusNoContent, resp.StatusCode)
	}

	var deckCount int64
	if err := db.Model(&models.Deck{}).Where("id = ?", deck.ID).Count(&deckCount).Error; err != nil {
		t.Fatalf("count decks failed: %v", err)
	}
	if deckCount != 0 {
		t.Errorf("expected deck to be deleted, found %d", deckCount)
	}

	var itemCount int64
	if err := db.Model(&models.DeckItem{}).Where("deck_id = ?", deck.ID).Count(&itemCount).Error; err != nil {
		t.Fatalf("count items failed: %v", err)
	}
	if itemCount != 0 {
		t.Errorf("expected items to be deleted, found %d", itemCount)
	}
}

func TestDeckDelete_NotFound(t *testing.T) {
	app, _ := setupDeckTestApp(t)

	req := httptest.NewRequest(http.MethodDelete, "/api/decks/999", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

// ListItems tests (allocation-backed)

func TestDeckListItems_GroupsByZoneEnrichesAndComputesShortfall(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Allocated")

	// Card data + inventory for an any-printing main-board card.
	createDeckTestCard(t, db, "scry-bolt", "oracle-bolt", "Lightning Bolt", "lea", "common")
	addDeckInventory(t, db, "oracle-bolt", "scry-bolt", 2)

	// Main: own 2, want 4 -> under-owned by 2.
	if err := db.Create(&models.DeckItem{
		DeckID: deck.ID, OracleID: "oracle-bolt", Zone: models.ZoneMain, DesiredQuantity: 4,
	}).Error; err != nil {
		t.Fatalf("create item failed: %v", err)
	}
	// Side: own 0, want 1 -> under-owned by 1.
	if err := db.Create(&models.DeckItem{
		DeckID: deck.ID, OracleID: "oracle-side", Zone: models.ZoneSide, DesiredQuantity: 1,
	}).Error; err != nil {
		t.Fatalf("create item failed: %v", err)
	}
	// Maybe: must not contribute to shortfall even though under-owned.
	if err := db.Create(&models.DeckItem{
		DeckID: deck.ID, OracleID: "oracle-maybe", Zone: models.ZoneMaybe, DesiredQuantity: 10,
	}).Error; err != nil {
		t.Fatalf("create item failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/decks/%d/items", deck.ID), nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var got DeckItemsResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got.DeckID != deck.ID {
		t.Errorf("expected deck_id=%d, got %d", deck.ID, got.DeckID)
	}
	if len(got.Main) != 1 || len(got.Side) != 1 || len(got.Maybe) != 1 || len(got.Command) != 0 {
		t.Fatalf("unexpected grouping main=%d side=%d maybe=%d command=%d",
			len(got.Main), len(got.Side), len(got.Maybe), len(got.Command))
	}

	main := got.Main[0]
	if main.Name != "Lightning Bolt" || main.SetCode != "lea" {
		t.Errorf("expected enriched name/set, got name=%q set=%q", main.Name, main.SetCode)
	}
	if main.Owned != 2 {
		t.Errorf("expected main owned=2, got %d", main.Owned)
	}
	if !main.UnderOwned {
		t.Error("expected main item to be under-owned (want 4, own 2)")
	}

	// Shortfall = (4-2) main + (1-0) side = 3; maybe excluded.
	if got.AggregateShortfall != 3 {
		t.Errorf("expected aggregate_shortfall=3, got %d", got.AggregateShortfall)
	}
}

// A card split across two demand zones of one deck (e.g. 3 maindeck + 1
// sideboard) is legitimate; its copies are all committed. Shortfall and
// under-ownership must measure the deck's combined demand for the Oracle
// against what is owned, not each row independently.
func TestDeckListItems_SameOracleSplitAcrossZones(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Split")

	createDeckTestCard(t, db, "scry-bolt", "oracle-bolt", "Lightning Bolt", "lea", "common")
	addDeckInventory(t, db, "oracle-bolt", "scry-bolt", 3) // own 3

	// 3 maindeck + 1 sideboard of the same card -> combined demand 4, own 3.
	if err := db.Create(&models.DeckItem{
		DeckID: deck.ID, OracleID: "oracle-bolt", Zone: models.ZoneMain, DesiredQuantity: 3,
	}).Error; err != nil {
		t.Fatalf("create main item failed: %v", err)
	}
	if err := db.Create(&models.DeckItem{
		DeckID: deck.ID, OracleID: "oracle-bolt", Zone: models.ZoneSide, DesiredQuantity: 1,
	}).Error; err != nil {
		t.Fatalf("create side item failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/decks/%d/items", deck.ID), nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	var got DeckItemsResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(got.Main) != 1 || len(got.Side) != 1 {
		t.Fatalf("unexpected grouping main=%d side=%d", len(got.Main), len(got.Side))
	}

	// Combined demand 4 > owned 3, so both rows are under-owned and the deck is
	// short exactly 1 — not 0 (the per-row bug) and not 2 (double-counting).
	if !got.Main[0].UnderOwned {
		t.Error("expected main row to be under-owned (combined demand 4 > own 3)")
	}
	if !got.Side[0].UnderOwned {
		t.Error("expected side row to be under-owned (combined demand 4 > own 3)")
	}
	if got.AggregateShortfall != 1 {
		t.Errorf("expected aggregate_shortfall=1, got %d", got.AggregateShortfall)
	}
}

// over_committed and under_owned are distinct deck-detail signals and must never
// be conflated (FR98/IMPLEMENTATION_PLAN.md §2 "Two distinct deck-detail
// signals"). over_committed means "you own enough for this deck alone, but not
// across all decks"; it must not fire for a card that is simply under-owned.
func TestDeckListItems_OverCommittedDistinctFromUnderOwned(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deckA := createTestDeck(t, db, "A")
	deckB := createTestDeck(t, db, "B")

	// oracle-bolt: own 4. Deck A wants 3 (fits this deck alone), Deck B also
	// wants 3 -> global demand 6 > owned 4. From Deck A's view the card is NOT
	// under-owned (3 <= 4) but IS over-committed across decks.
	createDeckTestCard(t, db, "scry-bolt", "oracle-bolt", "Lightning Bolt", "lea", "common")
	addDeckInventory(t, db, "oracle-bolt", "scry-bolt", 4)
	if err := db.Create(&models.DeckItem{
		DeckID: deckA.ID, OracleID: "oracle-bolt", Zone: models.ZoneMain, DesiredQuantity: 3,
	}).Error; err != nil {
		t.Fatalf("create deckA bolt item failed: %v", err)
	}
	if err := db.Create(&models.DeckItem{
		DeckID: deckB.ID, OracleID: "oracle-bolt", Zone: models.ZoneMain, DesiredQuantity: 3,
	}).Error; err != nil {
		t.Fatalf("create deckB bolt item failed: %v", err)
	}

	// oracle-orb: Deck A wants 2 but none are owned -> purely under-owned, which
	// must NOT also be reported as over-committed (the regression guard).
	if err := db.Create(&models.DeckItem{
		DeckID: deckA.ID, OracleID: "oracle-orb", Zone: models.ZoneMain, DesiredQuantity: 2,
	}).Error; err != nil {
		t.Fatalf("create deckA orb item failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/decks/%d/items", deckA.ID), nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	var got DeckItemsResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	byOracle := make(map[string]EnrichedDeckItem, len(got.Main))
	for _, item := range got.Main {
		byOracle[item.OracleID] = item
	}

	bolt, ok := byOracle["oracle-bolt"]
	if !ok {
		t.Fatal("expected oracle-bolt in main zone")
	}
	if bolt.UnderOwned {
		t.Error("oracle-bolt: own 4, deck wants 3 -> must not be under-owned")
	}
	if !bolt.OverCommitted {
		t.Error("oracle-bolt: global demand 6 > owned 4 -> must be over-committed")
	}

	orb, ok := byOracle["oracle-orb"]
	if !ok {
		t.Fatal("expected oracle-orb in main zone")
	}
	if !orb.UnderOwned {
		t.Error("oracle-orb: own 0, deck wants 2 -> must be under-owned")
	}
	if orb.OverCommitted {
		t.Error("oracle-orb: under-owned cards must not also be flagged over-committed")
	}
}

// Aggregate over-committed tests. aggregate_over_committed is the deck-level twin
// of the per-item over_committed flag: it counts the distinct cards a deck covers
// alone but that other decks want too. Both endpoints that expose deck-level
// totals (List and ListItems) must agree.

func seedDeckItem(t *testing.T, db *gorm.DB, deckID uint, oracleID string, zone models.DeckZone, qty int) {
	t.Helper()
	item := models.DeckItem{DeckID: deckID, OracleID: oracleID, Zone: zone, DesiredQuantity: qty}
	if err := db.Create(&item).Error; err != nil {
		t.Fatalf("failed to create deck item for %s: %v", oracleID, err)
	}
}

func fetchDeckSummaries(t *testing.T, app *fiber.App) map[uint]DeckSummary {
	t.Helper()
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/decks", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	var list []DeckSummary
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		t.Fatalf("failed to decode deck list: %v", err)
	}
	byID := make(map[uint]DeckSummary, len(list))
	for _, s := range list {
		byID[s.ID] = s
	}
	return byID
}

func fetchDeckItems(t *testing.T, app *fiber.App, deckID uint) DeckItemsResponse {
	t.Helper()
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/decks/%d/items", deckID), nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	var got DeckItemsResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode deck items: %v", err)
	}
	return got
}

// assertDeckTotals checks the deck-level totals on both endpoints at once.
func assertDeckTotals(t *testing.T, app *fiber.App, deck models.Deck, wantShortfall, wantOverCommitted int) {
	t.Helper()

	summary, ok := fetchDeckSummaries(t, app)[deck.ID]
	if !ok {
		t.Fatalf("deck %q missing from list", deck.Name)
	}
	if summary.AggregateShortfall != wantShortfall || summary.AggregateOverCommitted != wantOverCommitted {
		t.Errorf("deck %q list: shortfall=%d over_committed=%d, want shortfall=%d over_committed=%d",
			deck.Name, summary.AggregateShortfall, summary.AggregateOverCommitted, wantShortfall, wantOverCommitted)
	}

	items := fetchDeckItems(t, app, deck.ID)
	if items.AggregateShortfall != wantShortfall || items.AggregateOverCommitted != wantOverCommitted {
		t.Errorf("deck %q items: shortfall=%d over_committed=%d, want shortfall=%d over_committed=%d",
			deck.Name, items.AggregateShortfall, items.AggregateOverCommitted, wantShortfall, wantOverCommitted)
	}
	// shared_cards explains exactly the cards aggregate_over_committed counts.
	if len(items.SharedCards) != wantOverCommitted {
		t.Errorf("deck %q items: %d shared_cards, want %d", deck.Name, len(items.SharedCards), wantOverCommitted)
	}
}

// The reported bug: a card owned once and wanted by two decks. Each deck covers it
// alone (no shortfall), so both used to read "You own everything this deck needs"
// even though one copy cannot serve both.
func TestDeckAggregateOverCommitted_OneCopyWantedByTwoDecks(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deckA := createTestDeck(t, db, "Byrke Commander")
	deckB := createTestDeck(t, db, "Foo")

	createDeckTestCard(t, db, "scry-swan", "oracle-swan", "Salvation Swan", "blb", "rare")
	addDeckInventory(t, db, "oracle-swan", "scry-swan", 1)
	seedDeckItem(t, db, deckA.ID, "oracle-swan", models.ZoneMain, 1)
	seedDeckItem(t, db, deckB.ID, "oracle-swan", models.ZoneMain, 1)

	// A card only deck A wants, with enough copies: uncontested, must not count.
	createDeckTestCard(t, db, "scry-solo", "oracle-solo", "Solo Card", "lea", "common")
	addDeckInventory(t, db, "oracle-solo", "scry-solo", 1)
	seedDeckItem(t, db, deckA.ID, "oracle-solo", models.ZoneMain, 1)

	assertDeckTotals(t, app, deckA, 0, 1)
	assertDeckTotals(t, app, deckB, 0, 1)

	// The per-item flag agrees with the aggregate.
	for _, item := range fetchDeckItems(t, app, deckB.ID).Main {
		if item.OracleID == "oracle-swan" && !item.OverCommitted {
			t.Error("Salvation Swan row should be flagged over_committed")
		}
	}
}

// Nothing shared and nothing short: both totals are zero, so the UI may say
// "You own everything this deck needs".
func TestDeckAggregateOverCommitted_ZeroWhenUncontested(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deckA := createTestDeck(t, db, "A")
	deckB := createTestDeck(t, db, "B")

	// Own 2, two decks want 1 each: exactly enough for both.
	createDeckTestCard(t, db, "scry-bolt", "oracle-bolt", "Lightning Bolt", "lea", "common")
	addDeckInventory(t, db, "oracle-bolt", "scry-bolt", 2)
	seedDeckItem(t, db, deckA.ID, "oracle-bolt", models.ZoneMain, 1)
	seedDeckItem(t, db, deckB.ID, "oracle-bolt", models.ZoneMain, 1)

	assertDeckTotals(t, app, deckA, 0, 0)
	assertDeckTotals(t, app, deckB, 0, 0)
}

// under_owned and over_committed stay disjoint at the deck level, like they do per
// item: a card the deck cannot cover alone is shortfall only; the deck that could
// cover it alone is over-committed only.
func TestDeckAggregateOverCommitted_DisjointFromShortfall(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deckA := createTestDeck(t, db, "A")
	deckB := createTestDeck(t, db, "B")

	// Own 1. Deck A wants 2 (short 1 on its own); deck B wants 1 (fits alone).
	createDeckTestCard(t, db, "scry-bolt", "oracle-bolt", "Lightning Bolt", "lea", "common")
	addDeckInventory(t, db, "oracle-bolt", "scry-bolt", 1)
	seedDeckItem(t, db, deckA.ID, "oracle-bolt", models.ZoneMain, 2)
	seedDeckItem(t, db, deckB.ID, "oracle-bolt", models.ZoneMain, 1)

	assertDeckTotals(t, app, deckA, 1, 0)
	assertDeckTotals(t, app, deckB, 0, 1)
}

// A card on a deck's maybe board is not committed demand, so it must not make
// that deck read as "shared", even while other decks genuinely conflict over it.
func TestDeckAggregateOverCommitted_IgnoresMaybeBoard(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deckA := createTestDeck(t, db, "A")
	deckB := createTestDeck(t, db, "B")
	deckMaybe := createTestDeck(t, db, "Maybe only")

	createDeckTestCard(t, db, "scry-bolt", "oracle-bolt", "Lightning Bolt", "lea", "common")
	addDeckInventory(t, db, "oracle-bolt", "scry-bolt", 1)
	seedDeckItem(t, db, deckA.ID, "oracle-bolt", models.ZoneMain, 1)
	seedDeckItem(t, db, deckB.ID, "oracle-bolt", models.ZoneMain, 1)
	seedDeckItem(t, db, deckMaybe.ID, "oracle-bolt", models.ZoneMaybe, 1)

	assertDeckTotals(t, app, deckA, 0, 1)
	assertDeckTotals(t, app, deckB, 0, 1)
	assertDeckTotals(t, app, deckMaybe, 0, 0)
}

// A card split across two demand zones of one deck is one shared card, not two.
func TestDeckAggregateOverCommitted_SplitZonesCountOnce(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deckA := createTestDeck(t, db, "A")
	deckB := createTestDeck(t, db, "B")

	// Own 3. Deck A wants 2 main + 1 side (combined 3, fits alone); deck B wants 1.
	createDeckTestCard(t, db, "scry-bolt", "oracle-bolt", "Lightning Bolt", "lea", "common")
	addDeckInventory(t, db, "oracle-bolt", "scry-bolt", 3)
	seedDeckItem(t, db, deckA.ID, "oracle-bolt", models.ZoneMain, 2)
	seedDeckItem(t, db, deckA.ID, "oracle-bolt", models.ZoneSide, 1)
	seedDeckItem(t, db, deckB.ID, "oracle-bolt", models.ZoneMain, 1)

	assertDeckTotals(t, app, deckA, 0, 1)
	assertDeckTotals(t, app, deckB, 0, 1)
}

func TestDeckListItems_NotFound(t *testing.T) {
	app, _ := setupDeckTestApp(t)

	req := httptest.NewRequest(http.MethodGet, "/api/decks/999/items", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

// Batch add item tests

func TestDeckCreateItemsBatch_HappyPath(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Batch")

	body, _ := json.Marshal(CreateDeckItemsBatchRequest{Items: []CreateDeckItemRequest{
		{OracleID: "oracle-1", Zone: models.ZoneMain, DesiredQuantity: 4},
		{OracleID: "oracle-2", ScryfallID: "scry-2", Treatment: "foil", Zone: models.ZoneSide, DesiredQuantity: 1},
	}})
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/decks/%d/items/batch", deck.ID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, resp.StatusCode)
	}
	var got []models.DeckItem
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 items, got %d", len(got))
	}

	var count int64
	db.Model(&models.DeckItem{}).Where("deck_id = ?", deck.ID).Count(&count)
	if count != 2 {
		t.Errorf("expected 2 persisted items, got %d", count)
	}
}

func TestDeckCreateItemsBatch_EmptyItemsRejected(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Empty")

	body, _ := json.Marshal(CreateDeckItemsBatchRequest{Items: []CreateDeckItemRequest{}})
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/decks/%d/items/batch", deck.ID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
}

func TestDeckCreateItemsBatch_ExceedsMaxRejected(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "TooMany")

	items := make([]CreateDeckItemRequest, MaxBatchItems+1)
	for i := range items {
		items[i] = CreateDeckItemRequest{OracleID: fmt.Sprintf("oracle-%d", i), Zone: models.ZoneMain, DesiredQuantity: 1}
	}
	body, _ := json.Marshal(CreateDeckItemsBatchRequest{Items: items})
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/decks/%d/items/batch", deck.ID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
}

func TestDeckCreateItemsBatch_InvalidItemRejected(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Invalid")

	// Invalid client input must be a 400, not a 500 from the model hook.
	cases := []struct {
		name string
		item CreateDeckItemRequest
	}{
		{"empty oracle_id", CreateDeckItemRequest{OracleID: "", Zone: models.ZoneMain, DesiredQuantity: 1}},
		{"zero desired_quantity", CreateDeckItemRequest{OracleID: "oracle-x", Zone: models.ZoneMain, DesiredQuantity: 0}},
		{"invalid zone", CreateDeckItemRequest{OracleID: "oracle-x", Zone: models.DeckZone("graveyard"), DesiredQuantity: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body, _ := json.Marshal(CreateDeckItemsBatchRequest{Items: []CreateDeckItemRequest{tc.item}})
			req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/decks/%d/items/batch", deck.ID), bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
			}
		})
	}
}

func TestDeckCreateItemsBatch_DeckNotFound(t *testing.T) {
	app, _ := setupDeckTestApp(t)

	body, _ := json.Marshal(CreateDeckItemsBatchRequest{Items: []CreateDeckItemRequest{
		{OracleID: "oracle-1", Zone: models.ZoneMain, DesiredQuantity: 1},
	}})
	req := httptest.NewRequest(http.MethodPost, "/api/decks/999/items/batch", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

// Update item tests

func TestDeckUpdateItem_QuantityZoneAndPinning(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "UpdateMe")
	item := models.DeckItem{DeckID: deck.ID, OracleID: "oracle-1", Zone: models.ZoneMain, DesiredQuantity: 1}
	if err := db.Create(&item).Error; err != nil {
		t.Fatalf("create item failed: %v", err)
	}

	qty := 3
	zone := models.ZoneSide
	scry := "scry-pinned"
	treat := "foil"
	body, _ := json.Marshal(UpdateDeckItemRequest{
		DesiredQuantity: &qty, Zone: &zone, ScryfallID: &scry, Treatment: &treat,
	})
	req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/decks/%d/items/%d", deck.ID, item.ID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	var got models.DeckItem
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got.DesiredQuantity != 3 || got.Zone != models.ZoneSide || got.ScryfallID != "scry-pinned" || got.Treatment != "foil" {
		t.Errorf("unexpected updated item: %+v", got)
	}
}

func TestDeckUpdateItem_NoFieldsRejected(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "UpdateNone")
	item := models.DeckItem{DeckID: deck.ID, OracleID: "oracle-1", Zone: models.ZoneMain, DesiredQuantity: 1}
	if err := db.Create(&item).Error; err != nil {
		t.Fatalf("create item failed: %v", err)
	}

	body, _ := json.Marshal(UpdateDeckItemRequest{})
	req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/decks/%d/items/%d", deck.ID, item.ID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
}

func TestDeckUpdateItem_NotFound(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "UpdateMissing")

	qty := 2
	body, _ := json.Marshal(UpdateDeckItemRequest{DesiredQuantity: &qty})
	req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/decks/%d/items/999", deck.ID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

func TestDeckUpdateItem_WrongDeckScoped(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deckA := createTestDeck(t, db, "DeckA")
	deckB := createTestDeck(t, db, "DeckB")
	item := models.DeckItem{DeckID: deckA.ID, OracleID: "oracle-1", Zone: models.ZoneMain, DesiredQuantity: 1}
	if err := db.Create(&item).Error; err != nil {
		t.Fatalf("create item failed: %v", err)
	}

	qty := 5
	body, _ := json.Marshal(UpdateDeckItemRequest{DesiredQuantity: &qty})
	// Item belongs to deckA but we address it via deckB -> must 404.
	req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/decks/%d/items/%d", deckB.ID, item.ID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

// Delete item tests

func TestDeckDeleteItem_HappyPath(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "DeleteMe")
	item := models.DeckItem{DeckID: deck.ID, OracleID: "oracle-1", Zone: models.ZoneMain, DesiredQuantity: 1}
	if err := db.Create(&item).Error; err != nil {
		t.Fatalf("create item failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/decks/%d/items/%d", deck.ID, item.ID), nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("expected status %d, got %d", http.StatusNoContent, resp.StatusCode)
	}
	var count int64
	db.Model(&models.DeckItem{}).Where("id = ?", item.ID).Count(&count)
	if count != 0 {
		t.Errorf("expected item deleted, found %d", count)
	}
}

func TestDeckDeleteItem_NotFound(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "DeleteMissing")

	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/decks/%d/items/999", deck.ID), nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

func TestDecksForCard(t *testing.T) {
	app, db := setupDeckTestApp(t)

	// Card "printP" with Oracle "oracleO".
	createDeckTestCard(t, db, "printP", "oracleO", "Sol Ring", "cmm", "rare")
	deck := createTestDeck(t, db, "My Deck")

	items := []models.DeckItem{
		{DeckID: deck.ID, OracleID: "oracleO", ScryfallID: "", Zone: models.ZoneMain, DesiredQuantity: 1},        // any-printing → included
		{DeckID: deck.ID, OracleID: "oracleO", ScryfallID: "printP", Zone: models.ZoneSide, DesiredQuantity: 2},  // pinned to this printing → included
		{DeckID: deck.ID, OracleID: "oracleO", ScryfallID: "printQ", Zone: models.ZoneMaybe, DesiredQuantity: 1}, // pinned to a different printing → excluded
	}
	for i := range items {
		if err := db.Create(&items[i]).Error; err != nil {
			t.Fatalf("failed to seed deck item: %v", err)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/api/decks/for-card/printP", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var usage []DeckCardUsage
	if err := json.NewDecoder(resp.Body).Decode(&usage); err != nil {
		t.Fatalf("failed to decode: %v", err)
	}

	if len(usage) != 2 {
		t.Fatalf("expected 2 usages (any-printing + this printing), got %d: %+v", len(usage), usage)
	}
	zones := map[models.DeckZone]bool{}
	for _, u := range usage {
		zones[u.Zone] = true
		if u.DeckName != "My Deck" {
			t.Errorf("expected deck name 'My Deck', got %q", u.DeckName)
		}
	}
	if !zones[models.ZoneMain] || !zones[models.ZoneSide] {
		t.Errorf("expected main + side usages, got %+v", zones)
	}
	if zones[models.ZoneMaybe] {
		t.Errorf("item pinned to a different printing should be excluded")
	}
}

// Duplicate (unique-index) conflict tests — #156

func postDeckBatch(t *testing.T, app *fiber.App, deckID uint, items []CreateDeckItemRequest) *http.Response {
	t.Helper()
	body, _ := json.Marshal(CreateDeckItemsBatchRequest{Items: items})
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/decks/%d/items/batch", deckID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	return resp
}

func TestDeckCreateItemsBatch_DuplicateOfExistingConflicts(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Dupes")
	existing := models.DeckItem{DeckID: deck.ID, OracleID: "oracle-1", Zone: models.ZoneMain, DesiredQuantity: 1}
	if err := db.Create(&existing).Error; err != nil {
		t.Fatalf("create item failed: %v", err)
	}

	resp := postDeckBatch(t, app, deck.ID, []CreateDeckItemRequest{
		{OracleID: "oracle-2", Zone: models.ZoneMain, DesiredQuantity: 1},
		{OracleID: "oracle-1", Zone: models.ZoneMain, DesiredQuantity: 2},
	})
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusConflict {
		t.Errorf("expected status %d, got %d", http.StatusConflict, resp.StatusCode)
	}

	// The batch is transactional: the non-duplicate item must not be left behind.
	var count int64
	db.Model(&models.DeckItem{}).Where("deck_id = ?", deck.ID).Count(&count)
	if count != 1 {
		t.Errorf("expected only the pre-existing item after rollback, got %d", count)
	}
}

func TestDeckCreateItemsBatch_DuplicateWithinRequestConflicts(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Dupes")

	item := CreateDeckItemRequest{OracleID: "oracle-1", ScryfallID: "scry-1", Treatment: "foil", Zone: models.ZoneSide, DesiredQuantity: 1}
	resp := postDeckBatch(t, app, deck.ID, []CreateDeckItemRequest{item, item})
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusConflict {
		t.Errorf("expected status %d, got %d", http.StatusConflict, resp.StatusCode)
	}
	var count int64
	db.Model(&models.DeckItem{}).Where("deck_id = ?", deck.ID).Count(&count)
	if count != 0 {
		t.Errorf("expected no items after rollback, got %d", count)
	}
}

func TestDeckUpdateItem_ZoneCollisionConflicts(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Collide")
	inMain := models.DeckItem{DeckID: deck.ID, OracleID: "oracle-1", Zone: models.ZoneMain, DesiredQuantity: 1}
	inSide := models.DeckItem{DeckID: deck.ID, OracleID: "oracle-1", Zone: models.ZoneSide, DesiredQuantity: 2}
	if err := db.Create(&inMain).Error; err != nil {
		t.Fatalf("create item failed: %v", err)
	}
	if err := db.Create(&inSide).Error; err != nil {
		t.Fatalf("create item failed: %v", err)
	}

	zone := models.ZoneMain
	body, _ := json.Marshal(UpdateDeckItemRequest{Zone: &zone})
	req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/decks/%d/items/%d", deck.ID, inSide.ID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusConflict {
		t.Errorf("expected status %d, got %d", http.StatusConflict, resp.StatusCode)
	}
	var reloaded models.DeckItem
	db.First(&reloaded, inSide.ID)
	if reloaded.Zone != models.ZoneSide {
		t.Errorf("expected item to stay in side zone, got %s", reloaded.Zone)
	}
}

// Move item tests

func postDeckMove(t *testing.T, app *fiber.App, deckID, itemID uint, zone models.DeckZone, qty int) *http.Response {
	t.Helper()
	body, _ := json.Marshal(MoveDeckItemRequest{Zone: zone, Quantity: qty})
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/decks/%d/items/%d/move", deckID, itemID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	return resp
}

func createDeckItem(t *testing.T, db *gorm.DB, deckID uint, zone models.DeckZone, qty int) models.DeckItem {
	t.Helper()
	item := models.DeckItem{DeckID: deckID, OracleID: "oracle-1", ScryfallID: "scry-1", Treatment: "foil", Zone: zone, DesiredQuantity: qty}
	if err := db.Create(&item).Error; err != nil {
		t.Fatalf("create item failed: %v", err)
	}
	return item
}

// deckZoneQuantities returns desired quantity per zone for the deck's items.
func deckZoneQuantities(t *testing.T, db *gorm.DB, deckID uint) map[models.DeckZone]int {
	t.Helper()
	var items []models.DeckItem
	db.Where("deck_id = ?", deckID).Find(&items)
	got := map[models.DeckZone]int{}
	for _, it := range items {
		if _, dup := got[it.Zone]; dup {
			t.Fatalf("more than one row in zone %s", it.Zone)
		}
		got[it.Zone] = it.DesiredQuantity
	}
	return got
}

func TestDeckMoveItem(t *testing.T) {
	cases := []struct {
		name     string
		side     int // copies in side (the source)
		main     int // copies already in main (0 = no row)
		move     int
		wantMain int
		wantSide int // 0 = source row deleted
	}{
		{"all copies, empty target moves the row", 2, 0, 2, 2, 0},
		{"some copies, empty target splits the row", 3, 0, 1, 1, 2},
		{"all copies merge into target", 1, 1, 1, 2, 0},
		{"some copies merge into target", 3, 2, 2, 4, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app, db := setupDeckTestApp(t)
			deck := createTestDeck(t, db, "Move")
			source := createDeckItem(t, db, deck.ID, models.ZoneSide, tc.side)
			if tc.main > 0 {
				createDeckItem(t, db, deck.ID, models.ZoneMain, tc.main)
			}

			resp := postDeckMove(t, app, deck.ID, source.ID, models.ZoneMain, tc.move)
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
			}
			var got models.DeckItem
			if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}
			if got.Zone != models.ZoneMain || got.DesiredQuantity != tc.wantMain {
				t.Errorf("expected target main x%d, got %s x%d", tc.wantMain, got.Zone, got.DesiredQuantity)
			}
			if got.ScryfallID != "scry-1" || got.Treatment != "foil" {
				t.Errorf("expected printing and finish to carry over, got %+v", got)
			}

			want := map[models.DeckZone]int{models.ZoneMain: tc.wantMain}
			if tc.wantSide > 0 {
				want[models.ZoneSide] = tc.wantSide
			}
			if zones := deckZoneQuantities(t, db, deck.ID); fmt.Sprint(zones) != fmt.Sprint(want) {
				t.Errorf("expected zones %v, got %v", want, zones)
			}
		})
	}
}

func TestDeckMoveItem_SameZoneIsNoOp(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Move")
	source := createDeckItem(t, db, deck.ID, models.ZoneSide, 2)

	resp := postDeckMove(t, app, deck.ID, source.ID, models.ZoneSide, 1)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	if zones := deckZoneQuantities(t, db, deck.ID); zones[models.ZoneSide] != 2 || len(zones) != 1 {
		t.Errorf("expected side x2 unchanged, got %v", zones)
	}
}

func TestDeckMoveItem_Rejections(t *testing.T) {
	cases := []struct {
		name       string
		zone       models.DeckZone
		qty        int
		otherDeck  bool
		wantStatus int
	}{
		{"quantity above desired", models.ZoneMain, 3, false, http.StatusBadRequest},
		{"zero quantity", models.ZoneMain, 0, false, http.StatusBadRequest},
		{"invalid zone", "graveyard", 1, false, http.StatusBadRequest},
		{"item in another deck", models.ZoneMain, 1, true, http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app, db := setupDeckTestApp(t)
			deck := createTestDeck(t, db, "Move")
			source := createDeckItem(t, db, deck.ID, models.ZoneSide, 2)
			deckID := deck.ID
			if tc.otherDeck {
				deckID = createTestDeck(t, db, "Other").ID
			}

			resp := postDeckMove(t, app, deckID, source.ID, tc.zone, tc.qty)
			defer resp.Body.Close()
			if resp.StatusCode != tc.wantStatus {
				t.Errorf("expected status %d, got %d", tc.wantStatus, resp.StatusCode)
			}
			if zones := deckZoneQuantities(t, db, deck.ID); zones[models.ZoneSide] != 2 || len(zones) != 1 {
				t.Errorf("expected side x2 unchanged, got %v", zones)
			}
		})
	}
}

// createDeckTestPrinting inserts a printing with an explicit collector number and
// language, for tests that tell printings of one card apart.
func createDeckTestPrinting(t *testing.T, db *gorm.DB, scryfallID, oracleID, name, set, number, lang string) {
	t.Helper()
	rawJSON := fmt.Sprintf(`{
		"id": "%s", "oracle_id": "%s", "name": "%s", "set": "%s", "set_name": "%s Set",
		"collector_number": "%s", "rarity": "common", "finishes": ["nonfoil"],
		"lang": "%s", "layout": "normal", "released_at": "2020-01-01"
	}`, scryfallID, oracleID, name, set, set, number, lang)
	if err := db.Create(&models.Card{ScryfallID: scryfallID, OracleID: oracleID, RawJSON: rawJSON}).Error; err != nil {
		t.Fatalf("failed to create test printing: %v", err)
	}
}

// The Swamp case: two decks pin the German printing more often than it is owned,
// although the card's total fits. A third deck that wants any printing is still
// flagged, and shared_cards tells it which printing and which decks are behind it.
func TestDeckListItems_SharedCardsExplainPinnedConflict(t *testing.T) {
	app, db := setupDeckTestApp(t)
	x := createTestDeck(t, db, "Fluch")
	y := createTestDeck(t, db, "Lorwyn")
	z := createTestDeck(t, db, "Schatten")

	createDeckTestPrinting(t, db, "scry-de", "oracle-swamp", "Swamp", "ecl", "271", "de")
	createDeckTestPrinting(t, db, "scry-en", "oracle-swamp", "Swamp", "ecl", "271", "en")
	addDeckInventory(t, db, "oracle-swamp", "scry-de", 4)
	addDeckInventory(t, db, "oracle-swamp", "scry-en", 5)
	seedPinnedDeckItem(t, db, x.ID, "oracle-swamp", "scry-de", models.ZoneMain, 3)
	seedPinnedDeckItem(t, db, y.ID, "oracle-swamp", "scry-de", models.ZoneMain, 2)
	seedDeckItem(t, db, z.ID, "oracle-swamp", models.ZoneMain, 1)

	assertDeckTotals(t, app, z, 0, 1)

	want := []SharedCard{{
		OracleID: "oracle-swamp",
		Name:     "Swamp",
		Conflicts: []AllocationConflict{{
			ScryfallID:      "scry-de",
			SetCode:         "ecl",
			CollectorNumber: "271",
			Lang:            "de",
			Owned:           4,
			Wanted:          5,
			Decks: []ConflictDeck{
				{DeckID: x.ID, DeckName: "Fluch", Quantity: 3},
				{DeckID: y.ID, DeckName: "Lorwyn", Quantity: 2},
			},
		}},
	}}
	if got := fetchDeckItems(t, app, z.ID).SharedCards; !reflect.DeepEqual(got, want) {
		t.Errorf("shared_cards:\n got  %+v\n want %+v", got, want)
	}
}

// A deck without over-committed cards sends an empty array, not null.
func TestDeckListItems_SharedCardsEmptyArray(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Solo")
	createDeckTestCard(t, db, "scry-solo", "oracle-solo", "Solo Card", "lea", "common")
	addDeckInventory(t, db, "oracle-solo", "scry-solo", 1)
	seedDeckItem(t, db, deck.ID, "oracle-solo", models.ZoneMain, 1)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/decks/%d/items", deck.ID), nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	var raw map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got := string(raw["shared_cards"]); got != "[]" {
		t.Errorf("shared_cards = %s, want []", got)
	}
}

// Legality endpoint tests. The rules themselves are covered in backend/legality;
// these check the wiring: card lookup by Oracle, maybe board, missing data.

// createLegalityTestCard stores a printing that is legal in every format.
func createLegalityTestCard(t *testing.T, db *gorm.DB, scryfallID, oracleID, name, typeLine string) {
	t.Helper()
	var legalities scryfall.Legalities
	v := reflect.ValueOf(&legalities).Elem()
	for i := range v.NumField() {
		v.Field(i).SetString(string(scryfall.LegalityLegal))
	}
	card, err := models.FromScryfallCard(scryfall.Card{
		ID: scryfallID, OracleID: oracleID, Name: name, Lang: "en",
		TypeLine: typeLine, Legalities: legalities,
	})
	if err != nil {
		t.Fatalf("failed to build test card: %v", err)
	}
	if err := db.Create(card).Error; err != nil {
		t.Fatalf("failed to create test card: %v", err)
	}
}

func fetchDeckLegality(t *testing.T, app *fiber.App, deckID uint) map[string]FormatLegality {
	t.Helper()
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/decks/%d/legality", deckID), nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var got []FormatLegality
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode legality: %v", err)
	}
	if len(got) != 9 || got[0].Format != "standard" || got[8].Format != "oathbreaker" {
		t.Fatalf("expected 9 formats from standard to oathbreaker, got %+v", got)
	}
	byFormat := make(map[string]FormatLegality, len(got))
	for _, f := range got {
		byFormat[f.Format] = f
	}
	return byFormat
}

func TestDeckLegality_ChecksDeckCards(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Mono Blue")

	createLegalityTestCard(t, db, "island-1", "island", "Island", "Basic Land — Island")
	createLegalityTestCard(t, db, "opt-1", "opt", "Opt", "Instant")
	seedDeckItem(t, db, deck.ID, "island", models.ZoneMain, 56)
	// Pinned to a printing that is not stored locally: resolved through its Oracle.
	pinned := models.DeckItem{DeckID: deck.ID, OracleID: "opt", ScryfallID: "opt-unknown-printing", Zone: models.ZoneMain, DesiredQuantity: 4}
	if err := db.Create(&pinned).Error; err != nil {
		t.Fatalf("failed to create pinned item: %v", err)
	}
	// Unknown card on the maybe board: ignored, so no "No card data" reason.
	seedDeckItem(t, db, deck.ID, "unknown", models.ZoneMaybe, 1)

	got := fetchDeckLegality(t, app, deck.ID)

	if modern := got["modern"]; !modern.Legal || modern.Reasons == nil || len(modern.Reasons) != 0 {
		t.Errorf("expected modern legal with empty reasons, got %+v", modern)
	}
	if cmdr := got["commander"]; cmdr.Legal || cmdr.Name != "Commander" {
		t.Errorf("expected commander not legal, got %+v", cmdr)
	}
}

func TestDeckLegality_MissingCardData(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Unknown")
	seedDeckItem(t, db, deck.ID, "not-imported-yet", models.ZoneMain, 1)

	got := fetchDeckLegality(t, app, deck.ID)

	modern := got["modern"]
	if modern.Legal || len(modern.Reasons) == 0 || modern.Reasons[0] != "No card data yet: 1 card" {
		t.Errorf("expected missing-data reason first, got %+v", modern)
	}
}

func TestDeckLegality_NotFound(t *testing.T) {
	app, _ := setupDeckTestApp(t)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/decks/999/legality", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

// createLocalizedDeckTestCard inserts a card printing with an optional localized
// printed_name and explicit legalities.
func createLocalizedDeckTestCard(t *testing.T, db *gorm.DB, scryfallID, oracleID, name, printedName, set, number, lang, typeLine string, legalities scryfall.Legalities) {
	t.Helper()
	var pn *string
	if printedName != "" {
		pn = &printedName
	}
	card, err := models.FromScryfallCard(scryfall.Card{
		ID:              scryfallID,
		OracleID:        oracleID,
		Name:            name,
		PrintedName:     pn,
		Set:             set,
		SetName:         set + " Set",
		CollectorNumber: number,
		Rarity:          "common",
		Finishes:        []scryfall.Finish{scryfall.FinishNonFoil},
		Lang:            scryfall.Lang(lang),
		Layout:          scryfall.LayoutNormal,
		TypeLine:        typeLine,
		Legalities:      legalities,
	})
	if err != nil {
		t.Fatalf("failed to build localized test card: %v", err)
	}
	if err := db.Create(card).Error; err != nil {
		t.Fatalf("failed to create localized test card: %v", err)
	}
}

func allLegalLegalities() scryfall.Legalities {
	var l scryfall.Legalities
	v := reflect.ValueOf(&l).Elem()
	for i := range v.NumField() {
		v.Field(i).SetString(string(scryfall.LegalityLegal))
	}
	return l
}

func TestDeckListItems_LocalizedCardNames(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Localized")

	legal := allLegalLegalities()
	// Pinned German printing.
	createLocalizedDeckTestCard(t, db, "bolt-de", "oracle-bolt", "Lightning Bolt", "Blitzschlag", "m10", "146", "de", "Instant", legal)
	// Any-printing card where the user owns a German printing (English also exists).
	createLocalizedDeckTestCard(t, db, "swamp-en", "oracle-swamp", "Swamp", "", "m10", "238", "en", "Basic Land — Swamp", legal)
	createLocalizedDeckTestCard(t, db, "swamp-de", "oracle-swamp", "Swamp", "Sumpf", "m10", "238", "de", "Basic Land — Swamp", legal)
	addDeckInventory(t, db, "oracle-swamp", "swamp-de", 4)
	// English printing (no printed_name).
	createLocalizedDeckTestCard(t, db, "sol-en", "oracle-sol", "Sol Ring", "", "cmm", "703", "en", "Artifact", legal)

	seedPinnedDeckItem(t, db, deck.ID, "oracle-bolt", "bolt-de", models.ZoneMain, 4)
	seedDeckItem(t, db, deck.ID, "oracle-swamp", models.ZoneMain, 4)
	seedPinnedDeckItem(t, db, deck.ID, "oracle-sol", "sol-en", models.ZoneMain, 1)

	got := fetchDeckItems(t, app, deck.ID)
	if len(got.Main) != 3 {
		t.Fatalf("expected 3 main items, got %d", len(got.Main))
	}

	byOracle := make(map[string]EnrichedDeckItem, len(got.Main))
	for _, it := range got.Main {
		byOracle[it.OracleID] = it
	}

	bolt := byOracle["oracle-bolt"]
	if bolt.Name != "Lightning Bolt" || bolt.PrintedName == nil || *bolt.PrintedName != "Blitzschlag" || bolt.Language != "de" {
		t.Errorf("pinned German item: got name=%q printed_name=%v lang=%q", bolt.Name, bolt.PrintedName, bolt.Language)
	}

	swamp := byOracle["oracle-swamp"]
	if swamp.Name != "Swamp" || swamp.PrintedName == nil || *swamp.PrintedName != "Sumpf" || swamp.Language != "de" {
		t.Errorf("any-printing owned German item: got name=%q printed_name=%v lang=%q", swamp.Name, swamp.PrintedName, swamp.Language)
	}

	sol := byOracle["oracle-sol"]
	if sol.Name != "Sol Ring" || sol.PrintedName != nil || sol.Language != "en" {
		t.Errorf("English item: got name=%q printed_name=%v lang=%q", sol.Name, sol.PrintedName, sol.Language)
	}
}

func TestDeckListItems_SharedCardsLocalizedNames(t *testing.T) {
	app, db := setupDeckTestApp(t)
	d1 := createTestDeck(t, db, "Deck One")
	d2 := createTestDeck(t, db, "Deck Two")

	legal := allLegalLegalities()
	// "Lightning Bolt" sorts after "Forest" in English, but German "Blitzschlag" sorts before "Forest".
	createLocalizedDeckTestCard(t, db, "bolt-de", "oracle-bolt", "Lightning Bolt", "Blitzschlag", "m10", "146", "de", "Instant", legal)
	createLocalizedDeckTestCard(t, db, "forest-en", "oracle-forest", "Forest", "", "m10", "246", "en", "Basic Land — Forest", legal)

	addDeckInventory(t, db, "oracle-bolt", "bolt-de", 4)
	addDeckInventory(t, db, "oracle-forest", "forest-en", 4)

	seedPinnedDeckItem(t, db, d1.ID, "oracle-forest", "forest-en", models.ZoneMain, 3)
	seedPinnedDeckItem(t, db, d1.ID, "oracle-bolt", "bolt-de", models.ZoneMain, 3)
	seedPinnedDeckItem(t, db, d2.ID, "oracle-forest", "forest-en", models.ZoneMain, 3)
	seedPinnedDeckItem(t, db, d2.ID, "oracle-bolt", "bolt-de", models.ZoneMain, 3)

	shared := fetchDeckItems(t, app, d1.ID).SharedCards
	if len(shared) != 2 {
		t.Fatalf("expected 2 shared cards, got %+v", shared)
	}
	if shared[0].OracleID != "oracle-bolt" || shared[0].Name != "Lightning Bolt" || shared[0].PrintedName == nil || *shared[0].PrintedName != "Blitzschlag" {
		t.Errorf("expected Blitzschlag first in shared_cards, got %+v", shared[0])
	}
	if shared[1].OracleID != "oracle-forest" || shared[1].Name != "Forest" || shared[1].PrintedName != nil {
		t.Errorf("expected Forest second in shared_cards, got %+v", shared[1])
	}
}

func TestDeckLegality_LocalizedCardNames(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "German Modern")

	legal := allLegalLegalities()
	bannedInModern := allLegalLegalities()
	bannedInModern.Modern = scryfall.LegalityBanned

	// Basic filler in English.
	createLocalizedDeckTestCard(t, db, "island-en", "oracle-island", "Island", "", "m10", "234", "en", "Basic Land — Island", legal)
	// Pinned German card banned in Modern.
	createLocalizedDeckTestCard(t, db, "lotus-de", "oracle-lotus", "Black Lotus", "Schwarzer Lotus", "lea", "232", "de", "Artifact", bannedInModern)
	// Any-printing card owned in German, over copy limit.
	createLocalizedDeckTestCard(t, db, "bolt-en", "oracle-bolt", "Lightning Bolt", "", "m10", "146", "en", "Instant", legal)
	createLocalizedDeckTestCard(t, db, "bolt-de", "oracle-bolt", "Lightning Bolt", "Blitzschlag", "m10", "146", "de", "Instant", legal)
	addDeckInventory(t, db, "oracle-bolt", "bolt-de", 5)

	seedDeckItem(t, db, deck.ID, "oracle-island", models.ZoneMain, 54)
	seedPinnedDeckItem(t, db, deck.ID, "oracle-lotus", "lotus-de", models.ZoneMain, 1)
	seedDeckItem(t, db, deck.ID, "oracle-bolt", models.ZoneMain, 5)

	got := fetchDeckLegality(t, app, deck.ID)
	modern := got["modern"]
	wantReasons := []string{
		"Banned: Schwarzer Lotus",
		"More than 4 copies: Blitzschlag (5)",
	}
	if modern.Legal || !reflect.DeepEqual(modern.Reasons, wantReasons) {
		t.Errorf("modern legality: got legal=%v reasons=%q, want legal=false reasons=%q",
			modern.Legal, modern.Reasons, wantReasons)
	}
}

func TestDeckLegality_FirstItemWinsAndFallbackToPreferred(t *testing.T) {
	app, db := setupDeckTestApp(t)
	deck := createTestDeck(t, db, "Resolution Precedence")

	legal := allLegalLegalities()
	bannedInModern := allLegalLegalities()
	bannedInModern.Modern = scryfall.LegalityBanned

	createLocalizedDeckTestCard(t, db, "island-en", "oracle-island", "Island", "", "m10", "234", "en", "Basic Land — Island", legal)

	// Oracle 1: first item (earlier created_at) is pinned German, second item is pinned English.
	// First item must win -> "Blitzschlag".
	createLocalizedDeckTestCard(t, db, "bolt-en", "oracle-bolt", "Lightning Bolt", "", "m10", "146", "en", "Instant", legal)
	createLocalizedDeckTestCard(t, db, "bolt-de", "oracle-bolt", "Lightning Bolt", "Blitzschlag", "m10", "146", "de", "Instant", legal)

	// Oracle 2: first item is pinned to a printing missing locally; second item is pinned English.
	// First item must win and fall back to the Oracle's preferred (owned German) printing -> "Schwarzer Lotus".
	createLocalizedDeckTestCard(t, db, "lotus-en", "oracle-lotus", "Black Lotus", "", "lea", "232", "en", "Artifact", bannedInModern)
	createLocalizedDeckTestCard(t, db, "lotus-de", "oracle-lotus", "Black Lotus", "Schwarzer Lotus", "lea", "232", "de", "Artifact", bannedInModern)
	addDeckInventory(t, db, "oracle-lotus", "lotus-de", 1)

	t0 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	items := []models.DeckItem{
		{BaseModel: models.BaseModel{CreatedAt: t0}, DeckID: deck.ID, OracleID: "oracle-island", Zone: models.ZoneMain, DesiredQuantity: 56},
		{BaseModel: models.BaseModel{CreatedAt: t0.Add(time.Second)}, DeckID: deck.ID, OracleID: "oracle-bolt", ScryfallID: "bolt-de", Zone: models.ZoneMain, DesiredQuantity: 3},
		{BaseModel: models.BaseModel{CreatedAt: t0.Add(2 * time.Second)}, DeckID: deck.ID, OracleID: "oracle-bolt", ScryfallID: "bolt-en", Zone: models.ZoneSide, DesiredQuantity: 2},
		{BaseModel: models.BaseModel{CreatedAt: t0.Add(3 * time.Second)}, DeckID: deck.ID, OracleID: "oracle-lotus", ScryfallID: "lotus-missing", Zone: models.ZoneMain, DesiredQuantity: 1},
		{BaseModel: models.BaseModel{CreatedAt: t0.Add(4 * time.Second)}, DeckID: deck.ID, OracleID: "oracle-lotus", ScryfallID: "lotus-en", Zone: models.ZoneSide, DesiredQuantity: 1},
	}
	for i := range items {
		if err := db.Create(&items[i]).Error; err != nil {
			t.Fatalf("failed to seed deck item %d: %v", i, err)
		}
	}

	got := fetchDeckLegality(t, app, deck.ID)
	modern := got["modern"]
	wantReasons := []string{
		"Banned: Schwarzer Lotus",
		"More than 4 copies: Blitzschlag (5)",
	}
	if modern.Legal || !reflect.DeepEqual(modern.Reasons, wantReasons) {
		t.Errorf("modern legality: got legal=%v reasons=%q, want legal=false reasons=%q",
			modern.Legal, modern.Reasons, wantReasons)
	}
}
