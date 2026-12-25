import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import {
	fetchSwipeDeck,
	listIncomingSwipes,
	listMatches,
	SESSION_COOKIE_NAME
} from '$lib/server/api';

export const load: PageServerLoad = async ({ locals, cookies, fetch, url }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!locals.user || !token) {
		throw redirect(303, '/login');
	}

	const requestedMode = url.searchParams.get('mode') || 'auto';
	const [deckRes, incomingRes, matchesRes] = await Promise.all([
		fetchSwipeDeck(fetch, token, requestedMode),
		listIncomingSwipes(fetch, token),
		listMatches(fetch, token)
	]);

	return {
		user: locals.user,
		cards: deckRes.ok && deckRes.data?.cards ? deckRes.data.cards : [],
		mode: deckRes.ok && deckRes.data?.mode ? deckRes.data.mode : 'marketing',
		incoming: incomingRes.ok && incomingRes.data?.incoming ? incomingRes.data.incoming : [],
		matches: matchesRes.ok && matchesRes.data?.matches ? matchesRes.data.matches : []
	};
};
