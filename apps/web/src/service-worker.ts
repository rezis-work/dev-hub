/// <reference types="@sveltejs/kit" />
/// <reference no-default-lib="true" />
/// <reference lib="esnext" />
/// <reference lib="webworker" />

import { build, files, version } from '$service-worker';

const sw = self as unknown as ServiceWorkerGlobalScope;

const STATIC_CACHE = `devhub-static-${version}`;
const RUNTIME_CACHE = `devhub-runtime-${version}`;
const MEDIA_CACHE = 'devhub-media-v1';

const PRECACHE_ASSETS = [...build, ...files, '/offline'];

sw.addEventListener('install', (event) => {
	event.waitUntil(
		(async () => {
			const cache = await caches.open(STATIC_CACHE);
			// Precache build chunks & static files; ignore individual failures so install never blocks
			await Promise.allSettled(PRECACHE_ASSETS.map((asset) => cache.add(asset)));
		})()
	);
});

sw.addEventListener('activate', (event) => {
	event.waitUntil(
		(async () => {
			const keys = await caches.keys();
			await Promise.all(
				keys
					.filter((key) => key !== STATIC_CACHE && key !== RUNTIME_CACHE && key !== MEDIA_CACHE)
					.map((key) => caches.delete(key))
			);
			await sw.clients.claim();
		})()
	);
});

sw.addEventListener('message', (event) => {
	if (event.data && event.data.type === 'SKIP_WAITING') {
		void sw.skipWaiting();
	}
});

sw.addEventListener('fetch', (event) => {
	const { request } = event;

	// Never intercept non-GET requests (mutations, uploads, auth POSTs)
	if (request.method !== 'GET') return;

	const url = new URL(request.url);
	if (url.origin !== sw.location.origin) return;

	// Never cache live SSE streams or private API endpoints
	if (url.pathname.startsWith('/api/v1/') || url.pathname.startsWith('/api/messages/stream')) {
		return;
	}

	// Immutable Tigris media images: cache-first for blazing fast mobile scrolling
	if (url.pathname.startsWith('/api/media/')) {
		event.respondWith(
			(async () => {
				const cache = await caches.open(MEDIA_CACHE);
				const cached = await cache.match(request);
				if (cached) return cached;
				const response = await fetch(request);
				if (response.ok) {
					void cache.put(request, response.clone());
				}
				return response;
			})()
		);
		return;
	}

	// Versioned SvelteKit build assets & static icons: cache-first
	if (PRECACHE_ASSETS.includes(url.pathname)) {
		event.respondWith(
			(async () => {
				const cached = await caches.match(request);
				if (cached) return cached;
				return fetch(request);
			})()
		);
		return;
	}

	// Page navigations: network-first, fall back to cached route or sleek /offline shell
	if (request.mode === 'navigate') {
		event.respondWith(
			(async () => {
				try {
					const response = await fetch(request);
					if (response.ok && !url.pathname.startsWith('/settings') && !url.pathname.startsWith('/messages')) {
						const cache = await caches.open(RUNTIME_CACHE);
						void cache.put(request, response.clone());
					}
					return response;
				} catch {
					const cached = await caches.match(request);
					if (cached) return cached;
					const offlinePage = await caches.match('/offline');
					if (offlinePage) return offlinePage;
					return new Response('Offline — reconnect to load DevHub.', {
						status: 503,
						headers: { 'Content-Type': 'text/plain; charset=utf-8' }
					});
				}
			})()
		);
	}
});
