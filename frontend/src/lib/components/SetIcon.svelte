<script lang="ts" module>
	// Module-level: shared across all component instances
	// eslint-disable-next-line svelte/prefer-svelte-reactivity -- module-level cache, not reactive state
	const svgCache = new Map<string, SVGSVGElement>();
	let gradientInjected = false;

	function injectFoilGradient() {
		if (gradientInjected || typeof document === 'undefined') return;
		gradientInjected = true;

		const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
		svg.setAttribute('width', '0');
		svg.setAttribute('height', '0');
		svg.style.position = 'absolute';
		svg.innerHTML = `
			<defs>
				<linearGradient id="foil-gradient" x1="0%" y1="0%" x2="100%" y2="100%">
					<stop offset="0%" stop-color="#ea8d66" />
					<stop offset="15%" stop-color="#ea8d66" />
					<stop offset="28%" stop-color="#fdef8a" />
					<stop offset="42%" stop-color="#8bcc93" />
					<stop offset="55%" stop-color="#a6dced" />
					<stop offset="68%" stop-color="#6f75aa" />
					<stop offset="84%" stop-color="#e599c2" />
					<stop offset="100%" stop-color="#e599c2" />
				</linearGradient>
			</defs>
		`;
		document.body.appendChild(svg);
	}
</script>

<script lang="ts">
	import { browser } from '$app/env';
	import { onMount } from 'svelte';
	import { sanitizeSvg } from '#lib/utils/sanitize-svg.ts';

	interface Props {
		setCode?: string;
		setName?: string;
		rarity?: string;
		isFoil?: boolean;
	}

	let { setCode = '', setName, rarity = 'common', isFoil = false }: Props = $props();

	// Never leave role="img" without an accessible name.
	const label = $derived(setName || setCode.toUpperCase());

	// A sanitized, detached node: cloned into the DOM, never re-parsed as HTML.
	let svgNode = $state<SVGSVGElement | null>(null);

	function renderIcon(target: HTMLElement) {
		target.replaceChildren(...(svgNode ? [svgNode.cloneNode(true)] : []));
	}

	onMount(() => {
		injectFoilGradient();
	});

	$effect(() => {
		const code = setCode?.toLowerCase();
		if (!code || !browser) {
			svgNode = null;
			return;
		}

		// Check cache first
		const cached = svgCache.get(code);
		if (cached) {
			svgNode = cached;
			return;
		}

		svgNode = null;
		const controller = new AbortController();

		// Fetch, sanitize, and cache
		fetch(`/api/sets/code/${encodeURIComponent(code)}/icon`, { signal: controller.signal })
			.then((res) => (res.ok ? res.text() : null))
			.then((raw) => {
				if (controller.signal.aborted) return;
				if (raw) {
					const safe = sanitizeSvg(raw);
					if (safe) {
						svgCache.set(code, safe);
						svgNode = safe;
						return;
					}
				}
				svgNode = null;
			})
			.catch(() => {
				if (!controller.signal.aborted) {
					svgNode = null;
				}
			});

		return () => controller.abort();
	});
</script>

<span
	class="set-icon"
	class:foil={isFoil}
	class:rarity-common={rarity === 'common'}
	class:rarity-uncommon={rarity === 'uncommon'}
	class:rarity-rare={rarity === 'rare'}
	class:rarity-mythic={rarity === 'mythic'}
	title={`${label} (${isFoil ? 'Foil' : 'Non-foil'} ${rarity})`}
	role="img"
	aria-label={label}
	{@attach renderIcon}></span>

<style>
	.set-icon {
		display: inline-block;
		width: 2em;
		height: 2em;
		vertical-align: middle;
		/* The icon is third-party SVG: keep it from painting outside its box. */
		overflow: hidden;
	}

	.set-icon :global(svg) {
		width: 100%;
		height: 100%;
		fill: currentColor;
	}

	/* Scryfall set SVGs often carry hardcoded fill="#000" / fill="#444" (and
	   rarely stroke="#000") on inner <path>/<g> elements, which overrides
	   inherited fill on <svg>. Re-bind explicit non-"none" fill/stroke so
	   rarity colours, foil gradients, and dark themes apply to every icon. */
	.set-icon :global(svg [fill]:not([fill='none' i])) {
		fill: currentColor;
	}

	.set-icon :global(svg [stroke]:not([stroke='none' i])) {
		stroke: currentColor;
	}

	/* Rarity colors from keyrune.css; common adapts to every light & dark theme */
	.rarity-common {
		color: var(--color-base-content, #1a1718);
	}

	.rarity-uncommon {
		color: #707883;
	}

	.rarity-rare {
		color: #a58e4a;
	}

	.rarity-mythic {
		color: #bf4427;
	}

	/* Foil effect - rainbow gradient matching keyrune.css */
	.set-icon.foil :global(svg),
	.set-icon.foil :global(svg [fill]:not([fill='none' i])) {
		fill: url(#foil-gradient);
	}

	.set-icon.foil :global(svg [stroke]:not([stroke='none' i])) {
		stroke: url(#foil-gradient);
	}
</style>
