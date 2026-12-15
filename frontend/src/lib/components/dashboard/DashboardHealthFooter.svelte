<script lang="ts">
	import { resolve } from '$app/paths';
	import type { DashboardHealth, DashboardTaskHealth } from '#lib';
	import { ArrowRight } from '@lucide/svelte';
	import { formatRelativeAge, isOlderThanHours } from './format';

	interface Props {
		health: DashboardHealth;
	}

	let { health }: Props = $props();

	/** Daily tasks (backup, incremental card sync) are overdue after two days. */
	const STALE_SYNC_HOURS = 48;
	/** The full bulk price update runs less often; overdue after two weeks. */
	const STALE_PRICE_HOURS = 24 * 14;

	interface HealthItem {
		label: string;
		text: string;
		dotClass: string;
		tooltip?: string;
	}

	function describeTask(
		label: string,
		task: DashboardTaskHealth,
		staleAfterHours: number
	): HealthItem {
		const tooltip = task.last_run ? new Date(task.last_run).toLocaleString() : undefined;
		const rel = task.last_run ? formatRelativeAge(task.last_run) : '';

		if (task.last_status === 'failed') {
			return {
				label,
				text: rel ? `Failed (last ok ${rel})` : 'Failed',
				dotClass: 'bg-error',
				tooltip
			};
		}

		if (task.last_status === 'in_progress') {
			return {
				label,
				text: 'Running',
				dotClass: 'bg-info animate-pulse',
				tooltip
			};
		}

		if (!task.last_run) {
			return {
				label,
				text: task.enabled ? 'Never' : 'Disabled',
				dotClass: 'bg-base-content/30'
			};
		}

		if (task.enabled && isOlderThanHours(task.last_run, staleAfterHours)) {
			return {
				label,
				// State must be in the text, not only the dot colour.
				text: `${rel} (overdue)`,
				dotClass: 'bg-warning',
				tooltip
			};
		}

		return {
			label,
			text: task.enabled ? rel : `${rel} (paused)`,
			dotClass: task.enabled ? 'bg-success' : 'bg-base-content/30',
			tooltip
		};
	}

	const items = $derived([
		describeTask('Backup', health.backup, STALE_SYNC_HOURS),
		describeTask('Card sync', health.card_sync, STALE_SYNC_HOURS),
		describeTask('Prices', health.price_data, STALE_PRICE_HOURS)
	]);
</script>

<footer
	aria-label="Backup and sync health"
	class="rounded-box bg-base-200/60 border border-base-300 px-4 py-2.5 flex flex-wrap items-center justify-between gap-x-6 gap-y-2 text-xs text-base-content/70">
	<div class="flex flex-wrap items-center gap-x-5 gap-y-1.5">
		{#each items as item (item.label)}
			<div class="inline-flex items-center gap-1.5" title={item.tooltip}>
				<span class="w-2 h-2 rounded-full shrink-0 {item.dotClass}" aria-hidden="true"></span>
				<span class="font-medium text-base-content/80">{item.label}:</span>
				<span>{item.text}</span>
			</div>
		{/each}
	</div>

	<a
		href={resolve('jobs')}
		class="link link-hover font-medium text-base-content/70 hover:text-primary inline-flex items-center gap-1 ml-auto">
		Jobs
		<ArrowRight class="w-3.5 h-3.5" aria-hidden="true" />
	</a>
</footer>
