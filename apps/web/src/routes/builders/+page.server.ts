import type { PageServerLoad } from './$types';
import { fetchBuilders } from '$lib/server/api';

export const load: PageServerLoad = async ({ url, fetch }) => {
	const q = url.searchParams.get('q') || '';
	const domain = url.searchParams.get('domain') || '';
	const availability = url.searchParams.get('availability') || '';
	const skill = url.searchParams.get('skill') || '';

	const res = await fetchBuilders(fetch, { q, domain, availability, skill });

	return {
		builders: res.ok && res.data?.builders ? res.data.builders : [],
		semanticUsed: Boolean(res.ok && res.data?.semantic_used),
		loadError: res.ok ? null : res.error,
		filters: { q, domain, availability, skill }
	};
};
