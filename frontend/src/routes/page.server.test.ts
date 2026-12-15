import { describe, it, expect, vi, type Mock } from 'vitest';
import { load } from './+page.server';
import type { DashboardResponse } from '#lib';

const sampleDashboard: DashboardResponse = {
	stats: {
		total_inventory_cards: 5,
		unique_cards: 3,
		total_collection_value: 25,
		total_collection_value_eur: 20,
		total_storage_locations: 1,
		total_decks: 0,
		ready_decks: 0,
		total_deck_shortfall: 0,
		total_lists: 0,
		total_list_cards_wanted: 0,
		total_list_cards_collected: 0,
		lists_completion_percentage: 0,
		total_remaining_lists_value: 0,
		total_remaining_lists_value_eur: 0
	},
	attention: { unassigned_cards: 0, shared_decks_count: 0, backup_failed: false },
	decks: [],
	lists: [],
	top_cards_usd: [],
	top_cards_eur: [],
	health: {
		backup: { enabled: true, last_status: '' },
		card_sync: { enabled: true, last_status: '' },
		price_data: { enabled: true, last_status: '' }
	}
};

async function runLoad(fetchMock: Mock, setHeadersMock: Mock) {
	const event = {
		fetch: fetchMock as unknown as typeof globalThis.fetch,
		setHeaders: setHeadersMock
	};
	return (await load(event as unknown as Parameters<typeof load>[0])) as Exclude<
		Awaited<ReturnType<typeof load>>,
		void
	>;
}

describe('/+page.server.ts load', () => {
	it('loads dashboard payload from /api/dashboard with cache-control: no-store', async () => {
		const fetchMock = vi.fn().mockResolvedValue(
			new Response(JSON.stringify(sampleDashboard), {
				status: 200,
				headers: { 'content-type': 'application/json' }
			})
		);
		const setHeadersMock = vi.fn();

		const result = await runLoad(fetchMock, setHeadersMock);

		expect(setHeadersMock).toHaveBeenCalledWith({ 'cache-control': 'no-store' });
		expect(fetchMock).toHaveBeenCalledTimes(1);
		expect(new URL(fetchMock.mock.calls[0][0] as string).pathname).toBe('/api/dashboard');
		expect(result.dashboard).toEqual(sampleDashboard);
		expect(result.error).toBeUndefined();
	});

	it('returns dashboard: null and error message on non-OK response', async () => {
		const fetchMock = vi.fn().mockResolvedValue(new Response('boom', { status: 500 }));
		const setHeadersMock = vi.fn();

		const result = await runLoad(fetchMock, setHeadersMock);

		expect(result.dashboard).toBeNull();
		expect(result.error).toBe('Failed to fetch dashboard data');
	});

	it('returns dashboard: null and error message on network failure', async () => {
		const fetchMock = vi.fn().mockRejectedValue(new Error('connection refused'));
		const setHeadersMock = vi.fn();

		const result = await runLoad(fetchMock, setHeadersMock);

		expect(result.dashboard).toBeNull();
		expect(result.error).toBe('connection refused');
	});
});
