import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { deleteCopilotThread, getCopilotThread, SESSION_COOKIE_NAME } from '$lib/server/api';

export const GET: RequestHandler = async ({ params, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const res = await getCopilotThread(fetch, token, params.id);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data);
};

export const DELETE: RequestHandler = async ({ params, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const res = await deleteCopilotThread(fetch, token, params.id);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data);
};
