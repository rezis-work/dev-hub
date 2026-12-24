import { error } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { fetchPublicCV } from '$lib/server/api';

export const load: PageServerLoad = async ({ params, fetch }) => {
	const res = await fetchPublicCV(fetch, params.slug);
	if (!res.ok || !res.data?.cv) {
		throw error(res.status === 404 ? 404 : 503, res.error ?? 'Public CV not found');
	}
	return { cv: res.data.cv };
};
