<script lang="ts">
	import { resolve } from '$app/paths';
	import type { DashboardDeckItem } from '#lib';
	import { ArrowRight, ChevronRight, Layers } from '@lucide/svelte';

	interface Props {
		decks: DashboardDeckItem[];
		totalDecks: number;
	}

	let { decks, totalDecks }: Props = $props();
</script>

<section
	aria-labelledby="dashboard-decks-heading"
	class="card bg-base-200 border border-base-300 shadow-sm">
	<div class="card-body p-5 gap-3">
		<div class="flex items-center justify-between gap-2">
			<h2 id="dashboard-decks-heading" class="card-title text-base flex items-center gap-2">
				<Layers class="w-4 h-4 text-secondary" aria-hidden="true" />
				Active Decks
			</h2>
			{#if totalDecks > 0}
				<a
					href={resolve('decks')}
					class="link link-hover text-xs font-medium text-base-content/70 hover:text-primary inline-flex items-center gap-1">
					View all ({totalDecks})
					<ArrowRight class="w-3.5 h-3.5" aria-hidden="true" />
				</a>
			{/if}
		</div>

		{#if decks.length === 0}
			<div class="py-6 text-center space-y-2">
				<p class="text-sm text-base-content/70">
					No decks yet. Build decks from cards you own and track missing or shared copies.
				</p>
				<a href={resolve('decks')} class="btn btn-sm btn-outline">Go to Decks</a>
			</div>
		{:else}
			<div class="divide-y divide-base-300 -mx-2">
				{#each decks as deck (deck.id)}
					<a
						href={resolve(`decks/${deck.id}`)}
						class="group flex items-center justify-between gap-3 px-2 py-2.5 rounded-lg hover:bg-base-300/60 transition-colors focus-visible:outline-2 focus-visible:outline-primary">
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
	</div>
</section>
