<script lang="ts">
	import { goto } from '$app/navigation';
	import type { PageData } from './$types';
	import IntroModal from '$lib/components/IntroModal.svelte';
	import { AVAILABILITY_META, ROLE_DOMAIN_META, type AvailabilityStatus, type BuilderCard, type RoleDomain } from '$lib/types';
	import {
		Briefcase,
		Code2,
		FileText,
		HeartHandshake,
		MapPin,
		Megaphone,
		MessageSquare,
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
	let selectedBuilder = $state<BuilderCard | null>(null);

	$effect(() => {
		searchQuery = data.filters.q;
	});

	const quickSkills = ['Go', 'SvelteKit', 'Python', 'TypeScript', 'GTM & Launch', 'DevRel', 'SEO', 'Paid Acquisition'];
	const domainFilters: { value: '' | RoleDomain; label: string }[] = [
		{ value: '', label: 'All Talent' },
		{ value: 'engineering', label: 'Engineers & Founders' },
		{ value: 'marketing', label: 'Marketing & Growth' }
	];
	const examplePrompts = [
		'Go + LangGraph backend co-founder',
		'DevRel & GTM marketing specialist for AI startup',
		'Founding full-stack engineer'
	];
	const availabilityFilters: { value: '' | AvailabilityStatus; label: string }[] = [
		{ value: '', label: 'All Availability' },
		{ value: 'looking_for_cofounder', label: 'Co-Founder' },
		{ value: 'open_to_side_projects', label: 'Side Projects' },
		{ value: 'open_to_work', label: 'Open to Work' },
		{ value: 'hiring', label: 'Hiring' }
	];

	function buildUrl(overrides: { q?: string; domain?: string; availability?: string; skill?: string }) {
		const params = new URLSearchParams();
		const q = overrides.q !== undefined ? overrides.q : data.filters.q;
		const dom = overrides.domain !== undefined ? overrides.domain : data.filters.domain;
		const av =
			overrides.availability !== undefined ? overrides.availability : data.filters.availability;
		const skill = overrides.skill !== undefined ? overrides.skill : data.filters.skill;
		if (q) params.set('q', q);
		if (dom) params.set('domain', dom);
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

	function roleMeta(rd?: RoleDomain) {
		return rd === 'marketing' ? ROLE_DOMAIN_META.marketing : ROLE_DOMAIN_META.engineering;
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
	<title>Builders Directory — DevHub</title>
</svelte:head>

<div class="relative">
	<div
		aria-hidden="true"
		class="page-glow pointer-events-none absolute inset-x-0 top-0 h-72 [mask-image:linear-gradient(to_bottom,black,transparent)]"
	></div>

	<div class="relative mx-auto max-w-6xl px-4 pb-14 pt-8 sm:px-6">
		<header class="mb-7">
			<div class="flex flex-wrap items-end justify-between gap-4">
				<div>
					<div class="flex items-center gap-2 font-mono text-[11px] uppercase tracking-[0.14em] text-zinc-500">
						<span class="h-1.5 w-1.5 rounded-full bg-emerald-400"></span>
						<span>Builders Directory</span>
						<span class="text-zinc-700">/</span>
						<span>Semantic pgvector Match</span>
					</div>
					<h1 class="mt-2 text-2xl font-bold tracking-[-0.03em] text-zinc-50 sm:text-[32px] sm:leading-tight">
						Find engineers, founders &amp; growth marketers.
					</h1>
					<p class="mt-1.5 max-w-2xl text-sm text-zinc-400">
						Search across engineering &amp; marketing talent in plain English, or swipe to match Tinder-style.
					</p>
				</div>

				<div class="flex flex-wrap items-center gap-2">
					<a
						href="/match"
						class="inline-flex min-h-[38px] items-center gap-1.5 rounded-xl bg-gradient-to-r from-fuchsia-500/25 to-emerald-500/25 border border-fuchsia-400/35 px-3.5 py-1.5 text-xs font-semibold text-zinc-100 transition hover:border-emerald-400/50"
					>
						<HeartHandshake class="h-4 w-4 text-fuchsia-300" aria-hidden="true" />
						Swipe Match
					</a>
					{#if data.semanticUsed}
						<span
							class="inline-flex items-center gap-1.5 rounded-full border border-emerald-500/40 bg-emerald-500/12 px-3 py-1 font-mono text-[11px] font-medium text-emerald-300"
						>
							<Sparkles class="h-3.5 w-3.5" aria-hidden="true" />
							pgvector semantic ranking
						</span>
					{/if}
				</div>
			</div>

			<!-- Natural-Language AI Search Bar -->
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
						aria-label="Search builders semantically"
						placeholder='Try: "Go + LangGraph backend engineer looking for a startup co-founder"'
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
					class="inline-flex min-h-[44px] items-center justify-center gap-1.5 rounded-xl bg-emerald-500 px-5 py-2.5 text-xs font-semibold text-zinc-950 shadow-[0_8px_24px_-8px_rgba(16,185,129,0.5)] transition hover:bg-emerald-400"
				>
					<Sparkles class="h-3.5 w-3.5" aria-hidden="true" />
					AI Match
				</button>
			</form>

			{#if !data.filters.q}
				<div class="mt-2.5 flex flex-wrap items-center gap-1.5">
					<span class="text-[11px] text-zinc-500">Prompts:</span>
					{#each examplePrompts as prompt}
						<a
							href={buildUrl({ q: prompt })}
							class="rounded-full border border-white/[0.07] bg-zinc-900/60 px-2.5 py-0.5 text-[11px] text-zinc-400 transition hover:border-emerald-500/35 hover:text-emerald-300"
						>
							"{prompt}"
						</a>
					{/each}
				</div>
			{/if}

			<!-- Faceted Filters -->
			<div class="mt-4 space-y-3 border-t border-white/[0.06] pt-4">
				<div class="flex flex-wrap items-center justify-between gap-2">
					<div class="flex flex-wrap items-center gap-1.5">
						{#each domainFilters as df}
							<a
								href={buildUrl({ domain: df.value })}
								class="inline-flex min-h-[34px] items-center gap-1.5 rounded-lg border px-3 py-1 text-xs font-semibold transition {data
									.filters.domain === df.value
									? df.value === 'marketing'
										? 'border-fuchsia-500/50 bg-fuchsia-500/15 text-fuchsia-200'
										: 'border-emerald-500/45 bg-emerald-500/15 text-emerald-300'
									: 'border-white/[0.08] bg-zinc-900/60 text-zinc-400 hover:border-white/15 hover:text-zinc-200'}"
							>
								{#if df.value === 'marketing'}
									<Megaphone class="h-3.5 w-3.5" aria-hidden="true" />
								{:else if df.value === 'engineering'}
									<Code2 class="h-3.5 w-3.5" aria-hidden="true" />
								{/if}
								{df.label}
							</a>
						{/each}
					</div>

					<span class="font-mono text-[11px] text-zinc-500">
						{data.builders.length} {data.builders.length === 1 ? 'member' : 'members'}
					</span>
				</div>

				<div class="flex flex-wrap items-center gap-1.5">
					{#each availabilityFilters as item}
						<a
							href={buildUrl({ availability: item.value })}
							class="inline-flex min-h-[32px] items-center rounded-lg border px-2.5 py-1 text-[11px] font-medium transition {data
								.filters.availability === item.value
								? 'border-emerald-500/45 bg-emerald-500/15 text-emerald-300'
								: 'border-white/[0.08] bg-zinc-900/60 text-zinc-400 hover:border-white/15 hover:text-zinc-200'}"
						>
							{item.label}
						</a>
					{/each}
				</div>

				<div class="flex flex-wrap items-center gap-1.5">
					<span class="mr-1 font-mono text-[11px] text-zinc-500">Stack:</span>
					{#each quickSkills as sk}
						<a
							href={buildUrl({
								skill: data.filters.skill.toLowerCase() === sk.toLowerCase() ? '' : sk
							})}
							class="rounded-lg border px-2.5 py-1 font-mono text-[11px] transition {data.filters.skill.toLowerCase() ===
							sk.toLowerCase()
								? 'border-emerald-500/45 bg-emerald-500/15 text-emerald-300'
								: 'border-white/[0.07] bg-zinc-950/90 text-zinc-400 hover:border-white/15 hover:text-zinc-200'}"
						>
							#{sk}
						</a>
					{/each}
					{#if data.filters.q || data.filters.availability || data.filters.skill}
						<a
							href="/builders"
							class="ml-1 inline-flex items-center gap-1 rounded-lg px-2 py-1 text-xs text-zinc-400 transition hover:bg-rose-500/10 hover:text-rose-300"
						>
							<X class="h-3.5 w-3.5" aria-hidden="true" />
							Clear
						</a>
					{/if}
				</div>
			</div>
		</header>

		{#if data.loadError}
			<div role="alert" class="rounded-2xl border border-rose-500/35 bg-rose-500/10 p-5 text-xs text-rose-200">
				{data.loadError}
			</div>
		{:else if data.builders.length === 0}
			<div class="surface-card p-12 text-center">
				<div class="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl border border-white/[0.08] bg-zinc-900 text-zinc-400">
					<Users class="h-6 w-6" aria-hidden="true" />
				</div>
				<h2 class="mt-4 text-base font-semibold text-zinc-100">No matching builders</h2>
				<p class="mt-1.5 text-xs text-zinc-400">
					Try clearing filters or broadening your semantic query.
				</p>
			</div>
		{:else}
			<div class="grid gap-4 md:grid-cols-2">
				{#each data.builders as b (b.user_id)}
					<article class="surface-card-interactive flex flex-col justify-between p-5 sm:p-6">
						<div>
							<div class="flex items-start justify-between gap-3">
								<div class="flex min-w-0 items-start gap-3.5">
									<a href={`/@${b.username}`} class="shrink-0">
										{#if b.avatar_url}
											<img
												src={b.avatar_url}
												alt={b.display_name}
												class="h-12 w-12 rounded-2xl border border-white/10 object-cover"
											/>
										{:else}
											<span
												class="flex h-12 w-12 items-center justify-center rounded-2xl border border-emerald-500/25 bg-gradient-to-br from-emerald-500/20 to-zinc-950 font-mono text-sm font-bold text-emerald-300"
											>
												{b.display_name.slice(0, 2).toUpperCase()}
											</span>
										{/if}
									</a>

									<div class="min-w-0">
										<div class="flex flex-wrap items-baseline gap-x-2">
											<a
												href={`/@${b.username}`}
												class="truncate text-base font-bold tracking-[-0.01em] text-zinc-50 transition hover:text-emerald-300"
											>
												{b.display_name}
											</a>
											<span class="font-mono text-xs text-zinc-500">@{b.username}</span>
										</div>
										{#if b.headline}
											<p class="mt-0.5 line-clamp-1 text-xs text-zinc-300">{b.headline}</p>
										{/if}
									</div>
								</div>

								{#if b.match_score && b.match_score > 0}
									<span
										class="shrink-0 rounded-full border border-emerald-500/40 bg-emerald-500/12 px-2.5 py-0.5 font-mono text-[11px] font-semibold text-emerald-300"
									>
										{b.match_score}% match
									</span>
								{/if}
							</div>

							<div class="mt-3.5 flex flex-wrap items-center gap-2 text-[11px]">
								<span
									class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 font-medium {roleMeta(b.role_domain).badgeClass}"
								>
									{#if b.role_domain === 'marketing'}
										<Megaphone class="h-3 w-3" aria-hidden="true" />
									{:else}
										<Code2 class="h-3 w-3" aria-hidden="true" />
									{/if}
									{roleMeta(b.role_domain).shortLabel}
								</span>
								<span
									class="rounded-full border px-2.5 py-0.5 font-medium {availabilityMeta(b.availability).badgeClass}"
								>
									{availabilityMeta(b.availability).label}
								</span>
								{#if b.location}
									<span class="inline-flex items-center gap-1 text-zinc-400">
										<MapPin class="h-3 w-3 text-zinc-500" aria-hidden="true" />
										{b.location}
									</span>
								{/if}
								{#if b.years_experience > 0}
									<span class="inline-flex items-center gap-1 text-zinc-400">
										<Briefcase class="h-3 w-3 text-zinc-500" aria-hidden="true" />
										{b.years_experience}y exp
									</span>
								{/if}
							</div>

							{#if b.bio}
								<p class="mt-3 line-clamp-2 text-xs leading-relaxed text-zinc-400">{b.bio}</p>
							{/if}

							{#if b.skills.length > 0}
								<div class="mt-3.5 flex flex-wrap gap-1.5">
									{#each b.skills.slice(0, 7) as sk}
										<span
											class="rounded-md border border-white/[0.07] bg-zinc-950/90 px-2 py-0.5 font-mono text-[11px] text-zinc-300"
										>
											{sk}
										</span>
									{/each}
									{#if b.skills.length > 7}
										<span class="rounded-md px-1.5 py-0.5 font-mono text-[11px] text-zinc-500">
											+{b.skills.length - 7}
										</span>
									{/if}
								</div>
							{/if}
						</div>

						<div class="mt-5 flex flex-wrap items-center justify-between gap-2 border-t border-white/[0.06] pt-4">
							<div class="flex items-center gap-3 text-xs text-zinc-400">
								<span class="inline-flex items-center gap-1">
									<Rocket class="h-3.5 w-3.5 text-zinc-500" aria-hidden="true" />
									{b.projects_count} {b.projects_count === 1 ? 'project' : 'projects'}
								</span>
								{#if b.public_cv_slug}
									<a
										href={`/cv/s/${b.public_cv_slug}`}
										class="inline-flex items-center gap-1 font-medium text-emerald-400 transition hover:text-emerald-300"
									>
										<FileText class="h-3.5 w-3.5" aria-hidden="true" />
										CV
									</a>
								{/if}
							</div>

							{#if data.user?.id !== b.user_id}
								<div class="flex items-center gap-2">
									<button
										type="button"
										onclick={() => openDirectMessage(b)}
										aria-label={`Direct message ${b.display_name}`}
										class="inline-flex min-h-[34px] items-center gap-1.5 rounded-xl border border-white/[0.08] bg-zinc-950/90 px-3 py-1.5 text-xs font-medium text-zinc-200 transition hover:border-white/20 hover:bg-zinc-800"
									>
										<MessageSquare class="h-3.5 w-3.5" aria-hidden="true" />
										DM
									</button>
									<button
										type="button"
										onclick={() => openIntro(b)}
										class="inline-flex min-h-[34px] items-center gap-1.5 rounded-xl bg-emerald-500 px-3.5 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
									>
										<Sparkles class="h-3.5 w-3.5" aria-hidden="true" />
										Send Intro
									</button>
								</div>
							{:else}
								<span class="rounded-full border border-white/[0.08] bg-zinc-950 px-2.5 py-0.5 font-mono text-[10px] text-zinc-400">
									You
								</span>
							{/if}
						</div>
					</article>
				{/each}
			</div>
		{/if}
	</div>
</div>

{#if selectedBuilder}
	<IntroModal
		bind:open={introOpen}
		recipientUsername={selectedBuilder.username}
		recipientName={selectedBuilder.display_name}
	/>
{/if}
