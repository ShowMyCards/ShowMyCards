import { page } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { DeckCardUsage } from '#lib';
import CardPanel from './CardPanel.svelte';
import { live } from './live.svelte';
import { invalidatePrintings } from './printings';
import { card, cardsView, fakeBackend, location, row, type FakeBackend } from './test-fixtures';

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

const inBurn: DeckCardUsage = {
	deck_id: 3,
	deck_name: 'Burn',
	zone: 'main',
	desired_quantity: 4,
	scryfall_id: '',
	treatment: ''
};

let backend: FakeBackend;

beforeEach(() => {
	live.reset();
	invalidatePrintings();
	backend = fakeBackend();
});

afterEach(() => vi.restoreAllMocks());

describe('CardPanel', () => {
	it('lists your copies, the decks and the other printings', async () => {
		backend.decks = [inBurn];
		backend.printings = [
			card(),
			card([], {}, { id: 'bolt-2', set_name: 'Alpha', collector_number: '161' })
		];
		const bolt = card([row(1, 2, 1, 'foil')]);
		await render(CardPanel, { card: bolt, view: cardsView({ collection: [bolt] }) });

		await expect.element(page.getByText('Box A')).toBeInTheDocument();
		await expect.element(page.getByRole('link', { name: 'Burn' })).toBeInTheDocument();
		// The opened printing isn't among the others.
		await expect.element(page.getByTitle('Alpha · #161')).toBeInTheDocument();
		await expect.element(page.getByTitle('Magic 2011 · #149')).not.toBeInTheDocument();
	});

	it('hides sections with nothing in them', async () => {
		// Its own card: other printings are cached per card for the session.
		const opt = card([], {}, { id: 'opt-1', oracle_id: 'opt', name: 'Opt' });
		await render(CardPanel, { card: opt, view: cardsView() });

		await expect.element(page.getByText('None yet')).toBeInTheDocument();
		// No deck wants it: "In decks" is just the link to add it to one.
		await expect.element(page.getByRole('button', { name: 'Add to deck' })).toBeInTheDocument();
		await vi.waitFor(() =>
			expect(backend.requests().some((r) => r.startsWith('GET /api/cards/printings/'))).toBe(true)
		);
		await expect.element(page.getByText('Other printings')).not.toBeInTheDocument();
	});

	it('shows owned printings in other languages with a language badge and selects them on click', async () => {
		const english = card();
		const japanese = card(
			[row(2, 2, 1, 'nonfoil', 'brimaz-ja')],
			{},
			{
				id: 'brimaz-ja',
				set_name: 'Born of the Gods',
				collector_number: '5',
				language: 'ja',
				printed_name: 'オレスコスの王、ブリマーズ'
			}
		);
		backend.printings = [japanese];
		const view = cardsView({ collection: [english] });
		await render(CardPanel, { card: english, view });

		const button = page.getByTitle('Born of the Gods · #5 · Japanese');
		await expect.element(button).toBeInTheDocument();
		await expect.element(button.getByText('2')).toBeInTheDocument();
		await expect.element(button.getByText('ja')).toBeInTheDocument();

		await button.click();
		expect(view.selected?.id).toBe('brimaz-ja');
	});

	it('tells a failed load from an empty one, and retries', async () => {
		backend.failing = ['GET /api/decks/for-card/'];
		backend.decks = [inBurn];
		await render(CardPanel, { card: card(), view: cardsView() });

		await expect.element(page.getByText(/Couldn't load its decks\./)).toBeInTheDocument();

		backend.failing = [];
		await page.getByRole('button', { name: 'Retry' }).click();
		await expect.element(page.getByRole('link', { name: 'Burn' })).toBeInTheDocument();
	});

	it('shows the card text in its own language', async () => {
		const german = card(
			[],
			{},
			{
				language: 'de',
				printed_name: 'Blitzschlag',
				oracle_text: 'Lightning Bolt deals 3 damage to any target.',
				printed_text: 'Der Blitzschlag fügt einem Ziel deiner Wahl 3 Schadenspunkte zu.'
			}
		);
		await render(CardPanel, { card: german, view: cardsView() });

		await expect.element(page.getByRole('heading', { name: 'Blitzschlag' })).toBeInTheDocument();
		await expect.element(page.getByText(/3 Schadenspunkte/)).toBeInTheDocument();
		await expect.element(page.getByText(/deals 3 damage/)).not.toBeInTheDocument();
	});

	it('orders stacks by manual storage location sort_order with Unassigned last', async () => {
		const locZ = location(1, 'Zebra Box', 1);
		const locA = location(2, 'Alpha Box', 3);
		const locM = location(3, 'Middle Binder', 2);
		const bolt = card([row(1, 1, null), row(2, 1, 2), row(3, 1, 3), row(4, 1, 1)]);
		await render(CardPanel, {
			card: bolt,
			view: cardsView({ collection: [bolt] }, [locZ, locM, locA])
		});

		await expect.element(page.getByText('Zebra Box').first()).toBeInTheDocument();
		const section = page.getByRole('heading', { name: 'Your copies' }).element().closest('section');
		const labels = Array.from(
			section?.querySelectorAll('ul.divide-y > li > span:nth-child(2)') ?? []
		).map((el) => el.textContent?.trim());
		expect(labels).toEqual(['Zebra Box', 'Middle Binder', 'Alpha Box', 'Unassigned']);
	});

	it('shows playable formats with restricted highlighted, placed above Your copies', async () => {
		backend.decks = [inBurn];
		backend.printings = [
			card(),
			card([], {}, { id: 'ring-2', set_name: 'Commander 2021', collector_number: '263' })
		];
		const solRing = card(
			[],
			{},
			{
				id: 'ring-1',
				name: 'Sol Ring',
				legalities: [
					{ format: 'vintage', name: 'Vintage', restricted: true },
					{ format: 'commander', name: 'Commander' }
				]
			}
		);
		const screen = await render(CardPanel, { card: solRing, view: cardsView() });

		await expect.element(page.getByRole('heading', { name: 'Legal in' })).toBeInTheDocument();
		const restricted = page.getByText('Vintage (restricted)', { exact: true });
		const legal = page.getByText('Commander', { exact: true });
		await expect.element(restricted).toBeInTheDocument();
		await expect.element(legal).toBeInTheDocument();
		expect(restricted.element().className).toContain('badge-warning');
		expect(legal.element().className).toContain('badge-ghost');
		expect(legal.element().closest('button, a')).toBeNull();

		await expect.element(page.getByRole('heading', { name: 'In decks' })).toBeInTheDocument();
		await expect
			.element(page.getByRole('heading', { name: 'Other printings' }))
			.toBeInTheDocument();
		const headings = Array.from(screen.container.querySelectorAll('h3')).map((h) =>
			h.textContent?.trim()
		);
		expect(headings).toEqual(['Legal in', 'Your copies', 'In decks', 'Other printings']);
	});

	it('shows a quiet note when a real card is not legal in any format', async () => {
		const acorn = card([], {}, { id: 'acorn-1', name: 'Acorn Card', legalities: [] });
		await render(CardPanel, { card: acorn, view: cardsView() });

		await expect.element(page.getByRole('heading', { name: 'Legal in' })).toBeInTheDocument();
		await expect.element(page.getByText('Not legal in any format')).toBeInTheDocument();
	});

	it('hides the Legal in section for deck extras', async () => {
		const token = card([], {}, { id: 'token-1', name: 'Goblin', legalities: null });
		await render(CardPanel, { card: token, view: cardsView() });

		await expect.element(page.getByRole('heading', { name: 'Legal in' })).not.toBeInTheDocument();
		await expect.element(page.getByText('Not legal in any format')).not.toBeInTheDocument();
	});

	it('collapses cards unrestrictedly legal in every format into a single All formats pill', async () => {
		const allNine = [
			{ format: 'standard', name: 'Standard' },
			{ format: 'pioneer', name: 'Pioneer' },
			{ format: 'modern', name: 'Modern' },
			{ format: 'legacy', name: 'Legacy' },
			{ format: 'vintage', name: 'Vintage' },
			{ format: 'pauper', name: 'Pauper' },
			{ format: 'future', name: 'Future Standard' },
			{ format: 'commander', name: 'Commander' },
			{ format: 'oathbreaker', name: 'Oathbreaker' }
		];
		const plains = card([], {}, { id: 'plains-1', name: 'Plains', legalities: allNine });
		await render(CardPanel, { card: plains, view: cardsView() });

		const pill = page.getByText('All formats', { exact: true });
		await expect.element(pill).toBeInTheDocument();
		expect(pill.element().className).toContain('badge-ghost');
		expect(pill.element().getAttribute('title')).toBe(
			'Standard, Pioneer, Modern, Legacy, Vintage, Pauper, Future Standard, Commander, Oathbreaker'
		);
		await expect.element(page.getByText('Standard', { exact: true })).not.toBeInTheDocument();
	});

	it('keeps individual pills when one of the nine formats is restricted', async () => {
		const nineWithRestricted = [
			{ format: 'standard', name: 'Standard' },
			{ format: 'pioneer', name: 'Pioneer' },
			{ format: 'modern', name: 'Modern' },
			{ format: 'legacy', name: 'Legacy' },
			{ format: 'vintage', name: 'Vintage', restricted: true },
			{ format: 'pauper', name: 'Pauper' },
			{ format: 'future', name: 'Future Standard' },
			{ format: 'commander', name: 'Commander' },
			{ format: 'oathbreaker', name: 'Oathbreaker' }
		];
		const weird = card(
			[],
			{},
			{ id: 'weird-1', name: 'Restricted Standard', legalities: nineWithRestricted }
		);
		await render(CardPanel, { card: weird, view: cardsView() });

		await expect.element(page.getByText('All formats', { exact: true })).not.toBeInTheDocument();
		await expect
			.element(page.getByText('Vintage (restricted)', { exact: true }))
			.toBeInTheDocument();
		await expect.element(page.getByText('Standard', { exact: true })).toBeInTheDocument();
	});
});
