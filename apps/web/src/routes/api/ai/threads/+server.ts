import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { createCopilotThread, listCopilotThreads, SESSION_COOKIE_NAME } from '$lib/server/api';

export const GET: RequestHandler = async ({ cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const res = await listCopilotThreads(fetch, token);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data);
};

export const POST: RequestHandler = async ({ request, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	let title = 'New Copilot Chat';
	try {
		const body = (await request.json()) as { title?: string };
		if (body?.title) title = body.title;
	} catch {
		// Default title
	}
	const res = await createCopilotThread(fetch, token, title);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data, { status: 201 });
};
