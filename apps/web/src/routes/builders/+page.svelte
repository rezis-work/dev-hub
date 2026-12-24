<script lang="ts">
	import { goto } from '$app/navigation';
	import type { PageData } from './$types';
	import IntroModal from '$lib/components/IntroModal.svelte';
	import { AVAILABILITY_META, type AvailabilityStatus, type BuilderCard } from '$lib/types';
	import {
		Briefcase,
		FileText,
		MapPin,
		MessageSquare,
		Rocket,
		Search,
		Sparkles,
		Users,
		X
	} from '@lucide/svelte';

	let { data }: { data: PageData } = $props();

	let searchQuery = $state('');
	let introOpen = $state(false);
	let selectedBuilder = $state<BuilderCard | null>(null);

	$effect(() => {
		searchQuery = data.filters.q;
	});

	const quickSkills = ['Go', 'SvelteKit', 'Python', 'TypeScript', 'Rust', 'LangGraph', 'PostgreSQL'];
	const availabilityFilters: { value: '' | AvailabilityStatus; label: string }[] = [
		{ value: '', label: 'All Builders' },
		{ value: 'looking_for_cofounder', label: 'Looking for Co-Founder' },
		{ value: 'open_to_side_projects', label: 'Open to Side Projects' },
		{ value: 'open_to_work', label: 'Open to Work' },
		{ value: 'hiring', label: 'Hiring' }
	];

	function buildUrl(overrides: { q?: string; availability?: string; skill?: string }) {
		const params = new URLSearchParams();
		const q = overrides.q !== undefined ? overrides.q : data.filters.q;
		const av =
			overrides.availability !== undefined ? overrides.availability : data.filters.availability;
		const skill = overrides.skill !== undefined ? overrides.skill : data.filters.skill;
		if (q) params.set('q', q);
		if (av) params.set('availability', av);
		if (skill) params.set('skill', skill);
		const qs = params.toString();
		return qs ? `/builders?${qs}` : '/builders';
	}

	async function onSearch(e: SubmitEvent) {
		e.preventDefault();
		await goto(buildUrl({ q: searchQuery.trim() }));
	}

	async function openIntro(builder: BuilderCard) {
		if (!data.user) {
			await goto('/login');
			return;
		}
		selectedBuilder = builder;
		introOpen = true;
	}

	async function openDirectMessage(builder: BuilderCard) {
		if (!data.user) {
			await goto('/login');
			return;
		}
		const res = await fetch('/api/messages/conversations', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ peer_username: builder.username })
		});
		if (res.ok) {
			const body = (await res.json()) as { conversation?: { id: string } };
			await goto(body.conversation ? `/messages?c=${body.conversation.id}` : '/messages');
		}
	}
	function availabilityMeta(av: AvailabilityStatus) {
		return AVAILABILITY_META[av] ?? AVAILABILITY_META.open_to_side_projects;
	}
</script>

<svelte:head>
	<title>Builders Directory — DevHub</title>
</svelte:head>

<div class="mx-auto max-w-6xl px-4 py-8 sm:px-6">
	<section class="mb-7">
		<div class="flex flex-wrap items-center justify-between gap-4">
			<div>
				<h1 class="text-2xl font-bold tracking-tight text-zinc-50 sm:text-3xl">
					Find Engineers &amp; Co-Founders
				</h1>
				<p class="mt-1 text-sm text-zinc-400">
					Use natural-language semantic search powered by <span class="font-mono text-zinc-200">pgvector</span> or filter by availability and stack.
				</p>
			</div>
			{#if data.semanticUsed}
				<span
					class="inline-flex items-center gap-1.5 rounded-full border border-emerald-500/40 bg-emerald-500/15 px-3 py-1 text-xs font-medium text-emerald-300"
				>
					<Sparkles class="h-3.5 w-3.5" />
					Semantic pgvector ranking active
				</span>
			{/if}
		</div>

		<!-- Natural-Language AI Search Bar -->
		<form onsubmit={onSearch} class="mt-5 flex flex-col gap-2 sm:flex-row">
			<div class="relative flex-1">
				<Search
					class="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-emerald-400"
				/>
				<input
					type="search"
					bind:value={searchQuery}
					placeholder='Try: "Go + LangGraph backend engineer looking for a startup co-founder"'
					class="w-full rounded-xl border border-zinc-800 bg-zinc-900/80 py-2.5 pl-10 pr-4 text-sm text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60"
				/>
			</div>
			<button
				type="submit"
				class="inline-flex items-center justify-center gap-1.5 rounded-xl bg-emerald-500 px-5 py-2.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
			>
				<Sparkles class="h-3.5 w-3.5" />
				AI Match
			</button>
		</form>

		<!-- Faceted Filters -->
		<div class="mt-4 flex flex-wrap items-center gap-2">
			{#each availabilityFilters as item}
				<a
					href={buildUrl({ availability: item.value })}
					class="rounded-lg border px-3 py-1 text-xs font-medium transition {data.filters
						.availability === item.value
						? 'border-emerald-500/50 bg-emerald-500/15 text-emerald-300'
						: 'border-zinc-800 bg-zinc-900/60 text-zinc-400 hover:border-zinc-700 hover:text-zinc-200'}"
				>
					{item.label}
				</a>
			{/each}
		</div>

		<div class="mt-2.5 flex flex-wrap items-center gap-1.5">
			<span class="mr-1 text-xs text-zinc-500">Skill:</span>
			{#each quickSkills as sk}
				<a
					href={buildUrl({
						skill: data.filters.skill.toLowerCase() === sk.toLowerCase() ? '' : sk
					})}
					class="rounded-md border px-2 py-0.5 font-mono text-[11px] transition {data.filters.skill.toLowerCase() ===
					sk.toLowerCase()
						? 'border-emerald-500/50 bg-emerald-500/15 text-emerald-300'
						: 'border-zinc-800 bg-zinc-950 text-zinc-400 hover:border-zinc-700 hover:text-zinc-200'}"
				>
					#{sk}
				</a>
			{/each}
			{#if data.filters.q || data.filters.availability || data.filters.skill}
				<a
					href="/builders"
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
	{:else if data.builders.length === 0}
		<div
			class="rounded-2xl border border-dashed border-zinc-800 bg-zinc-900/20 p-12 text-center"
		>
			<Users class="mx-auto h-8 w-8 text-zinc-600" />
			<h2 class="mt-3 text-base font-semibold text-zinc-200">No builders found</h2>
			<p class="mt-1 text-xs text-zinc-400">Try clearing filters or broadening your semantic query.</p>
		</div>
	{:else}
		<div class="grid gap-4 md:grid-cols-2">
			{#each data.builders as b (b.user_id)}
				<article
					class="flex flex-col justify-between rounded-2xl border border-zinc-800 bg-zinc-900/50 p-5 transition hover:border-zinc-700"
				>
					<div>
						<div class="flex items-start justify-between gap-3">
							<div class="flex min-w-0 items-start gap-3">
								{#if b.avatar_url}
									<img
										src={b.avatar_url}
										alt={b.display_name}
										class="h-10 w-10 shrink-0 rounded-xl border border-zinc-800 object-cover"
									/>
								{:else}
									<span
										class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-zinc-800 bg-zinc-950 font-mono text-xs font-bold text-emerald-300"
									>
										{b.display_name.slice(0, 2).toUpperCase()}
									</span>
								{/if}
								<div class="min-w-0">
									<div class="flex flex-wrap items-center gap-2">
										<a
											href={`/@${b.username}`}
											class="text-base font-semibold text-zinc-100 hover:text-emerald-300"
										>
											{b.display_name}
										</a>
										<span class="font-mono text-xs text-zinc-500">@{b.username}</span>
									</div>
									{#if b.headline}
										<p class="mt-0.5 text-xs text-zinc-300">{b.headline}</p>
									{/if}
								</div>
							</div>

							{#if b.match_score && b.match_score > 0}
								<span
									class="shrink-0 rounded-full border border-emerald-500/40 bg-emerald-500/15 px-2.5 py-0.5 font-mono text-xs font-semibold text-emerald-300"
								>
									{b.match_score}% match
								</span>
							{/if}
						</div>

						<div class="mt-3 flex flex-wrap items-center gap-2 text-[11px]">
							<span
								class="rounded-full border px-2.5 py-0.5 font-medium {availabilityMeta(b.availability).badgeClass}"
							>
								{availabilityMeta(b.availability).label}
							</span>
							{#if b.location}
								<span class="inline-flex items-center gap-1 text-zinc-400">
									<MapPin class="h-3 w-3" />
									{b.location}
								</span>
							{/if}
							{#if b.years_experience > 0}
								<span class="inline-flex items-center gap-1 text-zinc-400">
									<Briefcase class="h-3 w-3" />
									{b.years_experience}y exp
								</span>
							{/if}
						</div>

						{#if b.bio}
							<p class="mt-3 line-clamp-2 text-xs leading-relaxed text-zinc-400">{b.bio}</p>
						{/if}

						{#if b.skills.length > 0}
							<div class="mt-3 flex flex-wrap gap-1.5">
								{#each b.skills.slice(0, 8) as sk}
									<span
										class="rounded border border-zinc-800 bg-zinc-950 px-2 py-0.5 font-mono text-[11px] text-zinc-300"
									>
										{sk}
									</span>
								{/each}
							</div>
						{/if}
					</div>

					<div
						class="mt-5 flex flex-wrap items-center justify-between gap-2 border-t border-zinc-800/80 pt-3.5"
					>
						<div class="flex items-center gap-3 text-xs text-zinc-400">
							<span class="inline-flex items-center gap-1">
								<Rocket class="h-3.5 w-3.5 text-zinc-500" />
								{b.projects_count} projects
							</span>
							{#if b.public_cv_slug}
								<a
									href={`/cv/s/${b.public_cv_slug}`}
									class="inline-flex items-center gap-1 text-emerald-400 hover:text-emerald-300"
								>
									<FileText class="h-3.5 w-3.5" />
									Public CV
								</a>
							{/if}
						</div>

						{#if data.user?.id !== b.user_id}
							<div class="flex items-center gap-2">
								<button
									type="button"
									onclick={() => openDirectMessage(b)}
									class="inline-flex items-center gap-1 rounded-lg border border-zinc-700 bg-zinc-950 px-2.5 py-1.5 text-xs font-medium text-zinc-200 hover:bg-zinc-800"
								>
									<MessageSquare class="h-3.5 w-3.5" />
									DM
								</button>
								<button
									type="button"
									onclick={() => openIntro(b)}
									class="inline-flex items-center gap-1 rounded-lg bg-emerald-500 px-3 py-1.5 text-xs font-semibold text-zinc-950 hover:bg-emerald-400"
								>
									<Sparkles class="h-3.5 w-3.5" />
									Send Intro
								</button>
							</div>
						{:else}
							<span class="font-mono text-[11px] text-zinc-500">You</span>
						{/if}
					</div>
				</article>
			{/each}
		</div>
	{/if}
</div>

{#if selectedBuilder}
	<IntroModal
		bind:open={introOpen}
		recipientUsername={selectedBuilder.username}
		recipientName={selectedBuilder.display_name}
	/>
{/if}
