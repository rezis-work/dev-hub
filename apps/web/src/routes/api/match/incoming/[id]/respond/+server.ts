import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { respondIncomingSwipe, SESSION_COOKIE_NAME } from '$lib/server/api';

export const POST: RequestHandler = async ({ params, request, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const body = (await request.json()) as { action: 'accept' | 'pass' };
	const res = await respondIncomingSwipe(fetch, token, params.id, body.action);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data);
};
