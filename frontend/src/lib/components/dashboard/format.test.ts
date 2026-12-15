import { afterEach, describe, expect, it } from 'vitest';
import { currency } from '#lib/stores/currency.svelte.ts';
import { formatCurrencyValue, formatRelativeAge, isOlderThanHours, pickByCurrency } from './format';

describe('dashboard format helpers', () => {
	afterEach(() => {
		currency.set('usd');
	});

	it('picks the value for the active currency', () => {
		currency.set('usd');
		expect(pickByCurrency(1, 2)).toBe(1);
		currency.set('eur');
		expect(pickByCurrency(1, 2)).toBe(2);
	});

	it('formats currency values with two decimal places and separators', () => {
		expect(formatCurrencyValue(0, '$')).toBe('$0.00');
		expect(formatCurrencyValue(1234.5, '€')).toBe('€1,234.50');
	});

	it('formats relative ages across seconds, minutes, hours, and days', () => {
		const now = Date.parse('2026-12-02T12:00:00Z');
		expect(formatRelativeAge('2026-12-02T11:59:30Z', now)).toBe('Just now');
		expect(formatRelativeAge('2026-12-02T11:45:00Z', now)).toBe('15m ago');
		expect(formatRelativeAge('2026-12-02T09:00:00Z', now)).toBe('3h ago');
		expect(formatRelativeAge('2026-11-30T12:00:00Z', now)).toBe('2d ago');
		expect(formatRelativeAge('not-a-date', now)).toBe('');
	});

	it('checks staleness against an hour threshold', () => {
		const now = Date.parse('2026-12-02T12:00:00Z');
		expect(isOlderThanHours(undefined, 48, now)).toBe(false);
		expect(isOlderThanHours('invalid', 48, now)).toBe(false);
		expect(isOlderThanHours('2026-12-01T12:00:00Z', 48, now)).toBe(false);
		expect(isOlderThanHours('2026-11-30T11:59:00Z', 48, now)).toBe(true);
	});
});
