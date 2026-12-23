import {
	handleAddInventory,
	handleDeleteInventory,
	handleUpdateInventory
} from '#lib/server/inventory-actions.ts';
import { countInventoryRecords, fetchAllInventoryCards } from '#lib/server/inventory-cards.ts';
import { loadStorageLocations } from '#lib/server/storage.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ fetch }) => {
	try {
		// Fetch ALL unassigned cards and all locations (for the bulk move dropdown) in parallel.
		const [cards, allLocations] = await Promise.all([
			fetchAllInventoryCards(fetch, 'null'),
			loadStorageLocations(fetch)
		]);

		return {
			cards,
			allLocations,
			totalCards: countInventoryRecords(cards)
		};
	} catch (e) {
		console.error('[inventory/unassigned] Failed to load unassigned cards:', e);
		return {
			error: e instanceof Error ? e.message : 'Failed to load unassigned cards',
			cards: [],
			allLocations: [],
			totalCards: 0
		};
	}
};

export const actions = {
	addInventory: async ({ request, fetch }) => handleAddInventory(request, fetch),
	deleteInventory: async ({ request, fetch }) => handleDeleteInventory(request, fetch),
	updateInventory: async ({ request, fetch }) => handleUpdateInventory(request, fetch)
} satisfies Actions;
