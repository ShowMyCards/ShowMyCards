import { page } from 'vitest/browser';
import {
	afterAll,
	afterEach,
	beforeAll,
	beforeEach,
	describe,
	expect,
	it,
	onTestFinished,
	vi,
	type MockInstance
} from 'vitest';
import { render } from 'vitest-browser-svelte';
import Page from './+page.svelte';
import type { PageData } from './$types';
import { notifications, type DashboardResponse } from '#lib';
import { currency } from '#lib/stores/currency.svelte.ts';

function makeDashboard(overrides: Partial<DashboardResponse> = {}): DashboardResponse {
	return {
		stats: {
			total_inventory_cards: 120,
			unique_cards: 85,
			total_collection_value: 450,
			total_collection_value_eur: 380,
			total_storage_locations: 4,
			total_decks: 3,
			ready_decks: 1,
			total_deck_shortfall: 7,
			total_lists: 2,
			total_list_cards_wanted: 20,
			total_list_cards_collected: 12,
			lists_completion_percentage: 60,
			total_remaining_lists_value: 95,
			total_remaining_lists_value_eur: 72
		},
		attention: {
			unassigned_cards: 0,
			shared_decks_count: 0,
			backup_failed: false
		},
		decks: [
			{
				id: 10,
				name: 'Krenko Goblins',
				total_cards_demand: 100,
				aggregate_shortfall: 7,
				aggregate_over_committed: 2,
				last_activity_at: '2026-12-01T10:00:00Z'
			},
			{
				id: 11,
				name: 'Mono-Red Burn',
				total_cards_demand: 75,
				aggregate_shortfall: 0,
				aggregate_over_committed: 0,
				last_activity_at: '2026-11-30T10:00:00Z'
			}
		],
		lists: [
			{
				id: 20,
				name: 'Commander Staples',
				total_cards_wanted: 10,
				total_cards_collected: 6,
				completion_percentage: 60,
				remaining_value: 55,
				remaining_value_eur: 42,
				last_activity_at: '2026-12-01T12:00:00Z'
			},
			{
				id: 21,
				name: 'Done Wishlist',
				total_cards_wanted: 10,
				total_cards_collected: 10,
				completion_percentage: 100,
				remaining_value: 0,
				remaining_value_eur: 0,
				last_activity_at: '2026-11-28T12:00:00Z'
			}
		],
		top_cards_usd: [
			{
				scryfall_id: 'usd-top-1',
				name: 'Sheoldred, the Apocalypse',
				language: 'en',
				set_code: 'dmu',
				set_name: 'Dominaria United',
				rarity: 'mythic',
				treatment: 'foil',
				finishes: ['nonfoil', 'foil'],
				frame_effects: [],
				promo_types: [],
				quantity: 2,
				storage_locations: ['Trade Binder'],
				has_unassigned: true,
				unit_price_usd: 90,
				unit_price_eur: 45
			}
		],
		top_cards_eur: [
			{
				scryfall_id: 'eur-top-1',
				name: 'Lightning Bolt',
				printed_name: 'Blitzschlag',
				language: 'de',
				set_code: 'lea',
				set_name: 'Alpha',
				rarity: 'common',
				treatment: 'nonfoil',
				finishes: ['nonfoil'],
				frame_effects: [],
				promo_types: [],
				quantity: 1,
				storage_locations: ['Binder A', 'Binder B', 'Box C'],
				has_unassigned: false,
				unit_price_usd: 75,
				unit_price_eur: 110
			}
		],
		health: {
			backup: { enabled: true, last_run: new Date().toISOString(), last_status: 'success' },
			card_sync: { enabled: true, last_run: new Date().toISOString(), last_status: 'in_progress' },
			price_data: { enabled: false, last_status: '' }
		},
		...overrides
	};
}

function makeEmptyDashboard(): DashboardResponse {
	return {
		stats: {
			total_inventory_cards: 0,
			unique_cards: 0,
			total_collection_value: 0,
			total_collection_value_eur: 0,
			total_storage_locations: 0,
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
}

function makePageData(dashboard: DashboardResponse): PageData {
	return { dashboard };
}

describe('/+page.svelte', () => {
	// SetIcon fetches set icons over HTTP; with no backend running the dev proxy
	// answers 500 and logs noise. Answer set-icon requests with 404 and let
	// everything else through. Installed for the whole suite (not per test)
	// because resetting the currency in afterEach re-renders the still-mounted
	// page, which can mount new SetIcons after a per-test stub is removed.
	let fetchSpy: MockInstance<typeof fetch>;
	beforeAll(() => {
		const realFetch = globalThis.fetch;
		fetchSpy = vi.spyOn(globalThis, 'fetch').mockImplementation((input, init) => {
			const url = typeof input === 'string' ? input : input instanceof URL ? input.href : input.url;
			if (url.includes('/api/sets/')) {
				return Promise.resolve(new Response('', { status: 404 }));
			}
			return realFetch(input, init);
		});
	});
	afterAll(() => {
		fetchSpy.mockRestore();
	});

	beforeEach(() => {
		currency.set('usd');
	});
	afterEach(() => {
		currency.set('usd');
	});

	it('renders the button-free header and 4 clickable KPI tiles', async () => {
		await render(Page, { data: makePageData(makeDashboard()) });

		await expect.element(page.getByRole('heading', { level: 1, name: 'Dashboard' })).toBeVisible();
		await expect.element(page.getByText('85 unique cards')).toBeVisible();
		await expect.element(page.getByText('Across 4 storage locations')).toBeVisible();
		await expect.element(page.getByText('1 ready · 7 short')).toBeVisible();
		await expect.element(page.getByText('60% · $95.00 left')).toBeVisible();

		await expect
			.element(page.getByRole('link', { name: /Collection\s+120/ }))
			.toHaveAttribute('href', '/cards');
		await expect
			.element(page.getByRole('link', { name: /Collection Value/ }))
			.toHaveAttribute('href', '/inventory');
	});

	it('updates values and top valuable cards immediately when switching currency', async () => {
		await render(Page, { data: makePageData(makeDashboard()) });

		await expect.element(page.getByText('$450.00', { exact: true })).toBeVisible();
		await expect.element(page.getByText('$55.00 left', { exact: true })).toBeVisible();
		await expect.element(page.getByText('Sheoldred, the Apocalypse')).toBeVisible();
		await expect
			.element(page.getByRole('link', { name: /Sheoldred, the Apocalypse/ }))
			.toHaveAttribute('href', '/cards?q=%21%22Sheoldred%2C+the+Apocalypse%22&card=usd-top-1');
		await expect.element(page.getByText('$90.00', { exact: true })).toBeVisible();
		await expect.element(page.getByText('×2')).toBeVisible();
		await expect.element(page.getByText('Trade Binder, Unassigned')).toBeVisible();

		currency.set('eur');

		await expect.element(page.getByText('€380.00', { exact: true })).toBeVisible();
		await expect.element(page.getByText('€42.00 left', { exact: true })).toBeVisible();
		await expect.element(page.getByText('60% · €72.00 left')).toBeVisible();
		await expect.element(page.getByText('Blitzschlag')).toBeVisible();
		await expect
			.element(page.getByRole('link', { name: /Blitzschlag/ }))
			.toHaveAttribute('href', '/cards?q=%21%22Lightning+Bolt%22&card=eur-top-1');
		await expect.element(page.getByText('€110.00', { exact: true })).toBeVisible();
		await expect.element(page.getByText('Binder A, Binder B +1')).toBeVisible();
	});

	it('hides Needs Attention when clear and shows links when triggers are active', async () => {
		await render(Page, { data: makePageData(makeDashboard()) });
		expect(page.getByRole('heading', { name: 'Needs Attention' }).elements()).toHaveLength(0);

		await render(Page, {
			data: makePageData(
				makeDashboard({
					attention: {
						unassigned_cards: 5,
						shared_decks_count: 1,
						shared_deck_id: 10,
						backup_failed: true
					}
				})
			)
		});

		await expect.element(page.getByRole('heading', { name: 'Needs Attention' })).toBeVisible();
		await expect
			.element(page.getByText('5 unassigned cards need a storage location'))
			.toBeVisible();
		await expect
			.element(page.getByRole('link', { name: 'Review' }))
			.toHaveAttribute('href', '/cards?location=unassigned');
		await expect
			.element(page.getByRole('link', { name: 'Open deck' }))
			.toHaveAttribute('href', '/decks/10');
		await expect
			.element(page.getByRole('link', { name: 'View jobs' }))
			.toHaveAttribute('href', '/jobs');
	});

	it('links shared conflicts to /decks when multiple decks are affected', async () => {
		await render(Page, {
			data: makePageData(
				makeDashboard({
					attention: {
						unassigned_cards: 0,
						shared_decks_count: 3,
						backup_failed: false
					}
				})
			)
		});

		await expect.element(page.getByText('3 decks share over-committed cards')).toBeVisible();
		await expect
			.element(page.getByRole('link', { name: 'View decks' }))
			.toHaveAttribute('href', '/decks');
	});

	it('renders Active Decks, Lists Progress, and Backup & Sync Health footer', async () => {
		await render(Page, { data: makePageData(makeDashboard()) });

		await expect.element(page.getByText('Krenko Goblins')).toBeVisible();
		await expect.element(page.getByText('Short 7')).toBeVisible();
		await expect.element(page.getByText('Shared 2')).toBeVisible();
		await expect.element(page.getByText('Fully owned')).toBeVisible();

		await expect.element(page.getByText('Commander Staples')).toBeVisible();
		await expect.element(page.getByText('6 / 10 collected')).toBeVisible();
		await expect.element(page.getByText('Complete')).toBeVisible();

		await expect.element(page.getByText('Backup:')).toBeVisible();
		await expect.element(page.getByText('Running')).toBeVisible();
		await expect.element(page.getByText('Disabled')).toBeVisible();
		await expect.element(page.getByRole('link', { name: 'Jobs' })).toHaveAttribute('href', '/jobs');
	});

	it('shows compact empty prompts when an active user has no decks or lists', async () => {
		const dash = makeDashboard({
			decks: [],
			lists: [],
			top_cards_usd: [],
			top_cards_eur: []
		});
		dash.stats.total_decks = 0;
		dash.stats.total_lists = 0;

		await render(Page, { data: makePageData(dash) });

		await expect.element(page.getByRole('link', { name: 'Go to Decks' })).toBeVisible();
		await expect.element(page.getByRole('link', { name: 'Go to Lists' })).toBeVisible();
		await expect
			.element(page.getByText(/Price data will appear here after the next Scryfall/))
			.toBeVisible();
	});

	it('shows the onboarding card when the collection, decks, and lists are all empty', async () => {
		const empty = makeEmptyDashboard();

		await render(Page, { data: makePageData(empty) });

		await expect
			.element(page.getByRole('heading', { name: 'Get started with ShowMyCards' }))
			.toBeVisible();
		await expect
			.element(page.getByRole('link', { name: /Search Cards/ }))
			.toHaveAttribute('href', '/cards?source=catalog');
		await expect.element(page.getByRole('link', { name: /Import a List/ })).toBeVisible();
		await expect.element(page.getByRole('link', { name: /Set Up Storage/ })).toBeVisible();
		await expect.element(page.getByText('Backup:')).toBeVisible();
	});

	it('drops the storage prompt from onboarding when storage already exists', async () => {
		const dash = makeEmptyDashboard();
		dash.stats.total_storage_locations = 2;

		await render(Page, { data: makePageData(dash) });

		await expect.element(page.getByText(/Your storage is ready/)).toBeVisible();
		await expect
			.element(page.getByRole('link', { name: /Search Cards/ }))
			.toHaveAttribute('href', '/cards?source=catalog');
		expect(page.getByRole('link', { name: /Set Up Storage/ }).elements()).toHaveLength(0);
	});

	it('marks an enabled task past its threshold as overdue in text, not just colour', async () => {
		const threeDaysAgo = new Date(Date.now() - 3 * 24 * 3_600_000).toISOString();
		const dash = makeDashboard();
		dash.health.backup = { enabled: true, last_run: threeDaysAgo, last_status: 'success' };

		await render(Page, { data: makePageData(dash) });

		await expect.element(page.getByText('3d ago (overdue)')).toBeVisible();
	});

	it('treats top-card thumbnails as decorative so the name is announced once', async () => {
		await render(Page, { data: makePageData(makeDashboard()) });

		const link = page.getByRole('link', { name: /Sheoldred, the Apocalypse/ });
		await expect.element(link).toBeVisible();
		const imgs = link.element().querySelectorAll('img');
		expect(imgs.length).toBeGreaterThan(0);
		for (const img of imgs) {
			expect(img.getAttribute('alt')).toBe('');
		}
	});

	it('shows load error inline once, without masquerading as an empty collection', async () => {
		const errorSpy = vi.spyOn(notifications, 'error');
		onTestFinished(() => errorSpy.mockRestore());
		const errorData: PageData = { dashboard: null, error: 'Failed to fetch dashboard data' };
		await render(Page, { data: errorData });

		await expect.element(page.getByText('Failed to fetch dashboard data')).toBeVisible();
		expect(errorSpy).not.toHaveBeenCalled();
		expect(
			page.getByRole('heading', { name: 'Get started with ShowMyCards' }).elements()
		).toHaveLength(0);
	});
});
