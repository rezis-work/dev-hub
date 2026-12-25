import { fail, redirect } from '@sveltejs/kit';
import { z } from 'zod';
import type { Actions, PageServerLoad } from './$types';
import { applySessionCookies, registerAccount } from '$lib/server/api';

const registerSchema = z.object({
	email: z.string().trim().email('Enter a valid email address'),
	username: z
		.string()
		.trim()
		.toLowerCase()
		.regex(
			/^[a-z0-9][a-z0-9_-]{2,29}$/,
			'3–30 chars, lowercase letters, numbers, hyphens, or underscores'
		),
	displayName: z.string().trim().min(2, 'Display name must be at least 2 characters').max(80),
	password: z.string().min(8, 'Password must be at least 8 characters').max(128),
	roleDomain: z.enum(['engineering', 'marketing']).default('engineering'),
	skillsCsv: z.string().optional().default('')
});

export const load: PageServerLoad = async ({ locals }) => {
	if (locals.user) {
		throw redirect(303, `/@${locals.user.username}`);
	}
	return {};
};

export const actions: Actions = {
	default: async ({ request, fetch, cookies }) => {
		const formData = await request.formData();
		const values = {
			email: String(formData.get('email') ?? ''),
			username: String(formData.get('username') ?? ''),
			displayName: String(formData.get('displayName') ?? ''),
			password: String(formData.get('password') ?? ''),
			roleDomain: String(formData.get('roleDomain') ?? 'engineering'),
			skillsCsv: String(formData.get('skillsCsv') ?? '')
		};

		const parsed = registerSchema.safeParse(values);
		if (!parsed.success) {
			const fieldErrors = parsed.error.flatten().fieldErrors;
			return fail(400, {
				error: 'Please check the highlighted fields.',
				fieldErrors,
				values: {
					email: values.email,
					username: values.username,
					displayName: values.displayName,
					roleDomain: values.roleDomain
				}
			});
		}

		const skills = parsed.data.skillsCsv
			.split(',')
			.map((s) => s.trim())
			.filter(Boolean);

		const res = await registerAccount(fetch, {
			email: parsed.data.email,
			username: parsed.data.username,
			display_name: parsed.data.displayName,
			password: parsed.data.password,
			role_domain: parsed.data.roleDomain,
			skills
		});

		if (!res.ok) {
			return fail(res.status >= 400 && res.status < 600 ? res.status : 500, {
				error: res.error ?? 'Registration failed.',
				fieldErrors: {} as Record<string, string[]>,
				values: {
					email: values.email,
					username: values.username,
					displayName: values.displayName,
					roleDomain: values.roleDomain
				}
			});
		}

		applySessionCookies(cookies, res.setCookieHeaders);
		throw redirect(303, parsed.data.roleDomain === 'marketing' ? '/match' : '/settings/profile');
	}
};
