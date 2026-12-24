import { error, fail, redirect } from '@sveltejs/kit';
import { z } from 'zod';
import type { Actions, PageServerLoad } from './$types';
import { fetchProjectDetail, SESSION_COOKIE_NAME, updateProject } from '$lib/server/api';

const optionalUrl = z
	.string()
	.trim()
	.refine((v) => v === '' || /^https?:\/\/.+/.test(v), 'Must start with http:// or https://');

const optionalImageUrl = z
	.string()
	.trim()
	.refine(
		(v) => v === '' || /^https?:\/\/.+/.test(v) || /^\/api\/media\/[a-zA-Z0-9-]+$/.test(v),
		'Upload an image or provide a valid http(s) URL'
	);

const projectSchema = z.object({
	title: z.string().trim().min(2).max(100),
	tagline: z.string().trim().min(5).max(160),
	description: z.string().trim().max(12000),
	stage: z.enum(['idea', 'building', 'launched', 'growing']),
	lookingForCofounder: z.boolean(),
	techStackCsv: z.string(),
	openRolesCsv: z.string(),
	repoUrl: optionalUrl,
	demoUrl: optionalUrl,
	coverImageUrl: optionalImageUrl
});

export const load: PageServerLoad = async ({ params, locals, cookies, fetch }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!locals.user || !token) throw redirect(303, '/login');

	const res = await fetchProjectDetail(fetch, params.slug, token);
	if (!res.ok || !res.data?.project) {
		throw error(404, 'Project not found');
	}
	if (res.data.project.author.user_id !== locals.user.id) {
		throw error(403, 'You can only edit your own projects');
	}

	return { project: res.data.project };
};

export const actions: Actions = {
	default: async ({ params, request, cookies, fetch, locals }) => {
		const token = cookies.get(SESSION_COOKIE_NAME);
		if (!locals.user || !token) throw redirect(303, '/login');

		const fd = await request.formData();
		const parsed = projectSchema.safeParse({
			title: String(fd.get('title') ?? ''),
			tagline: String(fd.get('tagline') ?? ''),
			description: String(fd.get('description') ?? ''),
			stage: String(fd.get('stage') ?? 'building'),
			lookingForCofounder: fd.get('lookingForCofounder') === 'on',
			techStackCsv: String(fd.get('techStackCsv') ?? ''),
			openRolesCsv: String(fd.get('openRolesCsv') ?? ''),
			repoUrl: String(fd.get('repoUrl') ?? ''),
			demoUrl: String(fd.get('demoUrl') ?? ''),
			coverImageUrl: String(fd.get('coverImageUrl') ?? '')
		});

		if (!parsed.success) {
			return fail(400, { error: 'Please check the highlighted fields.' });
		}

		const splitCsv = (s: string) =>
			s
				.split(',')
				.map((item) => item.trim())
				.filter(Boolean);

		const res = await updateProject(fetch, token, params.slug, {
			title: parsed.data.title,
			tagline: parsed.data.tagline,
			description: parsed.data.description,
			stage: parsed.data.stage,
			looking_for_cofounder: parsed.data.lookingForCofounder,
			tech_stack: splitCsv(parsed.data.techStackCsv),
			open_roles: splitCsv(parsed.data.openRolesCsv),
			repo_url: parsed.data.repoUrl,
			demo_url: parsed.data.demoUrl,
			cover_image_url: parsed.data.coverImageUrl
		});

		if (!res.ok || !res.data?.project) {
			return fail(res.status >= 400 && res.status < 600 ? res.status : 500, {
				error: res.error ?? 'Failed to update project.'
			});
		}

		throw redirect(303, `/projects/${res.data.project.slug}`);
	}
};
