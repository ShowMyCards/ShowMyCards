import { goto } from '$app/navigation';
import { page } from '$app/state';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { live } from './live.svelte';
import { card, cardsView, fakeBackend, json, row, type FakeBackend } from './test-fixtures';

// The #lib barrel pulls in components that use more of $app/navigation than goto.
vi.mock('$app/navigation', () => ({
	goto: vi.fn(),
	invalidate: vi.fn(),
	refreshAll: vi.fn(),
	afterNavigate: vi.fn(),
	beforeNavigate: vi.fn(),
	onNavigate: vi.fn(),
	pushState: vi.fn(),
	replaceState: vi.fn()
}));
vi.mock('$app/state', () => ({ page: { url: new URL('http://localhost/cards') } }));

let backend: FakeBackend;

beforeEach(() => {
	page.url = new URL('http://localhost/cards');
	live.reset();
	backend = fakeBackend();
});

afterEach(() => vi.restoreAllMocks());

describe('CardsView', () => {
	/** All cards after searching "bolt": one page loaded, more to come. */
	const view = (data: Parameters<typeof cardsView>[0] = {}) =>
		cardsView({
			source: 'catalog',
			query: 'bolt',
			catalog: { cards: [card()], hasMore: true, total: 200, warnings: [] },
			...data
		});

	it('counts free copies per printing from the result, then from what a write re-read', () => {
		const v = view();
		const c = card([], { owned: 2, free: 1, printings: { 'bolt-1': 1 } });

		expect(v.freeForDecks(c)).toBe(1);
		live.availability['bolt'] = { owned: 2, decked: 2, free: 0, printings: { 'bolt-1': 0 } };
		expect(v.freeForDecks(c)).toBe(0);
	});

	it('stops loading more after a failure until Retry', async () => {
		backend.failing = ['GET /api/search'];
		const v = view();

		await v.loadMore();

		expect(v.loadMoreError).toMatch(/^Couldn't load more cards/);
		expect(v.canLoadMore).toBe(false);
		expect(v.hasMore).toBe(true);

		backend.failing = [];
		backend.spy.mockImplementationOnce(async () =>
			json({ data: [{ ...card(), id: 'bolt-2' }], page: 2, total_cards: 200, has_more: false })
		);
		v.retryLoadMore();
		await vi.waitFor(() => expect(v.catalog).toHaveLength(2));
		expect(v.loadMoreError).toBeNull();
		expect(v.hasMore).toBe(false);
	});

	it('asks for the next page with the picked language and sort', async () => {
		backend.spy.mockImplementationOnce(async () =>
			json({ data: [], page: 2, total_cards: 200, has_more: false })
		);
		const v = view({ language: 'ja', sort: { currency: 'usd', direction: 'desc' } });

		await v.loadMore();

		const url = new URL(backend.requests()[0].slice('GET '.length), 'http://localhost');
		expect(url.pathname).toBe('/api/search');
		expect(url.searchParams.get('q')).toBe('bolt order:usd direction:desc');
		expect(url.searchParams.get('lang')).toBe('ja');
		expect(url.searchParams.get('page')).toBe('2');
	});

	it('continues the loaded search, not one typed while its navigation is pending', async () => {
		backend.spy.mockImplementationOnce(async () =>
			json({ data: [], page: 2, total_cards: 200, has_more: false })
		);
		const v = view();
		v.query = 'counterspell'; // The header sets this just before navigating.

		await v.loadMore();

		const url = new URL(backend.requests()[0].slice('GET '.length), 'http://localhost');
		expect(url.searchParams.get('q')).toBe('bolt');
	});

	it('asks for the next page in every language without a pick', async () => {
		backend.spy.mockImplementationOnce(async () =>
			json({ data: [], page: 2, total_cards: 200, has_more: false })
		);
		const v = view();

		await v.loadMore();

		const url = new URL(backend.requests()[0].slice('GET '.length), 'http://localhost');
		expect(v.language).toBe('any');
		expect(url.searchParams.get('lang')).toBe('any');
	});

	it('carries a picked language over to the other view', () => {
		const path = window.location.pathname;
		const original = `${path}${window.location.search}`;
		history.replaceState(null, '', `${path}?source=collection&q=old&lang=ja`);
		try {
			cardsView({ language: 'ja' }).setSource('catalog', 'bolt');
			expect(goto).toHaveBeenLastCalledWith('/cards?source=catalog&q=bolt&lang=ja', {
				reset: false
			});

			cardsView({ source: 'catalog', query: 'bolt', language: 'ja' }).setSource(
				'collection',
				'bolt'
			);
			expect(goto).toHaveBeenLastCalledWith('/cards?source=collection&q=bolt&lang=ja', {
				reset: false
			});
		} finally {
			history.replaceState(null, '', original);
		}
	});

	it('clears any storage location when switching source and keeps the query', () => {
		const path = window.location.pathname;
		const original = `${path}${window.location.search}`;
		history.replaceState(null, '', `${path}?source=collection&location=2&q=old`);
		try {
			const v = cardsView();
			v.setSource('catalog', 't:dragon');

			expect(goto).toHaveBeenLastCalledWith('/cards?source=catalog&q=t%3Adragon', { reset: false });
		} finally {
			history.replaceState(null, '', original);
		}
	});

	it('sets and clears the storage location within My collection', () => {
		const path = window.location.pathname;
		const original = `${path}${window.location.search}`;
		history.replaceState(null, '', `${path}?source=collection`);
		try {
			const v = cardsView();
			v.setLocation(2, 't:dragon');
			expect(goto).toHaveBeenLastCalledWith('/cards?source=collection&location=2&q=t%3Adragon', {
				reset: false
			});

			history.replaceState(null, '', `${path}?source=collection&location=2`);
			v.setLocation('all', 't:dragon');
			expect(goto).toHaveBeenLastCalledWith('/cards?source=collection&q=t%3Adragon', {
				reset: false
			});
		} finally {
			history.replaceState(null, '', original);
		}
	});

	it('selects and opens the matching printing from ?card= in My collection', () => {
		const first = card([row(1, 1, 1, 'nonfoil', 'bolt-1')], {}, { id: 'bolt-1' });
		const second = card([row(2, 1, 1, 'nonfoil', 'bolt-2')], {}, { id: 'bolt-2' });
		page.url = new URL('http://localhost/cards?q=%21%22Lightning+Bolt%22&card=bolt-2');

		const v = cardsView({ collection: [first, second] });

		expect(v.selected?.id).toBe('bolt-2');
	});

	it('falls back to the first result when ?card= is not an exact match', () => {
		const returned = card([], {}, { id: 'bolt-newest' });
		page.url = new URL(
			'http://localhost/cards?source=catalog&q=%21%22Lightning+Bolt%22&card=bolt-old'
		);

		const v = view({ catalog: { cards: [returned], hasMore: false, total: 1, warnings: [] } });

		expect(v.selected?.id).toBe('bolt-newest');
	});

	it('leaves no card selected when ?card= is absent or results are empty', () => {
		const owned = card([row(1, 1)]);
		expect(cardsView({ collection: [owned] }).selected).toBeNull();

		page.url = new URL('http://localhost/cards?card=bolt-1');
		expect(cardsView({ collection: [] }).selected).toBeNull();
	});

	it('expands visibleCount when the ?card= match is past the initial slice', () => {
		const cards = Array.from({ length: 65 }, (_, i) =>
			card([row(i + 1, 1, 1, 'nonfoil', `card-${i}`)], {}, { id: `card-${i}` })
		);
		page.url = new URL('http://localhost/cards?card=card-62');

		const v = cardsView({ collection: cards });

		expect(v.selected?.id).toBe('card-62');
		expect(v.cards.some((c) => c.id === 'card-62')).toBe(true);
	});

	it('drops ?card= when navigating to a new search or scope', () => {
		const path = window.location.pathname;
		const original = `${path}${window.location.search}`;
		history.replaceState(null, '', `${path}?q=%21%22Lightning+Bolt%22&card=bolt-1`);
		try {
			const v = cardsView({ query: '!"Lightning Bolt"' });
			v.query = 't:dragon';
			v.navigate('collection');

			expect(goto).toHaveBeenLastCalledWith('/cards?q=t%3Adragon&source=collection', {
				reset: false
			});
		} finally {
			history.replaceState(null, '', original);
		}
	});
});
