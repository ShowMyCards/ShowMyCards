function cardQuery(name: string): string {
	// cardquery's quoted string reader does not support escaped quotes; fall back
	// to unquoted words for the few card names containing `"`.
	return name.includes('"') ? name.replaceAll('"', '').trim() : `!"${name}"`;
}

/**
 * Builds the query string for `/cards` that searches for a card by its canonical
 * English Oracle name and opens the detail panel for `printingId`.
 *
 * Returns `undefined` when `printingId` or `name` is missing so callers can
 * omit the link rather than navigating to an empty search.
 */
export function cardSearchParams(options: {
	printingId?: string;
	name?: string;
	owned?: boolean;
}): string | undefined {
	const printingId = options.printingId?.trim();
	const name = options.name?.trim();
	if (!printingId || !name) return undefined;

	const q = cardQuery(name);
	if (!q) return undefined;

	const params = new URLSearchParams();
	if (options.owned === false) params.set('source', 'catalog');
	params.set('q', q);
	params.set('card', printingId);
	return params.toString();
}
