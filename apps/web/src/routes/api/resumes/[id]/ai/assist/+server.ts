import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { assistCV, SESSION_COOKIE_NAME } from '$lib/server/api';
import type { CVContent } from '$lib/types';

export const POST: RequestHandler = async ({ cookies, fetch, params, request }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) {
		return json({ error: 'Authentication required' }, { status: 401 });
	}
	let body: { instruction?: string; content?: CVContent; section?: string };
	try {
		body = (await request.json()) as typeof body;
	} catch {
		return json({ error: 'Invalid JSON body' }, { status: 400 });
	}
	const res = await assistCV(fetch, token, params.id, {
		instruction: String(body.instruction ?? ''),
		content: body.content,
		section: body.section
	});
	if (!res.ok || !res.data) {
		return json({ error: res.error ?? 'AI CV assist failed' }, { status: res.status || 500 });
	}
	return json(res.data);
};
