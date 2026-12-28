package models

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	scryfall "github.com/BlueMonday/go-scryfall"
	"gorm.io/gorm"
)

// cleanRawJSON normalizes date fields in card JSON for the go-scryfall Date type.
// Replaces zero-time values with null and truncates timestamp date fields to date-only format.
func cleanRawJSON(rawJSON string) string {
	cleaned := strings.ReplaceAll(rawJSON, `"0001-01-01T00:00:00Z"`, `null`)

	var jsonData map[string]interface{}
	if err := json.Unmarshal([]byte(cleaned), &jsonData); err != nil {
		return cleaned
	}

	changed := false
	if releasedAt, ok := jsonData["released_at"].(string); ok && len(releasedAt) > 10 {
		jsonData["released_at"] = releasedAt[:10]
		changed = true
	}
	if preview, ok := jsonData["preview"].(map[string]interface{}); ok {
		if previewedAt, ok := preview["previewed_at"].(string); ok && len(previewedAt) > 10 {
			preview["previewed_at"] = previewedAt[:10]
			changed = true
		}
	}

	if !changed && !strings.Contains(rawJSON, `"0001-01-01T00:00:00Z"`) {
		return rawJSON
	}

	cleanedBytes, err := json.Marshal(jsonData)
	if err != nil {
		return cleaned
	}
	return string(cleanedBytes)
}

// Card represents a Magic card from Scryfall's bulk data
// Stores the complete card data as JSON to avoid duplication
// tygo:export
type Card struct {
	ScryfallID string `gorm:"primaryKey;type:varchar(255);not null" json:"scryfall_id"`
	OracleID   string `gorm:"index;type:varchar(255)" json:"oracle_id"` // Can be empty for tokens/emblems
	RawJSON    string `gorm:"type:text;not null" json:"-"`              // Don't expose in API

	// Sync timestamps used by IncrementalSyncService to diff against /cards/manifest.
	// Pre-upgrade rows default to "" to avoid a slow table-wide backfill on startup;
	// the first post-upgrade incremental sync populates them via a one-time full
	// bulk import fallback.
	ImageUpdatedAt string `gorm:"type:varchar(64);not null;default:''" json:"-"`
	DataUpdatedAt  string `gorm:"type:varchar(64);not null;default:''" json:"-"`

	// Generated columns (created via migration, not by GORM)
	// These are read-only and populated by SQLite from RawJSON
	// Use "-" tag to exclude from AutoMigrate entirely
	Name    string `gorm:"-" json:"name"`
	SetCode string `gorm:"-" json:"set_code"`
}

// TableName specifies the table name for the Card model
func (Card) TableName() string {
	return "cards"
}

// Validate a card is a valid record:
func (c *Card) ValidateCard(tx *gorm.DB) error {
	if c.ScryfallID == "" {
		return errors.New("scryfall_id cannot be empty")
	}
	// OracleID can be empty for some card types (tokens, emblems, etc.)
	if c.RawJSON == "" {
		return errors.New("raw_json cannot be empty")
	}
	return nil
}

// BeforeCreate validates the card before creation
func (c *Card) BeforeCreate(tx *gorm.DB) error {
	return c.ValidateCard(tx)
}

// BeforeUpdate validates the card before update
func (c *Card) BeforeUpdate(tx *gorm.DB) error {
	return c.ValidateCard(tx)
}

// ToScryfallCard unmarshals the RawJSON into a scryfall.Card struct.
// Applies cleanRawJSON to handle cards imported before date normalization was added.
func (c *Card) ToScryfallCard() (scryfall.Card, error) {
	var card scryfall.Card
	if err := json.Unmarshal([]byte(cleanRawJSON(c.RawJSON)), &card); err != nil {
		return scryfall.Card{}, err
	}
	return card, nil
}

// FromScryfallCard creates a Card from a scryfall.Card.
// Date fields are cleaned at import time so ToScryfallCard can do a single unmarshal.
func FromScryfallCard(scryfallCard scryfall.Card) (*Card, error) {
	rawJSON, err := json.Marshal(scryfallCard)
	if err != nil {
		return nil, err
	}

	imageUpdatedAt := ""
	if scryfallCard.ImageUpdatedAt != nil && !scryfallCard.ImageUpdatedAt.IsZero() {
		imageUpdatedAt = scryfallCard.ImageUpdatedAt.UTC().Format(time.RFC3339)
	}

	return &Card{
		ScryfallID:     scryfallCard.ID,
		OracleID:       scryfallCard.OracleID,
		RawJSON:        cleanRawJSON(string(rawJSON)),
		ImageUpdatedAt: imageUpdatedAt,
	}, nil
}

// CardSyncState holds the locally-stored timestamps used to diff against
// Scryfall's /cards/manifest endpoint without loading RawJSON.
type CardSyncState struct {
	ImageUpdatedAt string
	DataUpdatedAt  string
}

// GetCardSyncState returns a map of ScryfallID -> CardSyncState for every card
// in the local database, backed by idx_cards_sync_state.
func GetCardSyncState(ctx context.Context, db *gorm.DB) (map[string]CardSyncState, error) {
	rows, err := db.WithContext(ctx).Table("cards").Select("scryfall_id, image_updated_at, data_updated_at").Rows()
	if err != nil {
		return nil, fmt.Errorf("querying card sync state: %w", err)
	}
	defer func() { _ = rows.Close() }() // iteration errors are reported by rows.Err

	state := make(map[string]CardSyncState)
	for rows.Next() {
		var id, imgUpdated, dataUpdated string
		if err := rows.Scan(&id, &imgUpdated, &dataUpdated); err != nil {
			return nil, fmt.Errorf("scanning card sync state: %w", err)
		}
		state[id] = CardSyncState{
			ImageUpdatedAt: imgUpdated,
			DataUpdatedAt:  dataUpdated,
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating card sync state: %w", err)
	}

	return state, nil
}

// GetCardsByIDs fetches multiple cards by their Scryfall IDs and returns them as a map
func GetCardsByIDs(db *gorm.DB, scryfallIDs []string) (map[string]Card, error) {
	if len(scryfallIDs) == 0 {
		return make(map[string]Card), nil
	}

	var cards []Card
	if err := db.Where("scryfall_id IN ?", scryfallIDs).Find(&cards).Error; err != nil {
		return nil, fmt.Errorf("fetching cards by IDs: %w", err)
	}

	cardMap := make(map[string]Card, len(cards))
	for _, card := range cards {
		cardMap[card.ScryfallID] = card
	}
	return cardMap, nil
}

// PrintKey identifies a printing by its set code and collector number, which a
// card shares across all of its language variants.
type PrintKey struct {
	SetCode         string
	CollectorNumber string
}

// String returns the map key form "set|collector_number".
func (k PrintKey) String() string {
	return k.SetCode + "|" + k.CollectorNumber
}

// GetEnglishPricesByPrint returns English-printing prices keyed by
// "set|collector_number" for the requested prints. Scryfall populates prices
// only on the English printing of each set + collector number; non-English
// printings carry empty prices, so callers use this to back-fill them.
//
// Prices are read with json_extract (COALESCE'd to "") to avoid unmarshaling
// full card JSON. The query is backed by idx_cards_print_lookup.
func GetEnglishPricesByPrint(db *gorm.DB, keys []PrintKey) (map[string]scryfall.Prices, error) {
	result := make(map[string]scryfall.Prices)
	if len(keys) == 0 {
		return result, nil
	}

	// Dedupe input pairs for the IN clause.
	seen := make(map[string]bool, len(keys))
	pairs := make([][]any, 0, len(keys))
	for _, k := range keys {
		if seen[k.String()] {
			continue
		}
		seen[k.String()] = true
		pairs = append(pairs, []any{k.SetCode, k.CollectorNumber})
	}

	type priceRow struct {
		SetCode         string
		CollectorNumber string
		USD             string
		USDFoil         string
		USDEtched       string
		EUR             string
		EURFoil         string
		Tix             string
	}

	var rows []priceRow
	if err := db.Table("cards").
		Select(`set_code, collector_number,
			COALESCE(json_extract(raw_json, '$.prices.usd'), '') AS usd,
			COALESCE(json_extract(raw_json, '$.prices.usd_foil'), '') AS usd_foil,
			COALESCE(json_extract(raw_json, '$.prices.usd_etched'), '') AS usd_etched,
			COALESCE(json_extract(raw_json, '$.prices.eur'), '') AS eur,
			COALESCE(json_extract(raw_json, '$.prices.eur_foil'), '') AS eur_foil,
			COALESCE(json_extract(raw_json, '$.prices.tix'), '') AS tix`).
		Where("lang = ? AND (set_code, collector_number) IN ?", "en", pairs).
		Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("fetching english prices by print: %w", err)
	}

	for _, r := range rows {
		key := PrintKey{SetCode: r.SetCode, CollectorNumber: r.CollectorNumber}
		result[key.String()] = scryfall.Prices{
			USD:       r.USD,
			USDFoil:   r.USDFoil,
			USDEtched: r.USDEtched,
			EUR:       r.EUR,
			EURFoil:   r.EURFoil,
			Tix:       r.Tix,
		}
	}
	return result, nil
}

// GetScryfallCardsByPrints resolves printings by (set_code, collector_number) in
// the given language, returning parsed cards keyed by "set|collector_number".
//
// The collector number is matched literally against the stored value, so promo /
// stamp suffixes (e.g. "33p", "115s") — which Scryfall's cn: search normalises
// away, causing live lookups to miss — resolve correctly here. Set codes are
// lower-cased by the caller to match Scryfall's stored form. Backed by
// idx_cards_print_lookup.
func GetScryfallCardsByPrints(db *gorm.DB, keys []PrintKey, lang string) (map[string]scryfall.Card, error) {
	result := make(map[string]scryfall.Card)
	if len(keys) == 0 {
		return result, nil
	}
	if lang == "" {
		lang = "en"
	}

	// Dedupe input pairs for the IN clause.
	seen := make(map[string]bool, len(keys))
	pairs := make([][]any, 0, len(keys))
	for _, k := range keys {
		if seen[k.String()] {
			continue
		}
		seen[k.String()] = true
		pairs = append(pairs, []any{k.SetCode, k.CollectorNumber})
	}

	var cards []Card
	if err := db.Where("lang = ? AND (set_code, collector_number) IN ?", lang, pairs).
		Find(&cards).Error; err != nil {
		return nil, fmt.Errorf("fetching cards by print: %w", err)
	}

	for _, c := range cards {
		sc, err := c.ToScryfallCard()
		if err != nil {
			slog.Warn("failed to unmarshal card", "scryfall_id", c.ScryfallID, "error", err)
			continue
		}
		key := PrintKey{SetCode: sc.Set, CollectorNumber: sc.CollectorNumber}
		if _, ok := result[key.String()]; !ok {
			result[key.String()] = sc
		}
	}
	return result, nil
}

// preferredPrintingOrder ranks printings of one card from the most to the least
// "default" looking, approximating the printing Scryfall shows for a card
// rather than whichever row happens to come first. The query must alias cards
// as c and LEFT JOIN sets as s. Lower sorts first:
//
//  1. paper before digital-only printings
//  2. regular set types (core, expansion, masters, ...) before promo, box, The
//     List and other sets, and those before novelty sets (funny, memorabilia,
//     tokens, ...)
//  3. fewer special treatments: promo, full art, borderless, oversized,
//     promo_types such as boosterfun, and showcase/extended/inverted/etched frames
//  4. newest release first, then Scryfall ID so the choice is stable
//
// Frame effects that every printing of a card shares (legendary, miracle, ...)
// are deliberately not counted, so older printings without them aren't favoured.
const preferredPrintingOrder = `
	CASE WHEN COALESCE(json_extract(c.raw_json, '$.digital'), 0) THEN 1 ELSE 0 END,
	CASE
		-- Scryfall types The List as masters, but its reprints carry a stamp.
		WHEN json_extract(c.raw_json, '$.set') = 'plst' THEN 1
		WHEN s.set_type IN ('core', 'expansion', 'masters', 'draft_innovation', 'commander', 'starter') THEN 0
		WHEN s.set_type IN ('funny', 'memorabilia', 'token', 'minigame', 'alchemy', 'vanguard',
			'planechase', 'archenemy', 'treasure_chest') THEN 2
		ELSE 1
	END,
	COALESCE(json_extract(c.raw_json, '$.promo'), 0)
		+ COALESCE(json_extract(c.raw_json, '$.full_art'), 0)
		+ COALESCE(json_extract(c.raw_json, '$.oversized'), 0)
		+ (COALESCE(json_extract(c.raw_json, '$.border_color'), '') = 'borderless')
		+ (json_array_length(COALESCE(json_extract(c.raw_json, '$.promo_types'), '[]')) > 0)
		+ EXISTS (
			SELECT 1 FROM json_each(COALESCE(json_extract(c.raw_json, '$.frame_effects'), '[]'))
			WHERE value IN ('showcase', 'extendedart', 'inverted', 'etched', 'shatteredglass', 'textured', 'fullart')
		),
	json_extract(c.raw_json, '$.released_at') DESC,
	c.scryfall_id`

// firstCardPerPartition runs a window query that keeps the best-ranked card in
// each partition. where and args filter the cards (aliased c); orderPrefix and
// prefixArgs add ranking terms ahead of preferredPrintingOrder.
func firstCardPerPartition(db *gorm.DB, partitionBy, orderPrefix string, prefixArgs []any, where string, args ...any) ([]Card, error) {
	query := `
		SELECT scryfall_id, oracle_id, raw_json FROM (
			SELECT c.scryfall_id, c.oracle_id, c.raw_json,
				ROW_NUMBER() OVER (PARTITION BY ` + partitionBy + ` ORDER BY ` + orderPrefix + preferredPrintingOrder + `) AS rn
			FROM cards c
			LEFT JOIN sets s ON s.code = json_extract(c.raw_json, '$.set')
			WHERE ` + where + `
		) WHERE rn = 1`

	var cards []Card
	if err := db.Raw(query, append(prefixArgs, args...)...).Scan(&cards).Error; err != nil {
		return nil, err
	}
	return cards, nil
}

// GetScryfallCardsByNames resolves cards by exact name in the given language,
// returning one representative printing per name keyed by the lower-cased name.
// The representative is the most "default" printing (see preferredPrintingOrder).
// Names that do not match exactly (e.g. double-faced front names, or differing
// case/punctuation) are simply absent, so callers fall back to Scryfall for those.
func GetScryfallCardsByNames(db *gorm.DB, names []string, lang string) (map[string]scryfall.Card, error) {
	result := make(map[string]scryfall.Card)
	if len(names) == 0 {
		return result, nil
	}
	if lang == "" {
		lang = "en"
	}

	cards, err := firstCardPerPartition(db, "c.name", "", nil, "c.lang = ? AND c.name IN ?", lang, names)
	if err != nil {
		return nil, fmt.Errorf("fetching cards by name: %w", err)
	}

	for _, c := range cards {
		sc, err := c.ToScryfallCard()
		if err != nil {
			slog.Warn("failed to unmarshal card", "scryfall_id", c.ScryfallID, "error", err)
			continue
		}
		result[strings.ToLower(sc.Name)] = sc
	}
	return result, nil
}

// GetPreferredCardsByOracle returns one printing per Oracle ID, for showing a
// card that isn't pinned to a printing (e.g. an "any printing" deck item).
// When preferOwned is set, printings with inventory come first. Then printings
// in lang come first, then English, then preferredPrintingOrder decides.
func GetPreferredCardsByOracle(db *gorm.DB, oracleIDs []string, lang string, preferOwned bool) (map[string]scryfall.Card, error) {
	result := make(map[string]scryfall.Card, len(oracleIDs))
	if len(oracleIDs) == 0 {
		return result, nil
	}
	if lang == "" {
		lang = "en"
	}

	orderPrefix := ""
	if preferOwned {
		orderPrefix = `CASE WHEN EXISTS (
			SELECT 1 FROM inventories i WHERE i.scryfall_id = c.scryfall_id AND i.quantity > 0
		) THEN 0 ELSE 1 END, `
	}
	orderPrefix += `CASE json_extract(c.raw_json, '$.lang') WHEN ? THEN 0 WHEN 'en' THEN 1 ELSE 2 END, `

	cards, err := firstCardPerPartition(db, "c.oracle_id", orderPrefix, []any{lang}, "c.oracle_id IN ?", oracleIDs)
	if err != nil {
		return nil, fmt.Errorf("fetching preferred printings: %w", err)
	}

	for _, c := range cards {
		sc, err := c.ToScryfallCard()
		if err != nil {
			slog.Warn("failed to unmarshal card", "scryfall_id", c.ScryfallID, "error", err)
			continue
		}
		result[c.OracleID] = sc
	}
	return result, nil
}

// GetAnyCardsByOracle returns one arbitrary printing per Oracle ID, for
// Oracle-level data that is the same on every printing: legalities, English
// name, type line, rules text, keywords and color identity. Unlike
// GetPreferredCardsByOracle it does not rank printings, so it reads a single
// row per Oracle (found through the oracle_id index) instead of every printing.
func GetAnyCardsByOracle(db *gorm.DB, oracleIDs []string) (map[string]scryfall.Card, error) {
	result := make(map[string]scryfall.Card, len(oracleIDs))
	if len(oracleIDs) == 0 {
		return result, nil
	}

	var cards []Card
	if err := db.Raw(`
		SELECT scryfall_id, oracle_id, raw_json FROM cards
		WHERE rowid IN (SELECT MIN(rowid) FROM cards WHERE oracle_id IN ? GROUP BY oracle_id)`,
		oracleIDs).Scan(&cards).Error; err != nil {
		return nil, fmt.Errorf("fetching cards by oracle: %w", err)
	}

	for _, c := range cards {
		sc, err := c.ToScryfallCard()
		if err != nil {
			slog.Warn("failed to unmarshal card", "scryfall_id", c.ScryfallID, "error", err)
			continue
		}
		result[c.OracleID] = sc
	}
	return result, nil
}

// GetScryfallCardsByIDs fetches cards by their Scryfall IDs, unmarshals them,
// and returns a map of Scryfall ID to parsed scryfall.Card.
// Cards that fail to unmarshal are logged and skipped.
func GetScryfallCardsByIDs(db *gorm.DB, scryfallIDs []string) (map[string]scryfall.Card, error) {
	cardMap, err := GetCardsByIDs(db, scryfallIDs)
	if err != nil {
		return nil, err
	}

	result := make(map[string]scryfall.Card, len(cardMap))
	for id, card := range cardMap {
		scryfallCard, err := card.ToScryfallCard()
		if err != nil {
			slog.Warn("failed to unmarshal card", "scryfall_id", id, "error", err)
			continue
		}
		result[id] = scryfallCard
	}
	return result, nil
}
