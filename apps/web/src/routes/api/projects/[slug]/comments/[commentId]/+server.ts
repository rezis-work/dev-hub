import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { deleteProjectComment, SESSION_COOKIE_NAME } from '$lib/server/api';

export const DELETE: RequestHandler = async ({ params, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Sign in required' }, { status: 401 });

	const res = await deleteProjectComment(fetch, token, params.slug, params.commentId);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data);
};
