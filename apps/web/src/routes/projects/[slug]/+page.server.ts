import { error } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { fetchProjectDetail, SESSION_COOKIE_NAME } from '$lib/server/api';

export const load: PageServerLoad = async ({ params, fetch, cookies, locals }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	const res = await fetchProjectDetail(fetch, params.slug, token);
	if (!res.ok || !res.data?.project) {
		throw error(res.status === 404 ? 404 : 503, res.error ?? 'Project not found');
	}

	return {
		project: res.data.project,
		comments: res.data.comments ?? [],
		isOwner: locals.user?.id === res.data.project.author.user_id
	};
};
