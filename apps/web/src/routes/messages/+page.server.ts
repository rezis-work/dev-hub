import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import {
	listConnections,
	listConversations,
	listMeetings,
	listMessages,
	SESSION_COOKIE_NAME
} from '$lib/server/api';
import type { Meeting, Message } from '$lib/types';

export const load: PageServerLoad = async ({ locals, cookies, fetch, url }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!locals.user || !token) {
		throw redirect(303, '/login');
	}

	const [connRes, convRes, meetRes] = await Promise.all([
		listConnections(fetch, token),
		listConversations(fetch, token),
		listMeetings(fetch, token)
	]);

	const conversations = convRes.ok && convRes.data?.conversations ? convRes.data.conversations : [];
	const requestedConvId = url.searchParams.get('c') || '';
	const activeConversationId =
		(requestedConvId && conversations.some((c) => c.id === requestedConvId)
			? requestedConvId
			: conversations[0]?.id) || null;

	let initialMessages: Message[] = [];
	if (activeConversationId) {
		const mRes = await listMessages(fetch, token, activeConversationId);
		if (mRes.ok && mRes.data?.messages) {
			initialMessages = mRes.data.messages;
		}
	}

	const meetings: Meeting[] = meetRes.ok && meetRes.data?.meetings ? meetRes.data.meetings : [];
	const streamEnabled = Boolean(meetRes.ok && meetRes.data?.stream_enabled);

	return {
		user: locals.user,
		incoming: connRes.ok && connRes.data?.incoming ? connRes.data.incoming : [],
		outgoing: connRes.ok && connRes.data?.outgoing ? connRes.data.outgoing : [],
		conversations,
		activeConversationId,
		initialMessages,
		meetings,
		streamEnabled
	};
};
