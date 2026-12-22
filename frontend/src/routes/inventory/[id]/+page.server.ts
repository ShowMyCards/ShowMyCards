import { BACKEND_URL, type StorageLocationWithCount } from '#lib';
import {
	handleAddInventory,
	handleDeleteInventory,
	handleUpdateInventory
} from '#lib/server/inventory-actions.ts';
import { countInventoryRecords, fetchAllInventoryCards } from '#lib/server/inventory-cards.ts';
import { loadStorageLocations } from '#lib/server/storage.ts';
import type { PageServerLoad, Actions } from './$types';
import { error } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ params, fetch }) => {
	const { id } = params;

	try {
		// Fetch storage location info and all locations (for the bulk move
		// dropdown) in parallel
		const [locationResponse, allLocations] = await Promise.all([
			fetch(`${BACKEND_URL}/api/storage/${id}`),
			loadStorageLocations(fetch)
		]);

		if (!locationResponse.ok) {
			if (locationResponse.status === 404) {
				throw error(404, 'Storage location not found');
			}
			throw new Error('Failed to fetch storage location');
		}
		const location: StorageLocationWithCount = await locationResponse.json();

		// Fetch ALL cards for this location (for client-side filtering)
		const cards = await fetchAllInventoryCards(fetch, id);

		return {
			location,
			allLocations,
			cards,
			totalCards: countInventoryRecords(cards)
		};
	} catch (e) {
		if (e && typeof e === 'object' && 'status' in e) {
			throw e; // Re-throw SvelteKit errors
		}
		console.error(`[inventory/${id}] Failed to load storage location cards:`, e);
		return {
			error: e instanceof Error ? e.message : 'Failed to load inventory',
			location: null,
			allLocations: [],
			cards: [],
			totalCards: 0
		};
	}
};

export const actions = {
	addInventory: async ({ request, fetch }) => handleAddInventory(request, fetch),
	deleteInventory: async ({ request, fetch }) => handleDeleteInventory(request, fetch),
	updateInventory: async ({ request, fetch }) => handleUpdateInventory(request, fetch)
} satisfies Actions;
