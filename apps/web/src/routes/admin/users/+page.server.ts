import { error, redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { fetchAdminUsers, SESSION_COOKIE_NAME } from '$lib/server/api';

const VALID_LIMITS = new Set([10, 20, 50]);

export const load: PageServerLoad = async ({ cookies, fetch, locals, url }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token || !locals.user) {
		throw redirect(303, `/login?next=${encodeURIComponent(url.pathname + url.search)}`);
	}
	if (!locals.user.is_admin) {
		throw error(403, 'Admin access required to view the user directory.');
	}

	const q = (url.searchParams.get('q') ?? '').trim();
	const domain = (url.searchParams.get('domain') ?? '').trim();
	const availability = (url.searchParams.get('availability') ?? '').trim();
	const role = (url.searchParams.get('role') ?? '').trim();
	const sort = (url.searchParams.get('sort') ?? 'newest').trim() || 'newest';
	const rawPage = Number.parseInt(url.searchParams.get('page') ?? '1', 10);
	const page = Number.isFinite(rawPage) && rawPage > 0 ? rawPage : 1;
	const rawLimit = Number.parseInt(url.searchParams.get('limit') ?? '20', 10);
	const limit = VALID_LIMITS.has(rawLimit) ? rawLimit : 20;

	const res = await fetchAdminUsers(fetch, token, {
		q: q || undefined,
		domain: domain || undefined,
		availability: availability || undefined,
		role: role || undefined,
		sort,
		page,
		limit
	});

	if (!res.ok || !res.data) {
		if (res.status === 403) {
			throw error(403, 'Admin access required.');
		}
		if (res.status === 401) {
			throw redirect(303, '/login?next=/admin/users');
		}
		throw error(res.status || 502, res.error ?? 'Failed to load admin users directory.');
	}

	return {
		directory: res.data,
		filters: {
			q,
			domain,
			availability,
			role,
			sort,
			page: res.data.page,
			limit: res.data.limit
		},
		currentUserId: locals.user.id
	};
};
