import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { deleteAdminUser, SESSION_COOKIE_NAME, setAdminUserRole } from '$lib/server/api';

export const PATCH: RequestHandler = async ({ cookies, fetch, locals, params, request }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token || !locals.user) {
		return json({ error: 'Authentication required' }, { status: 401 });
	}
	if (!locals.user.is_admin) {
		return json({ error: 'Admin access required' }, { status: 403 });
	}

	let body: { is_admin?: boolean };
	try {
		body = (await request.json()) as { is_admin?: boolean };
	} catch {
		return json({ error: 'Invalid JSON body' }, { status: 400 });
	}

	if (typeof body.is_admin !== 'boolean') {
		return json({ error: 'is_admin boolean is required' }, { status: 400 });
	}

	const res = await setAdminUserRole(fetch, token, params.id, body.is_admin);
	if (!res.ok || !res.data) {
		return json({ error: res.error ?? 'Failed to update role' }, { status: res.status || 500 });
	}
	return json(res.data);
};

export const DELETE: RequestHandler = async ({ cookies, fetch, locals, params }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token || !locals.user) {
		return json({ error: 'Authentication required' }, { status: 401 });
	}
	if (!locals.user.is_admin) {
		return json({ error: 'Admin access required' }, { status: 403 });
	}

	const res = await deleteAdminUser(fetch, token, params.id);
	if (!res.ok || !res.data) {
		return json({ error: res.error ?? 'Failed to delete user' }, { status: res.status || 500 });
	}
	return json(res.data);
};
