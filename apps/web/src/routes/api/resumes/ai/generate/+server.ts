import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { generateCVWithAI, SESSION_COOKIE_NAME } from '$lib/server/api';
import type { CVTemplate } from '$lib/types';

export const POST: RequestHandler = async ({ cookies, fetch, request }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) {
		return json({ error: 'Authentication required' }, { status: 401 });
	}
	let body: { instruction?: string; title?: string; template?: CVTemplate; use_profile?: boolean };
	try {
		body = (await request.json()) as typeof body;
	} catch {
		return json({ error: 'Invalid JSON body' }, { status: 400 });
	}
	const res = await generateCVWithAI(fetch, token, {
		instruction: String(body.instruction ?? ''),
		title: body.title,
		template: body.template,
		use_profile: body.use_profile ?? true
	});
	if (!res.ok || !res.data) {
		return json({ error: res.error ?? 'AI CV generation failed' }, { status: res.status || 500 });
	}
	return json(res.data, { status: 201 });
};
