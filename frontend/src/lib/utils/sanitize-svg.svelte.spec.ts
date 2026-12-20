// Named *.svelte.spec.ts so it runs in the browser test project:
// sanitizeSvg depends on DOMParser, which the node project lacks.
import { afterEach, describe, expect, it } from 'vitest';
import { sanitizeSvg } from './sanitize-svg';

const SVG_NS = 'xmlns="http://www.w3.org/2000/svg"';
const XLINK_NS = 'xmlns:xlink="http://www.w3.org/1999/xlink"';

function sanitizeOrFail(raw: string): SVGSVGElement {
	const out = sanitizeSvg(raw);
	expect(out).not.toBeNull();
	return out as SVGSVGElement;
}

describe('sanitizeSvg', () => {
	afterEach(() => {
		delete (window as unknown as Record<string, unknown>).pwned;
		document.body.querySelectorAll('[data-test-host]').forEach((el) => el.remove());
	});

	it('preserves benign SVG content as a live SVG element', () => {
		const svg = sanitizeOrFail(
			`<svg ${SVG_NS} viewBox="0 0 10 10"><g><path d="M0 0h10v10H0z" fill="red" fill-rule="evenodd"/></g></svg>`
		);
		expect(svg).toBeInstanceOf(SVGSVGElement);
		expect(svg.ownerDocument).toBe(document);
		expect(svg.getAttribute('viewBox')).toBe('0 0 10 10');
		const path = svg.querySelector('g > path');
		expect(path?.getAttribute('d')).toBe('M0 0h10v10H0z');
		expect(path?.getAttribute('fill')).toBe('red');
		expect(path?.getAttribute('fill-rule')).toBe('evenodd');
	});

	it.each([
		'script',
		'foreignObject',
		'iframe',
		'object',
		'embed',
		'style',
		'use',
		'a',
		'animate',
		'set'
	])('drops <%s> elements', (tag) => {
		const svg = sanitizeOrFail(`<svg ${SVG_NS}><path d="M0 0"/><${tag}>x</${tag}></svg>`);
		expect(svg.children).toHaveLength(1);
		expect(svg.firstElementChild?.localName).toBe('path');
	});

	it('drops attributes that are not on the allowlist', () => {
		const svg = sanitizeOrFail(
			`<svg ${SVG_NS} ${XLINK_NS} onload="alert(1)" style="x"><path d="M0 0" onclick="alert(2)" ONMOUSEOVER="alert(3)" href="javascript:alert(4)" xlink:href="javascript:alert(5)"/></svg>`
		);
		expect(svg.attributes).toHaveLength(0);
		const path = svg.querySelector('path');
		expect([...(path?.attributes ?? [])].map((a) => a.name)).toEqual(['d']);
	});

	it.each([
		['comment', '<!--><img src=x onerror="window.pwned=1">-->'],
		['processing instruction', '<?x ><img src=x onerror="window.pwned=1">?>'],
		['CDATA section', '<![CDATA[</svg><img src=x onerror="window.pwned=1">]]>']
	])('does not carry over a %s that would break out when parsed as HTML', async (_, payload) => {
		const svg = sanitizeOrFail(`<svg ${SVG_NS}>${payload}<path d="M0 0"/></svg>`);
		expect(svg.childNodes).toHaveLength(1);
		expect(svg.outerHTML).not.toContain('img');

		const host = document.createElement('div');
		host.dataset.testHost = '';
		host.append(svg);
		document.body.append(host);
		await new Promise((resolve) => setTimeout(resolve, 50));

		expect(host.querySelector('img')).toBeNull();
		expect((window as unknown as Record<string, unknown>).pwned).toBeUndefined();
	});

	it('drops elements outside the SVG namespace', () => {
		const svg = sanitizeOrFail(
			`<svg ${SVG_NS}><path xmlns="http://www.w3.org/1999/xhtml" d="M0 0"/><path d="M1 1"/></svg>`
		);
		expect(svg.children).toHaveLength(1);
		expect(svg.firstElementChild?.getAttribute('d')).toBe('M1 1');
	});

	it('returns null for malformed markup', () => {
		expect(sanitizeSvg('<svg><path></svg>')).toBeNull();
		expect(sanitizeSvg('not svg at all')).toBeNull();
	});

	it('returns null when the root element is not an SVG <svg>', () => {
		expect(sanitizeSvg(`<g ${SVG_NS}><path d="M0 0"/></g>`)).toBeNull();
		expect(sanitizeSvg(`<script ${SVG_NS}>alert(1)</script>`)).toBeNull();
		expect(sanitizeSvg('<svg><path d="M0 0"/></svg>')).toBeNull();
	});
});
