import { page } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import CardsPage from './CardsPage.svelte';
import { live } from './live.svelte';
import { boxA, boxB, card, fakeBackend, row } from './test-fixtures';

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
vi.mock('$app/state', () => ({ page: { url: new URL('http://localhost/cards') }, navigating: {} }));

beforeEach(() => {
	live.reset();
	fakeBackend();
});

describe('CardsPage', () => {
	it('opens each card in a fresh panel, with nothing left open from the previous one', async () => {
		const bolt = card([row(1, 1)]);
		const sol = card(
			[row(2, 1, 1, 'nonfoil', 'sol-1')],
			{},
			{
				id: 'sol-1',
				oracle_id: 'sol',
				name: 'Sol Ring'
			}
		);
		await render(CardsPage, {
			data: {
				source: 'collection',
				query: '',
				language: null,
				sort: null,
				collection: [bolt, sol],
				catalog: { cards: [], hasMore: false, total: 0, warnings: [] },
				error: null,
				queryError: null
			},
			locations: [boxA, boxB]
		});

		await page.getByRole('button', { name: 'Show details for Lightning Bolt' }).click();
		const details = page.getByRole('complementary', { name: 'Card details' });
		await details.getByRole('button', { name: 'Add', exact: true }).click();
		await expect.element(details.getByRole('dialog', { name: 'Add Lightning Bolt' })).toBeVisible();

		await page.getByRole('button', { name: 'Show details for Sol Ring' }).click();

		await expect.element(details.getByRole('heading', { name: 'Sol Ring' })).toBeVisible();
		await expect.element(details.getByRole('dialog')).not.toBeInTheDocument();
		await expect.element(details.getByRole('button', { name: 'Add', exact: true })).toBeVisible();
	});

	it("returns focus to the card's tile when the panel closes", async () => {
		const bolt = card([row(1, 1)]);
		await render(CardsPage, {
			data: {
				source: 'collection',
				query: '',
				language: null,
				sort: null,
				collection: [bolt],
				catalog: { cards: [], hasMore: false, total: 0, warnings: [] },
				error: null,
				queryError: null
			},
			locations: [boxA, boxB]
		});

		const tile = page.getByRole('button', { name: 'Show details for Lightning Bolt' });
		await tile.click();
		await page.getByRole('button', { name: 'Close details' }).click();

		await expect.element(tile).toHaveFocus();
	});

	it('moves focus into the panel where it covers the page', async () => {
		await page.viewport(400, 800);
		const bolt = card([row(1, 1)]);
		await render(CardsPage, {
			data: {
				source: 'collection',
				query: '',
				language: null,
				sort: null,
				collection: [bolt],
				catalog: { cards: [], hasMore: false, total: 0, warnings: [] },
				error: null,
				queryError: null
			},
			locations: [boxA, boxB]
		});

		await page.getByRole('button', { name: 'Show details for Lightning Bolt' }).click();

		await expect.element(page.getByRole('complementary', { name: 'Card details' })).toHaveFocus();
	});
});
