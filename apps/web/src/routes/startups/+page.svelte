<script lang="ts">
	import { goto } from '$app/navigation';
	import type { PageData } from './$types';
	import IntroModal from '$lib/components/IntroModal.svelte';
	import { PROJECT_STAGE_META, type ProjectStage, type StartupCard } from '$lib/types';
	import {
		ArrowBigUp,
		ExternalLink,
		Plus,
		Rocket,
		Search,
		Sparkles,
		Users,
		X
	} from '@lucide/svelte';

	let { data }: { data: PageData } = $props();

	let searchQuery = $state('');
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
</script>

<svelte:head>
	<title>Startup &amp; Co-Founder Board — DevHub</title>
</svelte:head>

<div class="mx-auto max-w-6xl px-4 py-8 sm:px-6">
	<section class="mb-7">
		<div class="flex flex-wrap items-start justify-between gap-4">
			<div>
				<h1 class="text-2xl font-bold tracking-tight text-zinc-50 sm:text-3xl">
					Startup Pitches &amp; Open Roles
				</h1>
				<p class="mt-1 text-sm text-zinc-400">
					Early-stage builds actively looking for technical co-founders and founding engineers.
				</p>
			</div>

			<a
				href="/projects/new"
				class="inline-flex items-center gap-1.5 rounded-lg bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
			>
				<Plus class="h-4 w-4" />
				Post Startup Pitch
			</a>
		</div>

		<form onsubmit={onSearch} class="mt-5 flex flex-col gap-2 sm:flex-row">
			<div class="relative flex-1">
				<Search
					class="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-emerald-400"
				/>
				<input
					type="search"
					bind:value={searchQuery}
					placeholder='Semantic search: "AI devtools startup needing a SvelteKit frontend co-founder"'
					class="w-full rounded-xl border border-zinc-800 bg-zinc-900/80 py-2.5 pl-10 pr-4 text-sm text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60"
				/>
			</div>
			<button
				type="submit"
				class="inline-flex items-center justify-center gap-1.5 rounded-xl bg-emerald-500 px-5 py-2.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
			>
				<Sparkles class="h-3.5 w-3.5" />
				Search Pitches
			</button>
		</form>

		<div class="mt-4 flex flex-wrap items-center gap-2">
			{#each stageFilters as item}
				<a
					href={buildUrl({ stage: item.value })}
					class="rounded-lg border px-3 py-1 text-xs font-medium transition {data.filters.stage ===
					item.value
						? 'border-emerald-500/50 bg-emerald-500/15 text-emerald-300'
						: 'border-zinc-800 bg-zinc-900/60 text-zinc-400 hover:border-zinc-700 hover:text-zinc-200'}"
				>
					{item.label}
				</a>
			{/each}

			{#if data.filters.q || data.filters.stage || data.filters.role || data.filters.tag}
				<a
					href="/startups"
					class="ml-2 inline-flex items-center gap-1 text-xs text-zinc-400 hover:text-rose-300"
				>
					<X class="h-3 w-3" />
					Clear
				</a>
			{/if}
		</div>
	</section>

	{#if data.loadError}
		<div class="rounded-2xl border border-rose-500/30 bg-rose-500/10 p-5 text-xs text-rose-200">
			{data.loadError}
		</div>
	{:else if data.startups.length === 0}
		<div
			class="rounded-2xl border border-dashed border-zinc-800 bg-zinc-900/20 p-12 text-center"
		>
			<Rocket class="mx-auto h-8 w-8 text-zinc-600" />
			<h2 class="mt-3 text-base font-semibold text-zinc-200">No open startup pitches yet</h2>
			<p class="mt-1 text-xs text-zinc-400">
				Publish a project with "Looking for Co-Founder" or open roles to appear on the Startups board.
			</p>
			<a
				href="/projects/new"
				class="mt-4 inline-flex items-center gap-1.5 rounded-lg bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 hover:bg-emerald-400"
			>
				<Plus class="h-4 w-4" />
				Pitch your startup
			</a>
		</div>
	{:else}
		<div class="grid gap-4 md:grid-cols-2">
			{#each data.startups as st (st.id)}
				<article
					class="flex flex-col justify-between rounded-2xl border border-zinc-800 bg-zinc-900/50 p-6 transition hover:border-emerald-500/40"
				>
					<div>
						<div class="flex items-start justify-between gap-3">
							<div class="flex flex-wrap items-center gap-2">
								<span
									class="rounded-full border px-2 py-0.5 text-[11px] font-medium {stageInfo(st.stage).badgeClass}"
								>
									{stageInfo(st.stage).label}
								</span>
								{#if st.looking_for_cofounder}
									<span
										class="inline-flex items-center gap-1 rounded-full border border-emerald-500/40 bg-emerald-500/15 px-2 py-0.5 text-[11px] font-medium text-emerald-300"
									>
										<Users class="h-3 w-3" />
										Co-Founder Needed
									</span>
								{/if}
							</div>

							<div class="flex items-center gap-2">
								{#if st.match_score && st.match_score > 0}
									<span class="font-mono text-xs font-semibold text-emerald-400">
										{st.match_score}% match
									</span>
								{/if}
								<span class="inline-flex items-center gap-0.5 font-mono text-xs text-zinc-400">
									<ArrowBigUp class="h-4 w-4" />
									{st.upvotes_count}
								</span>
							</div>
						</div>

						<a
							href={`/projects/${st.slug}`}
							class="mt-3 block text-lg font-semibold text-zinc-100 hover:text-emerald-300"
						>
							{st.title}
						</a>
						<p class="mt-1 text-sm text-zinc-300">{st.tagline}</p>

						{#if st.cover_image_url}
							<a
								href={`/projects/${st.slug}`}
								class="mt-3.5 block overflow-hidden rounded-xl border border-zinc-800/90 bg-zinc-950"
							>
								<img
									src={st.cover_image_url}
									alt={st.title}
									class="h-40 w-full object-cover transition duration-300 hover:scale-[1.02]"
								/>
							</a>
						{/if}

						{#if st.open_roles.length > 0}
							<div class="mt-4">
								<p class="text-[11px] font-semibold uppercase tracking-wider text-zinc-500">
									Open Roles
								</p>
								<div class="mt-1.5 flex flex-wrap gap-1.5">
									{#each st.open_roles as role}
										<button
											type="button"
											onclick={() => pitchStartup(st, role)}
											class="rounded-full border border-emerald-500/35 bg-emerald-500/10 px-2.5 py-0.5 text-xs font-medium text-emerald-200 transition hover:bg-emerald-500/20"
										>
											+ {role}
										</button>
									{/each}
								</div>
							</div>
						{/if}

						{#if st.tech_stack.length > 0}
							<div class="mt-4 flex flex-wrap gap-1.5">
								{#each st.tech_stack as tag}
									<span
										class="rounded border border-zinc-800 bg-zinc-950 px-2 py-0.5 font-mono text-[11px] text-zinc-400"
									>
										#{tag}
									</span>
								{/each}
							</div>
						{/if}
					</div>

					<div
						class="mt-5 flex flex-wrap items-center justify-between gap-3 border-t border-zinc-800/80 pt-4"
					>
						<a href={`/@${st.author.username}`} class="text-xs text-zinc-400 hover:text-zinc-100">
							Founded by <span class="font-semibold text-zinc-200">{st.author.display_name}</span>
							<span class="font-mono text-zinc-500">@{st.author.username}</span>
						</a>

						<div class="flex items-center gap-2">
							<a
								href={`/projects/${st.slug}`}
								class="inline-flex items-center gap-1 rounded-lg border border-zinc-700 bg-zinc-950 px-2.5 py-1.5 text-xs text-zinc-300 hover:bg-zinc-800"
							>
								Details
								<ExternalLink class="h-3 w-3" />
							</a>
							{#if data.user?.id !== st.author.user_id}
								<button
									type="button"
									onclick={() => pitchStartup(st)}
									class="inline-flex items-center gap-1 rounded-lg bg-emerald-500 px-3 py-1.5 text-xs font-semibold text-zinc-950 hover:bg-emerald-400"
								>
									<Sparkles class="h-3.5 w-3.5" />
									Pitch to Join
								</button>
							{/if}
						</div>
					</div>
				</article>
			{/each}
		</div>
	{/if}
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
