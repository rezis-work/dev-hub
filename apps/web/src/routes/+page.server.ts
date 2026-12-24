import type { PageServerLoad } from './$types';
import { fetchFeed, fetchSystemHealth, SESSION_COOKIE_NAME } from '$lib/server/api';

export const load: PageServerLoad = async ({ url, fetch, cookies, locals }) => {
	const sort = url.searchParams.get('sort') || 'trending';
	const tag = url.searchParams.get('tag') || '';
	const q = url.searchParams.get('q') || '';
	const bookmarked = url.searchParams.get('bookmarked') === 'true' && Boolean(locals.user);
	const token = cookies.get(SESSION_COOKIE_NAME);

	const [feedRes, health] = await Promise.all([
		fetchFeed(fetch, { sort, tag, q, bookmarked }, token),
		fetchSystemHealth(fetch)
	]);

	return {
		projects: feedRes.ok && feedRes.data?.projects ? feedRes.data.projects : [],
		feedError: feedRes.ok ? null : feedRes.error,
		filters: { sort, tag, q, bookmarked },
		health
	};
};
