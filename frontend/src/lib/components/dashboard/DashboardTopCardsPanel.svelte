<script lang="ts">
	import { resolve } from '$app/paths';
	import {
		CardImage,
		CardPreview,
		TreatmentBadge,
		cardSearchParams,
		currency,
		getDisplayName,
		isFoilTreatment,
		scryfallImageUrl,
		type DashboardTopCard
	} from '#lib';
	import SetIcon from '#lib/components/SetIcon.svelte';
	import { Sparkles } from '@lucide/svelte';
	import DashboardPanel, { panelRowLinkClass, panelRowsClass } from './DashboardPanel.svelte';
	import { formatCurrencyValue, pickByCurrency } from './format';

	interface Props {
		cardsUsd: DashboardTopCard[];
		cardsEur: DashboardTopCard[];
		hasInventory: boolean;
	}

	let { cardsUsd, cardsEur, hasInventory }: Props = $props();

	const cards = $derived(pickByCurrency(cardsUsd, cardsEur));

	function locationLabels(card: DashboardTopCard): string[] {
		const labels = [...card.storage_locations];
		if (card.has_unassigned) {
			labels.push('Unassigned');
		}
		return labels;
	}
</script>

{#snippet rowContent(
	card: DashboardTopCard,
	displayName: string,
	foil: boolean,
	imageSrc: string,
	locations: string[]
)}
	<div class="shrink-0">
		<CardPreview src={imageSrc} alt={displayName} isFoil={foil} position="right">
			<div class="w-9">
				<!-- Decorative: the card name is already the link text. -->
				<CardImage src={imageSrc} alt="" isFoil={foil} />
			</div>
		</CardPreview>
	</div>

	<div class="min-w-0 flex-1">
		<div class="flex items-center gap-1.5 min-w-0">
			<span class="font-medium text-sm truncate group-hover:text-primary transition-colors">
				{displayName}
			</span>
			{#if card.quantity > 1}
				<span class="badge badge-neutral badge-xs tabular-nums shrink-0">
					×{card.quantity}
				</span>
			{/if}
		</div>

		<div
			class="flex flex-wrap items-center gap-x-1.5 gap-y-0.5 mt-0.5 text-xs text-base-content/70">
			<span class="inline-flex items-center gap-1 shrink-0">
				<span class="text-xs leading-none">
					<SetIcon
						setCode={card.set_code}
						setName={card.set_name}
						rarity={card.rarity}
						isFoil={foil} />
				</span>
				<span class="uppercase font-mono text-xs">{card.set_code}</span>
			</span>

			<TreatmentBadge
				treatment={card.treatment}
				finishes={card.finishes}
				frameEffects={card.frame_effects}
				promoTypes={card.promo_types}
				size="xs" />
		</div>

		{#if locations.length > 0}
			<div class="text-xs text-base-content/60 truncate mt-0.5">
				{#if locations.length <= 2}
					{locations.join(', ')}
				{:else}
					{locations.slice(0, 2).join(', ')} +{locations.length - 2}
				{/if}
			</div>
		{/if}
	</div>

	<div class="shrink-0 text-right">
		<span class="font-semibold text-sm tabular-nums text-success">
			{formatCurrencyValue(
				pickByCurrency(card.unit_price_usd, card.unit_price_eur),
				currency.symbol
			)}
		</span>
	</div>
{/snippet}

<DashboardPanel
	title="Top Valuable Cards"
	headingId="dashboard-top-cards-heading"
	icon={Sparkles}
	iconClass="text-success"
	link={{ href: resolve('/cards'), label: 'Browse all' }}>
	{#if cards.length === 0}
		<p class="py-4 text-sm text-base-content/70">
			{#if hasInventory}
				Price data will appear here after the next Scryfall full card data update.
			{:else}
				Add cards to your collection to see your most valuable hits here.
			{/if}
		</p>
	{:else}
		<div class={panelRowsClass}>
			{#each cards as card (`${card.scryfall_id}:${card.treatment}`)}
				{@const displayName = getDisplayName(card)}
				{@const foil = isFoilTreatment(card.treatment)}
				{@const imageSrc = card.image_uri ?? scryfallImageUrl(card.scryfall_id, 'thumb')}
				{@const locations = locationLabels(card)}
				{@const query = cardSearchParams({
					printingId: card.scryfall_id,
					name: card.name,
					owned: card.quantity > 0
				})}
				{#if query}
					<a
						href={resolve(`/cards?${query}`)}
						class="{panelRowLinkClass} flex items-center gap-3 px-2 py-2">
						{@render rowContent(card, displayName, foil, imageSrc, locations)}
					</a>
				{:else}
					<div class="flex items-center gap-3 px-2 py-2">
						{@render rowContent(card, displayName, foil, imageSrc, locations)}
					</div>
				{/if}
			{/each}
		</div>
	{/if}
</DashboardPanel>
