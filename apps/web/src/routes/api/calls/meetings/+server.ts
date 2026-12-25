import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { createMeeting, listMeetings, SESSION_COOKIE_NAME } from '$lib/server/api';
import type { MeetingType } from '$lib/types';

export const GET: RequestHandler = async ({ url, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const convId = url.searchParams.get('conversation_id') || undefined;
	const res = await listMeetings(fetch, token, convId);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data);
};

export const POST: RequestHandler = async ({ request, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) return json({ error: 'Unauthorized' }, { status: 401 });

	const body = (await request.json()) as {
		conversation_id?: string;
		title?: string;
		meeting_type?: MeetingType;
		agenda?: string;
		scheduled_for?: string;
		duration_minutes?: number;
	};
	const res = await createMeeting(fetch, token, body);
	if (!res.ok) return json({ error: res.error }, { status: res.status });
	return json(res.data, { status: 201 });
};
