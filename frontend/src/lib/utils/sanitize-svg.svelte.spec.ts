// Named *.svelte.spec.ts so it runs in the browser test project:
// sanitizeSvg depends on DOMParser, which the node project lacks.
import { describe, expect, it } from 'vitest';
import { sanitizeSvg } from './sanitize-svg';

const SVG_NS = 'xmlns="http://www.w3.org/2000/svg"';
const XLINK_NS = 'xmlns:xlink="http://www.w3.org/1999/xlink"';

/** Sanitizes and re-parses so assertions can query the result. */
function sanitizeToDom(raw: string): Element {
	const out = sanitizeSvg(raw);
	expect(out).not.toBeNull();
	return new DOMParser().parseFromString(out as string, 'image/svg+xml').documentElement;
}

describe('sanitizeSvg', () => {
	it('preserves benign SVG content', () => {
		const svg = sanitizeToDom(
			`<svg ${SVG_NS} viewBox="0 0 10 10"><path d="M0 0h10v10H0z" fill="red"/></svg>`
		);
		expect(svg.getAttribute('viewBox')).toBe('0 0 10 10');
		expect(svg.querySelector('path')?.getAttribute('fill')).toBe('red');
	});

	it.each(['script', 'iframe', 'object', 'embed'])('removes <%s> elements', (tag) => {
		const svg = sanitizeToDom(`<svg ${SVG_NS}><path d="M0 0"/><${tag}>x</${tag}></svg>`);
		expect(svg.getElementsByTagName(tag)).toHaveLength(0);
		expect(svg.querySelector('path')).not.toBeNull();
	});

	it('removes mixed-case foreignObject and its HTML content', () => {
		const svg = sanitizeToDom(
			`<svg ${SVG_NS}><foreignObject><div xmlns="http://www.w3.org/1999/xhtml">injected</div></foreignObject></svg>`
		);
		expect(svg.getElementsByTagName('foreignObject')).toHaveLength(0);
		expect(svg.textContent).not.toContain('injected');
	});

	it('removes event-handler attributes on any element', () => {
		const svg = sanitizeToDom(
			`<svg ${SVG_NS} onload="alert(1)"><path d="M0 0" onclick="alert(2)" ONMOUSEOVER="alert(3)"/></svg>`
		);
		expect(svg.hasAttribute('onload')).toBe(false);
		expect(svg.querySelector('path')?.attributes).toHaveLength(1);
	});

	it('removes href and xlink:href from links', () => {
		const svg = sanitizeToDom(
			`<svg ${SVG_NS} ${XLINK_NS}><a href="javascript:alert(1)"/><a xlink:href="javascript:alert(2)"/></svg>`
		);
		for (const a of svg.querySelectorAll('a')) {
			expect(a.attributes).toHaveLength(0);
		}
	});

	it('keeps same-document <use> references but strips external ones', () => {
		const svg = sanitizeToDom(
			`<svg ${SVG_NS} ${XLINK_NS}><use href="#a"/><use xlink:href=" #b"/><use href="https://example.com/x.svg#c"/><use xlink:href="data:image/svg+xml,x"/></svg>`
		);
		const uses = svg.querySelectorAll('use');
		expect(uses[0].getAttribute('href')).toBe('#a');
		expect(uses[1].getAttributeNS('http://www.w3.org/1999/xlink', 'href')).toBe(' #b');
		expect(uses[2].hasAttribute('href')).toBe(false);
		expect(uses[3].attributes).toHaveLength(0);
	});

	it('returns null for malformed markup', () => {
		expect(sanitizeSvg('<svg><path></svg>')).toBeNull();
		expect(sanitizeSvg('not svg at all')).toBeNull();
	});

	it('returns null when the root element is not <svg>', () => {
		expect(sanitizeSvg(`<g ${SVG_NS}><path d="M0 0"/></g>`)).toBeNull();
	});

	it('returns null when the root element itself is dangerous', () => {
		expect(sanitizeSvg(`<script ${SVG_NS}>alert(1)</script>`)).toBeNull();
	});
});
