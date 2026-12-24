import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { listMessages, sendMessage, SESSION_COOKIE_NAME } from '$lib/server/api';

export const GET: RequestHandler = async ({ params, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const res = await listMessages(fetch, token, params.id);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data);
};

export const POST: RequestHandler = async ({ params, request, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const body = (await request.json()) as { body: string };
	const res = await sendMessage(fetch, token, params.id, body.body);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data, { status: 201 });
};
