import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { fetchJobPosting, SESSION_COOKIE_NAME } from '$lib/server/api';

export const POST: RequestHandler = async ({ cookies, fetch, request }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) {
		return json({ error: 'Authentication required' }, { status: 401 });
	}
	let body: { url?: string };
	try {
		body = (await request.json()) as { url?: string };
	} catch {
		return json({ error: 'Invalid JSON body' }, { status: 400 });
	}
	const res = await fetchJobPosting(fetch, token, String(body.url ?? ''));
	if (!res.ok || !res.data) {
		return json(
			{
				ok: false,
				url: String(body.url ?? ''),
				fallback_needed: true,
				reason: res.error ?? 'Could not fetch job URL automatically.'
			},
			{ status: res.status || 200 }
		);
	}
	return json(res.data);
};
