<script lang="ts">
	import { resolve } from '$app/paths';
	import { Archive, Download, Search } from '@lucide/svelte';

	interface Props {
		/** Storage already exists, so don't prompt the user to set it up. */
		hasStorage?: boolean;
	}

	let { hasStorage = false }: Props = $props();
</script>

<section
	aria-labelledby="dashboard-onboarding-heading"
	class="card bg-base-200 border border-base-300 shadow-sm">
	<div class="card-body p-6 gap-5">
		<div class="space-y-1">
			<h2 id="dashboard-onboarding-heading" class="card-title text-lg">
				Get started with ShowMyCards
			</h2>
			<p class="text-sm text-base-content/70">
				{#if hasStorage}
					Your storage is ready. Add your first cards to unlock live collection stats, deck
					tracking, and top card highlights.
				{:else}
					Your collection is empty. Add your first cards or organize your storage boxes and binders
					to unlock live collection stats, deck tracking, and top card highlights.
				{/if}
			</p>
		</div>

		<div class="grid grid-cols-1 gap-3 {hasStorage ? 'sm:grid-cols-2' : 'sm:grid-cols-3'}">
			<a
				href={resolve('/cards?source=catalog')}
				class="card bg-base-100 border border-base-300 hover:border-primary/50 hover:shadow-sm transition-all">
				<div class="card-body p-4 gap-1.5">
					<div class="flex items-center gap-2 font-semibold text-sm">
						<Search class="w-4 h-4 text-primary" aria-hidden="true" />
						Search Cards
					</div>
					<p class="text-xs text-base-content/70">Find printings and add them to your inventory</p>
				</div>
			</a>

			<a
				href={resolve('import')}
				class="card bg-base-100 border border-base-300 hover:border-primary/50 hover:shadow-sm transition-all">
				<div class="card-body p-4 gap-1.5">
					<div class="flex items-center gap-2 font-semibold text-sm">
						<Download class="w-4 h-4 text-secondary" aria-hidden="true" />
						Import a List
					</div>
					<p class="text-xs text-base-content/70">
						Bulk-import cards from ManaBox, Moxfield, or text
					</p>
				</div>
			</a>

			{#if !hasStorage}
				<a
					href={resolve('storage')}
					class="card bg-base-100 border border-base-300 hover:border-primary/50 hover:shadow-sm transition-all">
					<div class="card-body p-4 gap-1.5">
						<div class="flex items-center gap-2 font-semibold text-sm">
							<Archive class="w-4 h-4 text-accent" aria-hidden="true" />
							Set Up Storage
						</div>
						<p class="text-xs text-base-content/70">
							Create boxes and binders to keep cards sorted
						</p>
					</div>
				</a>
			{/if}
		</div>
	</div>
</section>
