import type { PageServerLoad } from './$types';
import { fetchStartups, SESSION_COOKIE_NAME } from '$lib/server/api';

export const load: PageServerLoad = async ({ url, fetch, cookies }) => {
	const q = url.searchParams.get('q') || '';
	const stage = url.searchParams.get('stage') || '';
	const role = url.searchParams.get('role') || '';
	const tag = url.searchParams.get('tag') || '';
	const token = cookies.get(SESSION_COOKIE_NAME);

	const res = await fetchStartups(fetch, { q, stage, role, tag }, token);

	return {
		startups: res.ok && res.data?.startups ? res.data.startups : [],
		semanticUsed: Boolean(res.ok && res.data?.semantic_used),
		loadError: res.ok ? null : res.error,
		filters: { q, stage, role, tag }
	};
};
