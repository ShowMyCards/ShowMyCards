import { page } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import SetIcon from './SetIcon.svelte';

const VALID_SVG =
	'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path d="M0 0h10v10H0z"/></svg>';

describe('SetIcon', () => {
	afterEach(() => {
		vi.restoreAllMocks();
	});

	it('fetches the icon from /api/sets/code/:code/icon and renders the sanitized SVG', async () => {
		const fetchSpy = vi
			.spyOn(globalThis, 'fetch')
			.mockResolvedValue(new Response(VALID_SVG, { status: 200 }));

		await render(SetIcon, {
			setCode: 'WOT',
			setName: 'Wilds of Eldraine: Enchanting Tales',
			rarity: 'mythic',
			isFoil: true
		});

		await vi.waitFor(() => {
			expect(fetchSpy).toHaveBeenCalledWith(
				'/api/sets/code/wot/icon',
				expect.objectContaining({ signal: expect.any(AbortSignal) })
			);
		});

		const icon = page.getByRole('img', { name: 'Wilds of Eldraine: Enchanting Tales' });
		await expect.element(icon).toBeInTheDocument();
		await vi.waitFor(() => {
			expect(icon.element().querySelector('svg path')).not.toBeNull();
		});
	});

	it('strips dangerous elements and event attributes from fetched SVG', async () => {
		const maliciousSvg =
			'<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"><script>alert(2)</script><path d="M0 0h10v10H0z" onclick="alert(3)"/></svg>';
		vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(maliciousSvg, { status: 200 }));

		await render(SetIcon, {
			setCode: 'dmu',
			setName: 'Dominaria United',
			rarity: 'rare',
			isFoil: false
		});

		const icon = page.getByRole('img', { name: 'Dominaria United' });
		await vi.waitFor(() => {
			expect(icon.element().querySelector('svg path')).not.toBeNull();
		});
		expect(icon.element().querySelector('script')).toBeNull();
		expect(icon.element().querySelector('svg')?.getAttribute('onload')).toBeNull();
		expect(icon.element().querySelector('path')?.getAttribute('onclick')).toBeNull();
	});

	it('leaves the icon blank without throwing when the icon endpoint returns 404', async () => {
		const fetchSpy = vi
			.spyOn(globalThis, 'fetch')
			.mockResolvedValue(new Response('not found', { status: 404 }));

		await render(SetIcon, {
			setCode: 'missing-set',
			setName: 'Unknown Set',
			rarity: 'common',
			isFoil: false
		});

		await vi.waitFor(() => {
			expect(fetchSpy).toHaveBeenCalledWith(
				'/api/sets/code/missing-set/icon',
				expect.objectContaining({ signal: expect.any(AbortSignal) })
			);
		});

		// Let the fetch promise chain settle; asserting immediately would also
		// pass while the request is still pending.
		await new Promise((resolve) => setTimeout(resolve, 0));

		const icon = page.getByRole('img', { name: 'Unknown Set' });
		await expect.element(icon).toBeInTheDocument();
		expect(icon.element().querySelector('svg')).toBeNull();
	});

	it('strips javascript: links, including namespaced xlink:href', async () => {
		const maliciousSvg =
			'<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">' +
			'<defs><path id="p" d="M0 0h10v10H0z"/></defs>' +
			'<a xlink:href="javascript:alert(1)"><path d="M0 0h1v1z"/></a>' +
			'<a href="javascript:alert(2)"><path d="M0 0h1v1z"/></a>' +
			'<use href="#p"/><use xlink:href="https://example.com/x.svg#p"/></svg>';
		vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(maliciousSvg, { status: 200 }));

		await render(SetIcon, { setCode: 'xlk', setName: 'Xlink Set' });

		const icon = page.getByRole('img', { name: 'Xlink Set' });
		await vi.waitFor(() => {
			expect(icon.element().querySelector('svg')).not.toBeNull();
		});
		const root = icon.element();
		for (const a of root.querySelectorAll('a')) {
			expect(a.hasAttribute('href')).toBe(false);
			expect(a.hasAttribute('xlink:href')).toBe(false);
		}
		const uses = root.querySelectorAll('use');
		expect(uses[0].getAttribute('href')).toBe('#p');
		expect(uses[1].hasAttribute('xlink:href')).toBe(false);
	});

	it('removes foreignObject despite its mixed-case element name', async () => {
		const maliciousSvg =
			'<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0h10v10H0z"/>' +
			'<foreignObject><div xmlns="http://www.w3.org/1999/xhtml">injected</div></foreignObject></svg>';
		vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(maliciousSvg, { status: 200 }));

		await render(SetIcon, { setCode: 'fob', setName: 'Foreign Set' });

		const icon = page.getByRole('img', { name: 'Foreign Set' });
		await vi.waitFor(() => {
			expect(icon.element().querySelector('svg path')).not.toBeNull();
		});
		expect(icon.element().querySelector('foreignObject')).toBeNull();
		expect(icon.element().textContent).not.toContain('injected');
	});

	it('falls back to the set code for the accessible name when setName is empty', async () => {
		vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response('not found', { status: 404 }));

		await render(SetIcon, { setCode: 'abc', setName: '' });

		await expect.element(page.getByRole('img', { name: 'ABC' })).toBeInTheDocument();
	});
});
