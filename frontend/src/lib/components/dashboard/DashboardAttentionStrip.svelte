<script lang="ts">
	import { resolve } from '$app/paths';
	import type { DashboardAttention } from '#lib';
	import { AlertTriangle, ArrowRight } from '@lucide/svelte';

	interface Props {
		attention: DashboardAttention;
	}

	let { attention }: Props = $props();

	interface AttentionRow {
		id: string;
		message: string;
		actionLabel: string;
		path: '/cards?location=unassigned' | 'decks' | `decks/${number}` | 'jobs';
	}

	const rows = $derived.by(() => {
		const list: AttentionRow[] = [];

		if (attention.unassigned_cards > 0) {
			const n = attention.unassigned_cards;
			list.push({
				id: 'unassigned',
				message: `${n.toLocaleString()} unassigned ${n === 1 ? 'card needs' : 'cards need'} a storage location`,
				actionLabel: 'Review',
				path: '/cards?location=unassigned'
			});
		}

		if (attention.shared_decks_count > 0) {
			const n = attention.shared_decks_count;
			list.push({
				id: 'shared-decks',
				message:
					n === 1
						? '1 deck shares over-committed cards with other decks'
						: `${n} decks share over-committed cards`,
				actionLabel: attention.shared_deck_id !== undefined ? 'Open deck' : 'View decks',
				path: attention.shared_deck_id !== undefined ? `decks/${attention.shared_deck_id}` : 'decks'
			});
		}

		if (attention.backup_failed) {
			list.push({
				id: 'backup-failed',
				message: 'Last database backup failed',
				actionLabel: 'View jobs',
				path: 'jobs'
			});
		}

		return list;
	});
</script>

{#if rows.length > 0}
	<section
		aria-label="Needs attention"
		class="rounded-box bg-warning/10 border border-warning/30 p-4">
		<div class="flex items-center gap-2 text-sm font-semibold text-warning mb-2">
			<AlertTriangle class="w-4 h-4 shrink-0" aria-hidden="true" />
			<h2>Needs Attention</h2>
		</div>
		<ul class="divide-y divide-warning/20">
			{#each rows as row (row.id)}
				<li class="flex flex-wrap items-center justify-between gap-2 py-2 first:pt-0 last:pb-0">
					<span class="text-sm">{row.message}</span>
					<a href={resolve(row.path)} class="btn btn-xs btn-outline btn-warning gap-1">
						{row.actionLabel}
						<ArrowRight class="w-3 h-3" aria-hidden="true" />
					</a>
				</li>
			{/each}
		</ul>
	</section>
{/if}
