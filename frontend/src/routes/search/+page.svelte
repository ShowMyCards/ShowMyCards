<script lang="ts">
	import { browser } from '$app/env';
	import { untrack } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import { deserialize } from '$app/forms';
	import { resolve } from '$app/paths';
	import { navigating } from '$app/state';
	import type { PageData, Snapshot } from './$types';
	import {
		CardResultCard,
		PageHeader,
		StatsCard,
		EmptyState,
		Notification,
		Pagination,
		ViewToggle,
		CardFilter,
		TreatmentBadge,
		isFoilTreatment,
		getCardTreatmentName,
		getDisplayName,
		notifications,
		searchApi,
		usePersistedViewMode,
		SCRYFALL_LANGUAGES,
		type EnhancedCardResult,
		type InventoryCard
	} from '#lib';
	import { Search, Lightbulb, SlidersHorizontal } from '@lucide/svelte';
	import SearchBuilderModal from '#lib/components/SearchBuilderModal.svelte';
	import SetIcon from '#lib/components/SetIcon.svelte';

	let { data }: { data: PageData } = $props();

	// The search runs in the page load, so "searching" means a navigation to
	// /search is in flight (form submit, suggestion click, back/forward).
	const searching = $derived(navigating.to?.url.pathname === resolve('search'));
	let showSearchBuilder = $state(false);
	const removedCardIds = new SvelteSet<string>();
	let cards = $state<InventoryCard[]>([]);
	let suggestions = $state<string[]>([]);
	let inputRef = $state<HTMLInputElement | null>(null);
	// do NOT switch to $derived — both are user-editable (bind:value / oninput)
	// and are only re-seeded from the URL when a new search result arrives.
	// `untrack` makes the "capture, don't subscribe" intent explicit.
	let selectedLang = $state(untrack(() => data.lang ?? data.defaultLanguage));
	let queryText = $state(untrack(() => data.search?.query ?? ''));

	// Detect a typed `l:<code>` / `lang:<value>` clause (with optional `-`/`!`
	// negation) so we can dim the dropdown and tell the user the typed clause
	// wins. Mirrors the backend's hasLanguageClause regex.
	const typedLangClause = $derived(queryText.match(/(?:^|\s)([-!]?(?:l|lang):\S+)/i)?.[1] ?? null);
	const hasTypedLanguage = $derived(typedLangClause !== null);

	// View mode state with localStorage persistence
	const view = usePersistedViewMode('smc-search-view-mode', 'grid');

	// Client-side filtering state
	let filterText = $state('');
	let collectionFilter = $state<'all' | 'collection' | 'not-in-collection' | 'available'>('all');
	const PAGE_SIZE = 24;
	let currentPage = $state(1);

	// Scryfall pages (175 cards each) loaded so far via "Load more".
	let loadedScryfallPage = $state(1);
	let hasMore = $state(false);
	let loadingMore = $state(false);

	function handleSearchChange(text: string) {
		filterText = text;
		currentPage = 1;
	}

	function handlePageChange(page: number) {
		currentPage = page;
	}

	// Sync local state from the URL-driven search result. Runs on mount and
	// whenever a navigation produces a new result (submit, back/forward
	// between two searches). A browser back/forward restores page/filter state
	// from `snapshot` after this has run.
	$effect(() => {
		const search = data.search;
		const lang = data.lang;
		untrack(() => {
			cards = search?.data?.data ?? [];
			loadedScryfallPage = search?.data?.page ?? 1;
			hasMore = search?.data?.has_more ?? false;
			loadingMore = false;
			removedCardIds.clear();
			currentPage = 1;
			queryText = search?.query ?? '';
			if (inputRef) inputRef.value = queryText;
			selectedLang = lang ?? data.defaultLanguage;
		});
	});

	/**
	 * Fetch the next Scryfall page for the current search and append it.
	 * One request per click keeps us well inside Scryfall's rate limit; the
	 * backend re-applies the default search and language, so we send the
	 * user's original query.
	 */
	async function loadMore() {
		const search = data.search;
		if (!search?.query || !hasMore || loadingMore) return;

		loadingMore = true;
		try {
			const next = await searchApi.cards({
				q: search.query,
				page: loadedScryfallPage + 1,
				lang: data.lang
			});
			// A new search replaced this one while the request was in flight.
			if (data.search !== search) return;

			const seen = new Set(cards.map((c) => c.id));
			cards = [...cards, ...next.data.filter((c) => !seen.has(c.id))];
			loadedScryfallPage = next.page;
			hasMore = next.has_more;
		} catch (error) {
			if (data.search === search) {
				notifications.error(
					`Failed to load more results: ${error instanceof Error ? error.message : 'unknown error'}`
				);
			}
		} finally {
			if (data.search === search) loadingMore = false;
		}
	}

	// Fetch suggestions when search returns no results
	$effect(() => {
		if (!browser) return;
		const search = data.search;
		if (search?.data?.data?.length === 0 && search.query) {
			fetchSuggestions(search.query);
		} else {
			suggestions = [];
		}
	});

	async function fetchSuggestions(query: string) {
		try {
			const formData = new FormData();
			formData.append('q', query);

			const response = await fetch('?/autocomplete', {
				method: 'POST',
				body: formData
			});

			const result = deserialize(await response.text());
			if (result.type === 'success' && result.data) {
				suggestions = (result.data as { suggestions: string[] }).suggestions || [];
			}
		} catch {
			suggestions = [];
		}
	}

	function searchSuggestion(suggestion: string) {
		if (inputRef) {
			inputRef.value = suggestion;
			inputRef.form?.requestSubmit();
		}
	}

	// Display search errors once per search result (browser only)
	let lastErroredSearch: PageData['search'] = null;
	$effect(() => {
		if (!browser) return;
		const search = data.search;
		if (search?.error && search !== lastErroredSearch) {
			lastErroredSearch = search;
			notifications.error(search.error);
		}
	});

	// Restore results page and filters on browser back/forward.
	export const snapshot: Snapshot<{
		currentPage: number;
		filterText: string;
		collectionFilter: typeof collectionFilter;
	}> = {
		capture: () => ({ currentPage, filterText, collectionFilter }),
		restore: (value) => {
			({ filterText, collectionFilter } = value);
			// Pages fetched with "Load more" aren't restored, so the saved page
			// may no longer exist.
			currentPage = Math.min(value.currentPage, totalFilteredPages);
		}
	};

	/**
	 * Filter cards by search text (name, set, treatment)
	 */
	function filterCards(cardsList: InventoryCard[]): InventoryCard[] {
		let filtered = cardsList.filter((c) => !removedCardIds.has(c.id));

		if (collectionFilter === 'collection') {
			filtered = filtered.filter((card) => card.inventory.total_quantity > 0);
		} else if (collectionFilter === 'not-in-collection') {
			filtered = filtered.filter((card) => card.inventory.total_quantity === 0);
		} else if (collectionFilter === 'available') {
			// At least one owned copy not committed to any deck (Oracle-level).
			filtered = filtered.filter((card) => card.deck.free > 0);
		}

		if (filterText.trim()) {
			const search = filterText.toLowerCase().trim();
			filtered = filtered.filter((card) => {
				const name = `${card.name ?? ''} ${card.printed_name ?? ''}`.toLowerCase();
				const setName = (card.set_name || '').toLowerCase();
				const treatmentName = getCardTreatmentName(
					card.finishes,
					card.frame_effects ?? [],
					card.finishes[0] || 'nonfoil',
					card.promo_types ?? []
				).toLowerCase();

				return name.includes(search) || setName.includes(search) || treatmentName.includes(search);
			});
		}

		return filtered;
	}

	// Filtered and paginated cards
	const filteredCards = $derived(filterCards(cards));
	const isFiltering = $derived(filterText.trim() !== '' || collectionFilter !== 'all');
	const totalFilteredPages = $derived(Math.ceil(filteredCards.length / PAGE_SIZE) || 1);
	const paginatedCards = $derived(
		filteredCards.slice((currentPage - 1) * PAGE_SIZE, currentPage * PAGE_SIZE)
	);

	function handleRemove(cardId: string) {
		removedCardIds.add(cardId);
	}

	/**
	 * Get the primary treatment for display in table view
	 */
	function getPrimaryTreatment(card: EnhancedCardResult): string {
		return card.finishes[0] || 'nonfoil';
	}
</script>

<svelte:head>
	<title>Search Cards - ShowMyCards</title>
</svelte:head>

<div class="container mx-auto px-4 py-8 max-w-7xl">
	<PageHeader
		title="Search Cards"
		description="Search Scryfall's database for Magic: The Gathering cards" />

	<div class="card bg-base-200 shadow-lg mb-6">
		<div class="card-body">
			<form method="GET" action={resolve('search')} data-sveltekit-keepfocus>
				<div class="flex flex-wrap gap-2">
					<input
						bind:this={inputRef}
						type="text"
						name="q"
						value={queryText}
						oninput={(e) => (queryText = e.currentTarget.value)}
						placeholder="Search for cards..."
						class="input input-bordered flex-1 min-w-[12rem]"
						required />
					<select
						name="lang"
						bind:value={selectedLang}
						disabled={hasTypedLanguage}
						aria-label="Search language"
						title="Language filter — appended as l:<code> to the search"
						class="select select-bordered"
						class:opacity-50={hasTypedLanguage}>
						{#each SCRYFALL_LANGUAGES as lang (lang.code)}
							<option value={lang.code}>{lang.name}</option>
						{/each}
					</select>
					<button type="submit" disabled={searching} class="btn btn-primary">
						{#if searching}
							<span class="loading loading-spinner loading-sm"></span>
							Searching...
						{:else}
							<Search class="w-4 h-4" />
							Search
						{/if}
					</button>
					<button
						type="button"
						class="btn btn-outline"
						title="Advanced"
						onclick={() => (showSearchBuilder = true)}
						><SlidersHorizontal class="w-4 h-4" /> Advanced</button>
				</div>
				{#if hasTypedLanguage}
					<p class="text-xs opacity-70 mt-2">
						Language filter <code class="font-mono">{typedLangClause}</code> in your query overrides the
						dropdown.
					</p>
				{/if}
			</form>
		</div>
	</div>

	{#if data.search?.data}
		{#if data.search.data.warnings?.length}
			<!-- Scryfall ignored part of the query (e.g. an impossible c:wc). -->
			<Notification type="warning">
				<ul>
					{#each data.search.data.warnings as warning (warning)}
						<li>{warning}</li>
					{/each}
				</ul>
			</Notification>
		{/if}

		<StatsCard
			stats={[
				{
					title: 'Results Found',
					value: data.search.data.total_cards || 0,
					description: hasMore ? `${cards.length} loaded` : 'All results loaded'
				},
				{
					title: 'Displaying',
					value: paginatedCards.length,
					description: isFiltering
						? `Cards on this page (${filteredCards.length} match filters)`
						: 'Cards on this page'
				}
			]}
			class="mb-6 w-full" />

		<!-- Filter bar -->
		<div class="flex flex-col gap-4 mb-4">
			<div class="flex flex-col sm:flex-row gap-4 items-start sm:items-center justify-between">
				<div class="flex flex-col sm:flex-row gap-2 items-start sm:items-center">
					<CardFilter
						searchText={filterText}
						onSearchChange={handleSearchChange}
						showStatusFilter={false}
						placeholder="Filter results by name, set, or treatment..." />
					<div class="join">
						<button
							class="btn btn-sm join-item {collectionFilter === 'all'
								? 'btn-neutral'
								: 'btn-ghost'}"
							onclick={() => {
								collectionFilter = 'all';
								currentPage = 1;
							}}>
							All results
						</button>
						<button
							class="btn btn-sm join-item {collectionFilter === 'collection'
								? 'btn-neutral'
								: 'btn-ghost'}"
							onclick={() => {
								collectionFilter = 'collection';
								currentPage = 1;
							}}>
							In collection
						</button>
						<button
							class="btn btn-sm join-item {collectionFilter === 'not-in-collection'
								? 'btn-neutral'
								: 'btn-ghost'}"
							onclick={() => {
								collectionFilter = 'not-in-collection';
								currentPage = 1;
							}}>
							Not in collection
						</button>
						<button
							class="btn btn-sm join-item {collectionFilter === 'available'
								? 'btn-neutral'
								: 'btn-ghost'}"
							title="Owned cards with at least one copy not committed to any deck"
							onclick={() => {
								collectionFilter = 'available';
								currentPage = 1;
							}}>
							Available for deck building
						</button>
					</div>
				</div>
				<ViewToggle viewMode={view.viewMode} onViewModeChange={view.setViewMode} />
			</div>
			{#if isFiltering || totalFilteredPages > 1}
				<div class="text-sm opacity-70">
					{#if isFiltering}
						Showing {filteredCards.length} of {cards.length} loaded cards
					{/if}
					{#if totalFilteredPages > 1}
						(page {currentPage} of {totalFilteredPages})
					{/if}
					{#if isFiltering && hasMore}
						— filters only apply to loaded results
					{/if}
				</div>
			{/if}
		</div>

		{#if cards.length > 0 && filteredCards.length === 0}
			<EmptyState message="No cards match your filter">
				<p class="text-sm opacity-70">Try adjusting your search criteria</p>
			</EmptyState>
		{:else if paginatedCards.length > 0}
			{#if view.viewMode === 'grid'}
				<!-- Grid View -->
				<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
					{#each paginatedCards as card (card.id)}
						<CardResultCard
							{card}
							deck={card.deck.owned > 0 ? card.deck : undefined}
							onremove={handleRemove}
							storageLocations={data.storageLocations} />
					{/each}
				</div>
			{:else}
				<!-- Table View -->
				<div class="overflow-x-auto">
					<table class="table table-zebra">
						<thead>
							<tr>
								<th>Card Name</th>
								<th>Set</th>
								<th>#</th>
								<th>Treatment(s)</th>
								<th>In Collection</th>
							</tr>
						</thead>
						<tbody>
							{#each paginatedCards as card (card.id)}
								{@const primaryTreatment = getPrimaryTreatment(card)}
								{@const isFoil = isFoilTreatment(primaryTreatment)}
								{@const totalQty = card.inventory.total_quantity}
								<tr class="hover:bg-base-300">
									<td>
										<a href={resolve(`cards/${card.id}`)} class="font-semibold hover:text-primary"
											>{getDisplayName(card)}</a>
									</td>
									<td>
										<div class="flex items-center gap-2">
											<SetIcon
												setCode={card.set_code}
												setName={card.set_name}
												rarity="common"
												{isFoil} />

											<span class="text-sm">{card.set_name}</span>
										</div>
									</td>
									<td>#{card.collector_number || '?'}</td>
									<td>
										<div class="flex flex-wrap gap-1">
											{#each card.finishes as finish (finish)}
												<TreatmentBadge
													treatment={finish}
													finishes={card.finishes}
													frameEffects={card.frame_effects ?? []}
													promoTypes={card.promo_types ?? []}
													size="xs" />
											{/each}
										</div>
									</td>
									<td>
										{#if totalQty > 0}
											<span class="badge badge-primary">{totalQty}</span>
										{:else}
											<span class="opacity-50">-</span>
										{/if}
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{/if}

			<!-- Pagination -->
			{#if totalFilteredPages > 1}
				<div class="mt-6">
					<Pagination
						{currentPage}
						totalPages={totalFilteredPages}
						onPageChange={handlePageChange} />
				</div>
			{/if}
		{:else}
			<EmptyState message="No cards found" />

			{#if suggestions.length > 0}
				<div class="mt-4 p-4 bg-base-200 rounded-lg">
					<div class="flex items-center gap-2 text-sm opacity-70 mb-3">
						<Lightbulb class="w-4 h-4" />
						<span>Did you mean:</span>
					</div>
					<div class="flex flex-wrap gap-2">
						{#each suggestions as suggestion (suggestion)}
							<button
								type="button"
								class="btn btn-sm btn-outline"
								onclick={() => searchSuggestion(suggestion)}>
								{suggestion}
							</button>
						{/each}
					</div>
				</div>
			{/if}
		{/if}

		{#if hasMore && cards.length > 0}
			<div class="mt-6 flex flex-col items-center gap-2">
				<button type="button" class="btn btn-outline" disabled={loadingMore} onclick={loadMore}>
					{#if loadingMore}
						<span class="loading loading-spinner loading-sm"></span>
						Loading…
					{:else}
						Load more results
					{/if}
				</button>
				<p class="text-sm opacity-70">
					{cards.length} of {data.search.data.total_cards} results loaded
				</p>
			</div>
		{/if}
	{/if}
</div>

<SearchBuilderModal
	open={showSearchBuilder}
	onClose={() => (showSearchBuilder = false)}
	onSearch={(q) => {
		if (inputRef) {
			inputRef.value = q;
			queryText = q;
			inputRef.form?.requestSubmit();
		}
	}} />
