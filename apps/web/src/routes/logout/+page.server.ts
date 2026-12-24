import { redirect } from '@sveltejs/kit';
import type { Actions } from './$types';
import { applySessionCookies, logoutAccount, SESSION_COOKIE_NAME } from '$lib/server/api';

export const actions: Actions = {
	default: async ({ cookies, fetch }) => {
		const token = cookies.get(SESSION_COOKIE_NAME);
		const res = await logoutAccount(fetch, token);
		applySessionCookies(cookies, res.setCookieHeaders);
		cookies.delete(SESSION_COOKIE_NAME, { path: '/' });
		throw redirect(303, '/');
	}
};
