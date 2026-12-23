import type { HandleServerError } from '@sveltejs/kit/hooks';

/**
 * Global server-side error handler. Logs errors from loads, actions and SSR
 * rendering to stderr so they reach the process logs (e.g. journald or
 * `docker logs`). Returns nothing, so SvelteKit's default status and message
 * are kept.
 */
export const handleError: HandleServerError = ({ kind, error, event }) => {
	// Unknown routes are routine; don't fill the logs with them.
	if (kind === 'framework' && error.status === 404) return;

	console.error(
		`[server] ${kind} error on ${event.request.method} ${event.url.pathname} (route ${event.route.id ?? 'unknown'}):`,
		error
	);
};
