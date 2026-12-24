import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { createProjectComment, SESSION_COOKIE_NAME } from '$lib/server/api';

export const POST: RequestHandler = async ({ params, request, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Sign in to comment' }, { status: 401 });

	const body = (await request.json()) as { parent_id?: string; body: string };
	const res = await createProjectComment(fetch, token, params.slug, body);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data, { status: 201 });
};
