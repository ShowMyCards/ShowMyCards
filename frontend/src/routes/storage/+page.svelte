<script lang="ts">
	import { enhance } from '$app/forms';
	import {
		PageHeader,
		Modal,
		EmptyState,
		FormField,
		Notification,
		StorageLocationRow,
		notifications,
		getActionError,
		useStorageReorder
	} from '#lib';
	import type { PageData } from './$types';
	import { Plus } from '@lucide/svelte';

	let { data }: { data: PageData } = $props();

	// Server data overlaid with any in-flight optimistic reorder
	const reorder = useStorageReorder(() => data.locations || []);
	const displayedLocations = $derived(reorder.displayed);

	let showCreateModal = $state(false);
	let isCreating = $state(false);

	// Create form state
	let createFormValues = $state({
		name: '',
		storage_type: 'Box' as 'Box' | 'Binder'
	});
</script>

<svelte:head>
	<title>Storage Locations - ShowMyCards</title>
</svelte:head>

<div class="container mx-auto px-4 py-8 max-w-7xl">
	<PageHeader title="Storage Locations" description="Manage where you store your card collection">
		{#snippet actions()}
			<button onclick={() => (showCreateModal = true)} class="btn btn-primary">
				<Plus class="w-4 h-4" />
				New Location
			</button>
		{/snippet}
	</PageHeader>

	{#if data.error}
		<Notification type="error">{data.error}</Notification>
	{:else if displayedLocations.length === 0}
		<EmptyState message="No storage locations yet">
			<button onclick={() => (showCreateModal = true)} class="btn btn-primary">
				Create your first location
			</button>
		</EmptyState>
	{:else}
		<div class="card bg-base-200 shadow-lg">
			<div class="card-body p-0">
				<div class="divide-y divide-base-300">
					{#each displayedLocations as location, index (location.id)}
						<StorageLocationRow
							{location}
							{index}
							total={displayedLocations.length}
							onDrop={reorder.handleDrop}
							onMoveUp={() => reorder.moveUp(index)}
							onMoveDown={() => reorder.moveDown(index)} />
					{/each}
				</div>
			</div>
		</div>
	{/if}
</div>

<!-- Create Modal -->
<Modal
	open={showCreateModal}
	onClose={() => (showCreateModal = false)}
	title="Create Storage Location">
	<form
		method="POST"
		action="?/create"
		use:enhance={() => {
			isCreating = true;
			return async ({ result, update }) => {
				isCreating = false;

				// Update the page data first
				await update();

				// Then show notifications based on result
				if (result.type === 'success') {
					notifications.success('Storage location created successfully!');
					// Close modal on success
					showCreateModal = false;
					createFormValues = { name: '', storage_type: 'Box' };
				} else if (result.type === 'failure') {
					const errorMsg = getActionError(result.data, 'Failed to create storage location');
					notifications.error(errorMsg);
				}
			};
		}}>
		<div class="space-y-4">
			<FormField
				label="Name"
				id="create-name"
				name="name"
				placeholder="e.g., Living Room Shelf"
				bind:value={createFormValues.name}
				helper="A descriptive name for this storage location"
				required />

			<FormField label="Storage Type" id="create-type" required>
				<select
					id="create-type"
					name="storage_type"
					bind:value={createFormValues.storage_type}
					class="select select-bordered w-full">
					<option value="Box">Box</option>
					<option value="Binder">Binder</option>
				</select>
			</FormField>
		</div>

		<div class="modal-action">
			<button
				type="button"
				onclick={() => (showCreateModal = false)}
				disabled={isCreating}
				class="btn bg-base-100">
				Cancel
			</button>
			<button type="submit" disabled={isCreating} class="btn btn-primary">
				{#if isCreating}
					<span class="loading loading-spinner loading-sm"></span>
					Creating...
				{:else}
					Create
				{/if}
			</button>
		</div>
	</form>
</Modal>

<style>
	:global(.dragging) {
		opacity: 0.5;
		box-shadow:
			0 10px 15px -3px rgb(0 0 0 / 0.1),
			0 4px 6px -4px rgb(0 0 0 / 0.1);
	}

	:global(.drag-over) {
		background-color: color-mix(in oklab, var(--color-primary) 15%, transparent);
		box-shadow: 0 0 0 2px color-mix(in oklab, var(--color-primary) 30%, transparent);
		transform: scale(1.01);
	}
</style>
