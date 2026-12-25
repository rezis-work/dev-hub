<script lang="ts">
	import { browser } from '$app/environment';
	import { page } from '$app/state';
	import { pwa } from '$lib/pwa.svelte';
	import Logo from '$lib/components/Logo.svelte';
	import type { AuthenticatedUser } from '$lib/types';
	import {
		ChevronDown,
		Download,
		FileText,
		Flame,
		HeartHandshake,
		LogOut,
		MessageSquare,
		Plus,
		Rocket,
		Settings,
		Shield,
		Sparkles,
		User,
		Users
	} from '@lucide/svelte';

	let {
		user,
		copilotOpen = false,
		onOpenCopilot
	}: {
		user: AuthenticatedUser | null;
		copilotOpen?: boolean;
		onOpenCopilot: () => void;
	} = $props();

	let menuOpen = $state(false);
	let scrolled = $state(false);
	let menuContainer = $state<HTMLDivElement | null>(null);

	const pathname = $derived(page.url.pathname);

	const navItems = [
		{ id: 'feed', label: 'Feed', href: '/', icon: Flame, accent: 'emerald' },
		{ id: 'startups', label: 'Startups', href: '/startups', icon: Rocket, accent: 'sky' },
		{ id: 'match', label: 'Match', href: '/match', icon: HeartHandshake, accent: 'fuchsia' },
		{ id: 'builders', label: 'Builders', href: '/builders', icon: Users, accent: 'emerald' },
		{ id: 'cv', label: 'CV Studio', href: '/cv', icon: FileText, accent: 'violet' }
	] as const;

	// Close account menu automatically on route navigation
	$effect(() => {
		void pathname;
		menuOpen = false;
	});

	// Track scroll position for subtle glass elevation
	$effect(() => {
		if (!browser) return;
		const onScroll = () => {
			scrolled = window.scrollY > 10;
		};
		onScroll();
		window.addEventListener('scroll', onScroll, { passive: true });
		return () => window.removeEventListener('scroll', onScroll);
	});

	// Close dropdown on outside click
	$effect(() => {
		if (!browser || !menuOpen) return;
		const onPointerDown = (e: PointerEvent) => {
			if (menuContainer && !menuContainer.contains(e.target as Node)) {
				menuOpen = false;
			}
		};
		window.addEventListener('pointerdown', onPointerDown);
		return () => window.removeEventListener('pointerdown', onPointerDown);
	});

	function isNavActive(href: string): boolean {
		if (href === '/') {
			return (
				pathname === '/' ||
				(pathname.startsWith('/projects/') && !pathname.startsWith('/projects/new'))
			);
		}
		return pathname === href || pathname.startsWith(`${href}/`);
	}

	function activeIconClass(accent: string): string {
		if (accent === 'fuchsia') return 'text-fuchsia-400';
		if (accent === 'sky') return 'text-sky-400';
		if (accent === 'violet') return 'text-violet-400';
		return 'text-emerald-400';
	}

	function activeDotClass(accent: string): string {
		if (accent === 'fuchsia') return 'bg-fuchsia-400 shadow-[0_0_8px_rgba(232,121,249,0.85)]';
		if (accent === 'sky') return 'bg-sky-400 shadow-[0_0_8px_rgba(56,189,248,0.85)]';
		if (accent === 'violet') return 'bg-violet-400 shadow-[0_0_8px_rgba(167,139,250,0.85)]';
		return 'bg-emerald-400 shadow-[0_0_8px_rgba(52,211,153,0.85)]';
	}

	function userInitials(u: AuthenticatedUser): string {
		const source = (u.profile.display_name || u.username || 'U').trim();
		const parts = source.split(/\s+/).filter(Boolean);
		if (parts.length >= 2) return `${parts[0][0]}${parts[1][0]}`.toUpperCase();
		return source.slice(0, 2).toUpperCase();
	}

	function handleWindowKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && menuOpen) {
			menuOpen = false;
		}
	}
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<header
	class="no-print sticky top-0 z-30 transition-[background-color,border-color,box-shadow] duration-200 {scrolled
		? 'border-b border-white/[0.1] bg-zinc-950/88 shadow-[0_14px_40px_-18px_rgba(0,0,0,0.95)] backdrop-blur-2xl'
		: 'border-b border-white/[0.06] bg-zinc-950/72 backdrop-blur-xl'}"
	style="padding-top: env(safe-area-inset-top, 0px);"
>
	<!-- Subtle luminous hairline along the bottom edge -->
	<div
		aria-hidden="true"
		class="pointer-events-none absolute inset-x-0 bottom-0 h-px bg-gradient-to-r from-transparent via-emerald-400/30 to-transparent transition-opacity duration-300 {scrolled
			? 'opacity-100'
			: 'opacity-45'}"
	></div>

	<div class="mx-auto flex h-14 max-w-6xl items-center justify-between gap-3 px-4 sm:px-6 md:h-16">
		<!-- Left: Brand Identity -->
		<div class="flex shrink-0 items-center">
			<a
				href="/"
				class="inline-flex items-center rounded-xl py-1 pr-1 transition-opacity hover:opacity-95"
			>
				<span class="hidden lg:inline-flex">
					<Logo size="md" showBadge={true} />
				</span>
				<span class="inline-flex lg:hidden">
					<Logo size="sm" showBadge={false} />
				</span>
			</a>
		</div>

		<!-- Center: Floating Glass Segmented Navigation Capsule (Desktop) -->
		<nav
			aria-label="Primary navigation"
			class="hidden md:flex items-center rounded-full border border-white/[0.08] bg-zinc-900/70 p-1 shadow-[inset_0_1px_0_rgba(255,255,255,0.06),0_8px_24px_-12px_rgba(0,0,0,0.8)]"
		>
			{#each navItems as item (item.id)}
				<a
					href={item.href}
					aria-current={isNavActive(item.href) ? 'page' : undefined}
					class="group relative inline-flex items-center gap-1.5 rounded-full px-2.5 py-1.5 text-[13px] font-medium whitespace-nowrap transition-all duration-150 lg:px-3.5 {isNavActive(
						item.href
					)
						? 'bg-zinc-800/95 text-zinc-50 shadow-[0_2px_10px_rgba(0,0,0,0.5),inset_0_1px_0_rgba(255,255,255,0.12)]'
						: 'text-zinc-400 hover:bg-white/[0.04] hover:text-zinc-100'}"
				>
					<item.icon
						aria-hidden="true"
						class="h-3.5 w-3.5 transition-colors duration-150 {isNavActive(item.href)
							? activeIconClass(item.accent)
							: 'text-zinc-500 group-hover:text-zinc-300'}"
					/>
					<span>{item.label}</span>
					{#if isNavActive(item.href)}
						<span
							aria-hidden="true"
							class="ml-0.5 h-1.5 w-1.5 rounded-full {activeDotClass(item.accent)}"
						></span>
					{/if}
				</a>
			{/each}
		</nav>

		<!-- Right: Calm Utility & Account Actions (Desktop) -->
		<div class="hidden md:flex shrink-0 items-center gap-2">
			<!-- Helper AI Command Trigger -->
			<button
				type="button"
				onclick={onOpenCopilot}
				aria-pressed={copilotOpen}
				aria-label="Open Helper AI"
				title="Open Hub Copilot (Cmd/Ctrl + K)"
				class="group inline-flex h-9 items-center gap-1.5 rounded-full border px-2.5 text-xs font-medium transition-all duration-150 lg:px-3 {copilotOpen
					? 'border-emerald-400/55 bg-emerald-500/20 text-emerald-200 shadow-[0_0_20px_-6px_rgba(16,185,129,0.6)]'
					: 'border-emerald-500/25 bg-gradient-to-b from-emerald-500/[0.12] to-emerald-500/[0.04] text-emerald-300 hover:border-emerald-400/45 hover:from-emerald-500/[0.18] hover:to-emerald-500/[0.08]'}"
			>
				<Sparkles class="h-3.5 w-3.5 text-emerald-300" aria-hidden="true" />
				<span class="hidden xl:inline">Helper AI</span>
				<span class="hidden lg:inline xl:hidden">AI</span>
				<kbd
					class="hidden rounded-md border border-emerald-500/25 bg-zinc-950/75 px-1.5 py-0.5 font-mono text-[10px] leading-none text-emerald-300/85 lg:inline-block"
				>
					⌘K
				</kbd>
			</button>

			{#if user}
				<!-- Primary Ship CTA -->
				<a
					href="/projects/new"
					class="inline-flex h-9 items-center gap-1.5 rounded-full bg-gradient-to-b from-emerald-400 to-emerald-500 px-3.5 text-xs font-semibold text-zinc-950 shadow-[0_8px_22px_-8px_rgba(16,185,129,0.75),inset_0_1px_0_rgba(255,255,255,0.45)] transition-all duration-150 hover:brightness-105 active:scale-[0.98]"
				>
					<Plus class="h-3.5 w-3.5 stroke-[2.5]" aria-hidden="true" />
					<span>Ship</span>
				</a>

				<!-- Messages Circular Glass Button -->
				<a
					href="/messages"
					aria-label="Messages & Co-Founder Intros"
					aria-current={pathname.startsWith('/messages') ? 'page' : undefined}
					title="Messages & Co-Founder Intros"
					class="inline-flex h-9 w-9 items-center justify-center rounded-full border transition-all duration-150 {pathname.startsWith(
						'/messages'
					)
						? 'border-emerald-500/45 bg-emerald-500/15 text-emerald-300'
						: 'border-white/[0.09] bg-zinc-900/80 text-zinc-400 hover:border-white/[0.18] hover:bg-zinc-800/90 hover:text-zinc-100'}"
				>
					<MessageSquare class="h-4 w-4" aria-hidden="true" />
				</a>

				<!-- Unified Account Popover Menu -->
				<div bind:this={menuContainer} class="relative">
					<button
						type="button"
						onclick={() => (menuOpen = !menuOpen)}
						aria-expanded={menuOpen}
						aria-haspopup="menu"
						aria-label="Account menu"
						class="inline-flex h-9 items-center gap-2 rounded-full border py-1 pr-2.5 pl-1 text-xs font-medium transition-all duration-150 {menuOpen
							? 'border-white/25 bg-zinc-800/95 text-zinc-50'
							: 'border-white/[0.09] bg-zinc-900/80 text-zinc-200 hover:border-white/[0.18] hover:bg-zinc-800/80'}"
					>
						<span class="relative flex h-7 w-7 shrink-0 items-center justify-center">
							{#if user.profile.avatar_url}
								<img
									src={user.profile.avatar_url}
									alt={user.profile.display_name || user.username}
									class="h-7 w-7 rounded-full object-cover ring-1 ring-white/15"
								/>
							{:else}
								<span
									class="flex h-7 w-7 items-center justify-center rounded-full border border-emerald-500/35 bg-emerald-500/15 font-mono text-[10px] font-semibold text-emerald-200"
								>
									{userInitials(user)}
								</span>
							{/if}
							{#if user.is_admin}
								<span
									title="Admin account"
									class="absolute -right-0.5 -bottom-0.5 flex h-3.5 w-3.5 items-center justify-center rounded-full border border-zinc-950 bg-amber-400 text-zinc-950"
								>
									<Shield class="h-2 w-2 stroke-[2.75]" aria-hidden="true" />
								</span>
							{/if}
						</span>
						<span class="hidden max-w-[100px] truncate lg:inline">@{user.username}</span>
						<ChevronDown
							aria-hidden="true"
							class="h-3.5 w-3.5 text-zinc-400 transition-transform duration-150 {menuOpen
								? 'rotate-180 text-zinc-200'
								: ''}"
						/>
					</button>

					{#if menuOpen}
						<div
							role="menu"
							aria-label="Account actions"
							class="nav-popover absolute right-0 mt-2.5 w-64 origin-top-right rounded-2xl border border-white/[0.11] bg-zinc-950/96 p-1.5 shadow-[0_24px_60px_-14px_rgba(0,0,0,0.95),inset_0_1px_0_rgba(255,255,255,0.1)] backdrop-blur-2xl"
						>
							<!-- Identity Card -->
							<div class="mb-1 rounded-xl border border-white/[0.06] bg-zinc-900/75 px-3 py-2.5">
								<div class="flex items-center justify-between gap-2">
									<p class="truncate text-sm font-semibold text-zinc-100">
										{user.profile.display_name || user.username}
									</p>
									{#if user.is_admin}
										<span
											class="inline-flex shrink-0 items-center gap-1 rounded-md border border-amber-500/40 bg-amber-500/15 px-1.5 py-0.5 font-mono text-[10px] font-semibold uppercase text-amber-300"
										>
											<Shield class="h-2.5 w-2.5" aria-hidden="true" />
											Admin
										</span>
									{/if}
								</div>
								<p class="mt-0.5 truncate font-mono text-[11px] text-zinc-400">
									@{user.username}
								</p>
								<p class="truncate font-mono text-[11px] text-zinc-500">{user.email}</p>
							</div>

							<!-- Admin Console Shortcut (Admins Only) -->
							{#if user.is_admin}
								<a
									role="menuitem"
									href="/admin/users"
									onclick={() => (menuOpen = false)}
									class="mb-1 flex items-center justify-between rounded-xl border border-amber-500/25 bg-amber-500/10 px-3 py-2 text-xs font-semibold text-amber-200 transition hover:border-amber-400/45 hover:bg-amber-500/18"
								>
									<span class="flex items-center gap-2.5">
										<Shield class="h-3.5 w-3.5 text-amber-300" aria-hidden="true" />
										Admin · Users Directory
									</span>
									<span class="font-mono text-[10px] uppercase text-amber-300/80">Console</span>
								</a>
							{/if}

							<div class="space-y-0.5">
								<a
									role="menuitem"
									href={`/@${user.username}`}
									onclick={() => (menuOpen = false)}
									class="flex items-center gap-2.5 rounded-xl px-3 py-2 text-xs font-medium text-zinc-200 transition hover:bg-white/[0.06] hover:text-zinc-50"
								>
									<User class="h-3.5 w-3.5 text-zinc-400" aria-hidden="true" />
									<span>View Profile</span>
								</a>

								<a
									role="menuitem"
									href="/settings/profile"
									onclick={() => (menuOpen = false)}
									class="flex items-center gap-2.5 rounded-xl px-3 py-2 text-xs font-medium text-zinc-200 transition hover:bg-white/[0.06] hover:text-zinc-50"
								>
									<Settings class="h-3.5 w-3.5 text-zinc-400" aria-hidden="true" />
									<span>Profile &amp; Avatar Settings</span>
								</a>

								{#if pwa.canPromptInstall}
									<button
										role="menuitem"
										type="button"
										onclick={() => {
											menuOpen = false;
											void pwa.promptInstall();
										}}
										class="flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-left text-xs font-medium text-emerald-300 transition hover:bg-emerald-500/10"
									>
										<Download class="h-3.5 w-3.5" aria-hidden="true" />
										<span>Install DevHub App</span>
									</button>
								{/if}
							</div>

							<div class="mt-1 border-t border-white/[0.07] pt-1">
								<form method="POST" action="/logout">
									<button
										role="menuitem"
										type="submit"
										class="flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-left text-xs font-medium text-zinc-400 transition hover:bg-rose-500/12 hover:text-rose-300"
									>
										<LogOut class="h-3.5 w-3.5" aria-hidden="true" />
										<span>Sign out</span>
									</button>
								</form>
							</div>
						</div>
					{/if}
				</div>
			{:else}
				{#if pwa.canPromptInstall}
					<button
						type="button"
						onclick={() => pwa.promptInstall()}
						title="Install DevHub as a desktop app"
						class="inline-flex h-9 items-center gap-1.5 rounded-full border border-white/[0.09] bg-zinc-900/80 px-3 text-xs font-medium text-zinc-300 transition hover:border-emerald-500/35 hover:text-emerald-300"
					>
						<Download class="h-3.5 w-3.5" aria-hidden="true" />
						<span>Install</span>
					</button>
				{/if}

				<a
					href="/login"
					class="inline-flex h-9 items-center rounded-full px-3.5 text-xs font-medium text-zinc-300 transition hover:bg-white/[0.06] hover:text-zinc-50"
				>
					Sign in
				</a>
				<a
					href="/register"
					class="inline-flex h-9 items-center rounded-full bg-gradient-to-b from-emerald-400 to-emerald-500 px-4 text-xs font-semibold text-zinc-950 shadow-[0_8px_22px_-8px_rgba(16,185,129,0.75),inset_0_1px_0_rgba(255,255,255,0.45)] transition hover:brightness-105 active:scale-[0.98]"
				>
					Join DevHub
				</a>
			{/if}
		</div>

		<!-- Mobile Header Actions (paired with the bottom macOS MobileDock) -->
		<div class="flex md:hidden items-center gap-1.5">
			{#if !pwa.isStandalone && (pwa.canPromptInstall || pwa.isIOS)}
				<button
					type="button"
					onclick={() => pwa.promptInstall()}
					aria-label="Install DevHub app"
					class="inline-flex h-8 items-center gap-1 rounded-full border border-emerald-500/30 bg-emerald-500/10 px-2.5 text-[11px] font-medium text-emerald-300 transition active:scale-95"
				>
					<Download class="h-3 w-3" aria-hidden="true" />
					<span>App</span>
				</button>
			{/if}

			{#if user}
				{#if user.is_admin}
					<a
						href="/admin/users"
						aria-label="Admin Users Directory"
						class="inline-flex h-9 w-9 items-center justify-center rounded-full border transition active:scale-95 {pathname.startsWith(
							'/admin'
						)
							? 'border-amber-400/55 bg-amber-500/20 text-amber-200'
							: 'border-amber-500/30 bg-amber-500/10 text-amber-300'}"
					>
						<Shield class="h-4 w-4" aria-hidden="true" />
					</a>
				{/if}

				<button
					type="button"
					onclick={onOpenCopilot}
					aria-label="Open Helper AI"
					class="inline-flex h-9 w-9 items-center justify-center rounded-full border transition active:scale-95 {copilotOpen
						? 'border-emerald-400/55 bg-emerald-500/20 text-emerald-200'
						: 'border-emerald-500/25 bg-emerald-500/10 text-emerald-300'}"
				>
					<Sparkles class="h-4 w-4" aria-hidden="true" />
				</button>

				<a
					href="/messages"
					aria-label="Messages"
					class="inline-flex h-9 w-9 items-center justify-center rounded-full border transition active:scale-95 {pathname.startsWith(
						'/messages'
					)
						? 'border-emerald-500/45 bg-emerald-500/15 text-emerald-300'
						: 'border-white/[0.09] bg-zinc-900/85 text-zinc-300'}"
				>
					<MessageSquare class="h-4 w-4" aria-hidden="true" />
				</a>
			{:else}
				<a
					href="/login"
					class="inline-flex h-8 items-center rounded-full px-3 text-xs font-medium text-zinc-300 transition hover:text-zinc-50"
				>
					Sign in
				</a>
				<a
					href="/register"
					class="inline-flex h-8 items-center rounded-full bg-gradient-to-b from-emerald-400 to-emerald-500 px-3.5 text-xs font-semibold text-zinc-950 shadow-[0_6px_16px_-6px_rgba(16,185,129,0.7)] transition active:scale-95"
				>
					Join
				</a>
			{/if}
		</div>
	</div>
</header>

<style>
	.nav-popover {
		animation: popover-in 150ms cubic-bezier(0.22, 1, 0.36, 1);
	}

	@keyframes popover-in {
		from {
			opacity: 0;
			transform: translateY(-6px) scale(0.97);
		}
		to {
			opacity: 1;
			transform: translateY(0) scale(1);
		}
	}
</style>
