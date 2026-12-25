<script lang="ts">
	import { browser } from '$app/environment';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { pwa } from '$lib/pwa.svelte';
	import {
		ChevronRight,
		Download,
		FileText,
		Flame,
		HeartHandshake,
		LogIn,
		LogOut,
		MessageSquare,
		Plus,
		Rocket,
		Settings,
		Shield,
		Sparkles,
		User,
		UserPlus,
		Users,
		X
	} from '@lucide/svelte';
	import type { Component } from 'svelte';

	interface DockUser {
		username: string;
		is_admin?: boolean;
		profile: {
			display_name: string;
			avatar_url?: string | null;
		};
	}

	let {
		user,
		copilotOpen = false,
		onOpenCopilot
	}: {
		user: DockUser | null;
		copilotOpen?: boolean;
		onOpenCopilot: () => void;
	} = $props();

	interface DockItem {
		id: string;
		label: string;
		href?: string;
		icon: Component<{ class?: string }>;
		kind: 'nav' | 'ship' | 'ai' | 'account';
		group: 'left' | 'right';
	}

	const dockItems = $derived<DockItem[]>([
		{ id: 'feed', label: 'Feed', href: '/', icon: Flame, kind: 'nav', group: 'left' },
		{ id: 'startups', label: 'Startups', href: '/startups', icon: Rocket, kind: 'nav', group: 'left' },
		{ id: 'match', label: 'Match', href: '/match', icon: HeartHandshake, kind: 'nav', group: 'left' },
		{ id: 'cv', label: 'CV Studio', href: '/cv', icon: FileText, kind: 'nav', group: 'left' },
		{
			id: 'ship',
			label: 'Ship',
			href: user ? '/projects/new' : '/register',
			icon: Plus,
			kind: 'ship',
			group: 'right'
		},
		{ id: 'ai', label: 'Helper AI', icon: Sparkles, kind: 'ai', group: 'right' },
		{
			id: 'account',
			label: user ? `@${user.username}` : 'Account',
			icon: User,
			kind: 'account',
			group: 'right'
		}
	]);

	let dockEl = $state<HTMLElement | null>(null);
	let itemCenters = $state<number[]>([]);
	let pointerX = $state<number | null>(null);
	let focusedIndex = $state<number | null>(null);
	let isScrubbing = $state(false);
	let touchStartX = 0;
	let suppressNextClick = false;
	let sheetOpen = $state(false);
	let keyboardOpen = $state(false);
	let reducedMotion = $state(false);

	const pathname = $derived(page.url.pathname);
	const isCallRoom = $derived(pathname.startsWith('/calls/'));

	// Close quick sheet automatically on route navigation
	$effect(() => {
		void pathname;
		sheetOpen = false;
	});

	// Detect reduced motion preference and mobile virtual keyboard
	$effect(() => {
		if (!browser) return;

		const mq = window.matchMedia('(prefers-reduced-motion: reduce)');
		reducedMotion = mq.matches;
		const onMotionChange = (e: MediaQueryListEvent) => {
			reducedMotion = e.matches;
		};
		mq.addEventListener?.('change', onMotionChange);

		const vv = window.visualViewport;
		const checkKeyboard = () => {
			if (!vv) return;
			keyboardOpen = window.innerHeight - vv.height > 150;
		};
		vv?.addEventListener('resize', checkKeyboard);

		return () => {
			mq.removeEventListener?.('change', onMotionChange);
			vv?.removeEventListener('resize', checkKeyboard);
		};
	});

	function isItemActive(item: DockItem): boolean {
		if (item.kind === 'ai') return copilotOpen;
		if (item.kind === 'account') {
			return (
				sheetOpen ||
				pathname.startsWith('/admin') ||
				pathname.startsWith('/messages') ||
				pathname.startsWith('/settings') ||
				pathname.startsWith('/@') ||
				pathname.startsWith('/login')
			);
		}
		if (item.kind === 'ship') {
			return pathname.startsWith('/projects/new');
		}
		if (!item.href) return false;
		if (item.href === '/') {
			return pathname === '/' || (pathname.startsWith('/projects/') && !pathname.startsWith('/projects/new'));
		}
		return pathname === item.href || pathname.startsWith(`${item.href}/`);
	}

	function measureCenters() {
		if (!dockEl) return;
		const nodes = dockEl.querySelectorAll<HTMLElement>('[data-dock-index]');
		const centers: number[] = [];
		nodes.forEach((node) => {
			const idx = Number(node.dataset.dockIndex);
			const rect = node.getBoundingClientRect();
			centers[idx] = rect.left + rect.width / 2;
		});
		itemCenters = centers;
	}

	function findNearestIndex(clientX: number): number | null {
		if (itemCenters.length === 0) return null;
		let bestIdx = 0;
		let bestDist = Infinity;
		for (let i = 0; i < itemCenters.length; i++) {
			const c = itemCenters[i];
			if (typeof c !== 'number') continue;
			const dist = Math.abs(clientX - c);
			if (dist < bestDist) {
				bestDist = dist;
				bestIdx = i;
			}
		}
		return bestDist < 72 ? bestIdx : null;
	}

	function hapticTick(ms = 6) {
		if (browser && 'vibrate' in navigator) {
			try {
				navigator.vibrate(ms);
			} catch {
				// Ignore unsupported browsers
			}
		}
	}

	function getBoost(index: number): number {
		if (reducedMotion || pointerX === null) return 0;
		const center = itemCenters[index];
		if (typeof center !== 'number') return 0;
		const dist = Math.abs(pointerX - center);
		if (dist > 115) return 0;
		return Math.exp(-(dist * dist) / (2 * 40 * 40));
	}

	function getTileStyle(index: number): string {
		const boost = getBoost(index);
		if (boost <= 0.01) {
			return 'transform: translate3d(0, 0, 0) scale(1);';
		}
		const scale = 1 + boost * 0.36;
		const liftY = -(boost * 13);
		return `transform: translate3d(0, ${liftY.toFixed(1)}px, 0) scale(${scale.toFixed(3)});`;
	}

	function triggerItem(item: DockItem) {
		hapticTick(8);
		if (item.kind === 'ai') {
			sheetOpen = false;
			onOpenCopilot();
			return;
		}
		if (item.kind === 'account') {
			sheetOpen = !sheetOpen;
			return;
		}
		if (item.href) {
			sheetOpen = false;
			if (pathname !== item.href) {
				void goto(item.href);
			} else if (browser) {
				window.scrollTo({ top: 0, behavior: 'smooth' });
			}
		}
	}

	function handleTouchStart(e: TouchEvent) {
		if (e.touches.length !== 1) return;
		measureCenters();
		const x = e.touches[0].clientX;
		touchStartX = x;
		isScrubbing = false;
		pointerX = x;
		focusedIndex = findNearestIndex(x);
	}

	function handleTouchMove(e: TouchEvent) {
		if (e.touches.length !== 1) return;
		const x = e.touches[0].clientX;
		if (!isScrubbing && Math.abs(x - touchStartX) > 6) {
			isScrubbing = true;
		}
		if (isScrubbing) {
			e.preventDefault();
		}
		pointerX = x;
		const nextIdx = findNearestIndex(x);
		if (nextIdx !== null && nextIdx !== focusedIndex) {
			focusedIndex = nextIdx;
			hapticTick(5);
		}
	}

	function handleTouchEnd() {
		if (isScrubbing && focusedIndex !== null) {
			const target = dockItems[focusedIndex];
			if (target) {
				suppressNextClick = true;
				setTimeout(() => {
					suppressNextClick = false;
				}, 320);
				triggerItem(target);
			}
		}
		pointerX = null;
		focusedIndex = null;
		isScrubbing = false;
	}

	function handlePointerMove(e: PointerEvent) {
		if (e.pointerType !== 'mouse') return;
		if (itemCenters.length === 0) measureCenters();
		pointerX = e.clientX;
		focusedIndex = findNearestIndex(e.clientX);
	}

	function handlePointerLeave(e: PointerEvent) {
		if (e.pointerType !== 'mouse') return;
		pointerX = null;
		focusedIndex = null;
	}

	function handleItemClick(e: MouseEvent, item: DockItem) {
		if (suppressNextClick) {
			e.preventDefault();
			return;
		}
		if (item.kind === 'ai' || item.kind === 'account') {
			e.preventDefault();
			triggerItem(item);
			return;
		}
		hapticTick(6);
		sheetOpen = false;
		if (item.href && pathname === item.href && browser) {
			e.preventDefault();
			window.scrollTo({ top: 0, behavior: 'smooth' });
		}
	}

	async function handleInstallFromSheet() {
		sheetOpen = false;
		await pwa.promptInstall();
	}
</script>

<!-- Subtle bottom gradient veil so scrolling content glides behind the floating dock -->
{#if !isCallRoom}
<div
	aria-hidden="true"
	class="no-print pointer-events-none fixed inset-x-0 bottom-0 z-30 h-28 bg-gradient-to-t from-[#09090b] via-[#09090b]/70 to-transparent transition-opacity duration-200 md:hidden {keyboardOpen
		? 'opacity-0'
		: 'opacity-100'}"
></div>

<!-- Slide-up iOS/macOS Quick Sheet for Account, Messages, Settings & Install -->
{#if sheetOpen}
	<div class="no-print fixed inset-0 z-40 md:hidden">
		<button
			type="button"
			aria-label="Close menu"
			onclick={() => (sheetOpen = false)}
			class="absolute inset-0 bg-black/60 backdrop-blur-sm transition-opacity"
		></button>

		<div
			role="dialog"
			aria-label="Account & Quick Actions"
			class="dock-sheet-enter absolute inset-x-3 rounded-[28px] border border-white/[0.12] bg-zinc-950/92 p-4 shadow-[0_24px_64px_rgba(0,0,0,0.9),inset_0_1px_0_rgba(255,255,255,0.12)] backdrop-blur-2xl"
			style="bottom: calc(env(safe-area-inset-bottom, 0px) + 92px);"
		>
			<div class="mx-auto mb-3 h-1 w-9 rounded-full bg-zinc-700/80"></div>

			<div class="mb-3 flex items-center justify-between px-1">
				<span class="font-mono text-[11px] font-medium uppercase tracking-wider text-zinc-400">
					{user ? 'Workspace' : 'Welcome to DevHub'}
				</span>
				<button
					type="button"
					onclick={() => (sheetOpen = false)}
					class="rounded-full p-1 text-zinc-400 transition hover:bg-zinc-800 hover:text-zinc-100"
					aria-label="Close"
				>
					<X class="h-4 w-4" />
				</button>
			</div>

			{#if user}
				<a
					href={`/@${user.username}`}
					onclick={() => (sheetOpen = false)}
					class="mb-3 flex items-center justify-between rounded-2xl border border-white/[0.08] bg-zinc-900/80 p-3 transition active:scale-[0.99]"
				>
					<div class="flex items-center gap-3 min-w-0">
						{#if user.profile.avatar_url}
							<img
								src={user.profile.avatar_url}
								alt={user.profile.display_name}
								class="h-11 w-11 rounded-2xl object-cover ring-1 ring-white/15"
							/>
						{:else}
							<div
								class="flex h-11 w-11 items-center justify-center rounded-2xl bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-500/30"
							>
								<User class="h-5 w-5" />
							</div>
						{/if}
						<div class="min-w-0">
							<p class="truncate text-sm font-semibold text-zinc-100">
								{user.profile.display_name || user.username}
							</p>
							<p class="truncate font-mono text-xs text-zinc-400">@{user.username}</p>
						</div>
					</div>
					<ChevronRight class="h-4 w-4 shrink-0 text-zinc-500" />
				</a>

				<div class="grid gap-1.5">
					{#if user.is_admin}
						<a
							href="/admin/users"
							onclick={() => (sheetOpen = false)}
							class="flex items-center justify-between rounded-2xl border border-amber-500/25 bg-amber-500/10 px-3.5 py-2.5 text-sm font-medium text-amber-200 transition hover:bg-amber-500/15 active:bg-amber-500/20"
						>
							<span class="flex items-center gap-3">
								<span class="flex h-8 w-8 items-center justify-center rounded-xl bg-amber-500/20 text-amber-300">
									<Shield class="h-4 w-4" aria-hidden="true" />
								</span>
								Admin Console · Users
							</span>
							<ChevronRight class="h-4 w-4 text-amber-400/70" aria-hidden="true" />
						</a>
					{/if}

					<a
						href="/builders"
						onclick={() => (sheetOpen = false)}
						class="flex items-center justify-between rounded-2xl px-3.5 py-2.5 text-sm font-medium text-zinc-200 transition hover:bg-white/[0.06] active:bg-white/[0.08]"
					>
						<span class="flex items-center gap-3">
							<span class="flex h-8 w-8 items-center justify-center rounded-xl bg-fuchsia-500/15 text-fuchsia-300">
								<Users class="h-4 w-4" />
							</span>
							Builders &amp; Marketers Directory
						</span>
						<ChevronRight class="h-4 w-4 text-zinc-500" />
					</a>

					<a
						href="/messages"
						onclick={() => (sheetOpen = false)}
						class="flex items-center justify-between rounded-2xl px-3.5 py-2.5 text-sm font-medium text-zinc-200 transition hover:bg-white/[0.06] active:bg-white/[0.08]"
					>
						<span class="flex items-center gap-3">
							<span class="flex h-8 w-8 items-center justify-center rounded-xl bg-sky-500/15 text-sky-300">
								<MessageSquare class="h-4 w-4" />
							</span>
							Messages & Co-Founder Intros
						</span>
						<ChevronRight class="h-4 w-4 text-zinc-500" />
					</a>

					<a
						href="/settings/profile"
						onclick={() => (sheetOpen = false)}
						class="flex items-center justify-between rounded-2xl px-3.5 py-2.5 text-sm font-medium text-zinc-200 transition hover:bg-white/[0.06] active:bg-white/[0.08]"
					>
						<span class="flex items-center gap-3">
							<span class="flex h-8 w-8 items-center justify-center rounded-xl bg-zinc-800 text-zinc-300">
								<Settings class="h-4 w-4" />
							</span>
							Edit Profile & Avatar
						</span>
						<ChevronRight class="h-4 w-4 text-zinc-500" />
					</a>

					{#if !pwa.isStandalone && (pwa.canPromptInstall || pwa.isIOS)}
						<button
							type="button"
							onclick={handleInstallFromSheet}
							class="flex w-full items-center justify-between rounded-2xl px-3.5 py-2.5 text-left text-sm font-medium text-emerald-300 transition hover:bg-emerald-500/10 active:bg-emerald-500/15"
						>
							<span class="flex items-center gap-3">
								<span
									class="flex h-8 w-8 items-center justify-center rounded-xl bg-emerald-500/15 text-emerald-300"
								>
									<Download class="h-4 w-4" />
								</span>
								Install DevHub App
							</span>
							<ChevronRight class="h-4 w-4 text-emerald-400/70" />
						</button>
					{/if}

					<form method="POST" action="/logout" class="mt-1 border-t border-white/[0.06] pt-2">
						<button
							type="submit"
							class="flex w-full items-center gap-3 rounded-2xl px-3.5 py-2.5 text-left text-sm font-medium text-rose-300 transition hover:bg-rose-500/10 active:bg-rose-500/15"
						>
							<span class="flex h-8 w-8 items-center justify-center rounded-xl bg-rose-500/15 text-rose-300">
								<LogOut class="h-4 w-4" />
							</span>
							Sign out
						</button>
					</form>
				</div>
			{:else}
				<div class="grid gap-2">
					<a
						href="/register"
						onclick={() => (sheetOpen = false)}
						class="flex items-center justify-between rounded-2xl bg-emerald-500 px-4 py-3 text-sm font-semibold text-zinc-950 transition active:scale-[0.99]"
					>
						<span class="flex items-center gap-2.5">
							<UserPlus class="h-4 w-4" />
							Join DevHub — Free
						</span>
						<ChevronRight class="h-4 w-4" />
					</a>

					<a
						href="/login"
						onclick={() => (sheetOpen = false)}
						class="flex items-center justify-between rounded-2xl border border-white/10 bg-zinc-900 px-4 py-3 text-sm font-medium text-zinc-100 transition active:scale-[0.99]"
					>
						<span class="flex items-center gap-2.5">
							<LogIn class="h-4 w-4 text-zinc-400" />
							Sign in
						</span>
						<ChevronRight class="h-4 w-4 text-zinc-500" />
					</a>

					{#if !pwa.isStandalone && (pwa.canPromptInstall || pwa.isIOS)}
						<button
							type="button"
							onclick={handleInstallFromSheet}
							class="flex w-full items-center justify-between rounded-2xl border border-emerald-500/25 bg-emerald-500/10 px-4 py-2.5 text-left text-sm font-medium text-emerald-300 transition active:scale-[0.99]"
						>
							<span class="flex items-center gap-2.5">
								<Download class="h-4 w-4" />
								Install DevHub App
							</span>
							<ChevronRight class="h-4 w-4 text-emerald-400/70" />
						</button>
					{/if}
				</div>
			{/if}
		</div>
	</div>
{/if}

<!-- macOS Dock-Style Floating Bottom Navigation -->
<nav
	aria-label="Primary mobile dock"
	class="no-print fixed inset-x-0 z-40 flex justify-center px-3 transition-all duration-300 ease-out md:hidden {keyboardOpen
		? 'pointer-events-none translate-y-24 opacity-0'
		: 'translate-y-0 opacity-100'}"
	style="bottom: calc(env(safe-area-inset-bottom, 0px) + 12px);"
>
	<div
		bind:this={dockEl}
		role="toolbar"
		tabindex="-1"
		aria-label="Quick navigation dock"
		ontouchstart={handleTouchStart}
		ontouchmove={handleTouchMove}
		ontouchend={handleTouchEnd}
		ontouchcancel={handleTouchEnd}
		onpointermove={handlePointerMove}
		onpointerleave={handlePointerLeave}
		class="dock-glass relative flex items-end gap-1 min-[390px]:gap-1.5 rounded-[26px] border border-white/[0.13] bg-zinc-950/78 px-2 min-[390px]:px-2.5 py-2 shadow-[0_22px_50px_-10px_rgba(0,0,0,0.92),0_0_0_0.5px_rgba(255,255,255,0.06),inset_0_1px_0_rgba(255,255,255,0.16)] backdrop-blur-2xl select-none"
		style="touch-action: pan-y;"
	>
		{#each dockItems as item, idx (item.id)}
			{#if idx === 4}
				<!-- Iconic macOS Dock vertical glass separator between apps & quick actions -->
				<div aria-hidden="true" class="mx-0.5 mb-2 h-6 min-[390px]:h-7 w-px shrink-0 rounded-full bg-white/[0.12]"></div>
			{/if}

			{#if item.href}
				<a
					href={item.href}
					data-dock-index={idx}
					aria-label={item.label}
					aria-current={isItemActive(item) ? 'page' : undefined}
					onclick={(e) => handleItemClick(e, item)}
					class="group relative flex flex-col items-center justify-end focus:outline-none"
				>
					<!-- Floating macOS Dock Tooltip Pill on scrub / hover -->
					{#if focusedIndex === idx}
						<span
							class="dock-tooltip pointer-events-none absolute -top-11 left-1/2 -translate-x-1/2 whitespace-nowrap rounded-full border border-white/15 bg-zinc-900/95 px-2.5 py-1 text-[11px] font-medium text-zinc-100 shadow-[0_8px_24px_rgba(0,0,0,0.7)] backdrop-blur-md"
						>
							{item.label}
						</span>
					{/if}

					<!-- Squircle Dock Tile -->
					<span
						style={getTileStyle(idx)}
						class="dock-tile flex h-10 w-10 min-[390px]:h-11 min-[390px]:w-11 items-center justify-center rounded-[14px] min-[390px]:rounded-[15px] transition-[transform,background-color,border-color,color,box-shadow] duration-150 ease-[cubic-bezier(0.22,1,0.36,1)] active:scale-90 {item.kind ===
						'ship'
							? 'border border-emerald-400/50 bg-gradient-to-b from-emerald-400 to-emerald-500 text-zinc-950 shadow-[0_6px_18px_rgba(16,185,129,0.4),inset_0_1px_0_rgba(255,255,255,0.45)]'
							: isItemActive(item)
								? 'border border-emerald-400/35 bg-gradient-to-b from-emerald-500/25 to-emerald-500/10 text-emerald-300 shadow-[0_6px_18px_rgba(16,185,129,0.2),inset_0_1px_0_rgba(255,255,255,0.16)]'
								: 'border border-white/[0.08] bg-gradient-to-b from-zinc-800/85 to-zinc-900/90 text-zinc-300 shadow-[inset_0_1px_0_rgba(255,255,255,0.08)]'}"
					>
						<item.icon class="h-[18px] w-[18px] min-[390px]:h-[19px] min-[390px]:w-[19px]" />
					</span>

					<!-- Iconic macOS running-app indicator dot -->
					<span
						aria-hidden="true"
						class="mt-1 h-1 w-1 rounded-full transition-all duration-200 {isItemActive(item)
							? 'scale-100 bg-emerald-400 shadow-[0_0_8px_#34d399]'
							: 'scale-0 bg-transparent'}"
					></span>
				</a>
			{:else}
				<button
					type="button"
					data-dock-index={idx}
					aria-label={item.label}
					aria-pressed={isItemActive(item)}
					onclick={(e) => handleItemClick(e, item)}
					class="group relative flex flex-col items-center justify-end focus:outline-none"
				>
					{#if focusedIndex === idx}
						<span
							class="dock-tooltip pointer-events-none absolute -top-11 left-1/2 -translate-x-1/2 whitespace-nowrap rounded-full border border-white/15 bg-zinc-900/95 px-2.5 py-1 text-[11px] font-medium text-zinc-100 shadow-[0_8px_24px_rgba(0,0,0,0.7)] backdrop-blur-md"
						>
							{item.label}
						</span>
					{/if}

					<span
						style={getTileStyle(idx)}
						class="dock-tile flex h-10 w-10 min-[390px]:h-11 min-[390px]:w-11 items-center justify-center overflow-hidden rounded-[14px] min-[390px]:rounded-[15px] transition-[transform,background-color,border-color,color,box-shadow] duration-150 ease-[cubic-bezier(0.22,1,0.36,1)] active:scale-90 {item.kind ===
						'ai'
							? 'border border-emerald-400/40 bg-gradient-to-br from-emerald-500/30 via-teal-500/20 to-cyan-500/30 text-emerald-200 shadow-[0_6px_18px_rgba(16,185,129,0.28),inset_0_1px_0_rgba(255,255,255,0.25)]'
							: isItemActive(item)
								? 'border border-emerald-400/35 bg-gradient-to-b from-emerald-500/25 to-emerald-500/10 text-emerald-300 shadow-[inset_0_1px_0_rgba(255,255,255,0.16)]'
								: 'border border-white/[0.08] bg-gradient-to-b from-zinc-800/85 to-zinc-900/90 text-zinc-300 shadow-[inset_0_1px_0_rgba(255,255,255,0.08)]'}"
					>
						{#if item.kind === 'account' && user?.profile.avatar_url}
							<img
								src={user.profile.avatar_url}
								alt={user.profile.display_name}
								class="h-full w-full object-cover"
							/>
						{:else}
							<item.icon class="h-[18px] w-[18px] min-[390px]:h-[19px] min-[390px]:w-[19px]" />
						{/if}
					</span>

					<span
						aria-hidden="true"
						class="mt-1 h-1 w-1 rounded-full transition-all duration-200 {isItemActive(item)
							? 'scale-100 bg-emerald-400 shadow-[0_0_8px_#34d399]'
							: 'scale-0 bg-transparent'}"
					></span>
				</button>
			{/if}
		{/each}
	</div>
</nav>
{/if}

<style>
	.dock-tile {
		will-change: transform;
		transform-origin: center bottom;
	}

	.dock-tooltip {
		animation: dock-pop 140ms cubic-bezier(0.22, 1, 0.36, 1);
	}

	.dock-sheet-enter {
		animation: sheet-rise 220ms cubic-bezier(0.22, 1, 0.36, 1);
	}

	@keyframes dock-pop {
		from {
			opacity: 0;
			transform: translate(-50%, 6px) scale(0.92);
		}
		to {
			opacity: 1;
			transform: translate(-50%, 0) scale(1);
		}
	}

	@keyframes sheet-rise {
		from {
			opacity: 0;
			transform: translateY(18px) scale(0.97);
		}
		to {
			opacity: 1;
			transform: translateY(0) scale(1);
		}
	}
</style>
