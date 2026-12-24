import { fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { createCV, listMyCVs, SESSION_COOKIE_NAME } from '$lib/server/api';
import type { CVTemplate } from '$lib/types';

export const load: PageServerLoad = async ({ locals, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!locals.user || !token) {
		throw redirect(303, '/login');
	}

	const res = await listMyCVs(fetch, token);
	return {
		cvs: res.ok && res.data?.cvs ? res.data.cvs : [],
		loadError: res.ok ? null : res.error
	};
};

export const actions: Actions = {
	create: async ({ request, cookies, fetch, locals }) => {
		const token = cookies.get(SESSION_COOKIE_NAME);
		if (!locals.user || !token) throw redirect(303, '/login');

		const fd = await request.formData();
		const title = String(fd.get('title') ?? '').trim() || 'Software Engineer CV';
		const templateRaw = String(fd.get('template') ?? 'classic');
		const template: CVTemplate = templateRaw === 'modern' ? 'modern' : 'classic';

		const res = await createCV(fetch, token, { title, template, is_public: false });
		if (!res.ok || !res.data?.cv) {
			return fail(res.status >= 400 && res.status < 600 ? res.status : 500, {
				error: res.error ?? 'Failed to create CV'
			});
		}
		throw redirect(303, `/cv/${res.data.cv.id}`);
	}
};
