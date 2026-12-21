import { describe, expect, it } from 'vitest';
import { cardSearchParams } from './card-link';

describe('cardSearchParams', () => {
	it('builds My collection params for owned cards and when owned is omitted', () => {
		expect(cardSearchParams({ printingId: 'sol-1', name: 'Sol Ring', owned: true })).toBe(
			'q=%21%22Sol+Ring%22&card=sol-1'
		);
		expect(cardSearchParams({ printingId: 'sol-1', name: 'Sol Ring' })).toBe(
			'q=%21%22Sol+Ring%22&card=sol-1'
		);
	});

	it('adds source=catalog for unowned cards', () => {
		expect(cardSearchParams({ printingId: 'crypt-1', name: 'Mana Crypt', owned: false })).toBe(
			'source=catalog&q=%21%22Mana+Crypt%22&card=crypt-1'
		);
	});

	it('strips double quotes from card names', () => {
		expect(cardSearchParams({ printingId: 'henzie-1', name: 'Henzie "Toolbox" Torre' })).toBe(
			'q=Henzie+Toolbox+Torre&card=henzie-1'
		);
	});

	it('returns undefined when printingId or name is missing or empty', () => {
		expect(cardSearchParams({ printingId: '', name: 'Sol Ring' })).toBeUndefined();
		expect(cardSearchParams({ printingId: '   ', name: 'Sol Ring' })).toBeUndefined();
		expect(cardSearchParams({ printingId: 'sol-1', name: '' })).toBeUndefined();
		expect(cardSearchParams({ printingId: 'sol-1', name: '   ' })).toBeUndefined();
		expect(cardSearchParams({ printingId: 'sol-1', name: '""' })).toBeUndefined();
		expect(cardSearchParams({})).toBeUndefined();
	});
});
