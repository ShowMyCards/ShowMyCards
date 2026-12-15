<script lang="ts">
	import { resolve } from '$app/paths';
	import { currency, type DashboardListItem } from '#lib';
	import { ChevronRight, ListTodo } from '@lucide/svelte';
	import DashboardPanel, { panelRowLinkClass, panelRowsClass } from './DashboardPanel.svelte';
	import { formatCurrencyValue, pickByCurrency } from './format';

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
</script>

<DashboardPanel
	title="Lists Progress"
	headingId="dashboard-lists-heading"
	icon={ListTodo}
	iconClass="text-accent"
	link={totalLists > 0 ? { href: resolve('lists'), label: `View all (${totalLists})` } : undefined}>
	{#if lists.length === 0}
		<div class="py-6 text-center space-y-2">
			<p class="text-sm text-base-content/70">
				No lists yet. Create wishlists or collection targets to track your progress.
			</p>
			<a href={resolve('lists')} class="btn btn-sm btn-outline">Go to Lists</a>
		</div>
	{:else}
		<div class={panelRowsClass}>
			{#each lists as list (list.id)}
				{@const rem = pickByCurrency(list.remaining_value, list.remaining_value_eur)}
				<a href={resolve(`lists/${list.id}`)} class="{panelRowLinkClass} block px-2 py-2.5">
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
</DashboardPanel>
