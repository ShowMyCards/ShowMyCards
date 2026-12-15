<script lang="ts" module>
	// Module-level: shared across all component instances
	// eslint-disable-next-line svelte/prefer-svelte-reactivity -- module-level cache, not reactive state
	const svgCache = new Map<string, string>();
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

	// Compared against lowercased localName: selectors are case-sensitive in
	// XML documents, so querySelectorAll('foreignobject') never matches.
	const DANGEROUS_SVG_ELEMENTS = new Set(['script', 'foreignobject', 'iframe', 'object', 'embed']);
	const EVENT_ATTR_PATTERN = /^on/i;

	function sanitizeSvg(raw: string): string | null {
		try {
			const parser = new DOMParser();
			const doc = parser.parseFromString(raw, 'image/svg+xml');

			const parserError = doc.querySelector('parsererror');
			if (parserError) return null;

			for (const el of [...doc.querySelectorAll('*')]) {
				if (DANGEROUS_SVG_ELEMENTS.has(el.localName.toLowerCase())) {
					el.remove();
				}
			}

			for (const el of doc.querySelectorAll('*')) {
				for (const attr of [...el.attributes]) {
					if (EVENT_ATTR_PATTERN.test(attr.localName)) {
						el.removeAttributeNode(attr);
						continue;
					}
					// localName covers both `href` and namespaced `xlink:href`.
					// Only same-document <use> references (#id) are kept.
					if (attr.localName === 'href') {
						const isLocalUseRef = el.localName === 'use' && attr.value.trim().startsWith('#');
						if (!isLocalUseRef) el.removeAttributeNode(attr);
					}
				}
			}

			const svgEl = doc.documentElement;
			if (svgEl?.localName !== 'svg') return null;
			return svgEl.outerHTML;
		} catch {
			return null;
		}
	}
</script>

<script lang="ts">
	import { browser } from '$app/env';
	import { onMount } from 'svelte';

	interface Props {
		setCode?: string;
		setName?: string;
		rarity?: string;
		isFoil?: boolean;
	}

	let { setCode = '', setName, rarity = 'common', isFoil = false }: Props = $props();

	// Never leave role="img" without an accessible name.
	const label = $derived(setName || setCode.toUpperCase());

	let svgContent = $state<string | null>(null);

	onMount(() => {
		injectFoilGradient();
	});

	$effect(() => {
		const code = setCode?.toLowerCase();
		if (!code || !browser) {
			svgContent = null;
			return;
		}

		// Check cache first
		const cached = svgCache.get(code);
		if (cached) {
			svgContent = cached;
			return;
		}

		svgContent = null;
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
						svgContent = safe;
						return;
					}
				}
				svgContent = null;
			})
			.catch(() => {
				if (!controller.signal.aborted) {
					svgContent = null;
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
	aria-label={label}>
	{#if svgContent}
		<!-- eslint-disable-next-line svelte/no-at-html-tags -- SVG content is sanitized by sanitizeSvg() -->
		{@html svgContent}
	{/if}
</span>

<style>
	.set-icon {
		display: inline-block;
		width: 2em;
		height: 2em;
		vertical-align: middle;
	}

	.set-icon :global(svg) {
		width: 100%;
		height: 100%;
		fill: currentColor;
	}

	/* Rarity colors from keyrune.css */
	.rarity-common {
		color: #1a1718;
	}

	:global([data-theme='dark']) .rarity-common,
	:global(.dark) .rarity-common {
		color: oklch(0.9 0 0);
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
	.foil :global(svg) {
		fill: url(#foil-gradient);
	}
</style>
