<script lang="ts">
	import Logo from './Logo.svelte';
	import {
		ArrowUpRight,
		Code2,
		FileText,
		Flame,
		MessageSquare,
		Rocket,
		Sparkles,
		Terminal,
		Users
	} from '@lucide/svelte';

	let {
		onOpenCopilot
	}: {
		onOpenCopilot?: () => void;
	} = $props();

	const year = new Date().getFullYear();

	const platformLinks = [
		{ label: 'Project Feed', href: '/', icon: Flame },
		{ label: 'Startup Pitches', href: '/startups', icon: Rocket },
		{ label: 'Builders Directory', href: '/builders', icon: Users },
		{ label: 'AI CV Studio', href: '/cv', icon: FileText },
		{ label: 'Messages & Intros', href: '/messages', icon: MessageSquare }
	];

	const builderActions = [
		{ label: 'Publish a Project', href: '/projects/new' },
		{ label: 'Create Free Account (50k AI Tokens)', href: '/register' },
		{ label: 'Edit Developer Profile', href: '/settings/profile' },
		{ label: 'Sign In', href: '/login' }
	];

	const stackBadges = ['SvelteKit 5', 'Go', 'LangGraph', 'pgvector', 'Fly.io', 'Vercel'];
</script>

<footer class="no-print relative mt-16 overflow-hidden border-t border-zinc-800/80 bg-zinc-950">
	<!-- Top glowing emerald-cyan hairline -->
	<div
		class="pointer-events-none absolute inset-x-0 top-0 h-px bg-gradient-to-r from-transparent via-emerald-400/50 to-transparent"
	></div>

	<!-- Subtle ambient background glow -->
	<div
		class="pointer-events-none absolute -top-24 left-1/2 h-48 w-[36rem] -translate-x-1/2 rounded-full bg-emerald-500/8 blur-3xl"
	></div>

	<div class="relative mx-auto max-w-6xl px-4 py-14 sm:px-6">
		<div class="grid gap-10 md:grid-cols-12">
			<!-- Brand & Status Column -->
			<div class="space-y-5 md:col-span-5">
				<a href="/" class="inline-block">
					<Logo size="md" showBadge={true} />
				</a>

				<p class="max-w-sm text-sm leading-relaxed text-zinc-400">
					The builder-first hub where software engineers craft AI-enhanced CVs, publish side
					projects, and team up to launch startups.
				</p>

				<div class="flex flex-wrap items-center gap-2.5">
					<span
						class="inline-flex items-center gap-2 rounded-full border border-emerald-500/25 bg-emerald-500/10 px-3 py-1 text-xs font-medium text-emerald-300"
					>
						<span class="relative flex h-2 w-2">
							<span
								class="absolute inline-flex h-full w-full animate-ping rounded-full bg-emerald-400 opacity-75"
							></span>
							<span class="relative inline-flex h-2 w-2 rounded-full bg-emerald-400"></span>
						</span>
						All systems operational
					</span>

					{#if onOpenCopilot}
						<button
							type="button"
							onclick={onOpenCopilot}
							class="inline-flex items-center gap-1.5 rounded-full border border-zinc-800 bg-zinc-900 px-3 py-1 text-xs font-medium text-zinc-200 transition hover:border-emerald-500/40 hover:text-emerald-300"
						>
							<Sparkles class="h-3 w-3 text-emerald-400" />
							<span>Ask Hub Copilot</span>
							<kbd class="rounded bg-zinc-800 px-1 font-mono text-[10px] text-zinc-400">⌘K</kbd>
						</button>
					{/if}
				</div>
			</div>

			<!-- Platform Navigation -->
			<div class="md:col-span-2">
				<h3 class="text-xs font-semibold uppercase tracking-wider text-zinc-200">Platform</h3>
				<ul class="mt-4 space-y-2.5">
					{#each platformLinks as link}
						<li>
							<a
								href={link.href}
								class="inline-flex items-center gap-2 text-sm text-zinc-400 transition hover:text-emerald-300"
							>
								<link.icon class="h-3.5 w-3.5 text-zinc-600" />
								<span>{link.label}</span>
							</a>
						</li>
					{/each}
				</ul>
			</div>

			<!-- Get Started -->
			<div class="md:col-span-2">
				<h3 class="text-xs font-semibold uppercase tracking-wider text-zinc-200">Builders</h3>
				<ul class="mt-4 space-y-2.5">
					{#each builderActions as item}
						<li>
							<a
								href={item.href}
								class="text-sm text-zinc-400 transition hover:text-emerald-300"
							>
								{item.label}
							</a>
						</li>
					{/each}
				</ul>
			</div>

			<!-- Launch Card & Stack -->
			<div class="space-y-4 md:col-span-3">
				<div
					class="rounded-2xl border border-zinc-800/90 bg-gradient-to-br from-zinc-900/90 to-emerald-950/20 p-4"
				>
					<div class="flex items-center gap-2 text-xs font-semibold text-zinc-100">
						<Terminal class="h-3.5 w-3.5 text-emerald-400" />
						<span>Shipping something cool?</span>
					</div>
					<p class="mt-1.5 text-xs leading-relaxed text-zinc-400">
						Publish your repo or startup pitch in 60 seconds and get discovered by technical
						co-founders.
					</p>
					<a
						href="/projects/new"
						class="mt-3 inline-flex items-center gap-1 text-xs font-semibold text-emerald-400 transition hover:text-emerald-300"
					>
						<span>Ship a project</span>
						<ArrowUpRight class="h-3.5 w-3.5" />
					</a>
				</div>

				<div>
					<p class="text-[11px] font-medium uppercase tracking-wider text-zinc-500">
						Engineered With
					</p>
					<div class="mt-2 flex flex-wrap gap-1.5">
						{#each stackBadges as tech}
							<span
								class="rounded-md border border-zinc-800/80 bg-zinc-900/70 px-2 py-0.5 font-mono text-[10px] text-zinc-400"
							>
								{tech}
							</span>
						{/each}
					</div>
				</div>
			</div>
		</div>

		<!-- Bottom Legal / Meta Bar -->
		<div
			class="mt-12 flex flex-col items-center justify-between gap-4 border-t border-zinc-800/70 pt-6 text-xs text-zinc-500 sm:flex-row"
		>
			<div class="flex flex-wrap items-center gap-x-4 gap-y-1">
				<span>&copy; {year} DevHub. Built for software engineers.</span>
				<span class="hidden text-zinc-700 sm:inline">&middot;</span>
				<span class="font-mono text-[11px] text-zinc-500">Free plan includes 50,000 AI tokens</span>
			</div>

			<div class="flex items-center gap-4">
				<a
					href="https://github.com/rezis-work/dev-hub"
					target="_blank"
					rel="noopener noreferrer"
					class="inline-flex items-center gap-1.5 text-zinc-400 transition hover:text-zinc-100"
				>
					<Code2 class="h-3.5 w-3.5" />
					<span>GitHub</span>
					<ArrowUpRight class="h-3 w-3" />
				</a>
			</div>
		</div>
	</div>
</footer>
