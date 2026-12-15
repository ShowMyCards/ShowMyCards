<script lang="ts" module>
	/** Shared interaction styles for clickable rows inside a dashboard panel. */
	export const panelRowLinkClass =
		'group rounded-lg hover:bg-base-300/60 transition-colors focus-visible:outline-2 focus-visible:outline-primary';

	/** Wrapper for a panel's list of rows. */
	export const panelRowsClass = 'divide-y divide-base-300 -mx-2';
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { resolve } from '$app/paths';
	import { ArrowRight, type LucideIcon } from '@lucide/svelte';

	interface Props {
		title: string;
		headingId: string;
		icon: LucideIcon;
		iconClass: string;
		/** Optional header link. The type requires the caller to pass resolve() output. */
		link?: { href: ReturnType<typeof resolve>; label: string };
		children: Snippet;
	}

	let { title, headingId, icon: Icon, iconClass, link, children }: Props = $props();
</script>

<section aria-labelledby={headingId} class="card bg-base-200 border border-base-300 shadow-sm">
	<div class="card-body p-5 gap-3">
		<div class="flex items-center justify-between gap-2">
			<h2 id={headingId} class="card-title text-base flex items-center gap-2">
				<Icon class="w-4 h-4 {iconClass}" aria-hidden="true" />
				{title}
			</h2>
			{#if link}
				<!-- href is typed as resolve() output, so callers have already resolved it -->
				<!-- eslint-disable svelte/no-navigation-without-resolve -->
				<a
					href={link.href}
					class="link link-hover text-xs font-medium text-base-content/70 hover:text-primary inline-flex items-center gap-1">
					{link.label}
					<ArrowRight class="w-3.5 h-3.5" aria-hidden="true" />
				</a>
				<!-- eslint-enable svelte/no-navigation-without-resolve -->
			{/if}
		</div>

		{@render children()}
	</div>
</section>
