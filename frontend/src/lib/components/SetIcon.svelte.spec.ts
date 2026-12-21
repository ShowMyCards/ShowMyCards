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

	it('renders fetched SVG only after sanitizing it', async () => {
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

	it('falls back to the set code for the accessible name when setName is empty', async () => {
		vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response('not found', { status: 404 }));

		await render(SetIcon, { setCode: 'abc', setName: '' });

		await expect.element(page.getByRole('img', { name: 'ABC' })).toBeInTheDocument();
	});

	it('overrides hardcoded fill="#000" with the rarity color', async () => {
		const svg =
			'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path d="M0 0h10v10H0z" fill="#000"/></svg>';
		vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(svg, { status: 200 }));

		await render(SetIcon, {
			setCode: 'mythic-fill',
			setName: 'Dominaria United',
			rarity: 'mythic',
			isFoil: false
		});

		const icon = page.getByRole('img', { name: 'Dominaria United' });
		await vi.waitFor(() => {
			expect(icon.element().querySelector('svg path')).not.toBeNull();
		});
		const path = icon.element().querySelector('svg path')!;
		expect(getComputedStyle(path).fill).toBe('rgb(191, 68, 39)');
	});

	it('overrides hardcoded fill="#000" with the foil gradient when isFoil is true', async () => {
		const svg =
			'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path d="M0 0h10v10H0z" fill="#000"/></svg>';
		vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(svg, { status: 200 }));

		await render(SetIcon, {
			setCode: 'foil-fill',
			setName: 'Modern Horizons 2',
			rarity: 'mythic',
			isFoil: true
		});

		const icon = page.getByRole('img', { name: 'Modern Horizons 2' });
		await vi.waitFor(() => {
			expect(icon.element().querySelector('svg path')).not.toBeNull();
		});
		const path = icon.element().querySelector('svg path')!;
		expect(getComputedStyle(path).fill).toMatch(/url\(.*#foil-gradient.*\)/);
	});

	it('preserves fill="none" while recoloring nested fill="#000" and stroke="#000"', async () => {
		const svg =
			'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><g fill="none"><g fill="#000"><path d="M0 0h5v5H0z"/></g><path d="M5 5h5v5H5z"/></g><path d="M0 5h10" fill="#000" stroke="#000"/></svg>';
		vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(svg, { status: 200 }));

		await render(SetIcon, {
			setCode: 'nested-fill',
			setName: 'War of the Spark',
			rarity: 'rare',
			isFoil: false
		});

		const icon = page.getByRole('img', { name: 'War of the Spark' });
		await vi.waitFor(() => {
			expect(icon.element().querySelectorAll('svg path')).toHaveLength(3);
		});
		const paths = icon.element().querySelectorAll('svg path');
		expect(getComputedStyle(paths[0]).fill).toBe('rgb(165, 142, 74)');
		expect(getComputedStyle(paths[1]).fill).toBe('none');
		expect(getComputedStyle(paths[2]).stroke).toBe('rgb(165, 142, 74)');
	});

	it('adapts common rarity color to --color-base-content for any theme', async () => {
		const svg =
			'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path d="M0 0h10v10H0z" fill="#000"/></svg>';
		vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(svg, { status: 200 }));

		const previous = document.documentElement.style.getPropertyValue('--color-base-content');
		document.documentElement.style.setProperty('--color-base-content', 'rgb(230, 230, 230)');
		try {
			await render(SetIcon, {
				setCode: 'common-theme',
				setName: 'Prophecy',
				rarity: 'common',
				isFoil: false
			});

			const icon = page.getByRole('img', { name: 'Prophecy' });
			await vi.waitFor(() => {
				expect(icon.element().querySelector('svg path')).not.toBeNull();
			});
			const path = icon.element().querySelector('svg path')!;
			expect(getComputedStyle(path).fill).toBe('rgb(230, 230, 230)');
		} finally {
			if (previous) {
				document.documentElement.style.setProperty('--color-base-content', previous);
			} else {
				document.documentElement.style.removeProperty('--color-base-content');
			}
		}
	});
});
