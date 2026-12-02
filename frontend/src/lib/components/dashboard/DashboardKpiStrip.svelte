<script lang="ts">
	import { resolve } from '$app/paths';
	import { currency, type DashboardSummary } from '#lib';
	import { ArrowRight } from '@lucide/svelte';
	import { formatCurrencyValue } from './format';

	interface Props {
		stats: DashboardSummary;
	}

	let { stats }: Props = $props();

	const collectionValue = $derived(
		currency.current === 'eur' ? stats.total_collection_value_eur : stats.total_collection_value
	);
	const remainingListsValue = $derived(
		currency.current === 'eur'
			? stats.total_remaining_lists_value_eur
			: stats.total_remaining_lists_value
	);

	const storageSubtitle = $derived(
		stats.total_storage_locations === 0
			? 'No storage locations yet'
			: `Across ${stats.total_storage_locations.toLocaleString()} storage ${stats.total_storage_locations === 1 ? 'location' : 'locations'}`
	);

	const decksSubtitle = $derived.by(() => {
		if (stats.total_decks === 0) return 'No decks yet';
		if (stats.total_deck_shortfall > 0) {
			return `${stats.ready_decks} ready · ${stats.total_deck_shortfall.toLocaleString()} short`;
		}
		if (stats.ready_decks === stats.total_decks) return 'All fully owned';
		return `${stats.ready_decks} ready`;
	});

	const listsSubtitle = $derived.by(() => {
		if (stats.total_lists === 0) return 'No lists yet';
		if (stats.total_list_cards_wanted === 0) return 'No cards tracked yet';
		if (stats.lists_completion_percentage >= 100) return '100% collected';
		return `${stats.lists_completion_percentage}% · ${formatCurrencyValue(remainingListsValue, currency.symbol)} left`;
	});

	const tiles = $derived([
		{
			title: 'Collection',
			value: stats.total_inventory_cards.toLocaleString(),
			subtitle: `${stats.unique_cards.toLocaleString()} unique ${stats.unique_cards === 1 ? 'card' : 'cards'}`,
			valueClass: 'text-primary',
			path: 'inventory/all' as const
		},
		{
			title: 'Collection Value',
			value: formatCurrencyValue(collectionValue, currency.symbol),
			subtitle: storageSubtitle,
			valueClass: 'text-success',
			path: 'inventory' as const
		},
		{
			title: 'Decks',
			value: stats.total_decks.toLocaleString(),
			subtitle: decksSubtitle,
			valueClass: 'text-secondary',
			path: 'decks' as const
		},
		{
			title: 'Lists',
			value: stats.total_lists.toLocaleString(),
			subtitle: listsSubtitle,
			valueClass: 'text-accent',
			path: 'lists' as const
		}
	]);
</script>

<section
	aria-label="Collection summary"
	class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
	{#each tiles as tile (tile.title)}
		<a
			href={resolve(tile.path)}
			class="group card bg-base-200 border border-base-300 shadow-sm hover:border-primary/40 hover:shadow-md transition-all focus-visible:outline-2 focus-visible:outline-primary">
			<div class="card-body p-4 gap-1">
				<div class="flex items-center justify-between text-xs font-medium text-base-content/70">
					<span>{tile.title}</span>
					<ArrowRight
						class="w-3.5 h-3.5 opacity-40 group-hover:opacity-100 group-hover:translate-x-0.5 transition-all"
						aria-hidden="true" />
				</div>
				<div class="text-2xl font-bold tabular-nums {tile.valueClass}">{tile.value}</div>
				<div class="text-xs text-base-content/70 truncate">{tile.subtitle}</div>
			</div>
		</a>
	{/each}
</section>
