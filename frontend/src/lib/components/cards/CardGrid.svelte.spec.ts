import { page } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import CardGrid from './CardGrid.svelte';
import { card, cardsView } from './test-fixtures';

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

afterEach(() => vi.restoreAllMocks());

describe('CardGrid', () => {
	it('shows Scryfall warnings above matching results', async () => {
		const warning = 'Invalid expression "c:wc" was ignored.';
		const view = cardsView({
			source: 'catalog',
			query: 'c:wc',
			catalog: { cards: [card()], hasMore: false, total: 1, warnings: [warning] }
		});

		await render(CardGrid, { view });

		await expect.element(page.getByText(warning)).toBeVisible();
		await expect
			.element(page.getByRole('button', { name: 'Show details for Lightning Bolt' }))
			.toBeVisible();
	});

	it('shows a warning Scryfall repeats once per time it was sent', async () => {
		const warning = 'Invalid expression "c:wc" was ignored.';
		const view = cardsView({
			source: 'catalog',
			query: 'c:wc c:wc',
			catalog: { cards: [], hasMore: false, total: 0, warnings: [warning, warning] }
		});

		await render(CardGrid, { view });

		await expect.poll(() => page.getByText(warning).elements().length).toBe(2);
	});

	it('shows Scryfall warnings even when no cards matched', async () => {
		const warning = 'Ignored unrecognized clause.';
		const view = cardsView({
			source: 'catalog',
			query: 'c:wc',
			catalog: { cards: [], hasMore: false, total: 0, warnings: [warning] }
		});

		await render(CardGrid, { view });

		await expect.element(page.getByText(warning)).toBeVisible();
		await expect.element(page.getByText('No cards match')).toBeVisible();
	});

	it('omits the warning alert when there are no warnings', async () => {
		const view = cardsView({
			source: 'catalog',
			query: 'bolt',
			catalog: { cards: [card()], hasMore: false, total: 1, warnings: [] }
		});

		await render(CardGrid, { view });

		expect(page.getByText('Tread lightly...').elements()).toHaveLength(0);
	});
});
