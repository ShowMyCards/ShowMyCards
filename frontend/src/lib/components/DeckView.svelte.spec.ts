import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { EnrichedDeckItem } from '#lib';
import DeckView from './DeckView.svelte';

// Kit's own runtime (e.g. $app/forms) imports afterNavigate from this module, so it must be stubbed too.
vi.mock('$app/navigation', () => ({ refreshAll: vi.fn(), afterNavigate: vi.fn() }));

function makeItem(overrides: Partial<EnrichedDeckItem> = {}): EnrichedDeckItem {
	return {
		id: 1,
		created_at: '',
		updated_at: '',
		deck_id: 1,
		oracle_id: 'oracle-1',
		scryfall_id: '',
		treatment: '',
		zone: 'main',
		desired_quantity: 1,
		name: 'Sol Ring',
		set_code: 'cmm',
		collector_number: '703',
		finishes: ['nonfoil', 'foil'],
		image_uri: 'data:image/gif;base64,R0lGODlhAQABAAAAACw=',
		printing_id: 'printing-1',
		owned: 1,
		under_owned: false,
		over_committed: false,
		...overrides
	};
}

const items = [
	makeItem(),
	makeItem({
		id: 2,
		oracle_id: 'oracle-2',
		name: 'Ocelot Pride',
		scryfall_id: 'printing-2',
		printing_id: 'printing-2',
		set_code: 'mh3',
		collector_number: '38',
		treatment: 'foil'
	})
];

const props = {
	items,
	group: 'none' as const,
	sort: 'name' as const,
	getRollup: () => ({ deckWants: 1, spansZones: false })
};

describe('DeckView', () => {
	it('shows the foil overlay only for items with a foil finish', async () => {
		const screen = await render(DeckView, { ...props, view: 'grid' });

		await expect.element(page.getByRole('img', { name: 'Ocelot Pride' })).toBeInTheDocument();
		// "Any finish" ('') must not be mistaken for foil.
		expect(screen.container.querySelectorAll('.foil-overlay')).toHaveLength(1);
	});

	it('marks foil and pinned items in the text view', async () => {
		await render(DeckView, { ...props, view: 'text' });

		const pinned = page.getByLabelText('Pinned to MH3 #38', { exact: false });
		await expect.element(pinned).toBeInTheDocument();
		expect(page.getByLabelText(/^Pinned to/).elements()).toHaveLength(1);
		expect(page.getByLabelText('Foil', { exact: true }).elements()).toHaveLength(1);
	});

	it('displays printed_name and includes language in the pin tooltip', async () => {
		const localized = [
			makeItem({
				id: 3,
				oracle_id: 'oracle-bolt',
				name: 'Lightning Bolt',
				printed_name: 'Blitzschlag',
				language: 'de',
				scryfall_id: 'bolt-de',
				printing_id: 'bolt-de',
				set_code: 'm10',
				collector_number: '146'
			})
		];

		await render(DeckView, { ...props, items: localized, view: 'text' });
		const link = page.getByRole('link', { name: 'Blitzschlag' });
		await expect.element(link).toBeInTheDocument();
		await expect
			.element(link)
			.toHaveAttribute('href', '/cards?q=%21%22Lightning+Bolt%22&card=bolt-de');
		await expect
			.element(page.getByLabelText('Pinned to M10 #146 · German', { exact: false }))
			.toBeInTheDocument();

		await render(DeckView, { ...props, items: localized, view: 'grid' });
		await expect.element(page.getByRole('img', { name: 'Blitzschlag' })).toBeInTheDocument();
	});

	it('links owned cards to My collection and unowned cards to All cards across all views', async () => {
		const pair = [
			makeItem({ id: 10, name: 'Sol Ring', printing_id: 'sol-1', owned: 2 }),
			makeItem({ id: 11, name: 'Mana Crypt', printing_id: 'crypt-1', owned: 0 })
		];
		const ownedHref = '/cards?q=%21%22Sol+Ring%22&card=sol-1';
		const unownedHref = '/cards?source=catalog&q=%21%22Mana+Crypt%22&card=crypt-1';

		for (const view of ['text', 'grid', 'stacks'] as const) {
			const screen = await render(DeckView, { ...props, items: pair, view });
			const hrefs = [...screen.container.querySelectorAll('a')].map((a) => a.getAttribute('href'));
			expect(hrefs).toEqual([unownedHref, ownedHref]);
			screen.unmount();
		}
	});

	it('strips double quotes from card names and omits links when card identity is missing', async () => {
		const edgeItems = [
			makeItem({
				id: 20,
				name: 'Henzie "Toolbox" Torre',
				printing_id: 'henzie-1',
				owned: 1
			}),
			makeItem({ id: 21, name: 'Missing Printing', printing_id: '', owned: 1 })
		];

		await render(DeckView, { ...props, items: edgeItems, view: 'text' });
		await expect
			.element(page.getByRole('link', { name: 'Henzie "Toolbox" Torre' }))
			.toHaveAttribute('href', '/cards?q=Henzie+Toolbox+Torre&card=henzie-1');
		await expect
			.element(page.getByRole('link', { name: 'Missing Printing' }))
			.not.toBeInTheDocument();
	});
});
