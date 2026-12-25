import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { fetchSwipeDeck, SESSION_COOKIE_NAME } from '$lib/server/api';

export const GET: RequestHandler = async ({ url, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const mode = url.searchParams.get('mode') || 'auto';
	const res = await fetchSwipeDeck(fetch, token, mode);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data);
};
