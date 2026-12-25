<script lang="ts">
	import { goto } from '$app/navigation';
	import type { PageData } from './$types';
	import IntroModal from '$lib/components/IntroModal.svelte';
	import { PROJECT_STAGE_META, type ProjectStage, type StartupCard } from '$lib/types';
	import {
		ArrowBigUp,
		ArrowUpRight,
		Plus,
		Rocket,
		Search,
		Sparkles,
		Users,
		X
	} from '@lucide/svelte';

	let { data }: { data: PageData } = $props();

	let searchQuery = $state('');
	let searchInputEl = $state<HTMLInputElement | null>(null);
	let introOpen = $state(false);
	let selectedStartup = $state<StartupCard | null>(null);
	let selectedRole = $state('');

	$effect(() => {
		searchQuery = data.filters.q;
	});

	const stageFilters: { value: '' | ProjectStage; label: string }[] = [
		{ value: '', label: 'All Stages' },
		{ value: 'idea', label: 'Idea' },
		{ value: 'building', label: 'Building' },
		{ value: 'launched', label: 'Launched' },
		{ value: 'growing', label: 'Growing' }
	];

	const exampleQueries = [
		'AI devtools needing a frontend co-founder',
		'Go distributed systems startup',
		'Founding full-stack engineer'
	];

	function buildUrl(overrides: { q?: string; stage?: string; role?: string; tag?: string }) {
		const params = new URLSearchParams();
		const q = overrides.q !== undefined ? overrides.q : data.filters.q;
		const stage = overrides.stage !== undefined ? overrides.stage : data.filters.stage;
		const role = overrides.role !== undefined ? overrides.role : data.filters.role;
		const tag = overrides.tag !== undefined ? overrides.tag : data.filters.tag;
		if (q) params.set('q', q);
		if (stage) params.set('stage', stage);
		if (role) params.set('role', role);
		if (tag) params.set('tag', tag);
		const qs = params.toString();
		return qs ? `/startups?${qs}` : '/startups';
	}

	async function onSearch(e: SubmitEvent) {
		e.preventDefault();
		await goto(buildUrl({ q: searchQuery.trim() }));
	}

	async function pitchStartup(startup: StartupCard, role = '') {
		if (!data.user) {
			await goto('/login');
			return;
		}
		selectedStartup = startup;
		selectedRole = role || startup.open_roles[0] || 'Technical Co-Founder';
		introOpen = true;
	}

	function stageInfo(stage: ProjectStage) {
		return PROJECT_STAGE_META[stage] ?? PROJECT_STAGE_META.building;
	}

	function handleKeydown(e: KeyboardEvent) {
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
</script>

<svelte:window onkeydown={handleKeydown} />

<svelte:head>
	<title>Startup &amp; Co-Founder Board — DevHub</title>
</svelte:head>

<div class="relative">
	<div
		aria-hidden="true"
		class="page-glow pointer-events-none absolute inset-x-0 top-0 h-72 [mask-image:linear-gradient(to_bottom,black,transparent)]"
	></div>

	<div class="relative mx-auto max-w-6xl px-4 pb-14 pt-8 sm:px-6">
		<header class="mb-7">
			<div class="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
				<div>
					<div class="flex items-center gap-2 font-mono text-[11px] uppercase tracking-[0.14em] text-zinc-500">
						<span class="h-1.5 w-1.5 rounded-full bg-emerald-400"></span>
						<span>Startup Board</span>
						<span class="text-zinc-700">/</span>
						<span>Open Co-Founder Roles</span>
					</div>
					<h1 class="mt-2 text-2xl font-bold tracking-[-0.03em] text-zinc-50 sm:text-[32px] sm:leading-tight">
						Early builds looking for co-founders.
					</h1>
					<p class="mt-1.5 max-w-2xl text-sm text-zinc-400">
						Pitch directly on open technical roles or search startup briefs with natural language.
					</p>
				</div>

				<a
					href="/projects/new"
					class="inline-flex min-h-[42px] shrink-0 items-center justify-center gap-1.5 rounded-xl bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 shadow-[0_8px_24px_-8px_rgba(16,185,129,0.55)] transition hover:bg-emerald-400"
				>
					<Plus class="h-4 w-4" aria-hidden="true" />
					Post Startup Pitch
				</a>
			</div>

			<!-- Semantic Search Bar -->
			<form onsubmit={onSearch} class="mt-6 flex flex-col gap-2.5 sm:flex-row">
				<div class="relative flex-1">
					<Search
						aria-hidden="true"
						class="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-emerald-400"
					/>
					<input
						bind:this={searchInputEl}
						type="search"
						bind:value={searchQuery}
						aria-label="Search startup pitches"
						placeholder='Semantic search: "AI devtools startup needing a SvelteKit co-founder"'
						class="field-input pl-10 pr-12"
					/>
					<kbd
						aria-hidden="true"
						class="pointer-events-none absolute right-3 top-1/2 hidden -translate-y-1/2 rounded border border-white/10 bg-zinc-900 px-1.5 py-0.5 font-mono text-[10px] text-zinc-500 sm:inline"
					>
						/
					</kbd>
				</div>
				<button
					type="submit"
					class="inline-flex min-h-[44px] items-center justify-center gap-1.5 rounded-xl bg-emerald-500 px-5 py-2.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
				>
					<Sparkles class="h-3.5 w-3.5" aria-hidden="true" />
					Search Pitches
				</button>
			</form>

			{#if !data.filters.q}
				<div class="mt-2.5 flex flex-wrap items-center gap-1.5">
					<span class="text-[11px] text-zinc-500">Try:</span>
					{#each exampleQueries as preset}
						<a
							href={buildUrl({ q: preset })}
							class="rounded-full border border-white/[0.07] bg-zinc-900/60 px-2.5 py-0.5 text-[11px] text-zinc-400 transition hover:border-emerald-500/35 hover:text-emerald-300"
						>
							"{preset}"
						</a>
					{/each}
				</div>
			{/if}

			<!-- Stage Filters -->
			<div class="mt-4 flex flex-wrap items-center justify-between gap-3 border-t border-white/[0.06] pt-4">
				<div class="flex flex-wrap items-center gap-1.5">
					{#each stageFilters as item}
						<a
							href={buildUrl({ stage: item.value })}
							class="inline-flex min-h-[34px] items-center rounded-lg border px-3 py-1 text-xs font-medium transition {data
								.filters.stage === item.value
								? 'border-emerald-500/45 bg-emerald-500/15 text-emerald-300'
								: 'border-white/[0.08] bg-zinc-900/60 text-zinc-400 hover:border-white/15 hover:text-zinc-200'}"
						>
							{item.label}
						</a>
					{/each}

					{#if data.filters.q || data.filters.stage || data.filters.role || data.filters.tag}
						<a
							href="/startups"
							class="ml-1 inline-flex items-center gap-1 rounded-lg px-2.5 py-1 text-xs text-zinc-400 transition hover:bg-rose-500/10 hover:text-rose-300"
						>
							<X class="h-3.5 w-3.5" aria-hidden="true" />
							Clear filters
						</a>
					{/if}
				</div>

				<span class="font-mono text-[11px] text-zinc-500">
					{data.startups.length} active {data.startups.length === 1 ? 'pitch' : 'pitches'}
				</span>
			</div>
		</header>

		{#if data.loadError}
			<div role="alert" class="rounded-2xl border border-rose-500/35 bg-rose-500/10 p-5 text-xs text-rose-200">
				{data.loadError}
			</div>
		{:else if data.startups.length === 0}
			<div class="surface-card p-12 text-center">
				<div class="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl border border-white/[0.08] bg-zinc-900 text-zinc-400">
					<Rocket class="h-6 w-6" aria-hidden="true" />
				</div>
				<h2 class="mt-4 text-base font-semibold text-zinc-100">No open startup pitches match</h2>
				<p class="mx-auto mt-1.5 max-w-sm text-xs leading-relaxed text-zinc-400">
					Publish a project with "Looking for Co-Founder" or open roles to feature it on the Startups board.
				</p>
				<a
					href="/projects/new"
					class="mt-5 inline-flex min-h-[40px] items-center gap-1.5 rounded-xl bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
				>
					<Plus class="h-4 w-4" aria-hidden="true" />
					Pitch your startup
				</a>
			</div>
		{:else}
			<div class="grid gap-5 md:grid-cols-2">
				{#each data.startups as st (st.id)}
					<article class="surface-card-interactive flex flex-col justify-between overflow-hidden">
						{#if st.cover_image_url}
							<a
								href={`/projects/${st.slug}`}
								class="group relative block h-44 w-full overflow-hidden border-b border-white/[0.06] bg-zinc-950"
							>
								<img
									src={st.cover_image_url}
									alt={st.title}
									class="h-full w-full object-cover transition duration-300 group-hover:scale-[1.03]"
								/>
								<div
									aria-hidden="true"
									class="pointer-events-none absolute inset-0 bg-gradient-to-t from-zinc-950/75 via-transparent to-transparent"
								></div>
								<div class="absolute left-4 top-3.5 flex flex-wrap items-center gap-1.5">
									<span
										class="rounded-full border px-2.5 py-0.5 text-[10px] font-semibold backdrop-blur-md {stageInfo(st.stage).badgeClass}"
									>
										{stageInfo(st.stage).label}
									</span>
									{#if st.looking_for_cofounder}
										<span
											class="inline-flex items-center gap-1 rounded-full border border-emerald-400/45 bg-zinc-950/80 px-2.5 py-0.5 text-[10px] font-semibold text-emerald-300 backdrop-blur-md"
										>
											<Users class="h-3 w-3" aria-hidden="true" />
											Co-Founder
										</span>
									{/if}
								</div>
								<div class="absolute right-4 top-3.5 flex items-center gap-1.5">
									{#if st.match_score && st.match_score > 0}
										<span
											class="rounded-full border border-emerald-400/45 bg-zinc-950/85 px-2.5 py-0.5 font-mono text-[11px] font-semibold text-emerald-300 backdrop-blur-md"
										>
											{st.match_score}% match
										</span>
									{/if}
									<span
										class="inline-flex items-center gap-0.5 rounded-full border border-white/10 bg-zinc-950/80 px-2.5 py-0.5 font-mono text-[11px] text-zinc-200 backdrop-blur-md"
									>
										<ArrowBigUp class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
										{st.upvotes_count}
									</span>
								</div>
							</a>
						{/if}

						<div class="flex flex-1 flex-col justify-between p-5 sm:p-6">
							<div>
								{#if !st.cover_image_url}
									<div class="mb-3 flex items-start justify-between gap-3">
										<div class="flex flex-wrap items-center gap-1.5">
											<span
												class="rounded-full border px-2.5 py-0.5 text-[11px] font-medium {stageInfo(st.stage).badgeClass}"
											>
												{stageInfo(st.stage).label}
											</span>
											{#if st.looking_for_cofounder}
												<span
													class="inline-flex items-center gap-1 rounded-full border border-emerald-500/35 bg-emerald-500/12 px-2.5 py-0.5 text-[11px] font-medium text-emerald-300"
												>
													<Users class="h-3 w-3" aria-hidden="true" />
													Co-Founder Needed
												</span>
											{/if}
										</div>

										<div class="flex items-center gap-2">
											{#if st.match_score && st.match_score > 0}
												<span class="rounded-full border border-emerald-500/35 bg-emerald-500/10 px-2 py-0.5 font-mono text-[11px] font-semibold text-emerald-300">
													{st.match_score}% match
												</span>
											{/if}
											<span class="inline-flex items-center gap-0.5 font-mono text-xs text-zinc-400">
												<ArrowBigUp class="h-4 w-4" aria-hidden="true" />
												{st.upvotes_count}
											</span>
										</div>
									</div>
								{/if}

								<a
									href={`/projects/${st.slug}`}
									class="block text-lg font-bold tracking-[-0.02em] text-zinc-50 transition hover:text-emerald-300"
								>
									{st.title}
								</a>
								<p class="mt-1 text-sm leading-relaxed text-zinc-300">{st.tagline}</p>

								{#if st.open_roles.length > 0}
									<div class="mt-4">
										<p class="font-mono text-[10px] font-semibold uppercase tracking-[0.14em] text-zinc-500">
											Open Roles · Click to Pitch
										</p>
										<div class="mt-2 flex flex-wrap gap-1.5">
											{#each st.open_roles as role}
												<button
													type="button"
													onclick={() => pitchStartup(st, role)}
													class="rounded-full border border-emerald-500/35 bg-emerald-500/10 px-3 py-1 text-xs font-medium text-emerald-200 transition hover:border-emerald-400/60 hover:bg-emerald-500/20"
												>
													+ {role}
												</button>
											{/each}
										</div>
									</div>
								{/if}

								{#if st.tech_stack.length > 0}
									<div class="mt-4 flex flex-wrap gap-1.5">
										{#each st.tech_stack.slice(0, 6) as tag}
											<span
												class="rounded-md border border-white/[0.07] bg-zinc-950/90 px-2 py-0.5 font-mono text-[11px] text-zinc-400"
											>
												#{tag}
											</span>
										{/each}
									</div>
								{/if}
							</div>

							<div class="mt-5 flex flex-wrap items-center justify-between gap-3 border-t border-white/[0.06] pt-4">
								<a
									href={`/@${st.author.username}`}
									class="flex items-center gap-2 text-xs text-zinc-400 transition hover:text-zinc-100"
								>
									{#if st.author.avatar_url}
										<img
											src={st.author.avatar_url}
											alt={st.author.display_name}
											class="h-6 w-6 rounded-full object-cover ring-1 ring-white/10"
										/>
									{:else}
										<span class="flex h-6 w-6 items-center justify-center rounded-full bg-zinc-800 font-mono text-[10px] font-semibold text-emerald-300">
											{st.author.display_name.slice(0, 2).toUpperCase()}
										</span>
									{/if}
									<span>
										<span class="font-medium text-zinc-200">{st.author.display_name}</span>
										<span class="ml-1 font-mono text-zinc-500">@{st.author.username}</span>
									</span>
								</a>

								<div class="flex items-center gap-2">
									<a
										href={`/projects/${st.slug}`}
										class="inline-flex min-h-[34px] items-center gap-1 rounded-xl border border-white/[0.08] bg-zinc-950/90 px-3 py-1.5 text-xs font-medium text-zinc-300 transition hover:border-white/20 hover:text-zinc-100"
									>
										Details
										<ArrowUpRight class="h-3.5 w-3.5" aria-hidden="true" />
									</a>
									{#if data.user?.id !== st.author.user_id}
										<button
											type="button"
											onclick={() => pitchStartup(st)}
											class="inline-flex min-h-[34px] items-center gap-1.5 rounded-xl bg-emerald-500 px-3.5 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
										>
											<Sparkles class="h-3.5 w-3.5" aria-hidden="true" />
											Pitch to Join
										</button>
									{/if}
								</div>
							</div>
						</div>
					</article>
				{/each}
			</div>
		{/if}
	</div>
</div>

{#if selectedStartup}
	<IntroModal
		bind:open={introOpen}
		recipientUsername={selectedStartup.author.username}
		recipientName={selectedStartup.author.display_name}
		defaultProjectSlug={selectedStartup.slug}
		defaultProjectTitle={selectedStartup.title}
		defaultRole={selectedRole}
	/>
{/if}
