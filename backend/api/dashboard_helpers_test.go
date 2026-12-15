package api

import (
	"backend/models"
	"backend/services"
	"encoding/json"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	scryfall "github.com/BlueMonday/go-scryfall"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var dashboardT0 = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

func listItem(scryfallID, treatment string, desired, collected int, updated time.Time) models.ListItem {
	return models.ListItem{
		BaseModel:         models.BaseModel{UpdatedAt: updated},
		ScryfallID:        scryfallID,
		Treatment:         treatment,
		DesiredQuantity:   desired,
		CollectedQuantity: collected,
	}
}

func TestSummariseList(t *testing.T) {
	prices := map[string]scryfall.Prices{
		"priced": {USD: "2.00", USDFoil: "5.00", EUR: "1.50", EURFoil: "4.00"},
	}
	later := dashboardT0.Add(time.Hour)

	tests := []struct {
		name          string
		items         []models.ListItem
		wantWanted    int
		wantCollected int
		wantPct       int
		wantUSD       float64
		wantEUR       float64
		wantTier      int
		wantActivity  time.Time
	}{
		{
			name:         "empty list is the empty tier",
			wantTier:     listTierEmpty,
			wantActivity: dashboardT0,
		},
		{
			name: "partial list values only the missing copies",
			items: []models.ListItem{
				listItem("priced", "nonfoil", 4, 1, dashboardT0),
				listItem("priced", "foil", 1, 0, dashboardT0),
			},
			wantWanted:    5,
			wantCollected: 1,
			wantPct:       20,
			wantUSD:       3*2.00 + 5.00,
			wantEUR:       3*1.50 + 4.00,
			wantTier:      listTierIncomplete,
			wantActivity:  dashboardT0,
		},
		{
			name: "complete list has no remaining value",
			items: []models.ListItem{
				listItem("priced", "nonfoil", 2, 2, dashboardT0),
			},
			wantWanted:    2,
			wantCollected: 2,
			wantPct:       100,
			wantTier:      listTierComplete,
			wantActivity:  dashboardT0,
		},
		{
			name: "unpriced items count but add no value",
			items: []models.ListItem{
				listItem("unknown", "nonfoil", 3, 0, dashboardT0),
			},
			wantWanted:   3,
			wantTier:     listTierIncomplete,
			wantActivity: dashboardT0,
		},
		{
			name: "newer item update counts as list activity",
			items: []models.ListItem{
				listItem("priced", "nonfoil", 1, 1, later),
			},
			wantWanted:    1,
			wantCollected: 1,
			wantPct:       100,
			wantTier:      listTierComplete,
			wantActivity:  later,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			list := models.List{
				BaseModel: models.BaseModel{ID: 7, UpdatedAt: dashboardT0},
				Name:      "Wishlist",
				Items:     tc.items,
			}
			got := summariseList(list, prices)

			if got.item.ID != 7 || got.item.Name != "Wishlist" {
				t.Errorf("identity: got %d %q", got.item.ID, got.item.Name)
			}
			if got.item.TotalCardsWanted != tc.wantWanted {
				t.Errorf("wanted: want %d, got %d", tc.wantWanted, got.item.TotalCardsWanted)
			}
			if got.item.TotalCardsCollected != tc.wantCollected {
				t.Errorf("collected: want %d, got %d", tc.wantCollected, got.item.TotalCardsCollected)
			}
			if got.item.CompletionPercentage != tc.wantPct {
				t.Errorf("pct: want %d, got %d", tc.wantPct, got.item.CompletionPercentage)
			}
			if math.Abs(got.item.RemainingValue-tc.wantUSD) > 0.001 {
				t.Errorf("remaining USD: want %.2f, got %.2f", tc.wantUSD, got.item.RemainingValue)
			}
			if math.Abs(got.item.RemainingValueEUR-tc.wantEUR) > 0.001 {
				t.Errorf("remaining EUR: want %.2f, got %.2f", tc.wantEUR, got.item.RemainingValueEUR)
			}
			if got.tier != tc.wantTier {
				t.Errorf("tier: want %d, got %d", tc.wantTier, got.tier)
			}
			if !got.lastActivity.Equal(tc.wantActivity) {
				t.Errorf("lastActivity: want %v, got %v", tc.wantActivity, got.lastActivity)
			}
			if got.item.LastActivityAt != tc.wantActivity.Format(time.RFC3339) {
				t.Errorf("LastActivityAt: want %q, got %q", tc.wantActivity.Format(time.RFC3339), got.item.LastActivityAt)
			}
		})
	}
}

func deckItem(oracleID string, zone models.DeckZone, qty int, updated time.Time) models.DeckItem {
	return models.DeckItem{
		BaseModel:       models.BaseModel{UpdatedAt: updated},
		OracleID:        oracleID,
		Zone:            zone,
		DesiredQuantity: qty,
	}
}

func TestSummariseDeck(t *testing.T) {
	availability := services.AvailabilityMap{
		Oracle: map[string]services.OracleAvailability{
			"plenty": {OracleID: "plenty", Owned: 4},
			"scarce": {OracleID: "scarce", Owned: 1},
			"shared": {OracleID: "shared", Owned: 2, OverCommitted: true},
		},
	}
	later := dashboardT0.Add(time.Hour)

	tests := []struct {
		name              string
		items             []models.DeckItem
		wantDemand        int
		wantShortfall     int
		wantOverCommitted int
		wantNeedsAction   bool
		wantReady         bool
		wantActivity      time.Time
	}{
		{
			name:         "empty deck is neither ready nor needing action",
			wantActivity: dashboardT0,
		},
		{
			name:         "fully owned deck is ready",
			items:        []models.DeckItem{deckItem("plenty", models.ZoneMain, 4, dashboardT0)},
			wantDemand:   4,
			wantReady:    true,
			wantActivity: dashboardT0,
		},
		{
			name: "shortfall needs action",
			items: []models.DeckItem{
				deckItem("scarce", models.ZoneMain, 3, dashboardT0),
				deckItem("unowned", models.ZoneSide, 1, dashboardT0),
			},
			wantDemand:      4,
			wantShortfall:   3,
			wantNeedsAction: true,
			wantActivity:    dashboardT0,
		},
		{
			name:              "over-committed card needs action",
			items:             []models.DeckItem{deckItem("shared", models.ZoneCommand, 1, dashboardT0)},
			wantDemand:        1,
			wantOverCommitted: 1,
			wantNeedsAction:   true,
			wantActivity:      dashboardT0,
		},
		{
			name: "maybe and other zones add no demand but count as activity",
			items: []models.DeckItem{
				deckItem("plenty", models.ZoneMain, 1, dashboardT0),
				deckItem("unowned", models.ZoneMaybe, 4, later),
				deckItem("token", models.ZoneOther, 2, dashboardT0),
			},
			wantDemand:   1,
			wantReady:    true,
			wantActivity: later,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			deck := models.Deck{
				BaseModel: models.BaseModel{ID: 3, UpdatedAt: dashboardT0},
				Name:      "Deck",
				Items:     tc.items,
			}
			got := summariseDeck(deck, availability)

			if got.item.TotalCardsDemand != tc.wantDemand {
				t.Errorf("demand: want %d, got %d", tc.wantDemand, got.item.TotalCardsDemand)
			}
			if got.item.AggregateShortfall != tc.wantShortfall {
				t.Errorf("shortfall: want %d, got %d", tc.wantShortfall, got.item.AggregateShortfall)
			}
			if got.item.AggregateOverCommitted != tc.wantOverCommitted {
				t.Errorf("overCommitted: want %d, got %d", tc.wantOverCommitted, got.item.AggregateOverCommitted)
			}
			if got.needsAction != tc.wantNeedsAction {
				t.Errorf("needsAction: want %v, got %v", tc.wantNeedsAction, got.needsAction)
			}
			if got.ready != tc.wantReady {
				t.Errorf("ready: want %v, got %v", tc.wantReady, got.ready)
			}
			if !got.lastActivity.Equal(tc.wantActivity) {
				t.Errorf("lastActivity: want %v, got %v", tc.wantActivity, got.lastActivity)
			}
		})
	}
}

func TestCompareRankedLists(t *testing.T) {
	older, newer := dashboardT0, dashboardT0.Add(time.Hour)
	ranked := []rankedList{
		{item: DashboardListItem{ID: 1}, tier: listTierComplete, lastActivity: newer},
		{item: DashboardListItem{ID: 2}, tier: listTierEmpty, lastActivity: newer},
		{item: DashboardListItem{ID: 3}, tier: listTierIncomplete, lastActivity: older},
		{item: DashboardListItem{ID: 4}, tier: listTierIncomplete, lastActivity: newer},
		{item: DashboardListItem{ID: 5}, tier: listTierIncomplete, lastActivity: older},
	}
	slices.SortFunc(ranked, compareRankedLists)

	got := make([]uint, len(ranked))
	for i, r := range ranked {
		got[i] = r.item.ID
	}
	// Incomplete (newest activity first, then higher ID), then empty, then complete.
	want := []uint{4, 5, 3, 2, 1}
	if !slices.Equal(got, want) {
		t.Errorf("order: want %v, got %v", want, got)
	}
}

func TestCompareRankedDecks(t *testing.T) {
	older, newer := dashboardT0, dashboardT0.Add(time.Hour)
	ranked := []rankedDeck{
		{item: DashboardDeckItem{ID: 1}, needsAction: false, lastActivity: newer},
		{item: DashboardDeckItem{ID: 2}, needsAction: true, lastActivity: older},
		{item: DashboardDeckItem{ID: 3}, needsAction: true, lastActivity: newer},
		{item: DashboardDeckItem{ID: 4}, needsAction: true, lastActivity: older},
		{item: DashboardDeckItem{ID: 5}, needsAction: false, lastActivity: older},
	}
	slices.SortFunc(ranked, compareRankedDecks)

	got := make([]uint, len(ranked))
	for i, r := range ranked {
		got[i] = r.item.ID
	}
	// Needs action first (newest activity, then higher ID), then the rest.
	want := []uint{3, 4, 2, 1, 5}
	if !slices.Equal(got, want) {
		t.Errorf("order: want %v, got %v", want, got)
	}
}

func TestBuildDashboardTopCard_SerialisesEmptyArrays(t *testing.T) {
	acc := &topCardAccumulator{
		scryfallID: "abc",
		treatment:  "nonfoil",
		quantity:   1,
		locations:  map[uint]models.StorageLocation{},
	}
	card := scryfall.Card{ID: "abc", Name: "Test Card"} // nil Finishes, FrameEffects, PromoTypes

	raw, err := json.Marshal(buildDashboardTopCard(card, acc, 1, 1))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	body := string(raw)
	for _, field := range []string{"finishes", "frame_effects", "promo_types", "storage_locations"} {
		if !strings.Contains(body, `"`+field+`":[]`) {
			t.Errorf("%s: want [], got %s", field, body)
		}
	}
}

func TestDashboardTaskHealth_AlwaysSerialisesLastStatus(t *testing.T) {
	raw, err := json.Marshal(DashboardTaskHealth{})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(raw), `"last_status":""`) {
		t.Errorf("want last_status present, got %s", raw)
	}
}

func TestLatestCardSyncJobStatus_QueryErrorFallsBack(t *testing.T) {
	// No jobs table: the lookup fails and must be reported as "no answer"
	// so resolveCardSyncStatus falls back to comparing last-run times.
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	if status, ok := latestCardSyncJobStatus(db); ok || status != "" {
		t.Errorf("latestCardSyncJobStatus: want (\"\", false), got (%q, %v)", status, ok)
	}

	got := resolveCardSyncStatus(db, services.TaskStatusFailed, services.TaskStatusSuccess, true)
	if got != services.TaskStatusSuccess {
		t.Errorf("fallback with newer full success: want %q, got %q", services.TaskStatusSuccess, got)
	}
	got = resolveCardSyncStatus(db, services.TaskStatusFailed, services.TaskStatusSuccess, false)
	if got != services.TaskStatusFailed {
		t.Errorf("fallback with newer incremental: want %q, got %q", services.TaskStatusFailed, got)
	}
}
