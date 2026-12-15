// Compared against lowercased localName: selectors are case-sensitive in
// XML documents, so querySelectorAll('foreignobject') never matches.
const DANGEROUS_SVG_ELEMENTS = new Set(['script', 'foreignobject', 'iframe', 'object', 'embed']);
const EVENT_ATTR_PATTERN = /^on/i;

/**
 * Sanitizes raw SVG markup for inline rendering via `{@html}`.
 *
 * Removes script-capable elements, event-handler attributes, and every
 * `href` / `xlink:href` except same-document `#id` references on `<use>`.
 * Browser-only: relies on `DOMParser`.
 *
 * @returns The sanitized `<svg>` markup, or `null` if the input is not
 *   well-formed SVG.
 */
export function sanitizeSvg(raw: string): string | null {
	try {
		const doc = new DOMParser().parseFromString(raw, 'image/svg+xml');

		if (doc.querySelector('parsererror')) return null;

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
