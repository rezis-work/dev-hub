import { error, redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { getMyCV, SESSION_COOKIE_NAME } from '$lib/server/api';

export const load: PageServerLoad = async ({ params, locals, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!locals.user || !token) {
		throw redirect(303, '/login');
	}

	const res = await getMyCV(fetch, token, params.id);
	if (!res.ok || !res.data?.cv) {
		throw error(res.status === 404 ? 404 : 503, res.error ?? 'CV not found');
	}

	return {
		cv: res.data.cv
	};
};
