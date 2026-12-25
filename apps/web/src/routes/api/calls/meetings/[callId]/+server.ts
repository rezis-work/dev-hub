import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { getMeetingRoom, SESSION_COOKIE_NAME, updateMeetingStatus } from '$lib/server/api';
import type { MeetingStatus } from '$lib/types';

export const GET: RequestHandler = async ({ params, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const res = await getMeetingRoom(fetch, token, params.callId);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data);
};

export const PATCH: RequestHandler = async ({ params, request, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const body = (await request.json()) as { status: MeetingStatus };
	const res = await updateMeetingStatus(fetch, token, params.callId, body.status);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data);
};
