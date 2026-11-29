import { refreshAll } from '$app/navigation';
import { deserialize } from '$app/forms';
import type { DragDropState } from '@thisux/sveltednd';
import { notifications } from '../stores/notifications.svelte';
import { getActionError } from '../utils/form-actions';
import type { RuntimeStorageLocation as StorageLocation } from '../types/runtime';

type SortOrderUpdate = { id: number; sort_order: number };

const SAVE_ERROR = 'Failed to save storage location order';

/**
 * Manages manual reordering of storage locations with optimistic updates.
 *
 * Reorders are applied to `displayed` immediately and persisted via the page's
 * `?/reorder` form action. Moves made while a save is in flight are coalesced:
 * only the latest order is sent once the current request finishes. Optimistic
 * state is cleared after the final save (or on failure) and server data is
 * re-fetched via `refreshAll`.
 */
export function useStorageReorder(getLocations: () => StorageLocation[]) {
	let optimistic = $state<StorageLocation[] | null>(null);
	const displayed = $derived(optimistic ?? getLocations());

	let isSaving = false;
	let pending: SortOrderUpdate[] | null = null;

	function takePending() {
		const next = pending;
		pending = null;
		return next;
	}

	function move(fromIndex: number, toIndex: number) {
		const count = displayed.length;
		if (
			fromIndex < 0 ||
			toIndex < 0 ||
			fromIndex >= count ||
			toIndex >= count ||
			fromIndex === toIndex
		) {
			return;
		}

		const next = [...displayed];
		const [moved] = next.splice(fromIndex, 1);
		next.splice(toIndex, 0, moved);

		const updated = next.map((loc, idx) => ({ ...loc, sort_order: idx + 1 }));

		optimistic = updated;
		void persist(updated.map((loc) => ({ id: loc.id, sort_order: loc.sort_order })));
	}

	function handleDrop(state: DragDropState<StorageLocation>) {
		const { draggedItem, targetContainer } = state;
		if (!draggedItem || targetContainer === undefined || targetContainer === null) return;

		const targetIndex = parseInt(targetContainer, 10);
		const draggedIndex = displayed.findIndex((loc) => loc.id === draggedItem.id);
		if (Number.isNaN(targetIndex) || draggedIndex === -1) return;

		move(draggedIndex, targetIndex);
	}

	async function persist(updates: SortOrderUpdate[]) {
		if (isSaving) {
			pending = updates;
			return;
		}

		isSaving = true;
		let current: SortOrderUpdate[] | null = updates;

		try {
			while (current) {
				const formData = new FormData();
				formData.append('updates', JSON.stringify(current));

				const response = await fetch('?/reorder', { method: 'POST', body: formData });
				const result = deserialize(await response.text());

				if (result.type !== 'success') {
					notifications.error(
						result.type === 'failure' ? getActionError(result.data, SAVE_ERROR) : SAVE_ERROR
					);
					await refreshAll().catch(() => {});
					break;
				}

				current = takePending();
				if (current) continue;

				await refreshAll();
				current = takePending();
			}
		} catch {
			notifications.error(SAVE_ERROR);
			await refreshAll().catch(() => {});
		} finally {
			optimistic = null;
			pending = null;
			isSaving = false;
		}
	}

	return {
		get displayed() {
			return displayed;
		},
		moveUp: (index: number) => move(index, index - 1),
		moveDown: (index: number) => move(index, index + 1),
		handleDrop
	};
}
