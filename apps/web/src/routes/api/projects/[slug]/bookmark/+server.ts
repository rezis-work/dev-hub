import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { SESSION_COOKIE_NAME, toggleProjectBookmark } from '$lib/server/api';

export const POST: RequestHandler = async ({ params, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Sign in to bookmark projects' }, { status: 401 });

	const res = await toggleProjectBookmark(fetch, token, params.slug);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data);
};
