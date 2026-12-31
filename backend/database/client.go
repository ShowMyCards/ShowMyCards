// Package database provides database connection and migration management for SQLite.
// It handles database lifecycle, custom migrations, and GORM configuration.
package database

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"backend/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Client holds the database connection
type Client struct {
	DB *gorm.DB
}

// sqliteParams are appended to the database DSN. WAL journaling makes hot
// backups safe — a copy of the main file can't capture a torn write — and is
// persistent once set; the mattn driver also lowers synchronous to NORMAL when
// WAL is requested. busy_timeout makes a writer wait briefly for a lock (e.g.
// during an external `sqlite3 .backup`) instead of failing with SQLITE_BUSY.
const sqliteParams = "?_journal_mode=WAL&_busy_timeout=5000"

// NewClient creates a new database client
func NewClient(dbPath string) (*Client, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// Connect to database with silent logger (only logs errors)
	db, err := gorm.Open(sqlite.Open(dbPath+sqliteParams), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Error),
		// Translate driver errors into GORM sentinels (e.g. gorm.ErrDuplicatedKey)
		// so handlers can detect constraint violations without string matching.
		TranslateError: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	// SQLite only supports one writer at a time
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Verify WAL mode took effect; warn loudly if not (e.g. on NFS volumes,
	// where SQLite silently falls back to a rollback journal).
	var journalMode string
	if err := db.Raw("PRAGMA journal_mode").Scan(&journalMode).Error; err != nil {
		_ = sqlDB.Close() // the original error is the one worth reporting
		return nil, fmt.Errorf("failed to read journal mode: %w", err)
	}
	if !strings.EqualFold(journalMode, "wal") {
		slog.Warn("SQLite is not in WAL mode; hot backups may capture a torn write", "journal_mode", journalMode)
	}

	// Run migrations
	if err := migrate(db); err != nil {
		_ = sqlDB.Close() // the original error is the one worth reporting
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	slog.Info("connected to database", "path", dbPath, "journal_mode", journalMode)
	return &Client{DB: db}, nil
}

// Close closes the database connection
func (c *Client) Close() error {
	sqlDB, err := c.DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}

	return sqlDB.Close()
}

// migrate runs database migrations
func migrate(db *gorm.DB) error {
	// Run auto-migrations for all models
	if err := db.AutoMigrate(
		&models.StorageLocation{},
		&models.SortingRule{},
		&models.Inventory{},
		&models.List{},
		&models.ListItem{},
		&models.Deck{},
		&models.DeckItem{},
		&models.Setting{},
		&models.Job{},
		&models.Card{},
		&models.Set{},
		&models.Symbol{},
	); err != nil {
		return fmt.Errorf("auto-migrate failed: %w", err)
	}

	if err := backfillStorageSortOrder(db); err != nil {
		return err
	}

	if err := renameSettingKeys(db); err != nil {
		return err
	}

	// Run custom migrations for features not supported by AutoMigrate
	if err := customMigrations(db); err != nil {
		return err
	}

	return nil
}

// tableColumns returns a set of column names for the given table.
// The table parameter must be a trusted constant — PRAGMA does not support parameterised queries.
func tableColumns(db *gorm.DB, table string) (map[string]bool, error) {
	type columnInfo struct {
		Name string `gorm:"column:name"`
	}
	var cols []columnInfo
	if err := db.Raw("PRAGMA table_xinfo(" + table + ")").Scan(&cols).Error; err != nil {
		return nil, fmt.Errorf("failed to read columns for table %s: %w", table, err)
	}
	m := make(map[string]bool, len(cols))
	for _, c := range cols {
		m[c.Name] = true
	}
	return m, nil
}

// backfillStorageSortOrder assigns deterministic alphabetical sort_order values
// (1..N, case-insensitive, tie-breaking by ID) to any existing storage_locations
// that still have sort_order <= 0. Once populated, restarts are no-ops so
// manual ordering is preserved.
func backfillStorageSortOrder(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var uninitialized []models.StorageLocation
		if err := tx.Where("sort_order <= 0").
			Order("name COLLATE NOCASE ASC, id ASC").
			Find(&uninitialized).Error; err != nil {
			return fmt.Errorf("failed to query storage locations for sort_order backfill: %w", err)
		}
		if len(uninitialized) == 0 {
			return nil
		}

		maxSortOrder, err := models.MaxStorageSortOrder(tx)
		if err != nil {
			return fmt.Errorf("backfilling storage sort_order: %w", err)
		}

		for i, loc := range uninitialized {
			if err := tx.Model(&loc).Update("sort_order", maxSortOrder+i+1).Error; err != nil {
				return fmt.Errorf("failed to backfill sort_order for storage location %d: %w", loc.ID, err)
			}
		}
		return nil
	})
}

// settingKeyRenames maps legacy setting keys to the standardized
// <task>_enabled / _time / _last_run / _last_status convention.
var settingKeyRenames = []struct{ from, to string }{
	{"bulk_data_auto_update", "bulk_data_update_enabled"},
	{"bulk_data_last_update", "bulk_data_update_last_run"},
	{"bulk_data_last_update_status", "bulk_data_update_last_status"},
	{"set_data_auto_update", "set_data_update_enabled"},
	{"set_data_last_update", "set_data_update_last_run"},
	{"set_data_last_update_status", "set_data_update_last_status"},
	{"symbol_data_auto_update", "symbol_data_update_enabled"},
	{"symbol_data_last_update", "symbol_data_update_last_run"},
	{"symbol_data_last_update_status", "symbol_data_update_last_status"},
	{"backup_auto_create", "data_backup_enabled"},
	{"backup_create_time", "data_backup_time"},
	{"backup_retention_count", "data_backup_retention_count"},
	{"backup_last_run", "data_backup_last_run"},
	{"backup_last_run_status", "data_backup_last_status"},
}

// renameSettingKeys moves legacy setting keys to their standardized names.
// It is idempotent: a legacy row is renamed only when the new key does not
// already exist, and any leftover legacy row is then removed. It must run
// before SettingsService seeds defaults so user-configured values survive.
func renameSettingKeys(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		for _, r := range settingKeyRenames {
			if err := tx.Exec(
				"UPDATE settings SET key = ? WHERE key = ? AND NOT EXISTS (SELECT 1 FROM settings WHERE key = ?)",
				r.to, r.from, r.to,
			).Error; err != nil {
				return fmt.Errorf("renaming setting %s to %s: %w", r.from, r.to, err)
			}
			if err := tx.Exec("DELETE FROM settings WHERE key = ?", r.from).Error; err != nil {
				return fmt.Errorf("removing legacy setting %s: %w", r.from, err)
			}
		}
		return nil
	})
}

// customMigrations handles database-specific features like generated columns
func customMigrations(db *gorm.DB) error {
	// Drop legacy bulk_cards table if it exists
	if err := db.Exec("DROP TABLE IF EXISTS bulk_cards").Error; err != nil {
		return fmt.Errorf("failed to drop legacy bulk_cards table: %w", err)
	}

	// Check if cards table exists first
	var tableExists int64
	if err := db.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='cards'").Scan(&tableExists).Error; err != nil {
		return fmt.Errorf("failed to check cards table existence: %w", err)
	}
	if tableExists == 0 {
		// Table doesn't exist yet, skip (will be created by AutoMigrate)
		return nil
	}

	// Add generated columns if they don't already exist
	existingCols, err := tableColumns(db, "cards")
	if err != nil {
		return err
	}

	if !existingCols["name"] {
		if err := db.Exec(`
			ALTER TABLE cards ADD COLUMN name TEXT
			GENERATED ALWAYS AS (json_extract(raw_json, '$.name')) STORED
		`).Error; err != nil {
			return fmt.Errorf("failed to add name column: %w", err)
		}
	}

	if !existingCols["set_code"] {
		if err := db.Exec(`
			ALTER TABLE cards ADD COLUMN set_code TEXT
			GENERATED ALWAYS AS (json_extract(raw_json, '$.set')) STORED
		`).Error; err != nil {
			return fmt.Errorf("failed to add set_code column: %w", err)
		}
	}

	// collector_number and lang back the English-price fallback: non-English
	// printings share a set + collector_number with the English printing but
	// Scryfall populates prices only on the English one (see GetEnglishPricesByPrint).
	// These are VIRTUAL (not STORED): SQLite rejects adding a STORED generated
	// column to an already-populated table, whereas a VIRTUAL one can be added
	// regardless of row count and can still be indexed (idx_cards_print_lookup).
	if !existingCols["collector_number"] {
		if err := db.Exec(`
			ALTER TABLE cards ADD COLUMN collector_number TEXT
			GENERATED ALWAYS AS (json_extract(raw_json, '$.collector_number')) VIRTUAL
		`).Error; err != nil {
			return fmt.Errorf("failed to add collector_number column: %w", err)
		}
	}

	if !existingCols["lang"] {
		if err := db.Exec(`
			ALTER TABLE cards ADD COLUMN lang TEXT
			GENERATED ALWAYS AS (json_extract(raw_json, '$.lang')) VIRTUAL
		`).Error; err != nil {
			return fmt.Errorf("failed to add lang column: %w", err)
		}
	}

	// Create indexes (IF NOT EXISTS is natively supported)
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_cards_name ON cards(name)").Error; err != nil {
		return fmt.Errorf("failed to create name index: %w", err)
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_cards_set_code ON cards(set_code)").Error; err != nil {
		return fmt.Errorf("failed to create set_code index: %w", err)
	}
	// Composite index for the English-price fallback lookup.
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_cards_print_lookup ON cards(set_code, collector_number, lang)").Error; err != nil {
		return fmt.Errorf("failed to create print lookup index: %w", err)
	}
	// Covering index for index-only incremental sync state scans.
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_cards_sync_state ON cards(scryfall_id, image_updated_at, data_updated_at)").Error; err != nil {
		return fmt.Errorf("failed to create card sync state index: %w", err)
	}

	return nil
}
