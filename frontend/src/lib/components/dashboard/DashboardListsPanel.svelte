<script lang="ts">
	import { resolve } from '$app/paths';
	import { currency, type DashboardListItem } from '#lib';
	import { ArrowRight, ChevronRight, ListTodo } from '@lucide/svelte';
	import { formatCurrencyValue } from './format';

	interface Props {
		lists: DashboardListItem[];
		totalLists: number;
	}

	let { lists, totalLists }: Props = $props();

	function progressColor(pct: number): string {
		if (pct >= 67) return 'progress-success';
		if (pct >= 34) return 'progress-warning';
		return 'progress-error';
	}

	function remainingValue(list: DashboardListItem): number {
		return currency.current === 'eur' ? list.remaining_value_eur : list.remaining_value;
	}
</script>

<section
	aria-labelledby="dashboard-lists-heading"
	class="card bg-base-200 border border-base-300 shadow-sm">
	<div class="card-body p-5 gap-3">
		<div class="flex items-center justify-between gap-2">
			<h2 id="dashboard-lists-heading" class="card-title text-base flex items-center gap-2">
				<ListTodo class="w-4 h-4 text-accent" aria-hidden="true" />
				Lists Progress
			</h2>
			{#if totalLists > 0}
				<a
					href={resolve('lists')}
					class="link link-hover text-xs font-medium text-base-content/70 hover:text-primary inline-flex items-center gap-1">
					View all ({totalLists})
					<ArrowRight class="w-3.5 h-3.5" aria-hidden="true" />
				</a>
			{/if}
		</div>

		{#if lists.length === 0}
			<div class="py-6 text-center space-y-2">
				<p class="text-sm text-base-content/70">
					No lists yet. Create wishlists or collection targets to track your progress.
				</p>
				<a href={resolve('lists')} class="btn btn-sm btn-outline">Go to Lists</a>
			</div>
		{:else}
			<div class="divide-y divide-base-300 -mx-2">
				{#each lists as list (list.id)}
					{@const rem = remainingValue(list)}
					<a
						href={resolve(`lists/${list.id}`)}
						class="group block px-2 py-2.5 rounded-lg hover:bg-base-300/60 transition-colors focus-visible:outline-2 focus-visible:outline-primary">
						<div class="flex items-center justify-between gap-2">
							<span class="font-medium text-sm truncate group-hover:text-primary transition-colors">
								{list.name}
							</span>
							<div class="flex items-center gap-1.5 shrink-0">
								{#if list.total_cards_wanted > 0 && list.completion_percentage >= 100}
									<span class="badge badge-success badge-sm">Complete</span>
								{:else if list.total_cards_wanted > 0}
									<span class="text-xs font-medium tabular-nums text-base-content/80">
										{formatCurrencyValue(rem, currency.symbol)} left
									</span>
								{/if}
								<ChevronRight
									class="w-4 h-4 text-base-content/40 group-hover:text-base-content/80 transition-colors"
									aria-hidden="true" />
							</div>
						</div>

						{#if list.total_cards_wanted === 0}
							<div class="text-xs text-base-content/60 mt-1">No cards tracked yet</div>
						{:else}
							<div class="mt-1.5 space-y-1">
								<progress
									class="progress {progressColor(list.completion_percentage)} w-full h-1.5 block"
									value={list.total_cards_collected}
									max={list.total_cards_wanted}></progress>
								<div
									class="flex items-center justify-between text-xs text-base-content/60 tabular-nums">
									<span>
										{list.total_cards_collected} / {list.total_cards_wanted} collected
									</span>
									<span>{list.completion_percentage}%</span>
								</div>
							</div>
						{/if}
					</a>
				{/each}
			</div>
		{/if}
	</div>
</section>
