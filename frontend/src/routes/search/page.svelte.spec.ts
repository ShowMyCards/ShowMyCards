import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { InventoryCard } from '#lib';
import Page from './+page.svelte';
import type { PageData } from './$types';

// Kit's own runtime (e.g. $app/forms) imports afterNavigate from this module, so it must be stubbed too.
vi.mock('$app/navigation', () => ({ refreshAll: vi.fn(), afterNavigate: vi.fn() }));
// Kit's real deserialize needs the client transport, which isn't initialised
// under vitest. Action responses in these tests carry plain JSON data.
vi.mock('$app/forms', async (importOriginal) => ({
	...(await importOriginal<typeof import('$app/forms')>()),
	deserialize: (text: string) => JSON.parse(text)
}));

function makeCard(id: string, name: string): InventoryCard {
	return {
		id,
		oracle_id: `oracle-${id}`,
		name,
		set_code: 'cmm',
		set_name: 'Commander Masters',
		collector_number: '1',
		language: 'en',
		color_identity: [],
		finishes: ['nonfoil'],
		prices: {},
		inventory: { this_printing: [], other_printings: [], total_quantity: 0 },
		deck: { owned: 0, decked: 0, free: 0 }
	} as unknown as InventoryCard;
}

function makeData(overrides: Partial<PageData> = {}): PageData {
	return {
		storageLocations: [],
		defaultLanguage: 'en',
		search: null,
		lang: null,
		...overrides
	} as PageData;
}

describe('/search/+page.svelte', () => {
	it('renders a GET form with q and lang fields so searches live in the URL', async () => {
		const { container } = await render(Page, { data: makeData() });

		const form = container.querySelector('form');
		expect(form?.method).toBe('get');
		expect(new URL(form!.action).pathname).toBe('/search');
		expect(form?.querySelector('input[name="q"]')).not.toBeNull();
		expect(form?.querySelector('select[name="lang"]')).not.toBeNull();
	});

	it('shows no results block without a search', async () => {
		await render(Page, { data: makeData() });
		expect(page.getByText('Results Found').query()).toBeNull();
	});

	it('pre-fills the query and language and renders results from the URL search', async () => {
		vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response('[]', { status: 200 }));
		await render(Page, {
			data: makeData({
				lang: 'de',
				search: {
					query: 'sol ring',
					data: {
						data: [makeCard('a', 'Sol Ring'), makeCard('b', 'Sol Talisman')],
						page: 1,
						total_cards: 2,
						has_more: false,
						warnings: []
					}
				}
			})
		});

		await expect.element(page.getByPlaceholder('Search for cards...')).toHaveValue('sol ring');
		await expect.element(page.getByRole('combobox', { name: 'Search language' })).toHaveValue('de');
		await expect.element(page.getByText('Results Found')).toBeInTheDocument();
		await expect.element(page.getByText('Sol Talisman').first()).toBeInTheDocument();
		vi.restoreAllMocks();
	});

	it("shows Scryfall's warnings about ignored query terms", async () => {
		vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response('[]', { status: 200 }));
		const warning =
			'Invalid expression “c:wc” was ignored. A card cannot be both colored and colorless.';
		await render(Page, {
			data: makeData({
				search: {
					query: 'c:wc',
					data: {
						data: [makeCard('a', 'Sol Ring')],
						page: 1,
						total_cards: 1,
						has_more: false,
						warnings: [warning]
					}
				}
			})
		});

		await expect.element(page.getByText(warning)).toBeInTheDocument();
		await expect.element(page.getByText('Sol Ring').first()).toBeInTheDocument();
		vi.restoreAllMocks();
	});

	it('shows the empty state and "Did you mean" suggestions for a zero-result search', async () => {
		const actionResult = {
			type: 'success',
			status: 200,
			data: { suggestions: ['Lightning Bolt'] }
		};
		const fetchSpy = vi
			.spyOn(globalThis, 'fetch')
			.mockResolvedValue(new Response(JSON.stringify(actionResult), { status: 200 }));
		await render(Page, {
			data: makeData({
				search: {
					query: 'lightnig bolt',
					data: { data: [], page: 1, total_cards: 0, has_more: false, warnings: [] }
				}
			})
		});

		await expect.element(page.getByText('No cards found')).toBeInTheDocument();
		await expect.element(page.getByText('Did you mean:')).toBeInTheDocument();
		await expect.element(page.getByRole('button', { name: 'Lightning Bolt' })).toBeInTheDocument();
		expect(fetchSpy).toHaveBeenCalledWith(
			'?/autocomplete',
			expect.objectContaining({ method: 'POST' })
		);
		vi.restoreAllMocks();
	});

	it('shows no results block when the search failed', async () => {
		await render(Page, {
			data: makeData({ search: { query: 'bolt', error: 'Search failed: Bad Gateway' } })
		});

		await expect.element(page.getByPlaceholder('Search for cards...')).toHaveValue('bolt');
		expect(page.getByText('Results Found').query()).toBeNull();
	});
});
