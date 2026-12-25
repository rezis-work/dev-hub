import { error, redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { getMeetingRoom, listMessages, SESSION_COOKIE_NAME } from '$lib/server/api';
import type { Message } from '$lib/types';

export const load: PageServerLoad = async ({ params, locals, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!locals.user || !token) {
		throw redirect(303, `/login`);
	}

	const res = await getMeetingRoom(fetch, token, params.id);
	if (!res.ok || !res.data) {
		throw error(res.status === 404 ? 404 : 503, res.error || 'Call room unavailable');
	}

	let initialMessages: Message[] = [];
	if (res.data.meeting.conversation_id) {
		const msgRes = await listMessages(fetch, token, res.data.meeting.conversation_id);
		if (msgRes.ok && msgRes.data?.messages) {
			initialMessages = msgRes.data.messages;
		}
	}

	return {
		user: locals.user,
		meeting: res.data.meeting,
		stream: res.data.stream,
		initialMessages
	};
};
