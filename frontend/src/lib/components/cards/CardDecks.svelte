<!--
	CardPanel's "In decks" section: the decks that want this card, and "Add to deck".
	Mounted once per card (CardsPage keys the panel on it), so it loads on mount.
-->
<script lang="ts">
	import { resolve } from '$app/paths';
	import { onMount } from 'svelte';
	import { decksApi, getDisplayName, type DeckCardUsage, type InventoryCard } from '#lib';
	import AddToDeckModal from '#lib/components/AddToDeckModal.svelte';
	import { Plus } from '@lucide/svelte';
	import { SECTION_TITLE } from './format';
	import { countOpen } from './live.svelte';
	import { ownedCount } from './owned';
	import { refreshCard } from './writes';

	let { card }: { card: InventoryCard } = $props();

	let decks = $state<DeckCardUsage[] | null>(null);
	let failed = $state(false);
	let deckModal = $state(false);

	/** `keepShown` leaves the current list up while it reloads (after an add). */
	function load(keepShown = false) {
		if (!keepShown) decks = null;
		failed = false;
		decksApi.forCard(card.id).then(
			(d) => (decks = d),
			() => (failed = true)
		);
	}

	// While the Add-to-deck dialog is open, Esc closes it (the dialog handles Esc),
	// not the panel.
	function openModal() {
		deckModal = true;
		countOpen(true);
	}

	function closeModal() {
		deckModal = false;
		countOpen(false);
	}

	onMount(() => {
		load();
		// The dialog can still be open when the panel closes for another card.
		return () => {
			if (deckModal) countOpen(false);
		};
	});

	/** A deck now wants this card: re-read its decks and the deck badge's counts. */
	function onAdded() {
		refreshCard(card);
		load(true);
	}
</script>

{#if decks || failed}
	<section>
		<div class="mb-1 flex items-center">
			<h3 class={SECTION_TITLE}>In decks</h3>
			<button type="button" class="btn btn-ghost btn-xs ml-auto" onclick={openModal}>
				<Plus class="size-3.5" /> Add to deck
			</button>
		</div>
		{#if failed}
			<p class="py-1 text-sm text-base-content/60" role="alert">
				Couldn't load its decks.
				<button type="button" class="link link-hover" onclick={() => load()}>Retry</button>
			</p>
		{:else if decks && decks.length > 0}
			<ul class="divide-y divide-base-200">
				{#each decks as d (`${d.deck_id}-${d.zone}-${d.scryfall_id}-${d.treatment}`)}
					<li class="flex items-center gap-2 py-1.5 text-sm">
						<a
							href={resolve('/decks/[id]', { id: String(d.deck_id) })}
							class="link-hover min-w-0 flex-1 truncate"
							>{d.deck_name}{#if d.zone !== 'main'}<span class="text-base-content/60">
									· {d.zone}</span
								>{/if}</a>
						<span class="shrink-0 tabular-nums text-base-content/60">{d.desired_quantity}×</span>
					</li>
				{/each}
			</ul>
		{/if}
	</section>
{/if}

{#if deckModal}
	<AddToDeckModal
		open
		cards={[
			{
				oracle_id: card.oracle_id,
				scryfall_id: card.id,
				name: getDisplayName(card),
				set_name: card.set_name,
				image_uri: card.image_uri,
				copies: 1
			}
		]}
		pinByDefault={ownedCount(card) > 0}
		onClose={closeModal}
		{onAdded} />
{/if}
