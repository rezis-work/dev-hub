import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { fetchAdminUsers, SESSION_COOKIE_NAME } from '$lib/server/api';

export const GET: RequestHandler = async ({ cookies, fetch, locals, url }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token || !locals.user) {
		return json({ error: 'Authentication required' }, { status: 401 });
	}
	if (!locals.user.is_admin) {
		return json({ error: 'Admin access required' }, { status: 403 });
	}

	const page = Number.parseInt(url.searchParams.get('page') ?? '1', 10) || 1;
	const limit = Number.parseInt(url.searchParams.get('limit') ?? '20', 10) || 20;

	const res = await fetchAdminUsers(fetch, token, {
		q: url.searchParams.get('q') ?? undefined,
		domain: url.searchParams.get('domain') ?? undefined,
		availability: url.searchParams.get('availability') ?? undefined,
		role: url.searchParams.get('role') ?? undefined,
		sort: url.searchParams.get('sort') ?? undefined,
		page,
		limit
	});

	if (!res.ok || !res.data) {
		return json({ error: res.error ?? 'Failed to load users' }, { status: res.status || 500 });
	}
	return json(res.data);
};
