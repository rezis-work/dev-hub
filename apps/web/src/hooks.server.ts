import type { Handle } from '@sveltejs/kit';
import { fetchCurrentUser, SESSION_COOKIE_NAME } from '$lib/server/api';

export const handle: Handle = async ({ event, resolve }) => {
	const token = event.cookies.get(SESSION_COOKIE_NAME);
	if (token) {
		event.locals.user = await fetchCurrentUser(event.fetch, token);
	} else {
		event.locals.user = null;
	}
	return resolve(event);
};
