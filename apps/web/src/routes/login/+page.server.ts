import { fail, redirect } from '@sveltejs/kit';
import { z } from 'zod';
import type { Actions, PageServerLoad } from './$types';
import { applySessionCookies, loginAccount } from '$lib/server/api';

const loginSchema = z.object({
	email: z.string().trim().email('Enter a valid email address'),
	password: z.string().min(1, 'Password is required')
});

function safeNextPath(raw: string | null): string | null {
	if (!raw) return null;
	const trimmed = raw.trim();
	if (!trimmed.startsWith('/') || trimmed.startsWith('//')) return null;
	return trimmed;
}

export const load: PageServerLoad = async ({ locals, url }) => {
	if (locals.user) {
		const next = safeNextPath(url.searchParams.get('next'));
		throw redirect(303, next ?? `/@${locals.user.username}`);
	}
	return {};
};

export const actions: Actions = {
	default: async ({ request, fetch, cookies, url }) => {
		const formData = await request.formData();
		const values = {
			email: String(formData.get('email') ?? ''),
			password: String(formData.get('password') ?? '')
		};

		const parsed = loginSchema.safeParse(values);
		if (!parsed.success) {
			return fail(400, {
				error: 'Enter a valid email and password.',
				email: values.email
			});
		}

		const res = await loginAccount(fetch, parsed.data);
		if (!res.ok) {
			return fail(res.status >= 400 && res.status < 600 ? res.status : 500, {
				error: res.error ?? 'Invalid email or password.',
				email: values.email
			});
		}

		applySessionCookies(cookies, res.setCookieHeaders);
		const next = safeNextPath(url.searchParams.get('next'));
		if (next) {
			throw redirect(303, next);
		}
		if (res.data?.user?.is_admin) {
			throw redirect(303, '/admin/users');
		}
		const username = res.data?.user?.username;
		throw redirect(303, username ? `/@${username}` : '/');
	}
};
