import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { bootstrapCV, SESSION_COOKIE_NAME } from '$lib/server/api';

export const POST: RequestHandler = async ({ request, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const body = (await request.json()) as { raw_text: string; title?: string };
	const res = await bootstrapCV(fetch, token, body);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data, { status: 201 });
};
