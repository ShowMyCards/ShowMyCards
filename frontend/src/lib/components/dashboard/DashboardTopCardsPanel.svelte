<script lang="ts">
	import { resolve } from '$app/paths';
	import {
		CardImage,
		CardPreview,
		TreatmentBadge,
		currency,
		getDisplayName,
		isFoilTreatment,
		scryfallImageUrl,
		type DashboardTopCard
	} from '#lib';
	import SetIcon from '#lib/components/SetIcon.svelte';
	import { ArrowRight, Sparkles } from '@lucide/svelte';
	import { formatCurrencyValue } from './format';

	interface Props {
		cardsUsd: DashboardTopCard[];
		cardsEur: DashboardTopCard[];
		hasInventory: boolean;
	}

	let { cardsUsd, cardsEur, hasInventory }: Props = $props();

	const cards = $derived(currency.current === 'eur' ? cardsEur : cardsUsd);

	function unitPrice(card: DashboardTopCard): number {
		return currency.current === 'eur' ? card.unit_price_eur : card.unit_price_usd;
	}

	function locationLabels(card: DashboardTopCard): string[] {
		const labels = [...card.storage_locations];
		if (card.has_unassigned) {
			labels.push('Unassigned');
		}
		return labels;
	}
</script>

<section
	aria-labelledby="dashboard-top-cards-heading"
	class="card bg-base-200 border border-base-300 shadow-sm">
	<div class="card-body p-5 gap-3">
		<div class="flex items-center justify-between gap-2">
			<h2 id="dashboard-top-cards-heading" class="card-title text-base flex items-center gap-2">
				<Sparkles class="w-4 h-4 text-success" aria-hidden="true" />
				Top Valuable Cards
			</h2>
			<a
				href={resolve('inventory/all')}
				class="link link-hover text-xs font-medium text-base-content/70 hover:text-primary inline-flex items-center gap-1">
				Browse all
				<ArrowRight class="w-3.5 h-3.5" aria-hidden="true" />
			</a>
		</div>

		{#if cards.length === 0}
			<p class="py-4 text-sm text-base-content/70">
				{#if hasInventory}
					Price data will appear here after the next Scryfall full card data update.
				{:else}
					Add cards to your collection to see your most valuable hits here.
				{/if}
			</p>
		{:else}
			<div class="divide-y divide-base-300 -mx-2">
				{#each cards as card (`${card.scryfall_id}:${card.treatment}`)}
					{@const displayName = getDisplayName(card)}
					{@const foil = isFoilTreatment(card.treatment)}
					{@const imageSrc = card.image_uri ?? scryfallImageUrl(card.scryfall_id, 'thumb')}
					{@const locations = locationLabels(card)}
					<a
						href={resolve(`cards/${card.scryfall_id}`)}
						class="group flex items-center gap-3 px-2 py-2 rounded-lg hover:bg-base-300/60 transition-colors focus-visible:outline-2 focus-visible:outline-primary">
						<div class="shrink-0">
							<CardPreview src={imageSrc} alt={displayName} isFoil={foil} position="right">
								<div class="w-9">
									<CardImage src={imageSrc} alt={displayName} isFoil={foil} />
								</div>
							</CardPreview>
						</div>

						<div class="min-w-0 flex-1">
							<div class="flex items-center gap-1.5 min-w-0">
								<span
									class="font-medium text-sm truncate group-hover:text-primary transition-colors">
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
									<span class="text-[0.65rem] leading-none">
										<SetIcon
											setCode={card.set_code}
											setName={card.set_name}
											rarity={card.rarity}
											isFoil={foil} />
									</span>
									<span class="uppercase font-mono text-[0.7rem]">{card.set_code}</span>
								</span>

								<TreatmentBadge
									treatment={card.treatment}
									finishes={card.finishes}
									frameEffects={card.frame_effects}
									promoTypes={card.promo_types}
									size="xs" />
							</div>

							{#if locations.length > 0}
								<div class="text-[0.7rem] text-base-content/60 truncate mt-0.5">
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
								{formatCurrencyValue(unitPrice(card), currency.symbol)}
							</span>
						</div>
					</a>
				{/each}
			</div>
		{/if}
	</div>
</section>
