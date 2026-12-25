<script lang="ts">
	import '../app.css';
	import type { Snippet } from 'svelte';
	import type { LayoutData } from './$types';
	import { navigating, page } from '$app/state';
	import { pwa } from '$lib/pwa.svelte';
	import CopilotDrawer from '$lib/components/CopilotDrawer.svelte';
	import Footer from '$lib/components/Footer.svelte';
	import Logo from '$lib/components/Logo.svelte';
	import MobileDock from '$lib/components/MobileDock.svelte';
	import PWAControls from '$lib/components/PWAControls.svelte';
	import {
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

	let { data, children }: { data: LayoutData; children: Snippet } = $props();
	let copilotOpen = $state(false);

	const pathname = $derived(page.url.pathname);

	const navItems = [
		{ label: 'Feed', href: '/', icon: Flame },
		{ label: 'Startups', href: '/startups', icon: Rocket },
		{ label: 'Match', href: '/match', icon: HeartHandshake },
		{ label: 'Builders', href: '/builders', icon: Users },
		{ label: 'CV Studio', href: '/cv', icon: FileText }
	];

	$effect(() => {
		pwa.init();
	});

	function isNavActive(href: string): boolean {
		if (href === '/') {
			return pathname === '/' || (pathname.startsWith('/projects/') && !pathname.startsWith('/projects/new'));
		}
		return pathname === href || pathname.startsWith(`${href}/`);
	}

	function handleGlobalKeydown(e: KeyboardEvent) {
		if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
			e.preventDefault();
			copilotOpen = !copilotOpen;
		}
	}
</script>

<svelte:window onkeydown={handleGlobalKeydown} />

<!-- Ultra-crisp top navigation progress bar for instant app-like route feedback -->
{#if navigating.to}
	<div
		aria-hidden="true"
		class="no-print pointer-events-none fixed inset-x-0 top-0 z-50 h-[2px] overflow-hidden bg-emerald-500/15"
	>
		<div
			class="animate-route-progress h-full w-full bg-gradient-to-r from-transparent via-emerald-400 to-cyan-400"
		></div>
	</div>
{/if}

<div class="min-h-screen flex flex-col">
	<header
		class="no-print sticky top-0 z-30 border-b border-zinc-800/80 bg-zinc-950/82 backdrop-blur-xl"
		style="padding-top: env(safe-area-inset-top, 0px);"
	>
		<div class="mx-auto flex h-14 max-w-6xl items-center justify-between px-4 sm:px-6">
			<div class="flex items-center gap-6">
				<a href="/" class="inline-flex items-center">
					<Logo size="md" showBadge={true} />
				</a>

				<nav class="hidden md:flex items-center gap-1">
					{#each navItems as item}
						<a
							href={item.href}
							aria-current={isNavActive(item.href) ? 'page' : undefined}
							class="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-sm transition {isNavActive(
								item.href
							)
								? 'bg-zinc-900 font-medium text-zinc-100 ring-1 ring-white/[0.08]'
								: 'text-zinc-400 hover:bg-zinc-900/70 hover:text-zinc-100'}"
						>
							<item.icon class="h-3.5 w-3.5 {isNavActive(item.href) ? 'text-emerald-400' : ''}" />
							{item.label}
						</a>
					{/each}
				</nav>
			</div>

			<!-- Desktop Header Actions -->
			<div class="hidden md:flex items-center gap-2">
				{#if pwa.canPromptInstall}
					<button
						type="button"
						onclick={() => pwa.promptInstall()}
						class="inline-flex items-center gap-1.5 rounded-lg border border-zinc-800 bg-zinc-900/80 px-2.5 py-1.5 text-xs font-medium text-zinc-300 transition hover:border-emerald-500/35 hover:text-emerald-300"
						title="Install DevHub as a desktop app"
					>
						<Download class="h-3.5 w-3.5" />
						<span>Install</span>
					</button>
				{/if}

				<button
					type="button"
					onclick={() => (copilotOpen = true)}
					class="inline-flex items-center gap-1.5 rounded-lg border border-emerald-500/35 bg-emerald-500/10 px-3 py-1.5 text-xs font-medium text-emerald-300 transition hover:bg-emerald-500/20"
					title="Open Hub Copilot (Cmd/Ctrl + K)"
				>
					<Sparkles class="h-3.5 w-3.5" />
					<span>Helper AI</span>
					<kbd class="rounded bg-zinc-900 px-1 font-mono text-[10px] text-zinc-400">
						⌘K
					</kbd>
				</button>

				{#if data.user}
					{#if data.user.is_admin}
						<a
							href="/admin/users"
							class="inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1.5 text-xs font-medium transition {pathname.startsWith(
								'/admin'
							)
								? 'border-amber-400/50 bg-amber-500/18 text-amber-200'
								: 'border-amber-500/30 bg-amber-500/10 text-amber-300 hover:border-amber-400/50 hover:bg-amber-500/18'}"
							title="Admin Users Console"
						>
							<Shield class="h-3.5 w-3.5" aria-hidden="true" />
							<span>Admin</span>
						</a>
					{/if}
					<a
						href="/projects/new"
						class="inline-flex items-center gap-1 rounded-lg bg-emerald-500 px-2.5 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
					>
						<Plus class="h-3.5 w-3.5" />
						<span>Ship</span>
					</a>
					<a
						href="/messages"
						class="inline-flex items-center justify-center rounded-lg border border-zinc-800 bg-zinc-900 p-1.5 text-zinc-400 transition hover:border-zinc-700 hover:text-emerald-300"
						title="Messages & Co-Founder Intros"
					>
						<MessageSquare class="h-4 w-4" />
					</a>
					<a
						href={`/@${data.user.username}`}
						class="inline-flex items-center gap-1.5 rounded-lg border border-zinc-800 bg-zinc-900 px-2.5 py-1.5 text-xs font-medium text-zinc-200 transition hover:border-zinc-700 hover:bg-zinc-800"
					>
						{#if data.user.profile.avatar_url}
							<img
								src={data.user.profile.avatar_url}
								alt={data.user.profile.display_name}
								class="h-4 w-4 rounded-full object-cover ring-1 ring-zinc-700"
							/>
						{:else}
							<User class="h-3.5 w-3.5 text-emerald-400" />
						{/if}
						<span>@{data.user.username}</span>
					</a>
					<a
						href="/settings/profile"
						class="inline-flex items-center justify-center rounded-lg border border-zinc-800 bg-zinc-900 p-1.5 text-zinc-400 transition hover:border-zinc-700 hover:text-zinc-100"
						title="Edit developer profile"
					>
						<Settings class="h-4 w-4" />
					</a>
					<form method="POST" action="/logout">
						<button
							type="submit"
							class="inline-flex items-center justify-center rounded-lg border border-zinc-800 bg-zinc-900 p-1.5 text-zinc-400 transition hover:border-rose-500/40 hover:text-rose-300"
							title="Sign out"
						>
							<LogOut class="h-4 w-4" />
						</button>
					</form>
				{:else}
					<a
						href="/login"
						class="rounded-lg px-3 py-1.5 text-xs font-medium text-zinc-300 transition hover:bg-zinc-900 hover:text-zinc-100"
					>
						Sign in
					</a>
					<a
						href="/register"
						class="rounded-lg bg-emerald-500 px-3 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
					>
						Join DevHub
					</a>
				{/if}
			</div>

			<!-- Clean, Uncluttered Mobile Header (core navigation lives in the bottom macOS Dock) -->
			<div class="flex md:hidden items-center gap-2">
				{#if !pwa.isStandalone && (pwa.canPromptInstall || pwa.isIOS)}
					<button
						type="button"
						onclick={() => pwa.promptInstall()}
						class="inline-flex items-center gap-1 rounded-full border border-emerald-500/30 bg-emerald-500/10 px-2.5 py-1 text-[11px] font-medium text-emerald-300 transition active:scale-95"
						aria-label="Install DevHub app"
					>
						<Download class="h-3 w-3" />
						<span>App</span>
					</button>
				{/if}

				{#if data.user}
					<a
						href="/messages"
						class="inline-flex h-9 w-9 items-center justify-center rounded-full border border-white/[0.08] bg-zinc-900/80 text-zinc-300 transition active:scale-95 {pathname.startsWith(
							'/messages'
						)
							? 'border-emerald-500/40 text-emerald-300'
							: ''}"
						aria-label="Messages"
					>
						<MessageSquare class="h-4 w-4" />
					</a>
				{:else}
					<a
						href="/login"
						class="rounded-full px-3 py-1.5 text-xs font-medium text-zinc-300 transition hover:text-zinc-100"
					>
						Sign in
					</a>
					<a
						href="/register"
						class="rounded-full bg-emerald-500 px-3 py-1.5 text-xs font-semibold text-zinc-950 transition active:scale-95"
					>
						Join
					</a>
				{/if}
			</div>
		</div>
	</header>

	<main class="flex-1">
		{@render children()}
	</main>

	<div class="pb-28 md:pb-0">
		<Footer onOpenCopilot={() => (copilotOpen = true)} />
	</div>
</div>

<MobileDock
	user={data.user}
	{copilotOpen}
	onOpenCopilot={() => (copilotOpen = true)}
/>

<PWAControls />

<CopilotDrawer bind:open={copilotOpen} user={data.user} />
