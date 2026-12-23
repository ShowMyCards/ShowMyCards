import { BACKEND_URL } from '#lib/config.ts';
import type { InventoryCard, InventoryCardsResponse } from '#lib';

/**
 * Load every inventory card, merging printings split across inventory-record pages.
 *
 * The backend paginates by inventory record, not by printing, so a printing with
 * several records (e.g. foil + nonfoil, or two separate adds) can appear on more
 * than one page. Concatenating pages naively yields duplicate card ids, which
 * crashes keyed `{#each}` blocks on the client (issue #258).
 *
 * @param storageLocationId - Optional filter: a location id, or `'null'` for unassigned.
 */
export async function fetchAllInventoryCards(
	fetch: typeof globalThis.fetch,
	storageLocationId?: string
): Promise<InventoryCard[]> {
	const filter =
		storageLocationId === undefined
			? ''
			: `&storage_location_id=${encodeURIComponent(storageLocationId)}`;

	async function fetchPage(page: number): Promise<InventoryCardsResponse> {
		const url = `${BACKEND_URL}/api/inventory/cards?page=${page}&page_size=50${filter}`;
		const response = await fetch(url);
		if (!response.ok) {
			console.error(`[inventory-cards] GET ${url} failed with HTTP ${response.status}`);
			throw new Error(`Failed to load cards (HTTP ${response.status})`);
		}
		return response.json();
	}

	const firstPage = await fetchPage(1);
	const cards = new Map<string, InventoryCard>();
	const inventoryIds = new Set<number>();

	function mergePage(page: InventoryCardsResponse) {
		for (const card of page.data ?? []) {
			let merged = cards.get(card.id);
			if (!merged) {
				merged = {
					...card,
					inventory: { this_printing: [], other_printings: [], total_quantity: 0 }
				};
				cards.set(card.id, merged);
			}
			for (const item of card.inventory.this_printing) {
				if (inventoryIds.has(item.id)) continue;
				inventoryIds.add(item.id);
				merged.inventory.this_printing.push(item);
				merged.inventory.total_quantity += item.quantity;
			}
		}
	}

	mergePage(firstPage);
	// Limit concurrent requests for large collections, while preserving page order.
	for (let page = 2; page <= firstPage.total_pages; page += 4) {
		const pages = await Promise.all(
			Array.from({ length: Math.min(4, firstPage.total_pages - page + 1) }, (_, i) =>
				fetchPage(page + i)
			)
		);
		for (const data of pages) mergePage(data);
	}

	return [...cards.values()];
}

/** Number of inventory records across merged cards (matches the backend's `total_cards`). */
export function countInventoryRecords(cards: InventoryCard[]): number {
	return cards.reduce((sum, card) => sum + card.inventory.this_printing.length, 0);
}
