import type { RequestHandler } from './$types';
import { apiBase } from '$lib/server/api';

export const GET: RequestHandler = async ({ params, request, fetch }) => {
	const headers: Record<string, string> = {};
	const inm = request.headers.get('if-none-match');
	if (inm) headers['If-None-Match'] = inm;

	const upstream = await fetch(
		`${apiBase()}/api/v1/media/${encodeURIComponent(params.id)}`,
		{ headers }
	);

	if (upstream.status === 304) {
		return new Response(null, { status: 304 });
	}
	if (!upstream.ok) {
		return new Response('Image not found', { status: upstream.status });
	}

	return new Response(upstream.body, {
		status: 200,
		headers: {
			'Content-Type': upstream.headers.get('content-type') || 'application/octet-stream',
			'Cache-Control': 'public, max-age=31536000, immutable',
			ETag: upstream.headers.get('etag') || `"${params.id}"`,
			'X-Content-Type-Options': 'nosniff'
		}
	});
};
