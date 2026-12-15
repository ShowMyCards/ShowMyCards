<script lang="ts">
	import { resolve } from '$app/paths';
	import type { DashboardDeckItem } from '#lib';
	import { ChevronRight, Layers } from '@lucide/svelte';
	import DashboardPanel, { panelRowLinkClass, panelRowsClass } from './DashboardPanel.svelte';

	interface Props {
		decks: DashboardDeckItem[];
		totalDecks: number;
	}

	let { decks, totalDecks }: Props = $props();
</script>

<DashboardPanel
	title="Active Decks"
	headingId="dashboard-decks-heading"
	icon={Layers}
	iconClass="text-secondary"
	link={totalDecks > 0 ? { href: resolve('decks'), label: `View all (${totalDecks})` } : undefined}>
	{#if decks.length === 0}
		<div class="py-6 text-center space-y-2">
			<p class="text-sm text-base-content/70">
				No decks yet. Build decks from cards you own and track missing or shared copies.
			</p>
			<a href={resolve('decks')} class="btn btn-sm btn-outline">Go to Decks</a>
		</div>
	{:else}
		<div class={panelRowsClass}>
			{#each decks as deck (deck.id)}
				<a
					href={resolve(`decks/${deck.id}`)}
					class="{panelRowLinkClass} flex items-center justify-between gap-3 px-2 py-2.5">
					<div class="min-w-0 flex-1">
						<div class="font-medium text-sm truncate group-hover:text-primary transition-colors">
							{deck.name}
						</div>
						<div class="text-xs text-base-content/60">
							{deck.total_cards_demand}
							{deck.total_cards_demand === 1 ? 'card' : 'cards'}
						</div>
					</div>

					<div class="flex flex-wrap items-center justify-end gap-1 shrink-0">
						{#if deck.aggregate_shortfall > 0}
							<span class="badge badge-warning badge-sm">
								Short {deck.aggregate_shortfall}
							</span>
						{/if}
						{#if deck.aggregate_over_committed > 0}
							<span class="badge badge-info badge-sm">
								Shared {deck.aggregate_over_committed}
							</span>
						{:else if deck.aggregate_shortfall === 0 && deck.total_cards_demand > 0}
							<span class="badge badge-success badge-sm">Fully owned</span>
						{/if}
						<ChevronRight
							class="w-4 h-4 text-base-content/40 group-hover:text-base-content/80 transition-colors"
							aria-hidden="true" />
					</div>
				</a>
			{/each}
		</div>
	{/if}
</DashboardPanel>
