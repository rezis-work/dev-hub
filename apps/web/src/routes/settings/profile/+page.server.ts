import { fail, redirect } from '@sveltejs/kit';
import { z } from 'zod';
import type { Actions, PageServerLoad } from './$types';
import { SESSION_COOKIE_NAME, updateProfile } from '$lib/server/api';

const optionalUrl = z
	.string()
	.trim()
	.refine((v) => v === '' || /^https?:\/\/.+/.test(v), 'Must start with http:// or https://');

const optionalImageUrl = z
	.string()
	.trim()
	.refine(
		(v) =>
			v === '' ||
			/^https?:\/\/.+/.test(v) ||
			/^\/api\/media\/[a-zA-Z0-9-]+$/.test(v) ||
			/^\/avatars\/[a-z0-9-]+\.webp$/.test(v),
		'Upload an image, choose a DevHub character, or provide a valid http(s) URL'
	);

const profileSchema = z.object({
	displayName: z.string().trim().min(2, 'Display name must be at least 2 characters').max(80),
	headline: z.string().trim().max(140),
	bio: z.string().trim().max(2000),
	location: z.string().trim().max(80),
	avatarUrl: optionalImageUrl,
	githubUrl: optionalUrl,
	linkedinUrl: optionalUrl,
	websiteUrl: optionalUrl,
	roleDomain: z.enum(['engineering', 'marketing']).default('engineering'),
	availability: z.enum([
		'looking_for_cofounder',
		'open_to_side_projects',
		'open_to_work',
		'hiring',
		'not_looking'
	]),
	yearsExperience: z.coerce.number().int().min(0).max(70),
	skillsCsv: z.string()
});

export const load: PageServerLoad = async ({ locals }) => {
	if (!locals.user) {
		throw redirect(303, '/login');
	}
	return {
		user: locals.user
	};
};

export const actions: Actions = {
	default: async ({ request, cookies, fetch, locals }) => {
		const token = cookies.get(SESSION_COOKIE_NAME);
		if (!token || !locals.user) {
			throw redirect(303, '/login');
		}

		const fd = await request.formData();
		const parsed = profileSchema.safeParse({
			displayName: String(fd.get('displayName') ?? ''),
			headline: String(fd.get('headline') ?? ''),
			bio: String(fd.get('bio') ?? ''),
			location: String(fd.get('location') ?? ''),
			avatarUrl: String(fd.get('avatarUrl') ?? ''),
			githubUrl: String(fd.get('githubUrl') ?? ''),
			linkedinUrl: String(fd.get('linkedinUrl') ?? ''),
			websiteUrl: String(fd.get('websiteUrl') ?? ''),
			roleDomain: String(fd.get('roleDomain') ?? 'engineering'),
			availability: String(fd.get('availability') ?? 'open_to_side_projects'),
			yearsExperience: fd.get('yearsExperience') ?? 0,
			skillsCsv: String(fd.get('skillsCsv') ?? '')
		});

		if (!parsed.success) {
			return fail(400, {
				error: 'Please check the highlighted profile fields.',
				fieldErrors: parsed.error.flatten().fieldErrors
			});
		}

		const skills = parsed.data.skillsCsv
			.split(',')
			.map((s) => s.trim())
			.filter(Boolean);

		const res = await updateProfile(fetch, token, {
			display_name: parsed.data.displayName,
			headline: parsed.data.headline,
			bio: parsed.data.bio,
			location: parsed.data.location,
			avatar_url: parsed.data.avatarUrl,
			github_url: parsed.data.githubUrl,
			linkedin_url: parsed.data.linkedinUrl,
			website_url: parsed.data.websiteUrl,
			role_domain: parsed.data.roleDomain,
			availability: parsed.data.availability,
			years_experience: parsed.data.yearsExperience,
			skills
		});

		if (!res.ok) {
			return fail(res.status >= 400 && res.status < 600 ? res.status : 500, {
				error: res.error ?? 'Failed to save profile.',
				fieldErrors: {} as Record<string, string[]>
			});
		}

		return { saved: true };
	}
};
