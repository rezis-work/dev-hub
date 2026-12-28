import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { createTailoredCVForJob, SESSION_COOKIE_NAME } from '$lib/server/api';
import type { CVTemplate } from '$lib/types';

export const POST: RequestHandler = async ({ cookies, fetch, params, request }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) {
		return json({ error: 'Authentication required' }, { status: 401 });
	}
	let body: {
		job_url?: string;
		job_description?: string;
		target_company?: string;
		target_role?: string;
		instructions?: string;
		template?: CVTemplate;
	};
	try {
		body = (await request.json()) as typeof body;
	} catch {
		return json({ error: 'Invalid JSON body' }, { status: 400 });
	}
	const res = await createTailoredCVForJob(fetch, token, params.id, body);
	if (!res.ok || !res.data) {
		return json(
			{
				error: res.error ?? 'Failed to generate personalized CV',
				fallback_needed: res.status === 422
			},
			{ status: res.status || 500 }
		);
	}
	return json(res.data, { status: 201 });
};
