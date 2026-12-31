package database

import (
	"backend/models"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// closeClient closes the client, failing the test if the close errors.
func closeClient(t *testing.T, client *Client) {
	t.Helper()
	if err := client.Close(); err != nil {
		t.Errorf("failed to close client: %v", err)
	}
}

func TestNewClient_Success(t *testing.T) {
	// Create temporary database
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	client, err := NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer closeClient(t, client)

	// Verify client was created
	if client == nil {
		t.Fatal("expected client to be non-nil")
	}
	if client.DB == nil {
		t.Fatal("expected DB to be non-nil")
	}

	// Verify database file was created
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Errorf("expected database file to exist at %s", dbPath)
	}
}

func TestNewClient_CreatesDirectory(t *testing.T) {
	// Create temporary parent directory
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "nested", "dir", "test.db")

	client, err := NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer closeClient(t, client)

	// Verify nested directory was created
	dir := filepath.Dir(dbPath)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Errorf("expected directory to exist at %s", dir)
	}
}

func TestNewClient_InMemoryDatabase(t *testing.T) {
	client, err := NewClient(":memory:")
	if err != nil {
		t.Fatalf("failed to create in-memory client: %v", err)
	}
	defer closeClient(t, client)

	// Verify client was created
	if client == nil {
		t.Fatal("expected client to be non-nil")
	}
	if client.DB == nil {
		t.Fatal("expected DB to be non-nil")
	}
}

func TestNewClient_RunsMigrations(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	client, err := NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer closeClient(t, client)

	// Verify all tables were created
	expectedTables := []string{
		"storage_locations",
		"sorting_rules",
		"inventories",
		"lists",
		"list_items",
		"settings",
		"jobs",
		"cards",
	}

	for _, tableName := range expectedTables {
		if !client.DB.Migrator().HasTable(tableName) {
			t.Errorf("expected table %s to exist", tableName)
		}
	}
}

func TestNewClient_ConnectionPoolSettings(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	client, err := NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer closeClient(t, client)

	sqlDB, err := client.DB.DB()
	if err != nil {
		t.Fatalf("failed to get database instance: %v", err)
	}

	// Verify connection pool settings
	stats := sqlDB.Stats()
	if stats.MaxOpenConnections != 1 {
		t.Errorf("expected MaxOpenConnections to be 1, got %d", stats.MaxOpenConnections)
	}
}

func TestNewClient_WALMode(t *testing.T) {
	// WAL must be verified against a file-backed database; an in-memory
	// SQLite database only supports the MEMORY or OFF journal modes.
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	client, err := NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer closeClient(t, client)

	var journalMode string
	if err := client.DB.Raw("PRAGMA journal_mode").Scan(&journalMode).Error; err != nil {
		t.Fatalf("failed to read journal mode: %v", err)
	}
	if !strings.EqualFold(journalMode, "wal") {
		t.Errorf("expected journal_mode 'wal', got '%s'", journalMode)
	}
}

func TestClose_Success(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	client, err := NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	err = client.Close()
	if err != nil {
		t.Errorf("expected Close to succeed, got error: %v", err)
	}
}

func TestMigrate_AllModels(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	client, err := NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer closeClient(t, client)

	// Verify we can create records in each table
	tests := []struct {
		name  string
		model interface{}
	}{
		{"StorageLocation", &models.StorageLocation{Name: "Test Box", StorageType: models.Box}},
		{"SortingRule", &models.SortingRule{Name: "Test Rule", Expression: "true", Priority: 1, StorageLocationID: 1, Enabled: true}},
		{"Inventory", &models.Inventory{ScryfallID: "test-id", OracleID: "oracle-id", Treatment: "nonfoil", Quantity: 1}},
		{"List", &models.List{Name: "Test List"}},
		{"Setting", &models.Setting{Key: "test_key", Value: "test_value"}},
		{"Job", &models.Job{Type: models.JobTypeBulkDataImport, Status: models.JobStatusPending}},
		{"Card", &models.Card{ScryfallID: "card-id", OracleID: "oracle-id", RawJSON: `{"name":"Test Card","set":"tst"}`}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.DB.Create(tt.model)
			if result.Error != nil {
				t.Errorf("failed to create %s: %v", tt.name, result.Error)
			}
		})
	}
}

func TestCustomMigrations_GeneratedColumns(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	client, err := NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer closeClient(t, client)

	// Create a card with raw JSON
	card := &models.Card{
		ScryfallID: "test-id",
		OracleID:   "oracle-id",
		RawJSON:    `{"name": "Lightning Bolt", "set": "lea"}`,
	}

	if err := client.DB.Create(card).Error; err != nil {
		t.Fatalf("failed to create card: %v", err)
	}

	// Verify generated columns were populated using raw SQL
	// (GORM's Select("*") doesn't include gorm:"-" tagged fields)
	var name, setCode string
	err = client.DB.Raw("SELECT name, set_code FROM cards WHERE scryfall_id = ?", "test-id").Row().Scan(&name, &setCode)
	if err != nil {
		t.Fatalf("failed to query generated columns: %v", err)
	}

	// Generated columns should be automatically populated from JSON
	if name != "Lightning Bolt" {
		t.Errorf("expected name 'Lightning Bolt', got '%s'", name)
	}
	if setCode != "lea" {
		t.Errorf("expected set_code 'lea', got '%s'", setCode)
	}
}

func TestCustomMigrations_Indexes(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	client, err := NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer closeClient(t, client)

	// Verify indexes exist
	expectedIndexes := []string{
		"idx_cards_name",
		"idx_cards_set_code",
		"idx_cards_print_lookup",
		"idx_cards_sync_state",
	}

	for _, indexName := range expectedIndexes {
		var count int64
		client.DB.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name=?", indexName).Scan(&count)
		if count == 0 {
			t.Errorf("expected index %s to exist", indexName)
		}
	}

	cols, err := tableColumns(client.DB, "cards")
	if err != nil {
		t.Fatalf("tableColumns failed: %v", err)
	}
	for _, col := range []string{"image_updated_at", "data_updated_at"} {
		if !cols[col] {
			t.Errorf("expected column %s on cards table", col)
		}
	}
}

func TestCustomMigrations_DropsLegacyTable(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	// Create a client to set up the database
	client, err := NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	// Manually create legacy table
	if err := client.DB.Exec("CREATE TABLE IF NOT EXISTS bulk_cards (id INTEGER PRIMARY KEY)").Error; err != nil {
		t.Fatalf("failed to create legacy table: %v", err)
	}

	// Verify legacy table exists
	if !client.DB.Migrator().HasTable("bulk_cards") {
		t.Fatal("expected legacy table to exist before migration")
	}

	closeClient(t, client)

	// Run migrations again (simulating app restart)
	client, err = NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer closeClient(t, client)

	// Verify legacy table was dropped
	if client.DB.Migrator().HasTable("bulk_cards") {
		t.Error("expected legacy table to be dropped")
	}
}

func TestCustomMigrations_IdempotentColumnAddition(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	// Create initial client
	client, err := NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	closeClient(t, client)

	// Run migrations again (should not error)
	client, err = NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to run migrations second time: %v", err)
	}
	defer closeClient(t, client)

	// Verify columns still exist and work
	card := &models.Card{
		ScryfallID: "test-id",
		OracleID:   "oracle-id",
		RawJSON:    `{"name": "Test Card", "set": "tst"}`,
	}

	if err := client.DB.Create(card).Error; err != nil {
		t.Fatalf("failed to create card after re-migration: %v", err)
	}

	// Verify generated columns using raw SQL
	var name string
	err = client.DB.Raw("SELECT name FROM cards WHERE scryfall_id = ?", "test-id").Row().Scan(&name)
	if err != nil {
		t.Fatalf("failed to query generated column: %v", err)
	}

	if name != "Test Card" {
		t.Errorf("expected name 'Test Card', got '%s'", name)
	}
}

func TestMigrate_Relationships(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	client, err := NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer closeClient(t, client)

	// Create parent records
	storage := &models.StorageLocation{Name: "Test Box", StorageType: models.Box}
	if err := client.DB.Create(storage).Error; err != nil {
		t.Fatalf("failed to create storage: %v", err)
	}

	list := &models.List{Name: "Test List"}
	if err := client.DB.Create(list).Error; err != nil {
		t.Fatalf("failed to create list: %v", err)
	}

	// Create child records with foreign keys
	sortingRule := &models.SortingRule{
		Name:              "Test Rule",
		Expression:        "true",
		Priority:          1,
		StorageLocationID: storage.ID,
		Enabled:           true,
	}
	if err := client.DB.Create(sortingRule).Error; err != nil {
		t.Fatalf("failed to create sorting rule: %v", err)
	}

	inventory := &models.Inventory{
		ScryfallID:        "test-id",
		OracleID:          "oracle-id",
		Treatment:         "nonfoil",
		Quantity:          1,
		StorageLocationID: &storage.ID,
	}
	if err := client.DB.Create(inventory).Error; err != nil {
		t.Fatalf("failed to create inventory: %v", err)
	}

	listItem := &models.ListItem{
		ListID:            list.ID,
		ScryfallID:        "test-id",
		OracleID:          "oracle-id",
		Treatment:         "nonfoil",
		DesiredQuantity:   4,
		CollectedQuantity: 1,
	}
	if err := client.DB.Create(listItem).Error; err != nil {
		t.Fatalf("failed to create list item: %v", err)
	}

	// Verify relationships work via preloading
	var loadedRule models.SortingRule
	if err := client.DB.Preload("StorageLocation").First(&loadedRule, sortingRule.ID).Error; err != nil {
		t.Fatalf("failed to preload sorting rule: %v", err)
	}
	if loadedRule.StorageLocation.Name != "Test Box" {
		t.Errorf("expected storage location name 'Test Box', got '%s'", loadedRule.StorageLocation.Name)
	}

	var loadedInventory models.Inventory
	if err := client.DB.Preload("StorageLocation").First(&loadedInventory, inventory.ID).Error; err != nil {
		t.Fatalf("failed to preload inventory: %v", err)
	}
	if loadedInventory.StorageLocation.Name != "Test Box" {
		t.Errorf("expected storage location name 'Test Box', got '%s'", loadedInventory.StorageLocation.Name)
	}

	var loadedList models.List
	if err := client.DB.Preload("Items").First(&loadedList, list.ID).Error; err != nil {
		t.Fatalf("failed to preload list: %v", err)
	}
	if len(loadedList.Items) != 1 {
		t.Errorf("expected 1 list item, got %d", len(loadedList.Items))
	}
}

func TestMigrate_CascadeDeletes(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	client, err := NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer closeClient(t, client)

	// Enable foreign key constraints (required for ON DELETE CASCADE to work)
	if err := client.DB.Exec("PRAGMA foreign_keys = ON").Error; err != nil {
		t.Fatalf("failed to enable foreign keys: %v", err)
	}

	// Create list with items
	list := &models.List{Name: "Test List"}
	if err := client.DB.Create(list).Error; err != nil {
		t.Fatalf("failed to create list: %v", err)
	}

	listItem := &models.ListItem{
		ListID:            list.ID,
		ScryfallID:        "test-id",
		OracleID:          "oracle-id",
		Treatment:         "nonfoil",
		DesiredQuantity:   4,
		CollectedQuantity: 1,
	}
	if err := client.DB.Create(listItem).Error; err != nil {
		t.Fatalf("failed to create list item: %v", err)
	}

	// Delete list (should cascade delete items)
	// Note: Need to use Select(clause.Associations) for cascade to work with GORM
	if err := client.DB.Select("Items").Delete(list).Error; err != nil {
		t.Fatalf("failed to delete list: %v", err)
	}

	// Verify list was deleted
	var deletedList models.List
	err = client.DB.First(&deletedList, list.ID).Error
	if err == nil {
		t.Error("expected list to be deleted")
	}

	// Verify list item was cascade deleted (via foreign key constraint)
	var count int64
	client.DB.Model(&models.ListItem{}).Where("list_id = ?", list.ID).Count(&count)
	if count != 0 {
		t.Errorf("expected list items to be cascade deleted, found %d", count)
	}
}

func TestMigrate_SetNullDeletes(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	client, err := NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer closeClient(t, client)

	// Enable foreign key constraints (required for ON DELETE SET NULL to work)
	if err := client.DB.Exec("PRAGMA foreign_keys = ON").Error; err != nil {
		t.Fatalf("failed to enable foreign keys: %v", err)
	}

	// Create storage with inventory
	storage := &models.StorageLocation{Name: "Test Box", StorageType: models.Box}
	if err := client.DB.Create(storage).Error; err != nil {
		t.Fatalf("failed to create storage: %v", err)
	}

	inventory := &models.Inventory{
		ScryfallID:        "test-id",
		OracleID:          "oracle-id",
		Treatment:         "nonfoil",
		Quantity:          1,
		StorageLocationID: &storage.ID,
	}
	if err := client.DB.Create(inventory).Error; err != nil {
		t.Fatalf("failed to create inventory: %v", err)
	}

	// Delete storage (should set inventory.storage_location_id to NULL via foreign key constraint)
	if err := client.DB.Delete(storage).Error; err != nil {
		t.Fatalf("failed to delete storage: %v", err)
	}

	// Verify storage was deleted
	var deletedStorage models.StorageLocation
	err = client.DB.First(&deletedStorage, storage.ID).Error
	if err == nil {
		t.Error("expected storage to be deleted")
	}

	// Verify inventory still exists but storage_location_id is NULL (via ON DELETE SET NULL)
	var loadedInventory models.Inventory
	if err := client.DB.First(&loadedInventory, inventory.ID).Error; err != nil {
		t.Fatalf("failed to retrieve inventory: %v", err)
	}
	if loadedInventory.StorageLocationID != nil {
		t.Errorf("expected storage_location_id to be NULL after storage deletion, got %v", *loadedInventory.StorageLocationID)
	}
}

// Deck extras are reclassified only after a Scryfall bulk import, never at
// startup: reopening a database with a token still in the main zone leaves it
// there.
func TestNewClient_StartupDoesNotReclassifyDeckExtras(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")

	client, err := NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	token := &models.Card{
		ScryfallID: "rabbit-1",
		OracleID:   "oracle-rabbit",
		RawJSON:    `{"id":"rabbit-1","oracle_id":"oracle-rabbit","name":"Rabbit","set":"tblb","lang":"en","layout":"token","type_line":"Token Creature — Rabbit"}`,
	}
	deck := &models.Deck{Name: "Rabbits"}
	if err := client.DB.Create(token).Error; err != nil {
		t.Fatalf("failed to create token card: %v", err)
	}
	if err := client.DB.Create(deck).Error; err != nil {
		t.Fatalf("failed to create deck: %v", err)
	}
	item := &models.DeckItem{DeckID: deck.ID, OracleID: "oracle-rabbit", ScryfallID: "rabbit-1", Zone: models.ZoneMain, DesiredQuantity: 1}
	if err := client.DB.Create(item).Error; err != nil {
		t.Fatalf("failed to create deck item: %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("failed to close client: %v", err)
	}

	client, err = NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to reopen client: %v", err)
	}
	defer func() { _ = client.Close() }()

	var got models.DeckItem
	if err := client.DB.First(&got, item.ID).Error; err != nil {
		t.Fatalf("failed to reload deck item: %v", err)
	}
	if got.Zone != models.ZoneMain {
		t.Errorf("zone after restart = %q, want %q", got.Zone, models.ZoneMain)
	}
}

func TestRenameSettingKeys(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	client, err := NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	// Simulate a pre-upgrade database: legacy keys with user values, plus one
	// legacy key whose new key already exists (new key must win).
	seed := []models.Setting{
		{Key: "bulk_data_auto_update", Value: "false"},
		{Key: "backup_create_time", Value: "04:15"},
		{Key: "backup_last_run_status", Value: "success"},
		{Key: "set_data_auto_update", Value: "false"},
		{Key: "set_data_update_enabled", Value: "true"},
	}
	if err := client.DB.Create(&seed).Error; err != nil {
		t.Fatalf("failed to seed legacy settings: %v", err)
	}
	closeClient(t, client)

	// Restart twice to prove idempotency.
	for range 2 {
		client, err = NewClient(dbPath)
		if err != nil {
			t.Fatalf("failed to re-run migrations: %v", err)
		}
		closeClient(t, client)
	}

	client, err = NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to open client: %v", err)
	}
	defer closeClient(t, client)

	tests := []struct {
		key  string
		want string
	}{
		{"bulk_data_update_enabled", "false"},
		{"data_backup_time", "04:15"},
		{"data_backup_last_status", "success"},
		{"set_data_update_enabled", "true"},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			var setting models.Setting
			if err := client.DB.Where("key = ?", tt.key).First(&setting).Error; err != nil {
				t.Fatalf("expected %s to exist: %v", tt.key, err)
			}
			if setting.Value != tt.want {
				t.Errorf("%s = %q, want %q", tt.key, setting.Value, tt.want)
			}
		})
	}

	var legacyCount int64
	legacy := []string{"bulk_data_auto_update", "backup_create_time", "backup_last_run_status", "set_data_auto_update"}
	if err := client.DB.Model(&models.Setting{}).Where("key IN ?", legacy).Count(&legacyCount).Error; err != nil {
		t.Fatalf("failed to count legacy keys: %v", err)
	}
	if legacyCount != 0 {
		t.Errorf("expected legacy keys to be removed, found %d", legacyCount)
	}
}

func TestMigrate_BackfillStorageSortOrder(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	client, err := NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	// Simulate pre-migration rows (sort_order = 0) inserted in non-alphabetical order,
	// including mixed casing and duplicate names to verify case-insensitive alphabetical
	// sorting with ID tie-breaking.
	seed := []models.StorageLocation{
		{Name: "zeta Box", StorageType: models.Box},
		{Name: "alpha Box", StorageType: models.Box},
		{Name: "Alpha Binder", StorageType: models.Binder},
		{Name: "Same", StorageType: models.Box},
		{Name: "Same", StorageType: models.Binder},
	}
	for i := range seed {
		if err := client.DB.Create(&seed[i]).Error; err != nil {
			t.Fatalf("failed to seed storage location %d: %v", i, err)
		}
		if err := client.DB.Model(&seed[i]).Update("sort_order", 0).Error; err != nil {
			t.Fatalf("failed to reset sort_order for %d: %v", i, err)
		}
	}
	if err := client.Close(); err != nil {
		t.Fatalf("failed to close client: %v", err)
	}

	// Reopen to trigger migrate() -> backfillStorageSortOrder()
	client, err = NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to reopen client: %v", err)
	}

	var ordered []models.StorageLocation
	if err := client.DB.Order("sort_order ASC, id ASC").Find(&ordered).Error; err != nil {
		t.Fatalf("failed to query storage locations: %v", err)
	}

	wantNames := []string{"Alpha Binder", "alpha Box", "Same", "Same", "zeta Box"}
	if len(ordered) != len(wantNames) {
		t.Fatalf("expected %d locations, got %d", len(wantNames), len(ordered))
	}
	for i, loc := range ordered {
		if loc.Name != wantNames[i] {
			t.Errorf("position %d: got %q, want %q", i, loc.Name, wantNames[i])
		}
		if loc.SortOrder != i+1 {
			t.Errorf("position %d (%q): got sort_order %d, want %d", i, loc.Name, loc.SortOrder, i+1)
		}
	}
	// Tie-break check for identical names
	if ordered[2].ID > ordered[3].ID {
		t.Errorf("expected identical names to tie-break by ID ascending, got %d before %d", ordered[2].ID, ordered[3].ID)
	}

	// Apply a manual reorder and verify reopening does not overwrite it.
	if err := client.DB.Model(&ordered[4]).Update("sort_order", 1).Error; err != nil {
		t.Fatalf("failed to update sort_order: %v", err)
	}
	if err := client.DB.Model(&ordered[0]).Update("sort_order", 5).Error; err != nil {
		t.Fatalf("failed to update sort_order: %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("failed to close client: %v", err)
	}

	client, err = NewClient(dbPath)
	if err != nil {
		t.Fatalf("failed to reopen client second time: %v", err)
	}
	defer closeClient(t, client)

	var afterReopen []models.StorageLocation
	if err := client.DB.Order("sort_order ASC, id ASC").Find(&afterReopen).Error; err != nil {
		t.Fatalf("failed to query storage locations after reopen: %v", err)
	}
	if afterReopen[0].Name != "zeta Box" || afterReopen[4].Name != "Alpha Binder" {
		t.Errorf("manual sort order was overwritten on reopen: got first=%q last=%q", afterReopen[0].Name, afterReopen[4].Name)
	}
}
