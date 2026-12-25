import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals }) => {
	if (!locals.user) {
		throw redirect(303, '/login?next=/admin/users');
	}
	if (!locals.user.is_admin) {
		throw redirect(303, '/');
	}
	throw redirect(303, '/admin/users');
};
