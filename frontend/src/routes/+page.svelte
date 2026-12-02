<script lang="ts">
	import { browser } from '$app/env';
	import { Notification, PageHeader, notifications } from '#lib';
	import {
		DashboardAttentionStrip,
		DashboardDecksPanel,
		DashboardHealthFooter,
		DashboardKpiStrip,
		DashboardListsPanel,
		DashboardOnboarding,
		DashboardTopCardsPanel
	} from '#lib/components/dashboard/index.ts';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	let hasShownLoadError = false;
	$effect(() => {
		if (!browser || hasShownLoadError) return;
		if (data.error) {
			hasShownLoadError = true;
			notifications.error(data.error);
		}
	});

	const isEmptyCollection = $derived.by(() => {
		const stats = data.dashboard?.stats;
		if (!stats) return false;
		return stats.total_inventory_cards === 0 && stats.total_decks === 0 && stats.total_lists === 0;
	});
</script>

<svelte:head>
	<title>ShowMyCards - Dashboard</title>
</svelte:head>

<div class="container mx-auto px-4 py-8 max-w-7xl space-y-6">
	<PageHeader title="Dashboard" description="Your Magic: The Gathering collection at a glance" />

	{#if data.error}
		<Notification type="error">{data.error}</Notification>
	{/if}

	{#if data.dashboard}
		{#if isEmptyCollection}
			<DashboardOnboarding />
		{:else}
			<DashboardKpiStrip stats={data.dashboard.stats} />

			<DashboardAttentionStrip attention={data.dashboard.attention} />

			<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
				<DashboardDecksPanel
					decks={data.dashboard.decks}
					totalDecks={data.dashboard.stats.total_decks} />
				<DashboardListsPanel
					lists={data.dashboard.lists}
					totalLists={data.dashboard.stats.total_lists} />
				<DashboardTopCardsPanel
					cardsUsd={data.dashboard.top_cards_usd}
					cardsEur={data.dashboard.top_cards_eur}
					hasInventory={data.dashboard.stats.total_inventory_cards > 0} />
			</div>
		{/if}

		<DashboardHealthFooter health={data.dashboard.health} />
	{/if}
</div>
