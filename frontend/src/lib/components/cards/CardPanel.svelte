<!--
	Detail panel: everything the tile leaves out. Copy and deck changes are saved.
	Sections: header (+prices), oracle text, legal in, your copies, in decks
	(CardDecks), other printings (OtherPrintings). Empty sections are hidden.
	CardsPage keys it on the card, so each card starts with fresh state.
-->
<script lang="ts">
	import { tick } from 'svelte';
	import { currency, getDisplayName, LegalityFormatCount, type InventoryCard } from '#lib';
	import { getTreatmentPrice } from '#lib/utils/card-prices.ts';
	import { Minus, Plus, X } from '@lucide/svelte';
	import AddPopover from './AddPopover.svelte';
	import CardDecks from './CardDecks.svelte';
	import MoveMenu from './MoveMenu.svelte';
	import OtherPrintings from './OtherPrintings.svelte';
	import { SECTION_TITLE } from './format';
	import { live } from './live.svelte';
	import { compareLocationOrder, effectiveStacks, finishLabel, locationName } from './owned';
	import type { Stack } from './stacks';
	import type { CardsView } from './view.svelte';
	import { addCopy, moveStack, removeCopy } from './writes';
	import { parseOracleText } from '#lib/utils/oracle-text.ts';

	let { card, view }: { card: InventoryCard; view: CardsView } = $props();

	let adding = $state(false);
	let addButton = $state<HTMLButtonElement>();

	// The Add button is replaced by the popover, so a keyboard close focuses it again.
	async function closeAdd(options?: { restoreFocus: boolean }) {
		adding = false;
		if (!options?.restoreFocus) return;
		await tick();
		addButton?.focus();
	}
	const busy = $derived(live.busy[card.id] ?? false);

	const stacks = $derived(
		effectiveStacks(card).sort(
			(a, b) =>
				a.finish.localeCompare(b.finish) ||
				compareLocationOrder(view.locations, a.locationId, b.locationId)
		)
	);

	const prices = $derived(
		card.finishes
			.map((f) => {
				const raw = getTreatmentPrice(card.prices, f, currency.current);
				return raw ? `${finishLabel(f)} ${currency.symbol}${raw}` : null;
			})
			.filter(Boolean)
			.join(' · ')
	);

	// Show the card in its own language; fall back to English Oracle text when
	// Scryfall has no localized text for this printing.
	const textLang = $derived(card.printed_text ? card.language : 'en');
	const oracle = $derived(parseOracleText(card.printed_text || card.oracle_text));

	const allFormats = $derived(
		Boolean(
			card.legalities &&
			card.legalities.length === LegalityFormatCount &&
			card.legalities.every((f) => !f.restricted)
		)
	);

	const key = (s: Stack) => `${s.finish}|${s.locationId}`;
</script>

{#snippet header()}
	<div class="min-w-0 flex-1">
		<h2 class="text-lg font-semibold leading-snug" lang={card.printed_name ? card.language : 'en'}>
			{getDisplayName(card)}
		</h2>
		<p class="truncate text-sm text-base-content/60">
			{card.set_name}{#if card.collector_number}&nbsp;· #{card.collector_number}{/if}
		</p>
		{#if prices}
			<p class="mt-1 text-sm tabular-nums text-base-content/80">{prices}</p>
		{/if}
	</div>
	<button
		type="button"
		class="btn btn-circle btn-ghost btn-sm -mr-1 -mt-1 shrink-0"
		aria-label="Close details"
		onclick={() => view.close()}>
		<X class="size-4" />
	</button>
{/snippet}

{#snippet oracleText()}
	{#if oracle.length > 0}
		<section class="space-y-3 text-sm leading-relaxed text-base-content/85" lang={textLang}>
			{#each oracle as face, f (f)}
				{#if f > 0}<hr class="border-base-300" />{/if}
				<div class="space-y-1.5">
					{#each face as line, l (l)}
						<p>
							{#each line as part, i (i)}{#if part.kind === 'symbol'}<i
										class="{part.cls} mx-px text-[0.85em]"
										role="img"
										aria-label={part.label}></i
									>{:else}<span class={part.reminder ? 'italic text-base-content/60' : ''}
										>{part.text}</span
									>{/if}{/each}
						</p>
					{/each}
				</div>
			{/each}
		</section>
	{/if}
{/snippet}

{#snippet legality()}
	{#if card.legalities}
		<section>
			<h3 class="{SECTION_TITLE} {card.legalities.length > 0 ? 'mb-2' : 'mb-1'}">Legal in</h3>
			{#if card.legalities.length === 0}
				<p class="py-1 text-sm text-base-content/60">Not legal in any format</p>
			{:else if allFormats}
				<ul class="flex flex-wrap items-center gap-1.5">
					<li
						class="badge badge-sm badge-ghost"
						title={card.legalities.map((f) => f.name).join(', ')}>
						All formats
					</li>
				</ul>
			{:else}
				<ul class="flex flex-wrap items-center gap-1.5">
					{#each card.legalities as f (f.format)}
						{#if f.restricted}
							<li class="badge badge-sm badge-soft badge-warning">{f.name} (restricted)</li>
						{:else}
							<li class="badge badge-sm badge-ghost">{f.name}</li>
						{/if}
					{/each}
				</ul>
			{/if}
		</section>
	{/if}
{/snippet}

{#snippet copies()}
	<section>
		<div class="mb-1 flex items-center">
			<h3 class={SECTION_TITLE}>Your copies</h3>
			{#if !adding}
				<button
					type="button"
					class="btn btn-ghost btn-xs ml-auto"
					bind:this={addButton}
					onclick={() => (adding = true)}>
					<Plus class="size-3.5" /> Add
				</button>
			{/if}
		</div>
		{#if adding}
			<div class="mb-2">
				<AddPopover {card} {view} inline onClose={closeAdd} />
			</div>
		{/if}
		{#if stacks.length === 0}
			{#if !adding}<p class="py-1 text-sm text-base-content/60">None yet</p>{/if}
		{:else}
			<ul class="divide-y divide-base-200">
				{#each stacks as s (key(s))}
					<li class="flex items-center gap-2 py-1.5 text-sm">
						<span class="w-16 shrink-0">{finishLabel(s.finish)}</span>
						<span class="min-w-0 flex-1 truncate text-base-content/60">
							{locationName(view.locations, s.locationId)}
						</span>
						<div class="flex shrink-0 items-center">
							<button
								type="button"
								class="btn btn-square btn-ghost btn-xs"
								aria-label="Remove one"
								disabled={busy}
								onclick={() => removeCopy(card, s)}>
								<Minus class="size-3.5" />
							</button>
							<span class="w-6 text-center font-medium tabular-nums">{s.quantity}</span>
							<button
								type="button"
								class="btn btn-square btn-ghost btn-xs"
								aria-label="Add one"
								disabled={busy}
								onclick={() => addCopy(card, s.finish, s.locationId ?? 'unassigned')}>
								<Plus class="size-3.5" />
							</button>
							<MoveMenu
								locations={view.locations}
								current={s.locationId}
								label="Move {finishLabel(s.finish)} copies from {locationName(
									view.locations,
									s.locationId
								)}"
								disabled={busy}
								onMove={(to) => moveStack(card, s, to)} />
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	</section>
{/snippet}

<div class="flex h-full flex-col">
	<div class="flex items-start gap-3 px-5 pt-5 pb-3">{@render header()}</div>
	<div class="flex-1 space-y-6 overflow-y-auto overscroll-contain px-5 pb-8">
		{@render oracleText()}
		{@render legality()}
		{@render copies()}
		<CardDecks {card} />
		<OtherPrintings {card} {view} />
	</div>
</div>
