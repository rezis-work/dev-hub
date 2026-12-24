import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { createConnection, SESSION_COOKIE_NAME } from '$lib/server/api';

export const POST: RequestHandler = async ({ request, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Sign in to send an intro request' }, { status: 401 });

	const body = (await request.json()) as {
		recipient_username: string;
		project_slug?: string;
		role_title?: string;
		pitch: string;
	};
	const res = await createConnection(fetch, token, body);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data, { status: 201 });
};
