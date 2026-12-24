import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { apiBase, SESSION_COOKIE_NAME } from '$lib/server/api';

export const POST: RequestHandler = async ({ request, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) {
		return json({ error: 'Sign in to upload images' }, { status: 401 });
	}

	const formData = await request.formData();
	const upstream = await fetch(`${apiBase()}/api/v1/uploads/image`, {
		method: 'POST',
		headers: {
			Cookie: `${SESSION_COOKIE_NAME}=${token}`
		},
		body: formData
	});

	const text = await upstream.text();
	return new Response(text, {
		status: upstream.status,
		headers: { 'Content-Type': 'application/json' }
	});
};
