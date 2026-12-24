import type { RequestHandler } from './$types';
import { apiBase, SESSION_COOKIE_NAME } from '$lib/server/api';

export const POST: RequestHandler = async ({ params, request, cookies }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) {
		return new Response(JSON.stringify({ error: 'Sign in to use Helper AI' }), {
			status: 401,
			headers: { 'Content-Type': 'application/json' }
		});
	}

	const rawBody = await request.text();
	const upstream = await fetch(
		`${apiBase()}/api/v1/ai/threads/${encodeURIComponent(params.id)}/messages`,
		{
			method: 'POST',
			headers: {
				'Content-Type': 'application/json',
				Accept: 'text/event-stream',
				Cookie: `${SESSION_COOKIE_NAME}=${token}`
			},
			body: rawBody,
			signal: request.signal
		}
	);

	if (!upstream.ok || !upstream.body) {
		const errText = await upstream.text().catch(() => '');
		return new Response(errText || JSON.stringify({ error: 'Helper AI request failed' }), {
			status: upstream.status || 502,
			headers: { 'Content-Type': 'application/json' }
		});
	}

	return new Response(upstream.body, {
		status: 200,
		headers: {
			'Content-Type': 'text/event-stream',
			'Cache-Control': 'no-cache, no-transform',
			Connection: 'keep-alive',
			'X-Accel-Buffering': 'no'
		}
	});
};
