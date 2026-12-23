# ShowMyCards Backend

A Go-based REST API server for managing collectible card collections.

This is part of the ShowMyCards monorepo. For development setup, Docker deployment, and build commands, see [DEVELOPMENT.md](../DEVELOPMENT.md) in the project root.

## Technology Stack

- **Framework**: Fiber v3 (FastHTTP-based web framework)
- **Database**: SQLite with GORM ORM
- **Language**: Go 1.26+
- **Type Generation**: Tygo (Go structs → TypeScript)

## Directory Structure

```
ShowMyCards/
├── backend/                     # This directory - Go API server
│   ├── main.go                  # Application entry point, graceful shutdown handling
│   ├── api/                     # HTTP handlers
│   │   ├── bulk_data.go         # Bulk data import operations
│   │   ├── collection_search.go # Collection search (Scryfall syntax, local engine)
│   │   ├── dashboard.go         # Dashboard statistics
│   │   ├── health.go            # Health check endpoint
│   │   ├── inventory.go         # Inventory CRUD + batch operations + resort
│   │   ├── jobs.go              # Background job management
│   │   ├── lists.go             # List CRUD + enriched items with pricing
│   │   ├── scheduler.go         # Job scheduler operations
│   │   ├── search.go            # Scryfall card search with inventory data
│   │   ├── settings.go          # Application settings
│   │   ├── sorting_rules.go     # Sorting rule CRUD + evaluation endpoints
│   │   ├── storage.go           # Storage location CRUD + batch sort-order operations
│   │   └── *_test.go            # Test files for each handler
│   ├── database/                # Database layer
│   │   └── client.go            # SQLite connection and lifecycle, migrations
│   ├── models/                  # Domain models (single source of truth)
│   │   ├── base.go              # BaseModel with ID, timestamps
│   │   ├── card.go              # Card data from Scryfall (RawJSON storage)
│   │   ├── inventory.go         # Card inventory (ScryfallID, Treatment, Quantity, StorageLocation)
│   │   ├── job.go               # Background job tracking
│   │   ├── list.go              # User-defined card lists
│   │   ├── list_item.go         # Items within lists
│   │   ├── setting.go           # Application settings
│   │   ├── sorting_rule.go      # SortingRule for automated card sorting
│   │   └── storage.go           # StorageLocation, StorageType enum
│   ├── rules/                   # Rule evaluation engine
│   │   ├── converter.go         # Scryfall card to rule data conversion
│   │   ├── evaluator.go         # expr-lang based rule evaluator
│   │   └── evaluator_test.go    # Rule evaluation tests
│   ├── cardquery/               # Local Scryfall-syntax engine (parser, keywords, sort)
│   ├── cmd/querycompare/        # Manual tool: compare collection search with Scryfall
│   ├── scryfall/                # Scryfall API client
│   │   └── client.go            # HTTP client for Scryfall API
│   ├── server/                  # Server setup and routing
│   │   ├── server.go            # Fiber app initialization
│   │   ├── routes.go            # Health route registration
│   │   └── *_routes.go          # Feature-specific route registration
│   ├── services/                # Business logic services
│   │   ├── bulk_data.go         # Bulk data import service
│   │   ├── job.go               # Job processing service
│   │   ├── scheduler.go         # Scheduled task management
│   │   └── settings.go          # Settings service
│   ├── utils/                   # Utility functions
│   │   ├── errors.go            # Error handling helpers
│   │   ├── pagination.go        # Pagination utilities
│   │   └── validation.go        # Validation helpers
│   ├── data/                    # SQLite database files (gitignored)
│   └── tygo.yaml                # Type generation config for frontend
├── frontend/                    # SvelteKit web application
│   └── src/lib/types/           # Auto-generated TypeScript types
├── website/                     # Astro marketing site
├── docker/                      # Docker configurations
├── Makefile                     # Build commands
└── DEVELOPMENT.md               # Development setup guide
```

## Key Patterns

- **Dependency injection**: Database client passed to server constructor
- **GORM hooks**: Validation via `BeforeCreate`/`BeforeUpdate` on models
- **Graceful shutdown**: Signal handling for SIGINT/SIGTERM in main.go
- **Single source of truth**: Go structs define the data contract

## Code Reviews

All code reviews must follow BACKEND_REVIEW_STANDARDS.md. Do not flag items listed in the Won't Fix section. Stop the review when only CONSIDER-level findings remain.

## Commands

From the project root (`ShowMyCards/`):

```bash
make dev-backend     # Run backend dev server (port 3000)
make build-backend   # Build Go backend
make test-backend    # Run Go tests
make types           # Generate TypeScript types from Go models
```

From the backend directory:

```bash
go run .             # Run server (default port 3000)
PORT=8080 go run .   # Run on custom port
go test ./...        # Run tests
```

## Type Generation for Frontend

This backend uses [tygo](https://github.com/gzuidhof/tygo) to automatically generate TypeScript types for the frontend.

### Configuration

Type generation is configured in `tygo.yaml`:

```yaml
packages:
  - path: "backend/models"
    output_path: "../frontend/src/lib/types/models.ts"
    type_mappings:
      time.Time: "string"
      uint: "number"
      gorm.DeletedAt: "string | null"
    flatten_embed_structs: true

  - path: "backend/api"
    output_path: "../frontend/src/lib/types/api.ts"
    type_mappings:
      time.Time: "string"
      uint: "number"
      models.Inventory: 'import("./models").Inventory'
    flatten_embed_structs: true
```

### Adding Exported Types

1. **Add the `// tygo:export` comment** above any struct that should be exported to TypeScript:

```go
// tygo:export
type MyNewType struct {
    ID   uint   `json:"id"`
    Name string `json:"name"`
}
```

2. **Use JSON tags** - These determine the TypeScript field names:

```go
type Example struct {
    PublicField  string `json:"public_field"`  // Exported as public_field
    PrivateField string `json:"-"`              // Excluded from TypeScript
}
```

3. **Regenerate types** - Run `make types` from the project root

### Type Mappings

Go types are mapped to TypeScript as follows:

| Go Type                          | TypeScript Type        |
| -------------------------------- | ---------------------- |
| `string`                         | `string`               |
| `int`, `int64`, `uint`, `uint64` | `number`               |
| `bool`                           | `boolean`              |
| `time.Time`                      | `string` (ISO 8601)    |
| `*T` (pointer)                   | `T \| undefined`       |
| `[]T` (slice)                    | `T[]`                  |
| `map[K]V`                        | `{ [key: K]: V }`      |
| `models.X`                       | `import("./models").X` |

### Best Practices

1. **Always add `// tygo:export` comment** to types that should be generated
2. **Use JSON tags** - These determine the TypeScript field names
3. **Regenerate after changes** - Always regenerate types after modifying Go structs
4. **Consistent naming** - Use snake_case in JSON tags for consistency
5. **Cross-package references** - Use type_mappings for types from other packages (e.g., `models.Inventory`)

## API Endpoints

### Health

- `GET /api/health` - Returns `{"status": "OK"}`

### Dashboard

- `GET /api/dashboard` - Aggregated dashboard payload (`DashboardResponse`):
  headline stats, attention items (unassigned cards, over-committed decks,
  failed backup), the top 5 decks and lists ranked by what needs action, the
  top 5 cards by unit price per currency, and backup/card-sync/price health
  derived from scheduler settings
- `GET /api/dashboard/stats` - Legacy flat statistics (`DashboardStats`)

### Storage Locations

- `GET /api/storage` - List storage locations (paginated, ordered by `sort_order` ascending, then `id`)
- `GET /api/storage/with-counts` - List all storage locations with card counts, item counts, and total values
- `GET /api/storage/:id` - Get single storage location
- `POST /api/storage` - Create storage location (appended with `sort_order = max + 1`)
- `PUT /api/storage/:id` - Update storage location
- `DELETE /api/storage/:id` - Delete storage location
- `POST /api/storage/batch/sort-order` - Batch update `sort_order` for multiple storage locations in a single transaction

### Inventory

- `GET /api/inventory` - List inventory items (paginated)
  - Query params: `scryfall_id`, `storage_location_id` (or "null" for unassigned)
- `GET /api/inventory/:id` - Get single inventory item with storage location
- `POST /api/inventory` - Create inventory item (auto-evaluates sorting rules if no storage location)
  - `unassigned: true` skips the sorting rules (400 together with `storage_location_id`)
  - `merge: true` adds the quantity to the oldest row of the same stack (printing,
    treatment, resolved location) and returns it with 200; without such a row it inserts (201)
- `PUT /api/inventory/:id` - Update inventory item (partial updates, `clear_storage` flag)
- `DELETE /api/inventory/:id` - Delete inventory item
- `POST /api/inventory/:id/split-move` - Move `quantity` copies of a stack to `storage_location_id`
  (absent = unassigned); the source stack and the destination stack each end up as a single row
- `GET /api/inventory/cards` - List inventory as enhanced card results with Scryfall data
  - Query params: `page`, `page_size`, `storage_location_id`
- `GET /api/inventory/by-oracle/:oracle_id` - Get all printings of a card by oracle ID
- `GET /api/inventory/search` - Search owned printings with Scryfall syntax, evaluated locally
  (package `cardquery`); every match in one response, newest first unless `order:`
  - Query params: `q`, `storage_location_id` (or "null" for unassigned; absent = everything)
  - Invalid or unsupported queries return 400 `{error, code, keyword}`
- `GET /api/inventory/auto-location` - Where the sorting rules would put a new copy (same code as
  Create); `{storage_location}` or null when the card is unknown or no rule matches; 500 on failure
  - Query params: `scryfall_id` (required), `treatment`
- `GET /api/inventory/availability/:oracle_id` - Copies of a card owned, decked and free for decks,
  plus free copies per owned printing (`printings`)
- `GET /api/inventory/unassigned/count` - Count inventory items without storage location
- `POST /api/inventory/batch/move` - Batch move items to a storage location
- `DELETE /api/inventory/batch` - Batch delete inventory items
- `POST /api/inventory/resort` - Re-evaluate items against sorting rules

### Lists

- `GET /api/lists` - List all card lists with summary statistics
- `GET /api/lists/:id` - Get single list
- `POST /api/lists` - Create new list
- `PUT /api/lists/:id` - Update list
- `DELETE /api/lists/:id` - Delete list (cascade deletes items)
- `GET /api/lists/:id/items` - List items with enriched card data and value calculations
  - Query params: `page`, `page_size`
- `POST /api/lists/:id/items` - Batch add items to list
- `PUT /api/lists/:id/items/:item_id` - Update list item (quantity tracking)
- `DELETE /api/lists/:id/items/:item_id` - Remove item from list

### Sorting Rules

- `GET /api/sorting-rules` - List sorting rules (paginated, ordered by priority)
  - Query params: `enabled=true|false` to filter by status
- `GET /api/sorting-rules/:id` - Get single sorting rule with storage location
- `POST /api/sorting-rules` - Create sorting rule
- `PUT /api/sorting-rules/:id` - Update sorting rule (partial updates supported)
- `DELETE /api/sorting-rules/:id` - Delete sorting rule
- `POST /api/sorting-rules/evaluate` - Evaluate card data against all enabled rules
- `POST /api/sorting-rules/validate` - Validate rule expression syntax

### Jobs

- `GET /api/jobs` - List background jobs (paginated)
  - Query params: `status` (filter by job status)
- `GET /api/jobs/:id` - Get single job details

### Banners

- `GET /api/banners` - List the UI banners that should currently be displayed.
  Derived on demand from job state (in-progress and failed Scryfall syncs);
  not persisted. See `services.BannerService`.

### Scheduler

- `GET /api/scheduler/tasks` - List every task registered in `services.Scheduler`
  (the registry is the single source of truth — registering a task surfaces it)
- `POST /api/scheduler/tasks/:name/run` - Start a task now, bypassing its
  enabled flag and time window. `202 {message, job_id}`; `404` for an unknown
  task; `409` if the task is already running (an in-progress Job of its type).

Each task's settings keys are derived from its `Name`: `<name>_enabled`,
`<name>_time` (`HH:MM`), `<name>_last_run` (RFC3339), `<name>_last_status`
(`in_progress` | `success` | `failed`), plus task-specific extras such as
`data_backup_retention_count` or `bulk_data_url` (declared as `Extras` on the task so the jobs
screen can edit them). New keys must be added to `defaultSettings()` in
`services/settings.go` (which also drives the whitelist). Legacy keys are
renamed on startup by `renameSettingKeys` in `database/client.go`.

### Settings

- `GET /api/settings` - Get application settings (whitelisted keys only)
- `PUT /api/settings` - Update application settings. Send only the keys you
  changed. Known keys are validated (`services.ValidateSetting`): `*_enabled`
  must be `true`/`false`, `*_time` must be `HH:MM`, `*_url` must be an
  absolute `http`/`https` URL, and integer settings must
  meet their minimum (`settingMinimums`). One invalid value rejects the whole
  request with `400`.

### Bulk Data

- `POST /api/bulk-data/import` - Alias of `POST /api/scheduler/tasks/bulk_data_update/run`
  (`/api/sets/import` and `/api/symbols/import` alias `set_data_update` and
  `symbol_data_update` the same way)

### Card Search

- `GET /api/search` - Search cards via Scryfall with inventory data
  - Query params: `q` (search query), `page` (default: 1), `lang` (a language code or `any`;
    default: the `scryfall_default_language` setting, unless `q` has a language clause)
  - Collection keywords (`finish:`, `qty`, `free`) return 400 `code: collection_only`
  - Returns enhanced results with inventory info (this printing, other printings) and deck
    availability (`deck`: owned, decked, free, and free copies per owned printing)
- `GET /api/cards/printings/:oracle_id` - Get all printings of a card (owned printings across all languages first, plus language-filtered Scryfall printings)
- `GET /api/cards/:id` - Get single card by Scryfall ID

## Domain Model

### BaseModel

All models inherit from BaseModel with:

- `ID` (uint, auto-increment primary key)
- `CreatedAt` (timestamp)
- `UpdatedAt` (timestamp)

### StorageType

Enum with values: `Box`, `Binder`

### StorageLocation

Represents where cards are stored.

- `Name` (string) - Name of the storage location
- `StorageType` (enum: Box, Binder) - Type of storage with database-level validation
- `SortOrder` (int, indexed) - Manual display order (`sort_order`; ascending with `id` tie-break, new locations append at `max + 1`, pre-migration rows with `sort_order <= 0` backfilled alphabetically on startup)

### Card

Represents Magic cards from Scryfall's bulk data.

- `ScryfallID` (string, primary key) - Unique Scryfall card identifier
- `OracleID` (string, indexed) - Oracle ID for card versions (can be empty for tokens)
- `RawJSON` (text) - Complete Scryfall card data as JSON (not exposed in API)
- `ImageUpdatedAt` (string, not exposed) - Last Scryfall image update timestamp used for incremental manifest sync
- `DataUpdatedAt` (string, not exposed) - Last Scryfall data update timestamp used for incremental manifest sync
- `Name` (string, generated column) - Card name extracted from JSON via SQLite
- `SetCode` (string, generated column) - Set code extracted from JSON via SQLite

**Storage Strategy:**

- Uses SQLite generated columns for frequently queried fields (name, set_code)
- Stores complete Scryfall JSON to avoid duplication and enable flexible queries
- Generated columns are indexed for performance

**Helper Methods:**

- `ToScryfallCard()` - Unmarshals RawJSON to scryfall.Card struct
- `FromScryfallCard()` - Creates Card from scryfall.Card

### Inventory

Represents cards in the collection.

- `ScryfallID` (string, indexed) - Scryfall card identifier for specific printing
- `OracleID` (string, indexed) - Oracle ID for grouping different printings
- `Treatment` (string) - Card treatment/finish (foil, nonfoil, etched, etc.)
- `Quantity` (int) - Number of copies (default: 1, validated >= 0)
- `StorageLocationID` (\*uint, nullable, indexed) - Optional storage location assignment
- `StorageLocation` (relationship) - Preloaded storage location (SET NULL on delete)

**Composite Index:** `idx_oracle_storage` on (oracle_id, storage_location_id) for efficient queries

### List

User-defined card lists (e.g., "Deck - Commander", "Wishlist").

- `Name` (string) - List name
- `Description` (string) - Optional description
- `Items` (relationship) - List items (cards in this list)

### ListItem

Individual cards within a list.

- `ListID` (uint, indexed) - Parent list
- `ScryfallID` (string) - Scryfall card identifier for specific printing
- `OracleID` (string, indexed) - Oracle ID for grouping printings
- `Treatment` (string) - Card treatment/finish
- `DesiredQuantity` (int) - Target number of copies (minimum: 1)
- `CollectedQuantity` (int) - Number of copies currently owned (default: 0)
- `List` (relationship) - Parent list (CASCADE on delete)

**Unique Constraint:** `idx_list_card_treatment` on (list_id, scryfall_id, treatment) prevents duplicates
**Validation:** collected_quantity cannot exceed desired_quantity

### SortingRule

Defines automated rules for sorting cards into storage locations.

- `Name` (string) - Human-readable rule name
- `Priority` (int) - Evaluation order (lower = higher priority)
- `Expression` (string) - expr-lang expression for matching cards
- `StorageLocationID` (uint) - Destination for matching cards
- `Enabled` (bool) - Whether rule is active (default: true)
- `StorageLocation` (relationship) - Preloaded destination location

**Rule Evaluation Engine:**

- Uses `expr-lang/expr` library for expression evaluation
- Rules evaluated sequentially by priority (ascending order)
- First matching rule wins
- Disabled rules are skipped
- Expression syntax: expr-lang (e.g., `prices.usd < 5.0`, `rarity == "mythic"`, `len(colors) > 2`)
- Expressions evaluated against Scryfall card data
- Validation endpoint available to test expressions before saving
- Evaluation endpoint returns matching storage location for given card data

### Job

Background job tracking for long-running operations.

- `Type` (string) - Job type: `bulk_data_import`, `incremental_card_sync`,
  `set_data_import`, `symbol_data_import`, `data_backup`, `job_cleanup`. Every
  scheduled task writes a Job record (its `JobType` in the scheduler registry).
- `Status` (string) - Current status (pending, in_progress, completed, failed, cancelled)
- `Error` (string) - Error message if failed
- `StartedAt` (\*time.Time) - When job started
- `CompletedAt` (\*time.Time) - When job finished
- `Metadata` (JSON) - Additional job-specific data

### Setting

Application settings and configuration.

- `Key` (string) - Setting key (unique)
- `Value` (string) - Setting value
- `Description` (string) - What this setting controls

## API Response Types

These types are exported to TypeScript via tygo and used in API responses.

### Search Types (`api/search.go`, `api/collection_search.go`)

- **CollectionSearchResponse** - Every owned printing matching a collection search (`data`, `total_cards`)
- **QueryErrorResponse** - A rejected query: `error` (one line for people), `code`, `keyword`
- **SearchResponse** - Paginated search results with `data`, `page`, `total_cards`, `has_more`
- **CardPrices** - Price data (usd, usd_foil, usd_etched, eur, eur_foil, tix)
- **CardResult** - Basic card data from Scryfall
- **CardInventoryData** - Inventory info with `this_printing`, `other_printings`, `total_quantity`
- **EnhancedCardResult** - CardResult + CardInventoryData for search results

### Inventory Types (`api/inventory.go`)

- **InventoryCard** - EnhancedCardResult + `deck` (DeckAvailability), the shape of search and collection-search results
- **DeckAvailability** - Copies owned, decked and free for decks, plus `printings` (free copies per owned printing)
- **InventoryCardsResponse** - Paginated card results with inventory data
- **ExistingPrintingInfo** - Info about a printing in inventory (scryfall_id, treatment, quantity, location)
- **ByOracleResponse** - All printings of a card by oracle ID with unique locations
- **AutoLocationResponse** - The storage location the sorting rules would pick (`storage_location` is
  untyped in the generated TypeScript: `tygo.yaml` has no mapping for `models.StorageLocation`)
- **SplitMoveRequest/Response** - Moving part of a stack
- **BatchMoveRequest/Response** - Batch move operations
- **BatchDeleteRequest/Response** - Batch delete operations
- **ResortRequest/ResortMovement/ResortResponse** - Re-sorting inventory against rules

### Storage Types (`api/storage.go`)

- **StorageLocationWithCount** - Storage location (including `sort_order`) with `card_count`, `item_count`, and `total_value`
- **BatchUpdateSortOrderItem/Request/Response** - Batch `sort_order` update operations

### Dashboard Types (`api/dashboard.go`)

- **DashboardResponse** - Aggregated payload: `stats`, `attention`, `decks`, `lists`, `top_cards_usd`, `top_cards_eur`, `health`
- **DashboardSummary** - Headline collection, deck, and list KPIs
- **DashboardAttention** - Actionable counts (unassigned cards, over-committed decks with `shared_deck_id` when exactly one, `backup_failed`)
- **DashboardDeckItem / DashboardListItem** - Ranked deck and list rows
- **DashboardTopCard** - Inventory printing+treatment group ranked by single-copy unit price
- **DashboardHealth / DashboardTaskHealth** - Backup, merged card sync (incremental + full), and price data freshness
- **DashboardStats** - Legacy flat statistics for `GET /api/dashboard/stats`

### List Types (`api/lists.go`)

- **ListSummary** - List with completion statistics (total items, wanted, collected, percentage)
- **EnrichedListItem** - List item with card data (name, set, rarity, price, finishes)
- **ListItemsResponse** - Paginated items with aggregate stats and value calculations
- **CreateListRequest/UpdateListRequest** - List CRUD operations
- **CreateListItemRequest/UpdateListItemRequest** - List item operations
- **CreateItemsBatchRequest** - Batch add items to list
