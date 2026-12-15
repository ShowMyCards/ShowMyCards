package api

import (
	"backend/models"
	"backend/services"
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestDashboard_CurrencyValues(t *testing.T) {
	app, db := setupDashboardTestApp(t)
	card := models.Card{
		ScryfallID: "priced-card", OracleID: "priced-oracle",
		RawJSON: `{"id":"priced-card","oracle_id":"priced-oracle","prices":{
			"usd":"10.00","usd_foil":"20.00","usd_etched":"30.00",
			"eur":"4.00","eur_foil":"7.00"
		}}`,
	}
	if err := db.Create(&card).Error; err != nil {
		t.Fatal(err)
	}
	list := models.List{Name: "Wishlist"}
	if err := db.Create(&list).Error; err != nil {
		t.Fatal(err)
	}
	for _, treatment := range []string{"nonfoil", "foil", "etched"} {
		if err := db.Create(&models.Inventory{
			ScryfallID: card.ScryfallID, OracleID: card.OracleID, Treatment: treatment, Quantity: 2,
		}).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Create(&models.ListItem{
			ListID: list.ID, ScryfallID: card.ScryfallID, OracleID: card.OracleID,
			Treatment: treatment, DesiredQuantity: 4, CollectedQuantity: 1,
		}).Error; err != nil {
			t.Fatal(err)
		}
	}

	resp, err := app.Test(httptest.NewRequest("GET", "/api/dashboard", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	var stats map[string]float64
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		t.Fatal(err)
	}
	for field, want := range map[string]float64{
		"total_collection_value": 120, "total_collected_from_lists": 60, "total_remaining_lists_value": 180,
		"total_collection_value_eur": 36, "total_collected_from_lists_eur": 18, "total_remaining_lists_value_eur": 54,
	} {
		if got, ok := stats[field]; !ok || math.Abs(got-want) > 0.001 {
			t.Errorf("%s: expected %.2f, got %.2f (present: %t)", field, want, got, ok)
		}
	}
}

func setupDashboardTestApp(t *testing.T) (*fiber.App, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}

	if err := db.AutoMigrate(&models.StorageLocation{}, &models.List{}, &models.ListItem{}, &models.Inventory{}, &models.Card{}); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	app := fiber.New()
	handler := NewDashboardHandler(db, nil)
	app.Get("/api/dashboard", handler.GetStats)

	return app, db
}

// Test empty database

func TestDashboard_EmptyDatabase(t *testing.T) {
	app, _ := setupDashboardTestApp(t)

	req := httptest.NewRequest("GET", "/api/dashboard", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}

	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("expected status %d, got %d", fiber.StatusOK, resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var stats DashboardStats
	if err := json.Unmarshal(body, &stats); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if stats.TotalInventoryCards != 0 {
		t.Errorf("expected 0 inventory cards, got %d", stats.TotalInventoryCards)
	}

	if stats.TotalWishlistCards != 0 {
		t.Errorf("expected 0 wishlist cards, got %d", stats.TotalWishlistCards)
	}

	if stats.TotalCollectionValue != 0 {
		t.Errorf("expected 0 collection value, got %f", stats.TotalCollectionValue)
	}

	if stats.TotalCollectedFromLists != 0 {
		t.Errorf("expected 0 collected from lists value, got %f", stats.TotalCollectedFromLists)
	}

	if stats.TotalRemainingListsValue != 0 {
		t.Errorf("expected 0 remaining lists value, got %f", stats.TotalRemainingListsValue)
	}

	if stats.TotalStorageLocations != 0 {
		t.Errorf("expected 0 storage locations, got %d", stats.TotalStorageLocations)
	}

	if stats.TotalLists != 0 {
		t.Errorf("expected 0 lists, got %d", stats.TotalLists)
	}

	if stats.UnassignedCards != 0 {
		t.Errorf("expected 0 unassigned cards, got %d", stats.UnassignedCards)
	}
}

// Test with inventory only

func TestDashboard_WithInventoryOnly(t *testing.T) {
	app, db := setupDashboardTestApp(t)

	// Create storage location
	storage := &models.StorageLocation{
		Name:        "Box 1",
		StorageType: models.Box,
	}
	db.Create(storage)

	// Create card with price
	cardJSON := `{
		"id": "card-1",
		"oracle_id": "oracle-1",
		"name": "Test Card",
		"set": "tst",
		"prices": {
			"usd": "10.50"
		}
	}`
	card := &models.Card{
		ScryfallID: "card-1",
		OracleID:   "oracle-1",
		RawJSON:    cardJSON,
	}
	db.Create(card)

	// Create inventory items
	inv1 := &models.Inventory{
		ScryfallID:        "card-1",
		OracleID:          "oracle-1",
		Treatment:         "nonfoil",
		Quantity:          4,
		StorageLocationID: &storage.ID,
	}
	db.Create(inv1)

	inv2 := &models.Inventory{
		ScryfallID: "card-1",
		OracleID:   "oracle-1",
		Treatment:  "foil",
		Quantity:   2,
		// No storage location - unassigned
	}
	db.Create(inv2)

	req := httptest.NewRequest("GET", "/api/dashboard", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}

	body, _ := io.ReadAll(resp.Body)
	var stats DashboardStats
	if err := json.Unmarshal(body, &stats); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if stats.TotalInventoryCards != 6 {
		t.Errorf("expected 6 inventory cards, got %d", stats.TotalInventoryCards)
	}

	if stats.TotalWishlistCards != 0 {
		t.Errorf("expected 0 wishlist cards, got %d", stats.TotalWishlistCards)
	}

	expectedValue := 10.50 * 6
	if stats.TotalCollectionValue != expectedValue {
		t.Errorf("expected collection value %f, got %f", expectedValue, stats.TotalCollectionValue)
	}

	if stats.TotalCollectedFromLists != 0 {
		t.Errorf("expected 0 collected from lists value, got %f", stats.TotalCollectedFromLists)
	}

	if stats.TotalRemainingListsValue != 0 {
		t.Errorf("expected 0 remaining lists value, got %f", stats.TotalRemainingListsValue)
	}

	if stats.TotalStorageLocations != 1 {
		t.Errorf("expected 1 storage location, got %d", stats.TotalStorageLocations)
	}

	if stats.TotalLists != 0 {
		t.Errorf("expected 0 lists, got %d", stats.TotalLists)
	}

	if stats.UnassignedCards != 2 {
		t.Errorf("expected 2 unassigned cards, got %d", stats.UnassignedCards)
	}
}

// Test with wishlists only

func TestDashboard_WithWishlistsOnly(t *testing.T) {
	app, db := setupDashboardTestApp(t)

	// Create card with price
	cardJSON := `{
		"id": "card-1",
		"oracle_id": "oracle-1",
		"name": "Test Card",
		"set": "tst",
		"prices": {
			"usd": "5.25"
		}
	}`
	card := &models.Card{
		ScryfallID: "card-1",
		OracleID:   "oracle-1",
		RawJSON:    cardJSON,
	}
	db.Create(card)

	// Create list
	list := &models.List{
		Name:        "Wishlist",
		Description: "Cards I want",
	}
	db.Create(list)

	// Create list items
	item := &models.ListItem{
		ListID:            list.ID,
		ScryfallID:        "card-1",
		OracleID:          "oracle-1",
		Treatment:         "nonfoil",
		DesiredQuantity:   4,
		CollectedQuantity: 3,
	}
	db.Create(item)

	req := httptest.NewRequest("GET", "/api/dashboard", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}

	body, _ := io.ReadAll(resp.Body)
	var stats DashboardStats
	if err := json.Unmarshal(body, &stats); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if stats.TotalInventoryCards != 0 {
		t.Errorf("expected 0 inventory cards, got %d", stats.TotalInventoryCards)
	}

	if stats.TotalWishlistCards != 3 {
		t.Errorf("expected 3 wishlist cards, got %d", stats.TotalWishlistCards)
	}

	if stats.TotalCollectionValue != 0 {
		t.Errorf("expected 0 collection value, got %f", stats.TotalCollectionValue)
	}

	expectedCollectedValue := 5.25 * 3 // 3 collected
	if stats.TotalCollectedFromLists != expectedCollectedValue {
		t.Errorf("expected collected from lists value %f, got %f", expectedCollectedValue, stats.TotalCollectedFromLists)
	}

	expectedRemainingValue := 5.25 * 1 // 1 remaining (4 desired - 3 collected)
	if stats.TotalRemainingListsValue != expectedRemainingValue {
		t.Errorf("expected remaining lists value %f, got %f", expectedRemainingValue, stats.TotalRemainingListsValue)
	}

	if stats.TotalStorageLocations != 0 {
		t.Errorf("expected 0 storage locations, got %d", stats.TotalStorageLocations)
	}

	if stats.TotalLists != 1 {
		t.Errorf("expected 1 list, got %d", stats.TotalLists)
	}

	if stats.UnassignedCards != 0 {
		t.Errorf("expected 0 unassigned cards, got %d", stats.UnassignedCards)
	}
}

// Test with both inventory and wishlists - verify separate counting

func TestDashboard_WithBothInventoryAndWishlists(t *testing.T) {
	app, db := setupDashboardTestApp(t)

	// Create storage location
	storage := &models.StorageLocation{
		Name:        "Box 1",
		StorageType: models.Box,
	}
	db.Create(storage)

	// Create card with price
	cardJSON := `{
		"id": "card-1",
		"oracle_id": "oracle-1",
		"name": "Test Card",
		"set": "tst",
		"prices": {
			"usd": "8.00"
		}
	}`
	card := &models.Card{
		ScryfallID: "card-1",
		OracleID:   "oracle-1",
		RawJSON:    cardJSON,
	}
	db.Create(card)

	// Create inventory
	inv := &models.Inventory{
		ScryfallID:        "card-1",
		OracleID:          "oracle-1",
		Treatment:         "nonfoil",
		Quantity:          5,
		StorageLocationID: &storage.ID,
	}
	db.Create(inv)

	// Create list with same card
	list := &models.List{
		Name:        "Wishlist",
		Description: "Cards I want",
	}
	db.Create(list)

	item := &models.ListItem{
		ListID:            list.ID,
		ScryfallID:        "card-1",
		OracleID:          "oracle-1",
		Treatment:         "foil",
		DesiredQuantity:   4,
		CollectedQuantity: 2,
	}
	db.Create(item)

	req := httptest.NewRequest("GET", "/api/dashboard", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}

	body, _ := io.ReadAll(resp.Body)
	var stats DashboardStats
	if err := json.Unmarshal(body, &stats); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	// Verify separate counting - no addition
	if stats.TotalInventoryCards != 5 {
		t.Errorf("expected 5 inventory cards, got %d", stats.TotalInventoryCards)
	}

	if stats.TotalWishlistCards != 2 {
		t.Errorf("expected 2 wishlist cards, got %d", stats.TotalWishlistCards)
	}

	expectedInventoryValue := 8.00 * 5
	if stats.TotalCollectionValue != expectedInventoryValue {
		t.Errorf("expected collection value %f, got %f", expectedInventoryValue, stats.TotalCollectionValue)
	}

	expectedCollectedValue := 8.00 * 2 // 2 collected
	if stats.TotalCollectedFromLists != expectedCollectedValue {
		t.Errorf("expected collected from lists value %f, got %f", expectedCollectedValue, stats.TotalCollectedFromLists)
	}

	expectedRemainingValue := 8.00 * 2 // 2 remaining (4 desired - 2 collected)
	if stats.TotalRemainingListsValue != expectedRemainingValue {
		t.Errorf("expected remaining lists value %f, got %f", expectedRemainingValue, stats.TotalRemainingListsValue)
	}

	if stats.TotalStorageLocations != 1 {
		t.Errorf("expected 1 storage location, got %d", stats.TotalStorageLocations)
	}

	if stats.TotalLists != 1 {
		t.Errorf("expected 1 list, got %d", stats.TotalLists)
	}

	if stats.UnassignedCards != 0 {
		t.Errorf("expected 0 unassigned cards, got %d", stats.UnassignedCards)
	}
}

// Test value calculations with nil/missing prices

func TestDashboard_WithNilPrices(t *testing.T) {
	app, db := setupDashboardTestApp(t)

	// Card with no prices object
	card1JSON := `{
		"id": "card-1",
		"oracle_id": "oracle-1",
		"name": "Test Card 1",
		"set": "tst"
	}`
	card1 := &models.Card{
		ScryfallID: "card-1",
		OracleID:   "oracle-1",
		RawJSON:    card1JSON,
	}
	db.Create(card1)

	// Card with prices but null usd
	card2JSON := `{
		"id": "card-2",
		"oracle_id": "oracle-2",
		"name": "Test Card 2",
		"set": "tst",
		"prices": {
			"usd": null,
			"eur": "5.00"
		}
	}`
	card2 := &models.Card{
		ScryfallID: "card-2",
		OracleID:   "oracle-2",
		RawJSON:    card2JSON,
	}
	db.Create(card2)

	// Card with empty string price
	card3JSON := `{
		"id": "card-3",
		"oracle_id": "oracle-3",
		"name": "Test Card 3",
		"set": "tst",
		"prices": {
			"usd": ""
		}
	}`
	card3 := &models.Card{
		ScryfallID: "card-3",
		OracleID:   "oracle-3",
		RawJSON:    card3JSON,
	}
	db.Create(card3)

	// Create inventory for all cards
	inv1 := &models.Inventory{
		ScryfallID: "card-1",
		OracleID:   "oracle-1",
		Treatment:  "nonfoil",
		Quantity:   2,
	}
	db.Create(inv1)

	inv2 := &models.Inventory{
		ScryfallID: "card-2",
		OracleID:   "oracle-2",
		Treatment:  "nonfoil",
		Quantity:   3,
	}
	db.Create(inv2)

	inv3 := &models.Inventory{
		ScryfallID: "card-3",
		OracleID:   "oracle-3",
		Treatment:  "nonfoil",
		Quantity:   1,
	}
	db.Create(inv3)

	req := httptest.NewRequest("GET", "/api/dashboard", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}

	body, _ := io.ReadAll(resp.Body)
	var stats DashboardStats
	if err := json.Unmarshal(body, &stats); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	// Cards should be counted
	if stats.TotalInventoryCards != 6 {
		t.Errorf("expected 6 inventory cards, got %d", stats.TotalInventoryCards)
	}

	// Value should be 0 (no valid USD prices)
	if stats.TotalCollectionValue != 0 {
		t.Errorf("expected 0 collection value with nil/empty prices, got %f", stats.TotalCollectionValue)
	}
}

// Test mixed data - comprehensive integration test

func TestDashboard_MixedData(t *testing.T) {
	app, db := setupDashboardTestApp(t)

	// Create storage locations
	storage := &models.StorageLocation{
		Name:        "Box 1",
		StorageType: models.Box,
	}
	db.Create(storage)

	// Create cards with different prices
	card1JSON := `{
		"id": "card-1",
		"oracle_id": "oracle-1",
		"name": "Expensive Card",
		"set": "tst",
		"prices": {
			"usd": "50.00"
		}
	}`
	card1 := &models.Card{
		ScryfallID: "card-1",
		OracleID:   "oracle-1",
		RawJSON:    card1JSON,
	}
	db.Create(card1)

	card2JSON := `{
		"id": "card-2",
		"oracle_id": "oracle-2",
		"name": "Cheap Card",
		"set": "tst",
		"prices": {
			"usd": "0.25"
		}
	}`
	card2 := &models.Card{
		ScryfallID: "card-2",
		OracleID:   "oracle-2",
		RawJSON:    card2JSON,
	}
	db.Create(card2)

	// Create inventory with different quantities
	inv1 := &models.Inventory{
		ScryfallID:        "card-1",
		OracleID:          "oracle-1",
		Treatment:         "nonfoil",
		Quantity:          2,
		StorageLocationID: &storage.ID,
	}
	db.Create(inv1)

	inv2 := &models.Inventory{
		ScryfallID: "card-2",
		OracleID:   "oracle-2",
		Treatment:  "foil",
		Quantity:   8,
		// Unassigned
	}
	db.Create(inv2)

	// Create list with items
	list := &models.List{Name: "Wishlist"}
	db.Create(list)

	item := &models.ListItem{
		ListID:            list.ID,
		ScryfallID:        "card-1",
		OracleID:          "oracle-1",
		Treatment:         "foil",
		DesiredQuantity:   4,
		CollectedQuantity: 3,
	}
	db.Create(item)

	req := httptest.NewRequest("GET", "/api/dashboard", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}

	body, _ := io.ReadAll(resp.Body)
	var stats DashboardStats
	if err := json.Unmarshal(body, &stats); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	// Verify counts
	if stats.TotalInventoryCards != 10 {
		t.Errorf("expected 10 inventory cards (2+8), got %d", stats.TotalInventoryCards)
	}

	if stats.TotalWishlistCards != 3 {
		t.Errorf("expected 3 wishlist cards, got %d", stats.TotalWishlistCards)
	}

	// Verify values
	expectedInventoryValue := 50.00*2 + 0.25*8 // 100 + 2 = 102
	if stats.TotalCollectionValue != expectedInventoryValue {
		t.Errorf("expected collection value %f, got %f", expectedInventoryValue, stats.TotalCollectionValue)
	}

	expectedCollectedValue := 50.00 * 3 // 3 collected = 150
	if stats.TotalCollectedFromLists != expectedCollectedValue {
		t.Errorf("expected collected from lists value %f, got %f", expectedCollectedValue, stats.TotalCollectedFromLists)
	}

	expectedRemainingValue := 50.00 * 1 // 1 remaining (4 desired - 3 collected) = 50
	if stats.TotalRemainingListsValue != expectedRemainingValue {
		t.Errorf("expected remaining lists value %f, got %f", expectedRemainingValue, stats.TotalRemainingListsValue)
	}

	// Verify storage and lists
	if stats.TotalStorageLocations != 1 {
		t.Errorf("expected 1 storage location, got %d", stats.TotalStorageLocations)
	}

	if stats.TotalLists != 1 {
		t.Errorf("expected 1 list, got %d", stats.TotalLists)
	}

	// Verify unassigned
	if stats.UnassignedCards != 8 {
		t.Errorf("expected 8 unassigned cards, got %d", stats.UnassignedCards)
	}
}

// Test multiple storage locations

func TestDashboard_MultipleStorageLocations(t *testing.T) {
	app, db := setupDashboardTestApp(t)

	// Create multiple storage locations
	storage1 := &models.StorageLocation{Name: "Box 1", StorageType: models.Box}
	storage2 := &models.StorageLocation{Name: "Box 2", StorageType: models.Box}
	storage3 := &models.StorageLocation{Name: "Binder 1", StorageType: models.Binder}
	db.Create(storage1)
	db.Create(storage2)
	db.Create(storage3)

	req := httptest.NewRequest("GET", "/api/dashboard", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}

	body, _ := io.ReadAll(resp.Body)
	var stats DashboardStats
	if err := json.Unmarshal(body, &stats); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if stats.TotalStorageLocations != 3 {
		t.Errorf("expected 3 storage locations, got %d", stats.TotalStorageLocations)
	}
}

// Test multiple lists

func TestDashboard_MultipleLists(t *testing.T) {
	app, db := setupDashboardTestApp(t)

	// Create multiple lists
	list1 := &models.List{Name: "Wishlist"}
	list2 := &models.List{Name: "Deck 1"}
	list3 := &models.List{Name: "Deck 2"}
	db.Create(list1)
	db.Create(list2)
	db.Create(list3)

	req := httptest.NewRequest("GET", "/api/dashboard", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}

	body, _ := io.ReadAll(resp.Body)
	var stats DashboardStats
	if err := json.Unmarshal(body, &stats); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if stats.TotalLists != 3 {
		t.Errorf("expected 3 lists, got %d", stats.TotalLists)
	}
}

// Test unassigned cards count

func TestDashboard_UnassignedCardsCount(t *testing.T) {
	app, db := setupDashboardTestApp(t)

	// Create storage location
	storage := &models.StorageLocation{
		Name:        "Box 1",
		StorageType: models.Box,
	}
	db.Create(storage)

	// Create some assigned inventory
	inv1 := &models.Inventory{
		ScryfallID:        "card-1",
		OracleID:          "oracle-1",
		Treatment:         "nonfoil",
		Quantity:          3,
		StorageLocationID: &storage.ID,
	}
	db.Create(inv1)

	// Create unassigned inventory
	inv2 := &models.Inventory{
		ScryfallID: "card-2",
		OracleID:   "oracle-2",
		Treatment:  "nonfoil",
		Quantity:   5,
		// No storage location
	}
	db.Create(inv2)

	inv3 := &models.Inventory{
		ScryfallID: "card-3",
		OracleID:   "oracle-3",
		Treatment:  "foil",
		Quantity:   2,
		// No storage location
	}
	db.Create(inv3)

	req := httptest.NewRequest("GET", "/api/dashboard", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}

	body, _ := io.ReadAll(resp.Body)
	var stats DashboardStats
	if err := json.Unmarshal(body, &stats); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if stats.UnassignedCards != 7 {
		t.Errorf("expected 7 unassigned cards (5+2), got %d", stats.UnassignedCards)
	}

	if stats.TotalInventoryCards != 10 {
		t.Errorf("expected 10 total inventory cards (3+5+2), got %d", stats.TotalInventoryCards)
	}
}

// --- Aggregated GET /api/dashboard tests ---

func setupFullDashboardTestApp(t *testing.T) (*fiber.App, *gorm.DB, *services.SettingsService) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}

	if err := db.AutoMigrate(
		&models.StorageLocation{},
		&models.List{},
		&models.ListItem{},
		&models.Deck{},
		&models.DeckItem{},
		&models.Inventory{},
		&models.Card{},
		&models.Setting{},
		&models.Job{},
	); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	// Add generated columns used by models.GetEnglishPricesByPrint (matches database/client.go).
	for _, stmt := range []string{
		`ALTER TABLE cards ADD COLUMN set_code TEXT GENERATED ALWAYS AS (json_extract(raw_json, '$.set')) VIRTUAL`,
		`ALTER TABLE cards ADD COLUMN collector_number TEXT GENERATED ALWAYS AS (json_extract(raw_json, '$.collector_number')) VIRTUAL`,
		`ALTER TABLE cards ADD COLUMN lang TEXT GENERATED ALWAYS AS (json_extract(raw_json, '$.lang')) VIRTUAL`,
	} {
		if err := db.Exec(stmt).Error; err != nil {
			t.Fatalf("failed to add generated column: %v", err)
		}
	}

	settingsSvc := services.NewSettingsService(db)
	app := fiber.New()
	handler := NewDashboardHandler(db, settingsSvc)
	app.Get("/api/dashboard", handler.GetDashboard)
	app.Get("/api/dashboard/stats", handler.GetStats)

	return app, db, settingsSvc
}

func fetchFullDashboard(t *testing.T, app *fiber.App) DashboardResponse {
	t.Helper()
	resp, err := app.Test(httptest.NewRequest("GET", "/api/dashboard", nil))
	if err != nil {
		t.Fatalf("GET /api/dashboard failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != fiber.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 200, got %d: %s", resp.StatusCode, string(body))
	}
	var out DashboardResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("failed to decode dashboard response: %v", err)
	}
	return out
}

func TestGetDashboard_EmptyDatabase(t *testing.T) {
	app, _, _ := setupFullDashboardTestApp(t)

	resp, err := app.Test(httptest.NewRequest("GET", "/api/dashboard", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body failed: %v", err)
	}

	// Ensure empty collections serialize as JSON arrays rather than null.
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		t.Fatalf("unmarshal raw failed: %v", err)
	}
	for _, key := range []string{"decks", "lists", "top_cards_usd", "top_cards_eur"} {
		if string(raw[key]) != "[]" {
			t.Errorf("expected %s to serialize as [], got %s", key, string(raw[key]))
		}
	}

	var data DashboardResponse
	if err := json.Unmarshal(body, &data); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if data.Stats.TotalInventoryCards != 0 || data.Stats.UniqueCards != 0 || data.Stats.TotalDecks != 0 || data.Stats.TotalLists != 0 {
		t.Errorf("expected zeroed stats, got %+v", data.Stats)
	}
	if data.Attention.UnassignedCards != 0 || data.Attention.SharedDecksCount != 0 || data.Attention.SharedDeckID != nil || data.Attention.BackupFailed {
		t.Errorf("expected clear attention, got %+v", data.Attention)
	}
	if !data.Health.Backup.Enabled || !data.Health.CardSync.Enabled || !data.Health.PriceData.Enabled {
		t.Errorf("expected default tasks enabled, got %+v", data.Health)
	}
}

func TestGetDashboard_TopCardsRankingGroupingAndCurrency(t *testing.T) {
	app, db, _ := setupFullDashboardTestApp(t)

	locB := models.StorageLocation{Name: "Binder B", StorageType: models.Binder, SortOrder: 2}
	locA := models.StorageLocation{Name: "Binder A", StorageType: models.Binder, SortOrder: 1}
	if err := db.Create(&locB).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&locA).Error; err != nil {
		t.Fatal(err)
	}

	// Create 6 priced cards where EUR order differs from USD order, plus a $0 card.
	cards := []models.Card{
		{ScryfallID: "c1", OracleID: "o1", RawJSON: `{"id":"c1","oracle_id":"o1","name":"High USD Card","lang":"en","set":"dmu","set_name":"Dominaria United","rarity":"mythic","finishes":["nonfoil","foil"],"prices":{"usd":"80.00","usd_foil":"120.00","eur":"40.00","eur_foil":"55.00"}}`},
		{ScryfallID: "c2", OracleID: "o2", RawJSON: `{"id":"c2","oracle_id":"o2","name":"High EUR Card","lang":"en","set":"ltr","set_name":"Lord of the Rings","rarity":"mythic","finishes":["nonfoil"],"prices":{"usd":"50.00","eur":"90.00"}}`},
		{ScryfallID: "c3", OracleID: "o3", RawJSON: `{"id":"c3","oracle_id":"o3","name":"Stack Card","lang":"en","set":"mh3","set_name":"MH3","rarity":"rare","finishes":["nonfoil"],"prices":{"usd":"20.00","eur":"18.00"}}`},
		{ScryfallID: "c4", OracleID: "o4", RawJSON: `{"id":"c4","oracle_id":"o4","name":"Card Four","lang":"en","set":"mh3","set_name":"MH3","rarity":"rare","finishes":["nonfoil"],"prices":{"usd":"15.00","eur":"14.00"}}`},
		{ScryfallID: "c5", OracleID: "o5", RawJSON: `{"id":"c5","oracle_id":"o5","name":"Card Five","lang":"en","set":"mh3","set_name":"MH3","rarity":"rare","finishes":["nonfoil"],"prices":{"usd":"10.00","eur":"9.00"}}`},
		{ScryfallID: "c6", OracleID: "o6", RawJSON: `{"id":"c6","oracle_id":"o6","name":"Card Six","lang":"en","set":"mh3","set_name":"MH3","rarity":"common","finishes":["nonfoil"],"prices":{"usd":"5.00","eur":"4.00"}}`},
		{ScryfallID: "c0", OracleID: "o0", RawJSON: `{"id":"c0","oracle_id":"o0","name":"Unpriced Card","lang":"en","set":"mh3","set_name":"MH3","rarity":"common","finishes":["nonfoil"],"prices":{}}`},
	}
	for _, c := range cards {
		if err := db.Create(&c).Error; err != nil {
			t.Fatal(err)
		}
	}

	// c1 foil split across locB, locA, and unassigned (should group into 1 entry with qty=3, locations=["Binder A","Binder B"], has_unassigned=true).
	// c1 nonfoil also owned (different treatment -> separate row, same oracle_id -> unique_cards counts o1 once!).
	// c3 has 10 copies ($200 stack) -> unit price $20 must STILL rank below c2 ($50 unit price, 1 copy).
	// c6 has an additional 0-quantity row that must be ignored.
	invRows := []models.Inventory{
		{ScryfallID: "c1", OracleID: "o1", Treatment: "foil", Quantity: 1, StorageLocationID: &locB.ID},
		{ScryfallID: "c1", OracleID: "o1", Treatment: "foil", Quantity: 1, StorageLocationID: &locA.ID},
		{ScryfallID: "c1", OracleID: "o1", Treatment: "foil", Quantity: 1, StorageLocationID: nil},
		{ScryfallID: "c1", OracleID: "o1", Treatment: "", Quantity: 1, StorageLocationID: &locA.ID}, // empty treatment normalizes to nonfoil
		{ScryfallID: "c2", OracleID: "o2", Treatment: "nonfoil", Quantity: 1, StorageLocationID: &locA.ID},
		{ScryfallID: "c3", OracleID: "o3", Treatment: "nonfoil", Quantity: 10, StorageLocationID: &locA.ID},
		{ScryfallID: "c4", OracleID: "o4", Treatment: "nonfoil", Quantity: 1, StorageLocationID: &locA.ID},
		{ScryfallID: "c5", OracleID: "o5", Treatment: "nonfoil", Quantity: 1, StorageLocationID: &locA.ID},
		{ScryfallID: "c6", OracleID: "o6", Treatment: "nonfoil", Quantity: 1, StorageLocationID: &locA.ID},
		{ScryfallID: "c0", OracleID: "o0", Treatment: "nonfoil", Quantity: 1, StorageLocationID: &locA.ID},
	}
	for _, row := range invRows {
		if err := db.Create(&row).Error; err != nil {
			t.Fatal(err)
		}
	}
	// Insert a zero-quantity inventory row explicitly to verify it is excluded.
	zeroRow := models.Inventory{ScryfallID: "c6", OracleID: "o6", Treatment: "foil", Quantity: 1}
	if err := db.Create(&zeroRow).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&zeroRow).Update("quantity", 0).Error; err != nil {
		t.Fatal(err)
	}

	data := fetchFullDashboard(t, app)

	// 1 + 1 + 1 + 1 + 1 + 10 + 1 + 1 + 1 + 1 = 19 copies; 7 unique oracle IDs (o1..o6 + o0).
	if data.Stats.TotalInventoryCards != 19 {
		t.Errorf("expected 19 copies, got %d", data.Stats.TotalInventoryCards)
	}
	if data.Stats.UniqueCards != 7 {
		t.Errorf("expected 7 unique cards, got %d", data.Stats.UniqueCards)
	}
	if data.Stats.TotalStorageLocations != 2 {
		t.Errorf("expected 2 storage locations, got %d", data.Stats.TotalStorageLocations)
	}
	if data.Attention.UnassignedCards != 1 {
		t.Errorf("expected 1 unassigned card, got %d", data.Attention.UnassignedCards)
	}

	// Top 5 USD: c1 foil ($120), c1 nonfoil ($80), c2 ($50), c3 ($20), c4 ($15)
	if len(data.TopCardsUSD) != 5 {
		t.Fatalf("expected 5 top USD cards, got %d", len(data.TopCardsUSD))
	}
	wantUSDOrder := []struct {
		id        string
		treatment string
		price     float64
	}{
		{"c1", "foil", 120},
		{"c1", "nonfoil", 80},
		{"c2", "nonfoil", 50},
		{"c3", "nonfoil", 20},
		{"c4", "nonfoil", 15},
	}
	for i, want := range wantUSDOrder {
		got := data.TopCardsUSD[i]
		if got.ScryfallID != want.id || got.Treatment != want.treatment || math.Abs(got.UnitPriceUSD-want.price) > 0.001 {
			t.Errorf("TopCardsUSD[%d]: want (%s, %s, %.2f), got (%s, %s, %.2f)",
				i, want.id, want.treatment, want.price, got.ScryfallID, got.Treatment, got.UnitPriceUSD)
		}
	}

	// Verify grouping and location sort order on c1 foil.
	c1Foil := data.TopCardsUSD[0]
	if c1Foil.Quantity != 3 {
		t.Errorf("expected c1 foil qty 3, got %d", c1Foil.Quantity)
	}
	if !c1Foil.HasUnassigned {
		t.Errorf("expected c1 foil has_unassigned=true")
	}
	if len(c1Foil.StorageLocations) != 2 || c1Foil.StorageLocations[0] != "Binder A" || c1Foil.StorageLocations[1] != "Binder B" {
		t.Errorf("expected locations [Binder A, Binder B], got %v", c1Foil.StorageLocations)
	}

	// Top 5 EUR: c2 (€90) outranks c1 foil (€55) and c1 nonfoil (€40)!
	if len(data.TopCardsEUR) != 5 {
		t.Fatalf("expected 5 top EUR cards, got %d", len(data.TopCardsEUR))
	}
	if data.TopCardsEUR[0].ScryfallID != "c2" || data.TopCardsEUR[1].ScryfallID != "c1" || data.TopCardsEUR[1].Treatment != "foil" {
		t.Errorf("unexpected EUR order: %+v, %+v", data.TopCardsEUR[0], data.TopCardsEUR[1])
	}
}

func TestGetDashboard_NonEnglishPriceBackfill(t *testing.T) {
	app, db, _ := setupFullDashboardTestApp(t)

	enCard := models.Card{
		ScryfallID: "en-bolt",
		OracleID:   "oracle-bolt",
		RawJSON:    `{"id":"en-bolt","oracle_id":"oracle-bolt","name":"Lightning Bolt","lang":"en","set":"lea","set_name":"Alpha","collector_number":"161","rarity":"common","finishes":["nonfoil"],"prices":{"usd":"100.00","eur":"85.00"}}`,
	}
	deCard := models.Card{
		ScryfallID: "de-bolt",
		OracleID:   "oracle-bolt",
		RawJSON:    `{"id":"de-bolt","oracle_id":"oracle-bolt","name":"Lightning Bolt","printed_name":"Blitzschlag","lang":"de","set":"lea","set_name":"Alpha","collector_number":"161","rarity":"common","finishes":["nonfoil"],"prices":{}}`,
	}
	if err := db.Create(&enCard).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&deCard).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.Inventory{
		ScryfallID: "de-bolt", OracleID: "oracle-bolt", Treatment: "nonfoil", Quantity: 2,
	}).Error; err != nil {
		t.Fatal(err)
	}
	list := models.List{Name: "German Staples"}
	if err := db.Create(&list).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.ListItem{
		ListID: list.ID, ScryfallID: "de-bolt", OracleID: "oracle-bolt",
		Treatment: "nonfoil", DesiredQuantity: 4, CollectedQuantity: 1,
	}).Error; err != nil {
		t.Fatal(err)
	}

	// Verify /api/dashboard backfills English prices for both inventory, lists, and top cards.
	dash := fetchFullDashboard(t, app)
	if math.Abs(dash.Stats.TotalCollectionValue-200) > 0.001 || math.Abs(dash.Stats.TotalCollectionValueEUR-170) > 0.001 {
		t.Errorf("expected backfilled collection value 200 USD / 170 EUR, got %.2f / %.2f",
			dash.Stats.TotalCollectionValue, dash.Stats.TotalCollectionValueEUR)
	}
	if math.Abs(dash.Stats.TotalRemainingListsValue-300) > 0.001 || math.Abs(dash.Stats.TotalRemainingListsValueEUR-255) > 0.001 {
		t.Errorf("expected backfilled remaining list value 300 USD / 255 EUR, got %.2f / %.2f",
			dash.Stats.TotalRemainingListsValue, dash.Stats.TotalRemainingListsValueEUR)
	}
	if len(dash.TopCardsUSD) != 1 || dash.TopCardsUSD[0].PrintedName == nil || *dash.TopCardsUSD[0].PrintedName != "Blitzschlag" || math.Abs(dash.TopCardsUSD[0].UnitPriceUSD-100) > 0.001 {
		t.Errorf("expected Blitzschlag in top cards at $100, got %+v", dash.TopCardsUSD)
	}

	// Verify legacy /api/dashboard/stats also gets the backfill fix.
	resp, err := app.Test(httptest.NewRequest("GET", "/api/dashboard/stats", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var legacy DashboardStats
	if err := json.NewDecoder(resp.Body).Decode(&legacy); err != nil {
		t.Fatal(err)
	}
	if math.Abs(legacy.TotalCollectionValue-200) > 0.001 || math.Abs(legacy.TotalRemainingListsValueEUR-255) > 0.001 {
		t.Errorf("expected legacy stats backfilled, got %+v", legacy)
	}
}

func TestGetDashboard_DecksPriorityCapAndSharedAttention(t *testing.T) {
	app, db, _ := setupFullDashboardTestApp(t)

	// Own 2 copies of oracle-shared and 4 copies of oracle-owned.
	for _, inv := range []models.Inventory{
		{ScryfallID: "s1", OracleID: "oracle-shared", Treatment: "nonfoil", Quantity: 2},
		{ScryfallID: "s2", OracleID: "oracle-owned", Treatment: "nonfoil", Quantity: 4},
	} {
		if err := db.Create(&inv).Error; err != nil {
			t.Fatal(err)
		}
	}

	baseTime := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)

	createDeck := func(name string, deckUpdated time.Time, items []models.DeckItem, itemUpdated time.Time) models.Deck {
		d := models.Deck{Name: name}
		if err := db.Create(&d).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&d).UpdateColumn("updated_at", deckUpdated).Error; err != nil {
			t.Fatal(err)
		}
		for _, item := range items {
			item.DeckID = d.ID
			if err := db.Create(&item).Error; err != nil {
				t.Fatal(err)
			}
			if err := db.Model(&item).UpdateColumn("updated_at", itemUpdated).Error; err != nil {
				t.Fatal(err)
			}
		}
		return d
	}

	// 6 decks total:
	// - Deck Ready Newest (fully owned, newest timestamp -> should STILL rank after Short/Shared decks)
	createDeck("Ready Newest", baseTime.Add(10*time.Hour), []models.DeckItem{
		{OracleID: "oracle-owned", Zone: models.ZoneMain, DesiredQuantity: 1},
	}, baseTime.Add(10*time.Hour))
	// - Deck Ready Older (fully owned, plus a maybeboard card we don't own -> maybeboard must NOT count as shortfall!)
	createDeck("Ready With Maybe", baseTime.Add(1*time.Hour), []models.DeckItem{
		{OracleID: "oracle-owned", Zone: models.ZoneMain, DesiredQuantity: 1},
		{OracleID: "oracle-unowned", Zone: models.ZoneMaybe, DesiredQuantity: 4},
	}, baseTime.Add(1*time.Hour))
	// - Deck Shared A (wants 2 of oracle-shared -> shared with Shared B)
	createDeck("Shared A", baseTime.Add(2*time.Hour), []models.DeckItem{
		{OracleID: "oracle-shared", Zone: models.ZoneMain, DesiredQuantity: 2},
	}, baseTime.Add(5*time.Hour)) // item activity is at +5h!
	// - Deck Shared B (wants 2 of oracle-shared -> shared with Shared A)
	createDeck("Shared B", baseTime.Add(3*time.Hour), []models.DeckItem{
		{OracleID: "oracle-shared", Zone: models.ZoneMain, DesiredQuantity: 2},
	}, baseTime.Add(3*time.Hour))
	// - Deck Short Newer (wants 3 of oracle-unowned -> shortfall 3)
	createDeck("Short Newer", baseTime.Add(4*time.Hour), []models.DeckItem{
		{OracleID: "oracle-unowned", Zone: models.ZoneMain, DesiredQuantity: 3},
	}, baseTime.Add(6*time.Hour))
	// - Deck Empty (0 cards)
	createDeck("Empty Deck", baseTime.Add(9*time.Hour), nil, baseTime.Add(9*time.Hour))

	data := fetchFullDashboard(t, app)

	if data.Stats.TotalDecks != 6 {
		t.Errorf("expected 6 total decks, got %d", data.Stats.TotalDecks)
	}
	if data.Stats.ReadyDecks != 2 {
		t.Errorf("expected 2 ready decks, got %d", data.Stats.ReadyDecks)
	}
	if data.Stats.TotalDeckShortfall != 3 {
		t.Errorf("expected 3 total shortfall, got %d", data.Stats.TotalDeckShortfall)
	}
	if data.Attention.SharedDecksCount != 2 {
		t.Errorf("expected 2 shared decks, got %d", data.Attention.SharedDecksCount)
	}
	if data.Attention.SharedDeckID != nil {
		t.Errorf("expected nil SharedDeckID when multiple decks share conflicts, got %d", *data.Attention.SharedDeckID)
	}

	// Cap at 5; action-priority decks first ordered by item activity:
	// 1. Short Newer (+6h), 2. Shared A (+5h), 3. Shared B (+3h), 4. Ready Newest (+10h), 5. Empty Deck (+9h)
	if len(data.Decks) != 5 {
		t.Fatalf("expected 5 decks capped, got %d", len(data.Decks))
	}
	wantNames := []string{"Short Newer", "Shared A", "Shared B", "Ready Newest", "Empty Deck"}
	for i, want := range wantNames {
		if data.Decks[i].Name != want {
			t.Errorf("Decks[%d]: expected %q, got %q", i, want, data.Decks[i].Name)
		}
	}
}

func TestGetDashboard_ListsPriorityCapAndHealth(t *testing.T) {
	app, db, settingsSvc := setupFullDashboardTestApp(t)

	card := models.Card{
		ScryfallID: "l-card",
		OracleID:   "l-oracle",
		RawJSON:    `{"id":"l-card","oracle_id":"l-oracle","name":"Fetch","lang":"en","set":"mh2","set_name":"MH2","rarity":"rare","finishes":["nonfoil"],"prices":{"usd":"10.00","eur":"8.00"}}`,
	}
	if err := db.Create(&card).Error; err != nil {
		t.Fatal(err)
	}

	baseTime := time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)
	createList := func(name string, listUpdated time.Time, desired, collected int, itemUpdated time.Time) {
		l := models.List{Name: name}
		if err := db.Create(&l).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&l).UpdateColumn("updated_at", listUpdated).Error; err != nil {
			t.Fatal(err)
		}
		if desired > 0 {
			item := models.ListItem{
				ListID: l.ID, ScryfallID: "l-card", OracleID: "l-oracle",
				Treatment: "nonfoil", DesiredQuantity: desired, CollectedQuantity: collected,
			}
			if err := db.Create(&item).Error; err != nil {
				t.Fatal(err)
			}
			if err := db.Model(&item).UpdateColumn("updated_at", itemUpdated).Error; err != nil {
				t.Fatal(err)
			}
		}
	}

	// 6 lists total: 3 incomplete, 1 empty, 2 completed (completed lists have newest timestamps to verify tier sorting!)
	createList("Completed Newest", baseTime.Add(20*time.Hour), 4, 4, baseTime.Add(20*time.Hour))
	createList("Completed Older", baseTime.Add(18*time.Hour), 2, 2, baseTime.Add(18*time.Hour))
	createList("Empty List", baseTime.Add(15*time.Hour), 0, 0, baseTime.Add(15*time.Hour))
	createList("Active Old", baseTime.Add(1*time.Hour), 4, 1, baseTime.Add(2*time.Hour))
	createList("Active Newest", baseTime.Add(1*time.Hour), 4, 2, baseTime.Add(8*time.Hour))
	createList("Active Mid", baseTime.Add(1*time.Hour), 2, 1, baseTime.Add(5*time.Hour))

	// Configure health settings including a failed backup.
	ctx := context.Background()
	lastBackup := "2026-11-10T03:30:00Z"
	lastSync := "2026-11-11T04:00:00Z"
	for k, v := range map[string]string{
		"data_backup_enabled":               "true",
		"data_backup_last_run":              lastBackup,
		"data_backup_last_status":           services.TaskStatusFailed,
		"incremental_card_sync_enabled":     "true",
		"incremental_card_sync_last_run":    lastSync,
		"incremental_card_sync_last_status": services.TaskStatusSuccess,
		"bulk_data_update_enabled":          "false",
	} {
		if err := settingsSvc.Set(ctx, k, v); err != nil {
			t.Fatalf("failed to set %s: %v", k, err)
		}
	}

	data := fetchFullDashboard(t, app)

	if data.Stats.TotalLists != 6 {
		t.Errorf("expected 6 total lists, got %d", data.Stats.TotalLists)
	}
	// Wanted: 4+2+0+4+4+2 = 16, Collected: 4+2+0+1+2+1 = 10 -> 62%
	if data.Stats.TotalListCardsWanted != 16 || data.Stats.TotalListCardsCollected != 10 || data.Stats.ListsCompletionPercentage != 62 {
		t.Errorf("unexpected list totals: wanted=%d collected=%d pct=%d",
			data.Stats.TotalListCardsWanted, data.Stats.TotalListCardsCollected, data.Stats.ListsCompletionPercentage)
	}
	// Remaining copies across all lists: 3 + 2 + 1 = 6 -> $60 / €48
	if math.Abs(data.Stats.TotalRemainingListsValue-60) > 0.001 || math.Abs(data.Stats.TotalRemainingListsValueEUR-48) > 0.001 {
		t.Errorf("expected remaining 60 USD / 48 EUR, got %.2f / %.2f",
			data.Stats.TotalRemainingListsValue, data.Stats.TotalRemainingListsValueEUR)
	}

	// Order: Active Newest, Active Mid, Active Old, Empty List, Completed Newest (capped at 5; Completed Older dropped)
	if len(data.Lists) != 5 {
		t.Fatalf("expected 5 lists capped, got %d", len(data.Lists))
	}
	wantListNames := []string{"Active Newest", "Active Mid", "Active Old", "Empty List", "Completed Newest"}
	for i, want := range wantListNames {
		if data.Lists[i].Name != want {
			t.Errorf("Lists[%d]: expected %q, got %q", i, want, data.Lists[i].Name)
		}
	}
	// Active Newest has 2 remaining -> $20 / €16
	if math.Abs(data.Lists[0].RemainingValue-20) > 0.001 || math.Abs(data.Lists[0].RemainingValueEUR-16) > 0.001 {
		t.Errorf("expected Active Newest remaining 20 USD / 16 EUR, got %.2f / %.2f",
			data.Lists[0].RemainingValue, data.Lists[0].RemainingValueEUR)
	}

	// Health & backup_failed attention
	if !data.Attention.BackupFailed {
		t.Errorf("expected backup_failed=true")
	}
	if data.Health.Backup.LastRun == nil || *data.Health.Backup.LastRun != lastBackup || data.Health.Backup.LastStatus != services.TaskStatusFailed {
		t.Errorf("unexpected backup health: %+v", data.Health.Backup)
	}
	if data.Health.CardSync.LastRun == nil || *data.Health.CardSync.LastRun != lastSync || data.Health.CardSync.LastStatus != services.TaskStatusSuccess {
		t.Errorf("unexpected card_sync health: %+v", data.Health.CardSync)
	}
	if data.Health.PriceData.Enabled || data.Health.PriceData.LastRun != nil {
		t.Errorf("unexpected price_data health: %+v", data.Health.PriceData)
	}

	// Sanity check: single shared deck sets SharedDeckID.
	if err := db.Create(&models.Inventory{ScryfallID: "x", OracleID: "ox", Treatment: "nonfoil", Quantity: 1}).Error; err != nil {
		t.Fatal(err)
	}
	d1 := models.Deck{Name: "Only Shared"}
	d2 := models.Deck{Name: "Under Owned"}
	if err := db.Create(&d1).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&d2).Error; err != nil {
		t.Fatal(err)
	}
	// d1 wants 1 (<= owned 1, but total demand across d1+d2 is 3 > 1 -> d1 is over-committed, d2 is under-owned so d2 counts as shortfall, NOT over-committed!)
	for _, item := range []models.DeckItem{
		{DeckID: d1.ID, OracleID: "ox", Zone: models.ZoneMain, DesiredQuantity: 1},
		{DeckID: d2.ID, OracleID: "ox", Zone: models.ZoneMain, DesiredQuantity: 2},
	} {
		if err := db.Create(&item).Error; err != nil {
			t.Fatal(err)
		}
	}
	data2 := fetchFullDashboard(t, app)
	if data2.Attention.SharedDecksCount != 1 || data2.Attention.SharedDeckID == nil || *data2.Attention.SharedDeckID != d1.ID {
		t.Errorf("expected single shared deck id=%d, got count=%d id=%v", d1.ID, data2.Attention.SharedDecksCount, data2.Attention.SharedDeckID)
	}
}

func TestGetDashboard_CardSyncIncludesFullUpdate(t *testing.T) {
	tests := []struct {
		name           string
		settings       map[string]string
		jobs           []models.Job
		wantEnabled    bool
		wantLastRun    string // empty means nil
		wantLastStatus string
		wantPriceRun   string // empty means nil
	}{
		{
			name: "full update newer than incremental uses full update timestamp",
			settings: map[string]string{
				"incremental_card_sync_enabled":     "true",
				"incremental_card_sync_last_run":    "2026-11-25T15:26:18+01:00",
				"incremental_card_sync_last_status": services.TaskStatusSuccess,
				"bulk_data_update_enabled":          "true",
				"bulk_data_update_last_run":         "2026-12-02T10:11:29+01:00",
				"bulk_data_update_last_status":      services.TaskStatusSuccess,
			},
			wantEnabled:    true,
			wantLastRun:    "2026-12-02T10:11:29+01:00",
			wantLastStatus: services.TaskStatusSuccess,
			wantPriceRun:   "2026-12-02T10:11:29+01:00",
		},
		{
			name: "incremental newer than full keeps incremental for card sync and full for prices",
			settings: map[string]string{
				"incremental_card_sync_enabled":     "true",
				"incremental_card_sync_last_run":    "2026-12-02T09:30:00Z", // 10:30+01:00, newer than 10:11+01:00
				"incremental_card_sync_last_status": services.TaskStatusSuccess,
				"bulk_data_update_enabled":          "true",
				"bulk_data_update_last_run":         "2026-12-02T10:11:29+01:00",
				"bulk_data_update_last_status":      services.TaskStatusSuccess,
			},
			wantEnabled:    true,
			wantLastRun:    "2026-12-02T09:30:00Z",
			wantLastStatus: services.TaskStatusSuccess,
			wantPriceRun:   "2026-12-02T10:11:29+01:00",
		},
		{
			name: "full update in progress marks card sync as running",
			settings: map[string]string{
				"incremental_card_sync_enabled":     "true",
				"incremental_card_sync_last_run":    "2026-12-01T04:00:00Z",
				"incremental_card_sync_last_status": services.TaskStatusSuccess,
				"bulk_data_update_enabled":          "true",
				"bulk_data_update_last_run":         "2026-11-25T03:00:00Z",
				"bulk_data_update_last_status":      services.TaskStatusInProgress,
			},
			wantEnabled:    true,
			wantLastRun:    "2026-12-01T04:00:00Z",
			wantLastStatus: services.TaskStatusInProgress,
			wantPriceRun:   "2026-11-25T03:00:00Z",
		},
		{
			name: "incremental disabled but full enabled keeps card sync enabled",
			settings: map[string]string{
				"incremental_card_sync_enabled": "false",
				"bulk_data_update_enabled":      "true",
				"bulk_data_update_last_run":     "2026-12-02T10:11:29+01:00",
				"bulk_data_update_last_status":  services.TaskStatusSuccess,
			},
			wantEnabled:    true,
			wantLastRun:    "2026-12-02T10:11:29+01:00",
			wantLastStatus: services.TaskStatusSuccess,
			wantPriceRun:   "2026-12-02T10:11:29+01:00",
		},
		{
			name: "older incremental failure superseded by newer full success shows success",
			settings: map[string]string{
				"incremental_card_sync_enabled":     "true",
				"incremental_card_sync_last_run":    "2026-11-25T15:26:18+01:00",
				"incremental_card_sync_last_status": services.TaskStatusFailed,
				"bulk_data_update_enabled":          "true",
				"bulk_data_update_last_run":         "2026-12-02T10:11:29+01:00",
				"bulk_data_update_last_status":      services.TaskStatusSuccess,
			},
			jobs: []models.Job{
				{Type: models.JobTypeIncrementalCardSync, Status: models.JobStatusFailed},
				{Type: models.JobTypeBulkDataImport, Status: models.JobStatusCompleted},
			},
			wantEnabled:    true,
			wantLastRun:    "2026-12-02T10:11:29+01:00",
			wantLastStatus: services.TaskStatusSuccess,
			wantPriceRun:   "2026-12-02T10:11:29+01:00",
		},
		{
			name: "newer incremental failure after earlier full success shows failed with full last_run",
			settings: map[string]string{
				"incremental_card_sync_enabled":     "true",
				"incremental_card_sync_last_run":    "2026-11-25T15:26:18+01:00",
				"incremental_card_sync_last_status": services.TaskStatusFailed,
				"bulk_data_update_enabled":          "true",
				"bulk_data_update_last_run":         "2026-12-02T10:11:29+01:00",
				"bulk_data_update_last_status":      services.TaskStatusSuccess,
			},
			jobs: []models.Job{
				{Type: models.JobTypeBulkDataImport, Status: models.JobStatusCompleted},
				{Type: models.JobTypeIncrementalCardSync, Status: models.JobStatusFailed},
			},
			wantEnabled:    true,
			wantLastRun:    "2026-12-02T10:11:29+01:00",
			wantLastStatus: services.TaskStatusFailed,
			wantPriceRun:   "2026-12-02T10:11:29+01:00",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app, db, settingsSvc := setupFullDashboardTestApp(t)
			ctx := context.Background()

			for k, v := range tc.settings {
				if err := settingsSvc.Set(ctx, k, v); err != nil {
					t.Fatalf("failed to set %s: %v", k, err)
				}
			}
			for _, job := range tc.jobs {
				if err := db.Create(&job).Error; err != nil {
					t.Fatalf("failed to create job: %v", err)
				}
			}

			data := fetchFullDashboard(t, app)
			got := data.Health.CardSync

			if got.Enabled != tc.wantEnabled {
				t.Errorf("CardSync.Enabled: want %v, got %v", tc.wantEnabled, got.Enabled)
			}
			gotRun := ""
			if got.LastRun != nil {
				gotRun = *got.LastRun
			}
			if gotRun != tc.wantLastRun {
				t.Errorf("CardSync.LastRun: want %q, got %q", tc.wantLastRun, gotRun)
			}
			if got.LastStatus != tc.wantLastStatus {
				t.Errorf("CardSync.LastStatus: want %q, got %q", tc.wantLastStatus, got.LastStatus)
			}
			gotPriceRun := ""
			if data.Health.PriceData.LastRun != nil {
				gotPriceRun = *data.Health.PriceData.LastRun
			}
			if gotPriceRun != tc.wantPriceRun {
				t.Errorf("PriceData.LastRun: want %q, got %q", tc.wantPriceRun, gotPriceRun)
			}
		})
	}
}

func TestDashboard_NonEnglishPriceBackfill(t *testing.T) {
	app, db := setupDashboardTestApp(t)

	addPrintLookupColumns(t, db)

	cards := []models.Card{
		{
			ScryfallID: "en-card",
			OracleID:   "oracle-1",
			RawJSON: `{"id":"en-card","oracle_id":"oracle-1","name":"Lightning Bolt","lang":"en","set":"lea","collector_number":"161","prices":{
				"usd":"10.00","usd_foil":"20.00","usd_etched":"30.00",
				"eur":"4.00","eur_foil":"7.00"
			}}`,
		},
		{
			ScryfallID: "de-card",
			OracleID:   "oracle-1",
			RawJSON:    `{"id":"de-card","oracle_id":"oracle-1","name":"Lightning Bolt","printed_name":"Blitzschlag","lang":"de","set":"lea","collector_number":"161","prices":{}}`,
		},
		{
			ScryfallID: "jp-orphan",
			OracleID:   "oracle-2",
			RawJSON:    `{"id":"jp-orphan","oracle_id":"oracle-2","name":"Orphan Card","lang":"ja","set":"xyz","collector_number":"999","prices":{}}`,
		},
	}
	for _, c := range cards {
		if err := db.Create(&c).Error; err != nil {
			t.Fatal(err)
		}
	}

	list := models.List{Name: "German Wishlist"}
	if err := db.Create(&list).Error; err != nil {
		t.Fatal(err)
	}

	for _, treatment := range []string{"nonfoil", "foil", "etched"} {
		if err := db.Create(&models.Inventory{
			ScryfallID: "de-card", OracleID: "oracle-1", Treatment: treatment, Quantity: 2,
		}).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Create(&models.ListItem{
			ListID: list.ID, ScryfallID: "de-card", OracleID: "oracle-1",
			Treatment: treatment, DesiredQuantity: 4, CollectedQuantity: 1,
		}).Error; err != nil {
			t.Fatal(err)
		}
	}
	// Non-English card with no English counterpart stays $0/€0 without failing the request.
	if err := db.Create(&models.Inventory{
		ScryfallID: "jp-orphan", OracleID: "oracle-2", Treatment: "nonfoil", Quantity: 3,
	}).Error; err != nil {
		t.Fatal(err)
	}

	resp, err := app.Test(httptest.NewRequest("GET", "/api/dashboard", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var stats DashboardStats
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	// Inventory: 2 * (10+20+30) = 120 USD; 2 * (4+7+7) = 36 EUR.
	// List collected: 1 * (10+20+30) = 60 USD; 1 * (4+7+7) = 18 EUR.
	// List remaining: 3 * (10+20+30) = 180 USD; 3 * (4+7+7) = 54 EUR.
	checks := map[string][2]float64{
		"total_collection_value":          {stats.TotalCollectionValue, 120},
		"total_collection_value_eur":      {stats.TotalCollectionValueEUR, 36},
		"total_collected_from_lists":      {stats.TotalCollectedFromLists, 60},
		"total_collected_from_lists_eur":  {stats.TotalCollectedFromListsEUR, 18},
		"total_remaining_lists_value":     {stats.TotalRemainingListsValue, 180},
		"total_remaining_lists_value_eur": {stats.TotalRemainingListsValueEUR, 54},
	}
	for field, pair := range checks {
		if math.Abs(pair[0]-pair[1]) > 0.001 {
			t.Errorf("%s: expected %.2f, got %.2f", field, pair[1], pair[0])
		}
	}
}
