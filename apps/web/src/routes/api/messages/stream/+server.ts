import type { RequestHandler } from './$types';
import { apiBase, SESSION_COOKIE_NAME } from '$lib/server/api';

export const GET: RequestHandler = async ({ cookies, request }) => {
	const token = cookies.get(SESSION_COOKIE_NAME);
	if (!token) {
		return new Response('Unauthorized', { status: 401 });
	}

	const upstream = await fetch(`${apiBase()}/api/v1/messages/stream`, {
		headers: {
			Accept: 'text/event-stream',
			Cookie: `${SESSION_COOKIE_NAME}=${token}`
		},
		signal: request.signal
	});

	if (!upstream.ok || !upstream.body) {
		return new Response('Stream unavailable', { status: upstream.status || 502 });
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
