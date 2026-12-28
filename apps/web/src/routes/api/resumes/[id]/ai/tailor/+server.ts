import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { SESSION_COOKIE_NAME, tailorCV } from '$lib/server/api';
import type { CVContent } from '$lib/types';

export const POST: RequestHandler = async ({ params, request, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const body = (await request.json()) as {
		job_description: string;
		target_role: string;
		content: CVContent;
	};
	const res = await tailorCV(fetch, token, params.id, body);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data);
};
