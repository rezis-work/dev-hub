import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { enhanceCVBullet, SESSION_COOKIE_NAME } from '$lib/server/api';

export const POST: RequestHandler = async ({ params, request, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const body = (await request.json()) as {
		bullet: string;
		role: string;
		company: string;
		tech_stack: string[];
	};
	const res = await enhanceCVBullet(fetch, token, params.id, body);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data);
};
