import { currency } from '#lib/stores/currency.svelte.ts';

/**
 * Choose the value for the active display currency. Reads reactive state, so
 * call it inside `$derived` or the template to stay reactive.
 */
export function pickByCurrency<T>(usd: T, eur: T): T {
	return currency.current === 'eur' ? eur : usd;
}

/** Format a numeric currency value with the given symbol (e.g. "$1,234.56"). */
export function formatCurrencyValue(value: number, symbol: string): string {
	return `${symbol}${value.toLocaleString('en-US', {
		minimumFractionDigits: 2,
		maximumFractionDigits: 2
	})}`;
}

/** Format an ISO-8601 timestamp as a short relative age (e.g. "Just now", "3h ago", "2d ago"). */
export function formatRelativeAge(iso: string, nowMs: number = Date.now()): string {
	const parsed = Date.parse(iso);
	if (Number.isNaN(parsed)) return '';

	const diffMs = Math.max(0, nowMs - parsed);
	const minutes = Math.floor(diffMs / 60_000);
	if (minutes < 1) return 'Just now';
	if (minutes < 60) return `${minutes}m ago`;

	const hours = Math.floor(minutes / 60);
	if (hours < 24) return `${hours}h ago`;

	const days = Math.floor(hours / 24);
	return `${days}d ago`;
}

/** Check whether an ISO-8601 timestamp is older than the given threshold in hours. */
export function isOlderThanHours(
	iso: string | undefined,
	hours: number,
	nowMs: number = Date.now()
): boolean {
	if (!iso) return false;
	const parsed = Date.parse(iso);
	if (Number.isNaN(parsed)) return false;
	return nowMs - parsed > hours * 3_600_000;
}
