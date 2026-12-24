import { error } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import {
	fetchPublicProfile,
	listPublicUserCVs,
	listUserProjects,
	SESSION_COOKIE_NAME
} from '$lib/server/api';

export const load: PageServerLoad = async ({ params, fetch, locals, cookies }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	const [profileRes, cvsRes, projectsRes] = await Promise.all([
		fetchPublicProfile(fetch, params.username),
		listPublicUserCVs(fetch, params.username),
		listUserProjects(fetch, params.username, token)
	]);

	if (!profileRes.ok || !profileRes.data) {
		throw error(
			profileRes.status === 404 ? 404 : 503,
			profileRes.error ?? 'Developer profile not found'
		);
	}

	return {
		developer: profileRes.data,
		publicCVs: cvsRes.ok && cvsRes.data?.cvs ? cvsRes.data.cvs : [],
		projects: projectsRes.ok && projectsRes.data?.projects ? projectsRes.data.projects : [],
		isOwner: locals.user?.username === profileRes.data.username
	};
};
