import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { deleteCV, SESSION_COOKIE_NAME, updateCV } from '$lib/server/api';
import type { CVContent, CVTemplate } from '$lib/types';

export const PUT: RequestHandler = async ({ params, request, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const body = (await request.json()) as {
		title: string;
		template: CVTemplate;
		is_public: boolean;
		content: CVContent;
		note?: string;
	};
	const res = await updateCV(fetch, token, params.id, body);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data);
};

export const DELETE: RequestHandler = async ({ params, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const res = await deleteCV(fetch, token, params.id);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data);
};
