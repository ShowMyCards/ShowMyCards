// place files you want to import through the `#lib` alias in this folder.

export { BACKEND_URL } from './config';

// Constants
export { TIMEOUTS, SCRYFALL_LANGUAGES } from './constants';

// Stores
export { notifications } from './stores/notifications.svelte';
export { keyboard } from './stores/keyboard.svelte';
export type { CardActions } from './stores/keyboard.svelte';
export { selection } from './stores/selection.svelte';
export { currency } from './stores/currency.svelte';
export type { Currency } from './stores/currency.svelte';

// API Resources
export { inventoryApi } from './api/resources/inventory';
export { bannersApi } from './api/resources/banners';
export { settingsApi } from './api/resources/settings';
export { searchApi } from './api/resources/search';
export { dataApi } from './api/resources/data';
export { decksApi } from './api/resources/decks';

// Composables
export { useFormState } from './composables/useFormState.svelte';
export { usePolling } from './composables/usePolling.svelte';
export { useExpressionValidation } from './composables/useExpressionValidation.svelte';
export { useRuleCrud } from './composables/useRuleCrud.svelte';
export { useStorageReorder } from './composables/useStorageReorder.svelte';
export { usePersistedViewMode } from './composables/usePersistedViewMode.svelte';

// Components
export { default as CardResultCard } from './components/CardResultCard.svelte';
export { default as Lozenge } from './components/Lozenge.svelte';
export { default as Notification } from './components/Notification.svelte';
export { default as NotificationContainer } from './components/NotificationContainer.svelte';
export { default as Modal } from './components/Modal.svelte';
export { default as EmptyState } from './components/EmptyState.svelte';
export { default as Pagination } from './components/Pagination.svelte';
export { default as PageHeader } from './components/PageHeader.svelte';
export { default as StatsCard } from './components/StatsCard.svelte';
export { default as TableCard } from './components/TableCard.svelte';
export { default as FormField } from './components/FormField.svelte';
export { default as SettingRow } from './components/SettingRow.svelte';
export { default as SettingActions } from './components/SettingActions.svelte';
export { default as ExpressionHelper } from './components/ExpressionHelper.svelte';
export { default as ExpressionInput } from './components/ExpressionInput.svelte';
export { default as RuleFormModal } from './components/RuleFormModal.svelte';
export { default as RulesTable } from './components/RulesTable.svelte';
export { default as RuleTester } from './components/RuleTester.svelte';
export { default as SortableRuleRow } from './components/SortableRuleRow.svelte';
export { default as ScheduledTaskCard } from './components/ScheduledTaskCard.svelte';
export { default as JobDetailModal } from './components/JobDetailModal.svelte';
export { default as ListCard } from './components/ListCard.svelte';
export { default as DeckCard } from './components/DeckCard.svelte';
export { default as DeckView } from './components/DeckView.svelte';
export { default as DeckLegality } from './components/DeckLegality.svelte';
export { default as DeckCardActions } from './components/DeckCardActions.svelte';
export { default as DeckSharedCards } from './components/DeckSharedCards.svelte';
export { default as ManaCost } from './components/ManaCost.svelte';
export { default as DeckAddResultCard } from './components/DeckAddResultCard.svelte';
export { default as AddToDeckModal } from './components/AddToDeckModal.svelte';
export { default as CardListExportModal } from './components/CardListExportModal.svelte';
export { default as ListStatsBar } from './components/ListStatsBar.svelte';
export { default as ListCardGrid } from './components/ListCardGrid.svelte';
export { default as ListCardTable } from './components/ListCardTable.svelte';
export { default as ListSearchResults } from './components/ListSearchResults.svelte';
export { default as StorageLocationRow } from './components/StorageLocationRow.svelte';
export { default as StorageLocationDropdown } from './components/StorageLocationDropdown.svelte';
export { default as KeyboardShortcutsHelp } from './components/KeyboardShortcutsHelp.svelte';
export { default as BulkActionsBar } from './components/BulkActionsBar.svelte';
export { default as SplitMoveModal } from './components/SplitMoveModal.svelte';
export { default as InventoryBrowser } from './components/InventoryBrowser.svelte';
export { default as ResortModal } from './components/ResortModal.svelte';
export { default as PrintingConflictModal } from './components/PrintingConflictModal.svelte';
export { default as SearchBuilderModal } from './components/SearchBuilderModal.svelte';
export { default as SetCombobox } from './components/SetCombobox.svelte';
export { default as CardImage } from './components/CardImage.svelte';
export { default as CardPreview } from './components/CardPreview.svelte';
export { default as TreatmentBadge } from './components/TreatmentBadge.svelte';
// Banners is the layout-level banner host. The presentational Banner.svelte is
// not re-exported: its name would collide with the Banner type below, and only
// Banners (and a future component preview) need it.
export { default as Banners } from './components/Banners.svelte';

// Card Collection controls
export { default as ViewToggle } from './components/card-collection/controls/ViewToggle.svelte';
export { default as CardFilter } from './components/card-collection/controls/CardFilter.svelte';
export type { ViewMode } from './components/card-collection/types';

// Re-export generated types from Go backend models
export type { JobType, Banner } from './types/models';

export {
	JobStatusPending,
	JobStatusInProgress,
	JobStatusCompleted,
	JobStatusFailed,
	JobStatusCancelled
} from './types/models';

// Re-export runtime-accurate types (flattened BaseModel)
export type {
	RuntimeStorageLocation as StorageLocation,
	RuntimeInventory as Inventory,
	RuntimeSortingRule as SortingRule,
	ScryfallCard
} from './types/runtime';

// Re-export List types from models
export type { List } from './types/models';

// Re-export Deck types from models
export type { Deck, DeckZone } from './types/models';

// Re-export runtime-accurate API types
export type {
	SearchResponse,
	CardResult,
	CardPrices,
	EnhancedCardResult,
	EvaluateResponse,
	EvaluateRequest,
	StorageLocationWithCount,
	InventoryCardsResponse,
	InventoryCard
} from './types/api-runtime';

// Re-export list-related API types
export type {
	ListSummary,
	CreateListRequest,
	UpdateListRequest,
	EnrichedListItem,
	CreateListItemRequest,
	CreateItemsBatchRequest,
	UpdateListItemRequest
} from './types/api';

// Re-export deck-related API types
export type {
	DeckSummary,
	CreateDeckRequest,
	EnrichedDeckItem,
	DeckItemsResponse,
	CreateDeckItemRequest,
	DeckCardUsage,
	SharedCard,
	AllocationConflict,
	FormatLegality
} from './types/api';

// Re-export local card-resolution API types
export type { ResolveResult } from './types/api';

// Re-export scheduler and dashboard types from API
export type {
	ScheduledTaskInfo,
	DashboardSummary,
	DashboardAttention,
	DashboardDeckItem,
	DashboardListItem,
	DashboardTopCard,
	DashboardTaskHealth,
	DashboardHealth,
	DashboardResponse
} from './types/api';

// Re-export data import/export types
export type { ExportData, ImportResponse } from './types/api';

// Utilities
export {
	getCardTreatmentName,
	getAvailableTreatments,
	isFoilTreatment
} from './utils/card-treatment';
export { getDisplayName } from './utils/card-name';
export { sortCardsBySetAndCollector } from './utils/sort-cards';
export { compareStorageLocations } from './utils/sort-storage';
export { groupCardsByTreatment } from './utils/search-results';
export { audio } from './utils/audio';
export { getActionError } from './utils/form-actions';
export { scryfallImageUrl } from './utils/scryfall-image';
export { ZONE_LABELS, PICKABLE_ZONES, zonesLabel } from './utils/deck-zones';
export {
	formatDuration,
	jobProgress,
	jobTypeLabel,
	jobTypeLabels,
	parseJobMetadata,
	statusColor,
	statusText
} from './utils/jobs';
export type { JobRecord } from './utils/jobs';
export { deckExportLines, listExportLines } from './utils/card-list-export';
