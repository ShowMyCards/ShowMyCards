import { BACKEND_URL, type DashboardResponse } from '#lib';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ fetch, setHeaders }) => {
	setHeaders({ 'cache-control': 'no-store' });

	try {
		const response = await fetch(`${BACKEND_URL}/api/dashboard`);
		if (!response.ok) {
			throw new Error('Failed to fetch dashboard data');
		}
		const dashboard: DashboardResponse = await response.json();

		return {
			dashboard
		};
	} catch (e) {
		return {
			error: e instanceof Error ? e.message : 'Failed to load dashboard data',
			dashboard: null
		};
	}
};
