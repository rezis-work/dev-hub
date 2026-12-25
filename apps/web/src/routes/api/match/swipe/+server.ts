import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { recordSwipe, SESSION_COOKIE_NAME } from '$lib/server/api';
import type { SwipeDirection, SwipeTargetType } from '$lib/types';

export const POST: RequestHandler = async ({ request, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const body = (await request.json()) as {
		target_type: SwipeTargetType;
		target_id: string;
		direction: SwipeDirection;
		note?: string;
	};
	const res = await recordSwipe(fetch, token, body);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data);
};
