<script lang="ts">
	import { goto } from '$app/navigation';
	import type { PageData } from './$types';
	import ProjectCard from '$lib/components/ProjectCard.svelte';
	import {
		Activity,
		Bookmark,
		Clock,
		FileText,
		Flame,
		Plus,
		Rocket,
		Search,
		Users,
		X
	} from '@lucide/svelte';

	let { data }: { data: PageData } = $props();

	let searchText = $state('');

	$effect(() => {
		searchText = data.filters.q;
	});

	const popularTags = ['Go', 'SvelteKit', 'TypeScript', 'Python', 'Rust', 'LangGraph', 'PostgreSQL', 'AI'];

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
</script>

<svelte:head>
	<title>DevHub — Software Engineers Hub</title>
</svelte:head>

<div class="mx-auto max-w-6xl px-4 py-8 sm:px-6">
	<!-- Compact Hero & Primary CTAs -->
	<section
		class="mb-8 flex flex-col justify-between gap-6 rounded-2xl border border-zinc-800/90 bg-gradient-to-br from-zinc-900/90 via-zinc-900/60 to-emerald-950/25 p-6 sm:flex-row sm:items-center"
	>
		<div>
			<h1 class="text-2xl font-bold tracking-tight text-zinc-50 sm:text-3xl">
				Ship side projects. Craft AI CVs. Find co-founders.
			</h1>
			<p class="mt-1.5 max-w-2xl text-sm text-zinc-400">
				Discover what engineers are building right now, give technical feedback, or join an early-stage startup team.
			</p>
		</div>

		<div class="flex flex-wrap items-center gap-2.5">
			<a
				href="/projects/new"
				class="inline-flex items-center gap-1.5 rounded-lg bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
			>
				<Plus class="h-4 w-4" />
				Publish Project
			</a>
			<a
				href="/cv"
				class="inline-flex items-center gap-1.5 rounded-lg border border-zinc-700 bg-zinc-900 px-3.5 py-2 text-xs font-medium text-zinc-200 transition hover:bg-zinc-800"
			>
				<FileText class="h-3.5 w-3.5 text-emerald-400" />
				AI CV Studio
			</a>
		</div>
	</section>

	<div class="grid gap-6 lg:grid-cols-12">
		<!-- Main Feed Column -->
		<div class="space-y-4 lg:col-span-8">
			<!-- Tabs & Search -->
			<div class="flex flex-wrap items-center justify-between gap-3">
				<div class="flex flex-wrap items-center gap-1 rounded-xl border border-zinc-800 bg-zinc-900/60 p-1">
					<a
						href={buildUrl({ sort: 'trending', bookmarked: false })}
						class="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium transition {data
							.filters.sort === 'trending' && !data.filters.bookmarked
							? 'bg-zinc-800 text-zinc-100'
							: 'text-zinc-400 hover:text-zinc-200'}"
					>
						<Flame class="h-3.5 w-3.5 text-emerald-400" />
						Trending
					</a>
					<a
						href={buildUrl({ sort: 'latest', bookmarked: false })}
						class="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium transition {data
							.filters.sort === 'latest' && !data.filters.bookmarked
							? 'bg-zinc-800 text-zinc-100'
							: 'text-zinc-400 hover:text-zinc-200'}"
					>
						<Clock class="h-3.5 w-3.5" />
						Latest
					</a>
					<a
						href={buildUrl({ sort: 'cofounders', bookmarked: false })}
						class="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium transition {data
							.filters.sort === 'cofounders' && !data.filters.bookmarked
							? 'bg-emerald-500/20 text-emerald-300'
							: 'text-zinc-400 hover:text-zinc-200'}"
					>
						<Users class="h-3.5 w-3.5" />
						Co-Founders
					</a>
					{#if data.user}
						<a
							href={buildUrl({ bookmarked: true })}
							class="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium transition {data
								.filters.bookmarked
								? 'bg-amber-500/20 text-amber-300'
								: 'text-zinc-400 hover:text-zinc-200'}"
						>
							<Bookmark class="h-3.5 w-3.5" />
							Saved
						</a>
					{/if}
				</div>

				<form onsubmit={handleSearchSubmit} class="relative flex-1 sm:max-w-xs">
					<Search
						class="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-zinc-500"
					/>
					<input
						type="search"
						bind:value={searchText}
						placeholder="Search projects..."
						class="w-full rounded-lg border border-zinc-800 bg-zinc-900/70 py-1.5 pl-8 pr-3 text-xs text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60"
					/>
				</form>
			</div>

			<!-- Active Filters -->
			{#if data.filters.tag || data.filters.q}
				<div class="flex flex-wrap items-center gap-2 text-xs">
					<span class="text-zinc-500">Filtering by:</span>
					{#if data.filters.tag}
						<button
							type="button"
							onclick={() => goto(buildUrl({ tag: '' }))}
							class="inline-flex items-center gap-1 rounded-full border border-emerald-500/40 bg-emerald-500/15 px-2.5 py-0.5 font-mono text-emerald-300"
						>
							#{data.filters.tag}
							<X class="h-3 w-3" />
						</button>
					{/if}
					{#if data.filters.q}
						<button
							type="button"
							onclick={() => goto(buildUrl({ q: '' }))}
							class="inline-flex items-center gap-1 rounded-full border border-zinc-700 bg-zinc-800 px-2.5 py-0.5 text-zinc-200"
						>
							"{data.filters.q}"
							<X class="h-3 w-3" />
						</button>
					{/if}
				</div>
			{/if}

			{#if data.feedError}
				<div
					class="rounded-2xl border border-zinc-800 bg-zinc-900/50 p-6 font-mono text-xs text-zinc-400"
				>
					Could not load feed ({data.feedError}). Make sure Postgres (<span class="text-emerald-300"
						>make infra-up</span
					>) and the Go API (<span class="text-emerald-300">make dev-api</span>) are running.
				</div>
			{:else if data.projects.length === 0}
				<div
					class="rounded-2xl border border-dashed border-zinc-800 bg-zinc-900/25 p-12 text-center"
				>
					<Rocket class="mx-auto h-9 w-9 text-zinc-600" />
					<h2 class="mt-3 text-base font-semibold text-zinc-200">No projects match yet</h2>
					<p class="mt-1 text-xs text-zinc-400">
						Be the first engineer to publish a side project, open-source tool, or startup prototype!
					</p>
					<a
						href="/projects/new"
						class="mt-4 inline-flex items-center gap-1.5 rounded-lg bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 hover:bg-emerald-400"
					>
						<Plus class="h-4 w-4" />
						Publish your first project
					</a>
				</div>
			{:else}
				<div class="space-y-4">
					{#each data.projects as project (project.id)}
						<ProjectCard
							{project}
							isAuthenticated={Boolean(data.user)}
							onTagClick={selectTag}
						/>
					{/each}
				</div>
			{/if}
		</div>

		<!-- Right Sidebar -->
		<aside class="space-y-4 lg:col-span-4">
			<div class="rounded-2xl border border-zinc-800 bg-zinc-900/50 p-5">
				<h2 class="text-xs font-semibold uppercase tracking-wider text-zinc-400">
					Filter by Stack
				</h2>
				<div class="mt-3 flex flex-wrap gap-1.5">
					{#each popularTags as tag}
						<button
							type="button"
							onclick={() => selectTag(tag)}
							class="rounded-md border px-2.5 py-1 font-mono text-xs transition {data.filters.tag.toLowerCase() ===
							tag.toLowerCase()
								? 'border-emerald-500/50 bg-emerald-500/15 text-emerald-300'
								: 'border-zinc-800 bg-zinc-950 text-zinc-400 hover:border-zinc-700 hover:text-zinc-200'}"
						>
							#{tag}
						</button>
					{/each}
				</div>
			</div>

			<div class="rounded-2xl border border-zinc-800 bg-zinc-900/50 p-5">
				<div class="flex items-center justify-between">
					<div class="flex items-center gap-2 text-xs font-semibold text-zinc-200">
						<Activity class="h-3.5 w-3.5 text-emerald-400" />
						<span>Stack Health</span>
					</div>
					<span
						class="rounded-full border px-2 py-0.5 font-mono text-[10px] {data.health.status ===
						'ok'
							? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-300'
							: 'border-amber-500/30 bg-amber-500/10 text-amber-300'}"
					>
						{data.health.status}
					</span>
				</div>

				{#if data.health.error}
					<p class="mt-2 font-mono text-[11px] text-zinc-500">
						API offline &middot; run <span class="text-zinc-300">make dev-api</span>
					</p>
				{:else}
					<div class="mt-3 space-y-1.5">
						{#each Object.entries(data.health.dependencies) as [name, dep]}
							<div class="flex items-center justify-between font-mono text-[11px]">
								<span class="text-zinc-400">{name}</span>
								<span class={dep.status === 'ok' ? 'text-emerald-400' : 'text-amber-300'}>
									{dep.status}{dep.provider ? ` (${dep.provider})` : ''}
								</span>
							</div>
						{/each}
					</div>
				{/if}
			</div>
		</aside>
	</div>
</div>
