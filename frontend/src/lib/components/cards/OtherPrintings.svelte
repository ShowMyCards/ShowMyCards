<!--
	CardPanel's "Other printings" section: the card's other printings (owned ones
	in any language), each opening in the panel. Mounted once per card (CardsPage
	keys the panel on it), so it loads on mount.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import type { InventoryCard } from '#lib';
	import { SECTION_TITLE } from './format';
	import { languageName } from './language';
	import { ownedCount } from './owned';
	import { loadPrintings } from './printings';
	import type { CardsView } from './view.svelte';

	let { card, view }: { card: InventoryCard; view: CardsView } = $props();

	let printings = $state<InventoryCard[] | null>(null);
	let failed = $state(false);

	function load() {
		printings = null;
		failed = false;
		if (!card.oracle_id) {
			printings = [];
			return;
		}
		const shown = card.id;
		loadPrintings(card.oracle_id, card.language).then(
			(all) => (printings = all.filter((p) => p.id !== shown)),
			() => (failed = true)
		);
	}

	onMount(load);
</script>

{#if failed}
	<section>
		<h3 class="{SECTION_TITLE} mb-1">Other printings</h3>
		<p class="py-1 text-sm text-base-content/60" role="alert">
			Couldn't load other printings.
			<button type="button" class="link link-hover" onclick={load}>Retry</button>
		</p>
	</section>
{:else if printings === null}
	<section>
		<h3 class="{SECTION_TITLE} mb-2">Other printings</h3>
		<div class="flex gap-2">
			{#each [0, 1, 2, 3] as i (i)}<div class="skeleton aspect-[488/680] w-14 shrink-0">
				</div>{/each}
		</div>
	</section>
{:else if printings.length > 0}
	<section>
		<h3 class="{SECTION_TITLE} mb-2">Other printings</h3>
		<div class="-mx-1 flex gap-2 overflow-x-auto px-1 pt-1.5 pb-2">
			{#each printings as p (p.id)}
				{@const n = ownedCount(p)}
				{@const diffLang = Boolean(p.language && p.language !== card.language)}
				<button
					type="button"
					class="relative w-14 shrink-0 transition hover:-translate-y-0.5"
					title="{p.set_name} · #{p.collector_number}{diffLang
						? ` · ${languageName(p.language)}`
						: ''}"
					onclick={() => view.select(p)}>
					{#if p.image_uri}
						<img
							src={p.image_uri}
							alt={diffLang ? `${p.set_name} (${languageName(p.language)})` : p.set_name}
							loading="lazy"
							class="aspect-[488/680] w-full rounded-[4.75%/3.4%] object-cover shadow-sm" />
					{/if}
					{#if n > 0}
						<span
							class="badge badge-primary badge-xs absolute -right-1.5 -top-1.5 rounded-full px-1 font-semibold tabular-nums"
							>{n}</span>
					{/if}
					{#if diffLang}
						<span
							class="badge badge-neutral badge-xs absolute bottom-1 left-1 rounded px-1 font-semibold uppercase"
							>{p.language}</span>
					{/if}
				</button>
			{/each}
		</div>
	</section>
{/if}
