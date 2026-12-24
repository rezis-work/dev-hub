<script lang="ts">
	import { browser } from '$app/environment';
	import { pwa } from '$lib/pwa.svelte';
	import { Download, PlusSquare, RefreshCw, Share, WifiOff, X } from '@lucide/svelte';

	let bannerReady = $state(false);

	$effect(() => {
		if (!browser) return;
		const timer = window.setTimeout(() => {
			bannerReady = true;
		}, 3500);
		return () => window.clearTimeout(timer);
	});
</script>

<!-- Offline Banner Pill -->
{#if !pwa.isOnline}
	<div
		role="status"
		class="no-print fixed left-1/2 top-[calc(env(safe-area-inset-top,0px)+64px)] z-50 flex -translate-x-1/2 items-center gap-2 rounded-full border border-amber-500/35 bg-zinc-950/92 px-3.5 py-1.5 text-xs font-medium text-amber-200 shadow-[0_12px_32px_rgba(0,0,0,0.75)] backdrop-blur-xl"
	>
		<WifiOff class="h-3.5 w-3.5 text-amber-400" />
		<span>Offline mode · Cached content available</span>
	</div>
{/if}

<!-- New Service Worker Version Toast -->
{#if pwa.updateAvailable}
	<div
		role="status"
		class="no-print fixed left-1/2 top-[calc(env(safe-area-inset-top,0px)+64px)] z-50 flex -translate-x-1/2 items-center gap-3 rounded-full border border-emerald-500/35 bg-zinc-950/92 py-1.5 pl-4 pr-2 text-xs text-zinc-100 shadow-[0_12px_32px_rgba(0,0,0,0.8)] backdrop-blur-xl"
	>
		<span>New DevHub update ready</span>
		<button
			type="button"
			onclick={() => pwa.applyUpdate()}
			class="inline-flex items-center gap-1 rounded-full bg-emerald-500 px-3 py-1 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400 active:scale-95"
		>
			<RefreshCw class="h-3 w-3" />
			Refresh
		</button>
	</div>
{/if}

<!-- Non-Intrusive Install DevHub Pill -->
{#if bannerReady && pwa.shouldShowInstallBanner && !pwa.showIOSGuide}
	<div
		class="pwa-install-anchor no-print fixed inset-x-3 z-30 flex justify-center md:inset-x-auto md:right-5 md:justify-end"
	>
		<div
			class="flex w-full max-w-sm items-center justify-between gap-3 rounded-2xl border border-white/[0.12] bg-zinc-950/90 px-3.5 py-2.5 shadow-[0_16px_40px_rgba(0,0,0,0.8),inset_0_1px_0_rgba(255,255,255,0.1)] backdrop-blur-2xl"
		>
			<div class="flex items-center gap-2.5 min-w-0">
				<img
					src="/icons/icon-192.png"
					alt="DevHub"
					class="h-9 w-9 shrink-0 rounded-xl ring-1 ring-white/10"
				/>
				<div class="min-w-0">
					<p class="truncate text-xs font-semibold text-zinc-100">Install DevHub</p>
					<p class="truncate text-[11px] text-zinc-400">
						Instant full-screen app & offline access
					</p>
				</div>
			</div>

			<div class="flex shrink-0 items-center gap-1.5">
				<button
					type="button"
					onclick={() => pwa.promptInstall()}
					class="inline-flex items-center gap-1 rounded-xl bg-emerald-500 px-3 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400 active:scale-95"
				>
					<Download class="h-3.5 w-3.5" />
					Install
				</button>
				<button
					type="button"
					onclick={() => pwa.dismissBanner()}
					aria-label="Dismiss install prompt"
					class="rounded-xl p-1.5 text-zinc-400 transition hover:bg-zinc-800 hover:text-zinc-200"
				>
					<X class="h-3.5 w-3.5" />
				</button>
			</div>
		</div>
	</div>
{/if}

<!-- iOS Safari Add-to-Home-Screen Sheet -->
{#if pwa.showIOSGuide}
	<div class="no-print fixed inset-0 z-50 flex items-end justify-center p-3 sm:items-center">
		<button
			type="button"
			aria-label="Close iOS install instructions"
			onclick={() => (pwa.showIOSGuide = false)}
			class="absolute inset-0 bg-black/65 backdrop-blur-sm"
		></button>

		<div
			role="dialog"
			aria-label="Install DevHub on iOS"
			class="relative w-full max-w-sm rounded-[28px] border border-white/[0.12] bg-zinc-950/95 p-5 shadow-[0_24px_64px_rgba(0,0,0,0.9),inset_0_1px_0_rgba(255,255,255,0.12)] backdrop-blur-2xl"
			style="margin-bottom: env(safe-area-inset-bottom, 0px);"
		>
			<div class="flex items-start justify-between gap-3">
				<div class="flex items-center gap-3">
					<img
						src="/icons/apple-touch-icon.png"
						alt="DevHub"
						class="h-11 w-11 rounded-2xl ring-1 ring-white/15"
					/>
					<div>
						<h3 class="text-sm font-semibold text-zinc-100">Install DevHub on iPhone</h3>
						<p class="text-xs text-zinc-400">Runs full-screen like a native app</p>
					</div>
				</div>
				<button
					type="button"
					onclick={() => (pwa.showIOSGuide = false)}
					class="rounded-full p-1 text-zinc-400 transition hover:bg-zinc-800 hover:text-zinc-100"
					aria-label="Close"
				>
					<X class="h-4 w-4" />
				</button>
			</div>

			<ol class="mt-4 space-y-2.5 text-xs text-zinc-300">
				<li class="flex items-center gap-3 rounded-2xl border border-white/[0.07] bg-zinc-900/70 p-3">
					<span
						class="flex h-7 w-7 shrink-0 items-center justify-center rounded-xl bg-sky-500/15 text-sky-300"
					>
						<Share class="h-4 w-4" />
					</span>
					<span>
						Tap the <strong class="text-zinc-100">Share</strong> button in Safari's toolbar.
					</span>
				</li>
				<li class="flex items-center gap-3 rounded-2xl border border-white/[0.07] bg-zinc-900/70 p-3">
					<span
						class="flex h-7 w-7 shrink-0 items-center justify-center rounded-xl bg-emerald-500/15 text-emerald-300"
					>
						<PlusSquare class="h-4 w-4" />
					</span>
					<span>
						Scroll down and tap <strong class="text-zinc-100">Add to Home Screen</strong>.
					</span>
				</li>
			</ol>

			<button
				type="button"
				onclick={() => {
					pwa.showIOSGuide = false;
					pwa.dismissBanner();
				}}
				class="mt-4 w-full rounded-2xl bg-zinc-900 py-2.5 text-xs font-medium text-zinc-200 ring-1 ring-white/10 transition hover:bg-zinc-800"
			>
				Got it
			</button>
		</div>
	</div>
{/if}

<style>
	.pwa-install-anchor {
		bottom: calc(env(safe-area-inset-bottom, 0px) + 92px);
	}

	@media (min-width: 768px) {
		.pwa-install-anchor {
			bottom: 1.25rem;
		}
	}
</style>
