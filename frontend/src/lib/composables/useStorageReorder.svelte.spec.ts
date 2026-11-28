import { afterEach, describe, expect, it, vi } from 'vitest';
import { refreshAll } from '$app/navigation';
import type { DragDropState } from '@thisux/sveltednd';
import { notifications } from '../stores/notifications.svelte';
import type { RuntimeStorageLocation as StorageLocation } from '../types/runtime';
import { useStorageReorder } from './useStorageReorder.svelte';

vi.mock('$app/navigation', () => ({ refreshAll: vi.fn(), afterNavigate: vi.fn() }));
// Kit's real `deserialize` needs the client transport, which never initialises under Vitest.
vi.mock('$app/forms', () => ({ deserialize: (text: string) => JSON.parse(text) }));

function makeLocation(id: number, name: string, sortOrder: number): StorageLocation {
	return {
		id,
		created_at: '2026-10-08T10:00:00Z',
		updated_at: '2026-10-08T10:00:00Z',
		name,
		storage_type: 'Box',
		sort_order: sortOrder
	};
}

const SERVER = [makeLocation(1, 'A', 1), makeLocation(2, 'B', 2), makeLocation(3, 'C', 3)];

function names(locations: StorageLocation[]) {
	return locations.map((l) => l.name);
}

function successResponse() {
	return new Response(JSON.stringify({ type: 'success', status: 200 }), { status: 200 });
}

function failureResponse(message: string) {
	return new Response(JSON.stringify({ type: 'failure', status: 500, data: { error: message } }), {
		status: 500
	});
}

function payload(call: Parameters<typeof fetch>) {
	const formData = call[1]?.body as FormData;
	return JSON.parse(String(formData.get('updates')));
}

function deferred<T>() {
	let resolve!: (value: T) => void;
	const promise = new Promise<T>((res) => (resolve = res));
	return { promise, resolve };
}

describe('useStorageReorder', () => {
	afterEach(() => {
		vi.restoreAllMocks();
		vi.mocked(refreshAll).mockReset();
		notifications.clear();
	});

	it('shows server data when no reorder is in flight', () => {
		const reorder = useStorageReorder(() => SERVER);
		expect(names(reorder.displayed)).toEqual(['A', 'B', 'C']);
	});

	it('ignores moves past either end of the list', () => {
		const fetchSpy = vi.spyOn(globalThis, 'fetch');
		const reorder = useStorageReorder(() => SERVER);

		reorder.moveUp(0);
		reorder.moveDown(2);

		expect(fetchSpy).not.toHaveBeenCalled();
		expect(names(reorder.displayed)).toEqual(['A', 'B', 'C']);
	});

	it('applies the move optimistically and persists the full renumbered order', async () => {
		const save = deferred<Response>();
		const fetchSpy = vi.spyOn(globalThis, 'fetch').mockReturnValueOnce(save.promise);
		vi.mocked(refreshAll).mockResolvedValue(undefined);
		const reorder = useStorageReorder(() => SERVER);

		reorder.moveDown(0);

		expect(names(reorder.displayed)).toEqual(['B', 'A', 'C']);
		expect(payload(fetchSpy.mock.calls[0])).toEqual([
			{ id: 2, sort_order: 1 },
			{ id: 1, sort_order: 2 },
			{ id: 3, sort_order: 3 }
		]);

		save.resolve(successResponse());
		await vi.waitFor(() => expect(refreshAll).toHaveBeenCalledTimes(1));
		// Optimistic overlay clears once saving settles, falling back to server data
		await vi.waitFor(() => expect(names(reorder.displayed)).toEqual(['A', 'B', 'C']));
	});

	it('coalesces moves made during an in-flight save into one follow-up request', async () => {
		const first = deferred<Response>();
		const fetchSpy = vi
			.spyOn(globalThis, 'fetch')
			.mockReturnValueOnce(first.promise)
			.mockResolvedValueOnce(successResponse());
		vi.mocked(refreshAll).mockResolvedValue(undefined);
		const reorder = useStorageReorder(() => SERVER);

		reorder.moveDown(0); // B A C
		reorder.moveDown(1); // B C A (queued)
		reorder.moveUp(1); // C B A (replaces queued)

		expect(names(reorder.displayed)).toEqual(['C', 'B', 'A']);
		expect(fetchSpy).toHaveBeenCalledTimes(1);

		first.resolve(successResponse());
		await vi.waitFor(() => expect(fetchSpy).toHaveBeenCalledTimes(2));
		expect(payload(fetchSpy.mock.calls[1])).toEqual([
			{ id: 3, sort_order: 1 },
			{ id: 2, sort_order: 2 },
			{ id: 1, sort_order: 3 }
		]);
		await vi.waitFor(() => expect(refreshAll).toHaveBeenCalledTimes(1));
	});

	it('notifies, refreshes, and drops the optimistic order when the save fails', async () => {
		vi.spyOn(globalThis, 'fetch').mockResolvedValueOnce(failureResponse('Database locked'));
		vi.mocked(refreshAll).mockResolvedValue(undefined);
		const errorSpy = vi.spyOn(notifications, 'error');
		const reorder = useStorageReorder(() => SERVER);

		reorder.moveDown(0);

		await vi.waitFor(() => expect(errorSpy).toHaveBeenCalledWith('Database locked'));
		expect(refreshAll).toHaveBeenCalledTimes(1);
		expect(names(reorder.displayed)).toEqual(['A', 'B', 'C']);
	});

	it('moves the dragged location to the drop target index', () => {
		const fetchSpy = vi.spyOn(globalThis, 'fetch').mockReturnValue(new Promise(() => {}));
		const reorder = useStorageReorder(() => SERVER);

		reorder.handleDrop({
			draggedItem: SERVER[2],
			sourceContainer: '2',
			targetContainer: '0'
		} as DragDropState<StorageLocation>);

		expect(names(reorder.displayed)).toEqual(['C', 'A', 'B']);
		expect(fetchSpy).toHaveBeenCalledTimes(1);
	});
});
