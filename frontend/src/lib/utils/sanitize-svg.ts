const SVG_NS = 'http://www.w3.org/2000/svg';

// Set icons are plain shapes. Anything not listed here is dropped, which
// rules out scripts, foreignObject, <style>, <use>, links and animation.
const ALLOWED_ELEMENTS = new Set([
	'svg',
	'g',
	'path',
	'circle',
	'ellipse',
	'rect',
	'line',
	'polyline',
	'polygon'
]);

// No href, event handler or style attribute is on this list.
const ALLOWED_ATTRIBUTES = new Set([
	'viewBox',
	'version',
	'width',
	'height',
	'preserveAspectRatio',
	'transform',
	'd',
	'points',
	'x',
	'y',
	'x1',
	'y1',
	'x2',
	'y2',
	'cx',
	'cy',
	'r',
	'rx',
	'ry',
	'fill',
	'fill-rule',
	'fill-opacity',
	'clip-rule',
	'opacity',
	'stroke',
	'stroke-width',
	'stroke-linecap',
	'stroke-linejoin',
	'stroke-miterlimit',
	'stroke-opacity'
]);

/**
 * Parses raw SVG markup and rebuilds it as a fresh SVG element using an
 * allowlist of shape elements and presentation attributes.
 *
 * The result is a DOM node, not a string: callers insert it directly, so
 * it is never parsed a second time. Re-parsing serialized XML as HTML
 * is what makes mutation XSS (e.g. via comments or processing
 * instructions) possible. Only allowlisted elements are copied; text,
 * comments, processing instructions and CDATA are never carried over.
 *
 * Browser-only: relies on `DOMParser` and `document`.
 *
 * @returns A detached `<svg>` element owned by `document`, or `null` if the
 *   input is not well-formed SVG with an `<svg>` root.
 */
export function sanitizeSvg(raw: string): SVGSVGElement | null {
	try {
		const doc = new DOMParser().parseFromString(raw, 'image/svg+xml');
		if (doc.querySelector('parsererror')) return null;

		const root = doc.documentElement;
		if (root?.namespaceURI !== SVG_NS || root.localName !== 'svg') return null;

		return copyAllowed(root) as SVGSVGElement;
	} catch {
		return null;
	}
}

function copyAllowed(source: Element): Element {
	const target = document.createElementNS(SVG_NS, source.localName);

	for (const attr of source.attributes) {
		// Namespaced attributes (xlink:*, xml:*, xmlns*) are never allowed.
		if (attr.namespaceURI === null && ALLOWED_ATTRIBUTES.has(attr.localName)) {
			target.setAttribute(attr.localName, attr.value);
		}
	}

	for (const child of source.children) {
		if (child.namespaceURI === SVG_NS && ALLOWED_ELEMENTS.has(child.localName)) {
			target.appendChild(copyAllowed(child));
		}
	}

	return target;
}
