import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { notifications } from '#lib';
import { live } from './live.svelte';
import { boxA, boxB, card, fakeBackend, row, type FakeBackend } from './test-fixtures';
import {
	addCopy,
	deleteCopies,
	moveStack,
	removeCopy,
	resortCopies,
	resolveAuto,
	undoAdd
} from './writes';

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
	live.reset();
	backend = fakeBackend();
	vi.spyOn(notifications, 'error');
	vi.spyOn(notifications, 'warning');
	vi.spyOn(notifications, 'success');
});

afterEach(() => vi.restoreAllMocks());

describe('addCopy', () => {
	it.each([
		['auto', {}],
		['unassigned', { unassigned: true }],
		[4, { storage_location_id: 4 }]
	] as const)('adds one copy to a stack at %s', async (destination, where) => {
		await addCopy(card(), 'foil', destination);

		expect(backend.bodyOf('POST /api/inventory')).toEqual({
			scryfall_id: 'bolt-1',
			oracle_id: 'bolt',
			treatment: 'foil',
			quantity: 1,
			merge: true,
			...where
		});
	});

	it('shows what the database holds after the save', async () => {
		backend.rows = [row(1, 3)];
		backend.availability = { owned: 3, decked: 1, free: 2, printings: { 'bolt-1': 2 } };

		const saved = await addCopy(card(), 'nonfoil', 'auto');

		expect(saved?.id).toBe(99);
		expect(live.rows['bolt-1']).toEqual([row(1, 3)]);
		expect(live.availability['bolt']).toEqual(backend.availability);
		expect(live.owned['bolt-1']).toBeDefined();
		expect(live.busy['bolt-1']).toBe(false);
	});

	it('reports a failed save and still re-reads the card', async () => {
		backend.failing = ['POST /api/inventory'];

		const saved = await addCopy(card(), 'nonfoil', 'auto');

		expect(saved).toBeUndefined();
		expect(notifications.error).toHaveBeenCalledWith(expect.stringMatching(/^Couldn't save: /));
		expect(backend.requests()).toContain('GET /api/inventory/availability/bolt');
	});

	it('warns, without calling it a failed save, when only the re-read fails', async () => {
		backend.failing = ['GET /api/inventory/availability/'];

		const saved = await addCopy(card(), 'nonfoil', 'auto');

		expect(saved?.id).toBe(99);
		expect(notifications.error).not.toHaveBeenCalled();
		expect(notifications.warning).toHaveBeenCalledWith(
			expect.stringMatching(/^Saved, but couldn't reload the card/)
		);
	});

	it('keeps the re-read rows when only the availability re-read fails', async () => {
		backend.rows = [row(1, 2)];
		backend.failing = ['GET /api/inventory/availability/'];

		await addCopy(card(), 'nonfoil', 'auto');

		expect(live.rows['bolt-1']).toEqual([row(1, 2)]);
	});

	it("doesn't list the card as newly owned in a search that started after the add", async () => {
		backend.rows = [row(1, 1)];

		const saving = addCopy(card(), 'nonfoil', 'auto');
		live.reset(); // A new server load (another search) while the add is in flight.
		await saving;

		expect(live.owned['bolt-1']).toBeUndefined();
		// The rows read afterwards are still current, so they are kept.
		expect(live.rows['bolt-1']).toEqual([row(1, 1)]);
	});

	it('runs quick repeated writes for a card one after another', async () => {
		const c = card();

		await Promise.all([addCopy(c, 'nonfoil', 'auto'), addCopy(c, 'foil', 'auto')]);

		const order = backend.requests().map((r) => r.split('?')[0]);
		// The second POST waits for the first write's re-read.
		expect(order).toEqual([
			'POST /api/inventory',
			'GET /api/inventory',
			'GET /api/inventory/availability/bolt',
			'POST /api/inventory',
			'GET /api/inventory',
			'GET /api/inventory/availability/bolt'
		]);
	});
});

describe('removeCopy', () => {
	it('lowers a row holding several copies', async () => {
		backend.rows = [row(1, 3)];

		await removeCopy(card(backend.rows), { finish: 'nonfoil', locationId: 1, quantity: 3 });

		expect(backend.bodyOf('PUT /api/inventory/1')).toEqual({ quantity: 2 });
	});

	it('deletes a row holding the last copy', async () => {
		backend.rows = [row(1, 1)];

		await removeCopy(card(backend.rows), { finish: 'nonfoil', locationId: 1, quantity: 1 });

		expect(backend.requests()).toContain('DELETE /api/inventory/1');
	});

	it('decides from the database, not stale shown rows', async () => {
		// The card still shows 1 copy (its re-read failed), but the database holds 2.
		backend.rows = [row(1, 2)];

		await removeCopy(card([row(1, 1)]), { finish: 'nonfoil', locationId: 1, quantity: 1 });

		expect(backend.requests()).not.toContain('DELETE /api/inventory/1');
		expect(backend.bodyOf('PUT /api/inventory/1')).toEqual({ quantity: 1 });
	});
});

describe('undoAdd', () => {
	it('takes back one copy from the saved row as the database holds it', async () => {
		backend.rows = [row(99, 3)];

		await undoAdd(card([row(99, 1)]), row(99, 1));

		expect(backend.bodyOf('PUT /api/inventory/99')).toEqual({ quantity: 2 });
	});
});

describe('resolveAuto', () => {
	it('previews where the rules would put the copy', async () => {
		backend.autoLocation = boxA;

		const id = await resolveAuto(card(), 'foil');

		expect(id).toBe(1);
		expect(backend.requests()).toContain(
			'GET /api/inventory/auto-location?scryfall_id=bolt-1&treatment=foil'
		);
	});

	it('resolves to null when no rule matches', async () => {
		const id = await resolveAuto(card(), 'foil');

		expect(id).toBeNull();
	});

	it('caches the preview within one server load', async () => {
		backend.autoLocation = boxA;

		await Promise.all([resolveAuto(card(), 'foil'), resolveAuto(card(), 'foil')]);

		expect(
			backend.requests().filter((r) => r.startsWith('GET /api/inventory/auto-location'))
		).toHaveLength(1);
	});

	it('refetches when a new server load may have changed the rules', async () => {
		backend.autoLocation = boxA;

		await resolveAuto(card(), 'foil');
		live.reset(); // The rules were edited on another page and the user came back.
		backend.autoLocation = boxB;

		const id = await resolveAuto(card(), 'foil');

		expect(id).toBe(2);
		expect(
			backend.requests().filter((r) => r.startsWith('GET /api/inventory/auto-location'))
		).toHaveLength(2);
	});

	it("doesn't cache a failed preview", async () => {
		backend.failing = ['GET /api/inventory/auto-location'];

		await expect(resolveAuto(card(), 'foil')).rejects.toThrow();
		backend.failing = [];
		backend.autoLocation = boxA;

		const id = await resolveAuto(card(), 'foil');

		expect(id).toBe(1);
	});
});

describe('moveStack', () => {
	it('moves every copy of a split stack in one request', async () => {
		backend.rows = [row(1, 2), row(2, 3)];

		await moveStack(card(backend.rows), { finish: 'nonfoil', locationId: 1, quantity: 5 }, 7);

		expect(backend.bodyOf('POST /api/inventory/')).toEqual({ quantity: 5, storage_location_id: 7 });
	});

	it('moves to unassigned without a location', async () => {
		backend.rows = [row(1, 2)];

		await moveStack(card(backend.rows), { finish: 'nonfoil', locationId: 1, quantity: 2 }, null);

		expect(backend.bodyOf('POST /api/inventory/1/split-move')).toEqual({ quantity: 2 });
	});
});

describe('bulk actions', () => {
	it('deletes in chunks of the backend batch limit', async () => {
		const rows = Array.from({ length: 1001 }, (_, i) => row(i + 1, 1));

		const done = await deleteCopies([card(rows)], 'all');

		expect(done).toBe(true);
		const batches = backend.spy.mock.calls
			.filter(
				([input, init]) => init?.method === 'DELETE' && String(input) === '/api/inventory/batch'
			)
			.map(([, init]) => JSON.parse(String(init?.body)).ids.length);
		expect(batches).toEqual([1000, 1]);
		expect(notifications.success).toHaveBeenCalledWith('Deleted 1001 copies');
	});

	it('never asks the rules to re-sort an empty selection (that re-sorts everything)', async () => {
		const done = await resortCopies([card([row(1, 1, 3)])], 5);

		expect(done).toBe(false);
		expect(backend.requests().some((r) => r.startsWith('POST /api/inventory/resort'))).toBe(false);
	});

	it('warns when cards could not be re-read after a bulk write', async () => {
		backend.failing = ['GET /api/inventory/availability/'];

		await deleteCopies([card([row(1, 1)])], 'all');

		expect(notifications.warning).toHaveBeenCalledWith(
			expect.stringMatching(/^Couldn't reload 1 card;/)
		);
	});
});
