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

function makeCards(prefix: string, count: number): InventoryCard[] {
	return Array.from({ length: count }, (_, i) => makeCard(`${prefix}${i}`, `${prefix} Card ${i}`));
}

function statValue(container: HTMLElement, title: string): string | undefined {
	const stat = [...container.querySelectorAll('.stat')].find(
		(el) => el.querySelector('.stat-title')?.textContent === title
	);
	return stat?.querySelector('.stat-value')?.textContent?.trim();
}

function searchData(
	cards: InventoryCard[],
	overrides: { has_more?: boolean; total_cards?: number } = {}
) {
	return {
		data: cards,
		page: 1,
		total_cards: overrides.total_cards ?? cards.length,
		has_more: overrides.has_more ?? false,
		warnings: []
	};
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

	describe('load more (#111)', () => {
		it('shows the per-page count rather than every loaded card', async () => {
			const { container } = await render(Page, {
				data: makeData({
					search: { query: 'c:g', data: searchData(makeCards('a', 30)) }
				})
			});

			await expect.element(page.getByText('Results Found')).toBeInTheDocument();
			expect(statValue(container, 'Displaying')).toBe('24');
		});

		it('hides the button when Scryfall has no more pages', async () => {
			await render(Page, {
				data: makeData({ search: { query: 'sol ring', data: searchData(makeCards('a', 3)) } })
			});

			await expect.element(page.getByText('All results loaded')).toBeInTheDocument();
			expect(page.getByRole('button', { name: 'Load more results' }).query()).toBeNull();
		});

		it('fetches the next Scryfall page and appends its cards', async () => {
			const fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue(
				new Response(
					JSON.stringify({
						data: [...makeCards('b', 2), makeCard('a0', 'a Card 0')],
						page: 2,
						total_cards: 5,
						has_more: false,
						warnings: []
					}),
					{ status: 200 }
				)
			);
			const { container } = await render(Page, {
				data: makeData({
					lang: 'de',
					search: {
						query: 'c:g',
						data: searchData(makeCards('a', 3), { has_more: true, total_cards: 5 })
					}
				})
			});

			await expect.element(page.getByText('3 of 5 results loaded')).toBeInTheDocument();
			await page.getByRole('button', { name: 'Load more results' }).click();

			await expect.element(page.getByText('b Card 1').first()).toBeInTheDocument();
			const url = new URL(String(fetchSpy.mock.calls[0][0]), 'http://localhost');
			expect(url.pathname).toBe('/api/search');
			expect(url.searchParams.get('q')).toBe('c:g');
			expect(url.searchParams.get('page')).toBe('2');
			expect(url.searchParams.get('lang')).toBe('de');
			// The duplicate a0 from page 2 is dropped: 3 + 2 new cards.
			expect(statValue(container, 'Displaying')).toBe('5');
			expect(page.getByRole('button', { name: 'Load more results' }).query()).toBeNull();
			vi.restoreAllMocks();
		});

		it('shows an error and keeps the button when loading fails', async () => {
			vi.spyOn(globalThis, 'fetch').mockResolvedValue(
				new Response(JSON.stringify({ error: 'failed to search cards' }), { status: 503 })
			);
			await render(Page, {
				data: makeData({
					search: {
						query: 'c:g',
						data: searchData(makeCards('a', 3), { has_more: true, total_cards: 5 })
					}
				})
			});

			await page.getByRole('button', { name: 'Load more results' }).click();

			await expect.element(page.getByRole('button', { name: 'Load more results' })).toBeEnabled();
			expect(page.getByText('3 of 5 results loaded').query()).not.toBeNull();
			vi.restoreAllMocks();
		});
	});
});
