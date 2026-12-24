<script lang="ts">
	import { goto } from '$app/navigation';
	import type { PageData } from './$types';
	import ProjectCard from '$lib/components/ProjectCard.svelte';
	import {
		ArrowRight,
		ArrowUpRight,
		Bookmark,
		Clock,
		FileText,
		Flame,
		Plus,
		Rocket,
		Search,
		Sparkles,
		Terminal,
		Users,
		X
	} from '@lucide/svelte';

	let { data }: { data: PageData } = $props();

	let searchText = $state('');
	let searchInputEl = $state<HTMLInputElement | null>(null);

	$effect(() => {
		searchText = data.filters.q;
	});

	const stackDirectory = [
		'Go',
		'SvelteKit',
		'TypeScript',
		'Python',
		'Rust',
		'LangGraph',
		'PostgreSQL',
		'pgvector',
		'WebGPU',
		'Kubernetes'
	];

	function buildUrl(overrides: {
		sort?: string;
		tag?: string;
		q?: string;
		bookmarked?: boolean;
	}) {
		const params = new URLSearchParams();
		const sort = overrides.sort ?? data.filters.sort;
		const tag = overrides.tag !== undefined ? overrides.tag : data.filters.tag;
		const q = overrides.q !== undefined ? overrides.q : data.filters.q;
		const bookmarked =
			overrides.bookmarked !== undefined ? overrides.bookmarked : data.filters.bookmarked;

		if (sort && sort !== 'trending') params.set('sort', sort);
		if (tag) params.set('tag', tag);
		if (q) params.set('q', q);
		if (bookmarked) params.set('bookmarked', 'true');
		const qs = params.toString();
		return qs ? `/?${qs}` : '/';
	}

	async function handleSearchSubmit(e: SubmitEvent) {
		e.preventDefault();
		await goto(buildUrl({ q: searchText.trim() }));
	}

	function selectTag(tag: string) {
		const nextTag = data.filters.tag.toLowerCase() === tag.toLowerCase() ? '' : tag;
		void goto(buildUrl({ tag: nextTag }));
	}

	function handleFeedKeydown(e: KeyboardEvent) {
		if (
			e.key === '/' &&
			!e.metaKey &&
			!e.ctrlKey &&
			document.activeElement?.tagName !== 'INPUT' &&
			document.activeElement?.tagName !== 'TEXTAREA'
		) {
			e.preventDefault();
			searchInputEl?.focus();
		}
	}

	const isTrending = $derived(data.filters.sort === 'trending' && !data.filters.bookmarked);
</script>

<svelte:window onkeydown={handleFeedKeydown} />

<svelte:head>
	<title>DevHub — What Software Engineers Are Shipping</title>
</svelte:head>

<!-- Subtle architectural dot-grid backdrop at top -->
<div class="relative">
	<div
		class="pointer-events-none absolute inset-x-0 top-0 h-64 bg-grid-subtle [mask-image:linear-gradient(to_bottom,black,transparent)]"
	></div>

	<div class="relative mx-auto max-w-6xl px-4 pb-12 pt-8 sm:px-6">
		<!-- Editorial Masthead (Crisp, Restrained, High-Craft) -->
		<header class="mb-7 flex flex-col justify-between gap-5 sm:flex-row sm:items-end">
			<div>
				<div class="flex items-center gap-2 font-mono text-[11px] uppercase tracking-[0.14em] text-zinc-500">
					<span class="h-1.5 w-1.5 rounded-full bg-emerald-400"></span>
					<span>Builder Feed</span>
					<span class="text-zinc-700">/</span>
					<span>Side Projects &amp; Startups</span>
				</div>
				<h1 class="mt-2 text-2xl font-bold tracking-[-0.03em] text-zinc-50 sm:text-[32px] sm:leading-tight">
					What engineers are shipping.
				</h1>
				<p class="mt-1.5 max-w-xl text-sm text-zinc-400">
					Real repos, weekend prototypes, and early startups looking for technical co-founders.
				</p>
			</div>

			<div class="flex flex-wrap items-center gap-2.5">
				<a
					href="/cv"
					class="inline-flex items-center gap-1.5 rounded-lg border border-zinc-800 bg-zinc-900/80 px-3.5 py-2 text-xs font-medium text-zinc-200 transition hover:border-zinc-700 hover:bg-zinc-900 hover:text-white"
				>
					<FileText class="h-3.5 w-3.5 text-zinc-400" />
					<span>AI CV Studio</span>
				</a>
				<a
					href="/projects/new"
					class="inline-flex items-center gap-1.5 rounded-lg bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 shadow-[inset_0_1px_0_rgba(255,255,255,0.35)] transition hover:bg-emerald-400 active:scale-[0.98]"
				>
					<Plus class="h-3.5 w-3.5 stroke-[2.5]" />
					<span>Ship a project</span>
				</a>
			</div>
		</header>

		<!-- Main Two-Column Editorial Grid -->
		<div class="grid items-start gap-8 lg:grid-cols-12">
			<!-- Left 8 Columns: Unified Feed Surface -->
			<div class="lg:col-span-8">
				<!-- Command Bar: Underline Tabs + Integrated Search -->
				<div
					class="flex flex-col justify-between gap-3 border-b border-zinc-800 pb-0 sm:flex-row sm:items-center"
				>
					<nav class="-mb-px flex items-center gap-1 overflow-x-auto" aria-label="Feed sort">
						<a
							href={buildUrl({ sort: 'trending', bookmarked: false })}
							class="inline-flex items-center gap-1.5 border-b-2 px-3 pb-3 pt-1 text-xs font-medium whitespace-nowrap transition {isTrending
								? 'border-emerald-400 text-zinc-50'
								: 'border-transparent text-zinc-400 hover:text-zinc-200'}"
						>
							<Flame class="h-3.5 w-3.5 {isTrending ? 'text-emerald-400' : 'text-zinc-500'}" />
							Trending
						</a>
						<a
							href={buildUrl({ sort: 'latest', bookmarked: false })}
							class="inline-flex items-center gap-1.5 border-b-2 px-3 pb-3 pt-1 text-xs font-medium whitespace-nowrap transition {data
								.filters.sort === 'latest' && !data.filters.bookmarked
								? 'border-emerald-400 text-zinc-50'
								: 'border-transparent text-zinc-400 hover:text-zinc-200'}"
						>
							<Clock class="h-3.5 w-3.5" />
							Latest
						</a>
						<a
							href={buildUrl({ sort: 'cofounders', bookmarked: false })}
							class="inline-flex items-center gap-1.5 border-b-2 px-3 pb-3 pt-1 text-xs font-medium whitespace-nowrap transition {data
								.filters.sort === 'cofounders' && !data.filters.bookmarked
								? 'border-emerald-400 text-zinc-50'
								: 'border-transparent text-zinc-400 hover:text-zinc-200'}"
						>
							<Users class="h-3.5 w-3.5" />
							Co-Founders
						</a>
						{#if data.user}
							<a
								href={buildUrl({ bookmarked: true })}
								class="inline-flex items-center gap-1.5 border-b-2 px-3 pb-3 pt-1 text-xs font-medium whitespace-nowrap transition {data
									.filters.bookmarked
									? 'border-amber-400 text-amber-200'
									: 'border-transparent text-zinc-400 hover:text-zinc-200'}"
							>
								<Bookmark class="h-3.5 w-3.5" />
								Saved
							</a>
						{/if}
					</nav>

					<form onsubmit={handleSearchSubmit} class="relative mb-2.5 sm:mb-2 sm:w-56">
						<Search
							class="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-zinc-500"
						/>
						<input
							bind:this={searchInputEl}
							type="search"
							bind:value={searchText}
							placeholder="Filter feed..."
							class="w-full rounded-lg border border-zinc-800/90 bg-zinc-900/60 py-1.5 pl-8 pr-7 text-xs text-zinc-100 placeholder-zinc-500 outline-none transition focus:border-zinc-600 focus:bg-zinc-900"
						/>
						<kbd
							class="pointer-events-none absolute right-2 top-1/2 -translate-y-1/2 rounded border border-zinc-800 bg-zinc-950 px-1 font-mono text-[10px] text-zinc-500"
						>
							/
						</kbd>
					</form>
				</div>

				<!-- Active Filter Chips -->
				{#if data.filters.tag || data.filters.q}
					<div class="flex flex-wrap items-center gap-2 border-b border-zinc-800/60 py-2.5 text-xs">
						<span class="font-mono text-[11px] text-zinc-500">Active:</span>
						{#if data.filters.tag}
							<button
								type="button"
								onclick={() => goto(buildUrl({ tag: '' }))}
								class="inline-flex items-center gap-1 rounded-md bg-emerald-500/12 px-2 py-0.5 font-mono text-[11px] text-emerald-300 ring-1 ring-inset ring-emerald-500/30 hover:bg-emerald-500/20"
							>
								{data.filters.tag}
								<X class="h-3 w-3" />
							</button>
						{/if}
						{#if data.filters.q}
							<button
								type="button"
								onclick={() => goto(buildUrl({ q: '' }))}
								class="inline-flex items-center gap-1 rounded-md bg-zinc-800 px-2 py-0.5 text-[11px] text-zinc-200 hover:bg-zinc-700"
							>
								"{data.filters.q}"
								<X class="h-3 w-3" />
							</button>
						{/if}
						<a
							href="/"
							class="ml-auto font-mono text-[11px] text-zinc-500 transition hover:text-zinc-200"
						>
							Reset all
						</a>
					</div>
				{/if}

				<!-- Feed Body -->
				{#if data.feedError}
					<div
						class="mt-4 rounded-xl border border-zinc-800 bg-zinc-900/40 p-6 font-mono text-xs text-zinc-400"
					>
						Feed temporarily unreachable ({data.feedError}).
					</div>
				{:else if data.projects.length === 0}
					<!-- High-Craft Architectural Empty State -->
					<div
						class="mt-5 overflow-hidden rounded-2xl border border-zinc-800/90 bg-zinc-900/30"
					>
						<!-- Subtle preview header bar -->
						<div
							class="flex items-center justify-between border-b border-zinc-800/75 bg-zinc-950/60 px-5 py-2.5 font-mono text-[11px] text-zinc-500"
						>
							<span class="flex items-center gap-2">
								<Terminal class="h-3.5 w-3.5 text-emerald-400" />
								<span>devhub://feed/{data.filters.sort}</span>
							</span>
							<span>0 items</span>
						</div>

						<div class="p-8 sm:p-10">
							{#if data.filters.tag || data.filters.q || data.filters.bookmarked}
								<h2 class="text-base font-semibold text-zinc-100">
									No launches match this filter yet.
								</h2>
								<p class="mt-1.5 max-w-md text-sm text-zinc-400">
									Clear the active filters to view all shipped projects, or publish the first build in this stack.
								</p>
								<div class="mt-5 flex flex-wrap gap-2.5">
									<a
										href="/"
										class="rounded-lg border border-zinc-700 bg-zinc-900 px-3.5 py-2 text-xs font-medium text-zinc-200 hover:bg-zinc-800"
									>
										Reset filters
									</a>
									<a
										href="/projects/new"
										class="inline-flex items-center gap-1.5 rounded-lg bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 hover:bg-emerald-400"
									>
										<Plus class="h-3.5 w-3.5" />
										Ship a project
									</a>
								</div>
							{:else}
								<p class="font-mono text-[11px] uppercase tracking-wider text-emerald-400">
									Fresh Launchpad
								</p>
								<h2 class="mt-2 text-xl font-semibold tracking-tight text-zinc-50">
									Be the first engineer to ship on DevHub.
								</h2>
								<p class="mt-2 max-w-lg text-sm leading-relaxed text-zinc-400">
									Share a weekend CLI, an open-source library, or an early startup pitch. Get technical feedback from builders and list open co-founder roles.
								</p>

								<div class="mt-6 grid gap-3 sm:grid-cols-3">
									<a
										href="/projects/new"
										class="group rounded-xl border border-emerald-500/35 bg-emerald-500/8 p-4 transition hover:border-emerald-400/60 hover:bg-emerald-500/12"
									>
										<Rocket class="h-4 w-4 text-emerald-400" />
										<p class="mt-3 text-xs font-semibold text-zinc-100">Publish a Project</p>
										<p class="mt-1 text-[11px] text-zinc-400">
											Add repo, demo, stack tags &amp; open roles.
										</p>
									</a>

									<a
										href="/cv"
										class="group rounded-xl border border-zinc-800 bg-zinc-950/70 p-4 transition hover:border-zinc-700"
									>
										<FileText class="h-4 w-4 text-zinc-300 group-hover:text-emerald-400" />
										<p class="mt-3 text-xs font-semibold text-zinc-100">Build an AI CV</p>
										<p class="mt-1 text-[11px] text-zinc-400">
											Rewrite bullets with LangGraph &amp; export PDF.
										</p>
									</a>

									<a
										href="/builders"
										class="group rounded-xl border border-zinc-800 bg-zinc-950/70 p-4 transition hover:border-zinc-700"
									>
										<Users class="h-4 w-4 text-zinc-300 group-hover:text-emerald-400" />
										<p class="mt-3 text-xs font-semibold text-zinc-100">Find Co-Founders</p>
										<p class="mt-1 text-[11px] text-zinc-400">
											Semantic pgvector matching across builders.
										</p>
									</a>
								</div>
							{/if}
						</div>
					</div>
				{:else}
					<!-- Unified Hairline List Surface (Zero Card Clutter) -->
					<div
						class="mt-4 overflow-hidden rounded-2xl border border-zinc-800/85 bg-zinc-950/65"
					>
						{#each data.projects as project, i (project.id)}
							<ProjectCard
								{project}
								rank={isTrending ? i + 1 : undefined}
								isAuthenticated={Boolean(data.user)}
								onTagClick={selectTag}
							/>
						{/each}
					</div>
				{/if}
			</div>

			<!-- Right 4 Columns: Purposeful, Restrained Rail -->
			<aside class="space-y-6 lg:col-span-4 lg:pt-1">
				<!-- Stack Filter -->
				<section>
					<div class="flex items-center justify-between">
						<h2 class="font-mono text-[11px] font-semibold uppercase tracking-[0.12em] text-zinc-500">
							Explore by Stack
						</h2>
						{#if data.filters.tag}
							<a href={buildUrl({ tag: '' })} class="font-mono text-[11px] text-emerald-400 hover:underline">
								clear
							</a>
						{/if}
					</div>
					<div class="mt-3 flex flex-wrap gap-1.5">
						{#each stackDirectory as tag}
							<button
								type="button"
								onclick={() => selectTag(tag)}
								class="rounded-lg border px-2.5 py-1 font-mono text-[11px] transition {data.filters.tag.toLowerCase() ===
								tag.toLowerCase()
									? 'border-emerald-500/50 bg-emerald-500/12 text-emerald-300'
									: 'border-zinc-800/90 bg-zinc-900/40 text-zinc-400 hover:border-zinc-700 hover:text-zinc-100'}"
							>
								{tag}
							</button>
						{/each}
					</div>
				</section>

				<div class="h-px bg-zinc-800/70"></div>

				<!-- Co-Founder & Startups Radar -->
				<section class="space-y-3">
					<h2 class="font-mono text-[11px] font-semibold uppercase tracking-[0.12em] text-zinc-500">
						Build Together
					</h2>

					<a
						href="/startups"
						class="group flex items-start justify-between gap-3 rounded-xl border border-zinc-800/90 bg-zinc-900/35 p-4 transition hover:border-zinc-700 hover:bg-zinc-900/70"
					>
						<div>
							<p class="text-xs font-semibold text-zinc-100 group-hover:text-emerald-300">
								Startup &amp; Co-Founder Board
							</p>
							<p class="mt-1 text-xs leading-relaxed text-zinc-400">
								Browse pitches actively recruiting founding engineers and send a direct intro.
							</p>
						</div>
						<ArrowUpRight class="h-4 w-4 shrink-0 text-zinc-600 transition group-hover:text-emerald-400" />
					</a>

					<a
						href="/builders"
						class="group flex items-start justify-between gap-3 rounded-xl border border-zinc-800/90 bg-zinc-900/35 p-4 transition hover:border-zinc-700 hover:bg-zinc-900/70"
					>
						<div>
							<p class="flex items-center gap-1.5 text-xs font-semibold text-zinc-100 group-hover:text-emerald-300">
								<Sparkles class="h-3.5 w-3.5 text-emerald-400" />
								<span>AI Builder Discovery</span>
							</p>
							<p class="mt-1 text-xs leading-relaxed text-zinc-400">
								Search engineers in plain English using pgvector semantic matching.
							</p>
						</div>
						<ArrowUpRight class="h-4 w-4 shrink-0 text-zinc-600 transition group-hover:text-emerald-400" />
					</a>
				</section>

				<div class="h-px bg-zinc-800/70"></div>

				<!-- Compact Free-Plan AI Callout + Subtle Live API Signal -->
				<section class="space-y-3">
					{#if !data.user}
						<div class="rounded-xl border border-zinc-800/90 bg-zinc-950 p-4">
							<p class="text-xs font-semibold text-zinc-100">Free Plan · 50,000 AI Tokens</p>
							<p class="mt-1 text-xs leading-relaxed text-zinc-400">
								Craft your ATS-ready CV, tailor bullets to job descriptions, and chat with Hub Copilot.
							</p>
							<a
								href="/register"
								class="mt-3 inline-flex items-center gap-1 text-xs font-semibold text-emerald-400 hover:text-emerald-300"
							>
								<span>Claim free account</span>
								<ArrowRight class="h-3.5 w-3.5" />
							</a>
						</div>
					{/if}

					<!-- Discreet 1-line live infrastructure heartbeat -->
					<div class="flex items-center justify-between px-1 font-mono text-[11px] text-zinc-500">
						<span class="inline-flex items-center gap-2">
							<span
								class="h-1.5 w-1.5 rounded-full {data.health.status === 'ok'
									? 'bg-emerald-400'
									: 'bg-amber-400'}"
							></span>
							<span>API {data.health.status === 'ok' ? 'operational' : data.health.status}</span>
						</span>
						<span>Press <kbd class="rounded border border-zinc-800 bg-zinc-900 px-1 text-[10px] text-zinc-400">⌘K</kbd> for AI</span>
					</div>
				</section>
			</aside>
		</div>
	</div>
</div>
