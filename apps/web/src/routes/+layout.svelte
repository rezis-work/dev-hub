<script lang="ts">
	import '../app.css';
	import type { Snippet } from 'svelte';
	import type { LayoutData } from './$types';
	import CopilotDrawer from '$lib/components/CopilotDrawer.svelte';
	import {
		Code2,
		FileText,
		Flame,
		LogOut,
		MessageSquare,
		Plus,
		Rocket,
		Settings,
		Sparkles,
		User,
		Users
	} from '@lucide/svelte';

	let { data, children }: { data: LayoutData; children: Snippet } = $props();
	let copilotOpen = $state(false);

	const navItems = [
		{ label: 'Feed', href: '/', icon: Flame },
		{ label: 'Startups', href: '/startups', icon: Rocket },
		{ label: 'Builders', href: '/builders', icon: Users },
		{ label: 'CV Studio', href: '/cv', icon: FileText }
	];

	function handleGlobalKeydown(e: KeyboardEvent) {
		if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
			e.preventDefault();
			copilotOpen = !copilotOpen;
		}
	}
</script>

<svelte:window onkeydown={handleGlobalKeydown} />

<div class="min-h-screen flex flex-col">
	<header class="no-print sticky top-0 z-30 border-b border-zinc-800/80 bg-zinc-950/85 backdrop-blur-md">
		<div class="mx-auto flex h-14 max-w-6xl items-center justify-between px-4 sm:px-6">
			<div class="flex items-center gap-6">
				<a href="/" class="flex items-center gap-2 font-semibold tracking-tight text-zinc-100">
					<span
						class="flex h-8 w-8 items-center justify-center rounded-lg bg-emerald-500/15 text-emerald-400 ring-1 ring-emerald-500/30"
					>
						<Code2 class="h-4 w-4" />
					</span>
					<span>DevHub</span>
					<span
						class="rounded border border-zinc-800 bg-zinc-900 px-1.5 py-0.5 font-mono text-[10px] text-zinc-400"
					>
						MVP
					</span>
				</a>

				<nav class="hidden md:flex items-center gap-1">
					{#each navItems as item}
						<a
							href={item.href}
							class="inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm text-zinc-400 transition hover:bg-zinc-900/70 hover:text-zinc-100"
						>
							<item.icon class="h-3.5 w-3.5" />
							{item.label}
						</a>
					{/each}
				</nav>
			</div>

			<div class="flex items-center gap-2">
				<button
					type="button"
					onclick={() => (copilotOpen = true)}
					class="inline-flex items-center gap-1.5 rounded-lg border border-emerald-500/35 bg-emerald-500/10 px-3 py-1.5 text-xs font-medium text-emerald-300 transition hover:bg-emerald-500/20"
					title="Open Hub Copilot (Cmd/Ctrl + K)"
				>
					<Sparkles class="h-3.5 w-3.5" />
					<span>Helper AI</span>
					<kbd class="hidden sm:inline rounded bg-zinc-900 px-1 font-mono text-[10px] text-zinc-400">
						⌘K
					</kbd>
				</button>

				{#if data.user}
					<a
						href="/projects/new"
						class="inline-flex items-center gap-1 rounded-lg bg-emerald-500 px-2.5 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
					>
						<Plus class="h-3.5 w-3.5" />
						<span class="hidden sm:inline">Ship</span>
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
						<User class="h-3.5 w-3.5 text-emerald-400" />
						<span class="hidden sm:inline">@{data.user.username}</span>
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
		</div>
	</header>

	<main class="flex-1">
		{@render children()}
	</main>

	<footer class="no-print border-t border-zinc-900 py-6 text-center text-xs text-zinc-500">
		DevHub &mdash; SvelteKit 5 &middot; Go Core API &middot; Python LangChain &amp; LangGraph
	</footer>
</div>

<CopilotDrawer bind:open={copilotOpen} user={data.user} />
