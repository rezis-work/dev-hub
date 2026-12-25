import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { createStreamToken, SESSION_COOKIE_NAME } from '$lib/server/api';

export const POST: RequestHandler = async ({ cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const res = await createStreamToken(fetch, token);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data);
};
