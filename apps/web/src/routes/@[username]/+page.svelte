<script lang="ts">
	import { goto } from '$app/navigation';
	import type { PageData } from './$types';
	import IntroModal from '$lib/components/IntroModal.svelte';
	import { AVAILABILITY_META, PROJECT_STAGE_META, ROLE_DOMAIN_META, type ProjectStage } from '$lib/types';
	import {
		ArrowBigUp,
		ArrowUpRight,
		Briefcase,
		Calendar,
		Check,
		Code2,
		Copy,
		FileText,
		Globe,
		MapPin,
		Megaphone,
		MessageSquare,
		Rocket,
		Settings,
		Sparkles
	} from '@lucide/svelte';

	let { data }: { data: PageData } = $props();
	let introOpen = $state(false);
	let copied = $state(false);
	let startingDM = $state(false);

	const profile = $derived(data.developer.profile);
	const availability = $derived(
		AVAILABILITY_META[profile.availability] ?? AVAILABILITY_META.open_to_side_projects
	);
	const domainMeta = $derived(
		profile.role_domain === 'marketing' ? ROLE_DOMAIN_META.marketing : ROLE_DOMAIN_META.engineering
	);
	const initials = $derived(
		profile.display_name
			.split(' ')
			.map((part) => part[0])
			.join('')
			.slice(0, 2)
			.toUpperCase()
	);
	const joinedLabel = $derived(
		new Date(data.developer.created_at).toLocaleDateString('en-US', {
			month: 'short',
			year: 'numeric'
		})
	);

	function stageMeta(stage: ProjectStage) {
		return PROJECT_STAGE_META[stage] ?? PROJECT_STAGE_META.building;
	}

	async function copyProfileUrl() {
		try {
			await navigator.clipboard.writeText(window.location.href);
			copied = true;
			setTimeout(() => (copied = false), 2000);
		} catch {
			// Ignore clipboard permission errors
		}
	}

	async function startDirectMessage() {
		if (!data.user) {
			await goto('/login');
			return;
		}
		startingDM = true;
		try {
			const res = await fetch('/api/messages/conversations', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ peer_username: data.developer.username })
			});
			if (res.ok) {
				const body = (await res.json()) as { conversation?: { id: string } };
				await goto(body.conversation ? `/messages?c=${body.conversation.id}` : '/messages');
			}
		} finally {
			startingDM = false;
		}
	}
</script>

<svelte:head>
	<title>{profile.display_name} (@{data.developer.username}) — DevHub</title>
	<meta
		name="description"
		content={profile.headline || `${profile.display_name}'s developer profile on DevHub`}
	/>
</svelte:head>

<div class="relative">
	<div
		aria-hidden="true"
		class="page-glow pointer-events-none absolute inset-x-0 top-0 h-72 [mask-image:linear-gradient(to_bottom,black,transparent)]"
	></div>

	<div class="relative mx-auto max-w-5xl px-4 pb-14 pt-8 sm:px-6">
		<!-- Hero Profile Card -->
		<section class="surface-card overflow-hidden">
			<div
				aria-hidden="true"
				class="h-24 w-full border-b border-white/[0.06] bg-gradient-to-r from-emerald-500/15 via-zinc-900/40 to-cyan-500/10 bg-grid-subtle sm:h-28"
			></div>

			<div class="px-5 pb-6 sm:px-8 sm:pb-8">
				<div class="-mt-11 flex flex-col gap-5 sm:-mt-12 sm:flex-row sm:items-end sm:justify-between">
					<div class="flex items-end gap-4">
						<div class="relative shrink-0">
							{#if profile.avatar_url}
								<img
									src={profile.avatar_url}
									alt={profile.display_name}
									class="h-20 w-20 rounded-2xl border-2 border-[#09090b] object-cover shadow-xl ring-1 ring-white/15 sm:h-24 sm:w-24"
								/>
							{:else}
								<div
									class="flex h-20 w-20 items-center justify-center rounded-2xl border-2 border-[#09090b] bg-gradient-to-br from-emerald-500/25 to-zinc-900 font-mono text-xl font-bold text-emerald-300 shadow-xl ring-1 ring-emerald-500/35 sm:h-24 sm:w-24 sm:text-2xl"
								>
									{initials}
								</div>
							{/if}
							<span
								aria-hidden="true"
								class="absolute -bottom-0.5 -right-0.5 h-3.5 w-3.5 rounded-full border-2 border-[#09090b] bg-emerald-400"
							></span>
						</div>

						<div class="pb-1 min-w-0">
							<div class="flex flex-wrap items-baseline gap-x-2.5 gap-y-0.5">
								<h1 class="text-2xl font-bold tracking-[-0.03em] text-zinc-50 sm:text-3xl">
									{profile.display_name}
								</h1>
								<span class="font-mono text-sm text-zinc-400">@{data.developer.username}</span>
							</div>
							{#if profile.headline}
								<p class="mt-1 text-sm text-zinc-300">{profile.headline}</p>
							{/if}
						</div>
					</div>

					<div class="flex flex-wrap items-center gap-2">
						<button
							type="button"
							onclick={copyProfileUrl}
							class="inline-flex min-h-[38px] items-center gap-1.5 rounded-xl border border-white/[0.1] bg-zinc-900/90 px-3 py-1.5 text-xs font-medium text-zinc-300 transition hover:border-white/20 hover:text-zinc-100"
						>
							{#if copied}
								<Check class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
								<span class="text-emerald-300">Copied</span>
							{:else}
								<Copy class="h-3.5 w-3.5" aria-hidden="true" />
								<span>Share</span>
							{/if}
						</button>

						{#if data.isOwner}
							<a
								href="/settings/profile"
								class="inline-flex min-h-[38px] items-center gap-1.5 rounded-xl bg-zinc-100 px-3.5 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-white"
							>
								<Settings class="h-3.5 w-3.5" aria-hidden="true" />
								Edit profile
							</a>
						{:else}
							<button
								type="button"
								disabled={startingDM}
								onclick={startDirectMessage}
								class="inline-flex min-h-[38px] items-center gap-1.5 rounded-xl border border-white/[0.1] bg-zinc-900/90 px-3.5 py-1.5 text-xs font-medium text-zinc-200 transition hover:border-white/20 hover:bg-zinc-800 disabled:opacity-60"
							>
								<MessageSquare class="h-3.5 w-3.5" aria-hidden="true" />
								<span>{startingDM ? 'Opening...' : 'Message'}</span>
							</button>
							<button
								type="button"
								onclick={() => {
									if (!data.user) {
										void goto('/login');
										return;
									}
									introOpen = true;
								}}
								class="inline-flex min-h-[38px] items-center gap-1.5 rounded-xl bg-emerald-500 px-4 py-1.5 text-xs font-semibold text-zinc-950 shadow-[0_6px_20px_-6px_rgba(16,185,129,0.55)] transition hover:bg-emerald-400"
							>
								<Sparkles class="h-3.5 w-3.5" aria-hidden="true" />
								Send Intro
							</button>
						{/if}
					</div>
				</div>

				<!-- Meta & Stats Strip -->
				<div class="mt-5 flex flex-wrap items-center gap-x-3 gap-y-2 text-xs text-zinc-400">
					<span
						class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 font-medium {domainMeta.badgeClass}"
					>
						{#if profile.role_domain === 'marketing'}
							<Megaphone class="h-3 w-3" aria-hidden="true" />
						{:else}
							<Code2 class="h-3 w-3" aria-hidden="true" />
						{/if}
						{domainMeta.shortLabel}
					</span>
					<span
						class="inline-flex items-center rounded-full border px-2.5 py-0.5 font-medium {availability.badgeClass}"
					>
						{availability.label}
					</span>
					{#if profile.location}
						<span class="inline-flex items-center gap-1.5">
							<MapPin class="h-3.5 w-3.5 text-zinc-500" aria-hidden="true" />
							{profile.location}
						</span>
					{/if}
					{#if profile.years_experience > 0}
						<span class="inline-flex items-center gap-1.5">
							<Briefcase class="h-3.5 w-3.5 text-zinc-500" aria-hidden="true" />
							{profile.years_experience}+ yrs engineering
						</span>
					{/if}
					<span class="inline-flex items-center gap-1.5">
						<Calendar class="h-3.5 w-3.5 text-zinc-500" aria-hidden="true" />
						Joined {joinedLabel}
					</span>
				</div>

				{#if profile.bio}
					<p class="mt-5 max-w-3xl whitespace-pre-line text-sm leading-relaxed text-zinc-300">
						{profile.bio}
					</p>
				{/if}

				<!-- Stack + External Links -->
				<div class="mt-6 flex flex-col gap-5 border-t border-white/[0.07] pt-5 sm:flex-row sm:items-end sm:justify-between">
					{#if profile.skills.length > 0}
						<div class="min-w-0 flex-1">
							<h2 class="font-mono text-[10px] font-semibold uppercase tracking-[0.14em] text-zinc-500">
								Core Tech Stack
							</h2>
							<div class="mt-2 flex flex-wrap gap-1.5">
								{#each profile.skills as skill}
									<a
										href={`/builders?skill=${encodeURIComponent(skill)}`}
										class="rounded-lg border border-white/[0.08] bg-zinc-950/90 px-2.5 py-1 font-mono text-[11px] text-zinc-200 transition hover:border-emerald-500/40 hover:text-emerald-300"
									>
										{skill}
									</a>
								{/each}
							</div>
						</div>
					{/if}

					{#if profile.github_url || profile.linkedin_url || profile.website_url}
						<div class="flex shrink-0 flex-wrap gap-2 text-xs">
							{#if profile.github_url}
								<a
									href={profile.github_url}
									target="_blank"
									rel="noopener noreferrer"
									class="inline-flex items-center gap-1.5 rounded-xl border border-white/[0.08] bg-zinc-950/90 px-3 py-1.5 text-zinc-300 transition hover:border-white/20 hover:text-zinc-100"
								>
									<Code2 class="h-3.5 w-3.5" aria-hidden="true" />
									GitHub
									<ArrowUpRight class="h-3 w-3 text-zinc-500" aria-hidden="true" />
								</a>
							{/if}
							{#if profile.linkedin_url}
								<a
									href={profile.linkedin_url}
									target="_blank"
									rel="noopener noreferrer"
									class="inline-flex items-center gap-1.5 rounded-xl border border-white/[0.08] bg-zinc-950/90 px-3 py-1.5 text-zinc-300 transition hover:border-white/20 hover:text-zinc-100"
								>
									<Briefcase class="h-3.5 w-3.5" aria-hidden="true" />
									LinkedIn
									<ArrowUpRight class="h-3 w-3 text-zinc-500" aria-hidden="true" />
								</a>
							{/if}
							{#if profile.website_url}
								<a
									href={profile.website_url}
									target="_blank"
									rel="noopener noreferrer"
									class="inline-flex items-center gap-1.5 rounded-xl border border-white/[0.08] bg-zinc-950/90 px-3 py-1.5 text-zinc-300 transition hover:border-white/20 hover:text-zinc-100"
								>
									<Globe class="h-3.5 w-3.5" aria-hidden="true" />
									Website
									<ArrowUpRight class="h-3 w-3 text-zinc-500" aria-hidden="true" />
								</a>
							{/if}
						</div>
					{/if}
				</div>
			</div>
		</section>

		<!-- Projects & Public CVs -->
		<div class="mt-6 grid gap-6 lg:grid-cols-12">
			<section class="surface-card p-6 lg:col-span-7">
				<div class="flex items-center justify-between gap-2">
					<h2 class="flex items-center gap-2 text-sm font-semibold text-zinc-100">
						<Rocket class="h-4 w-4 text-emerald-400" aria-hidden="true" />
						<span>Shipped Projects &amp; Startups</span>
						<span class="rounded-full bg-zinc-800 px-2 py-0.5 font-mono text-[10px] text-zinc-400">
							{data.projects.length}
						</span>
					</h2>
					{#if data.isOwner}
						<a
							href="/projects/new"
							class="text-xs font-semibold text-emerald-400 transition hover:text-emerald-300"
						>
							+ Ship new
						</a>
					{/if}
				</div>

				{#if data.projects.length > 0}
					<div class="mt-4 space-y-3">
						{#each data.projects as proj (proj.id)}
							<a
								href={`/projects/${proj.slug}`}
								class="group flex items-start gap-3.5 rounded-xl border border-white/[0.07] bg-zinc-950/75 p-3.5 transition hover:border-emerald-500/35 hover:bg-zinc-900/70"
							>
								{#if proj.cover_image_url}
									<img
										src={proj.cover_image_url}
										alt={proj.title}
										class="h-14 w-20 shrink-0 rounded-lg border border-white/[0.08] object-cover"
									/>
								{/if}
								<div class="min-w-0 flex-1">
									<div class="flex items-center justify-between gap-2">
										<span class="truncate text-sm font-semibold text-zinc-100 transition group-hover:text-emerald-300">
											{proj.title}
										</span>
										<span class="inline-flex shrink-0 items-center gap-0.5 font-mono text-[11px] text-zinc-400">
											<ArrowBigUp class="h-3.5 w-3.5" aria-hidden="true" />
											{proj.upvotes_count}
										</span>
									</div>
									<p class="mt-0.5 line-clamp-2 text-xs text-zinc-400">{proj.tagline}</p>
									<div class="mt-2 flex flex-wrap items-center gap-1.5">
										<span
											class="rounded-full border px-2 py-0.5 text-[10px] font-medium {stageMeta(proj.stage).badgeClass}"
										>
											{stageMeta(proj.stage).label}
										</span>
										{#each proj.tech_stack.slice(0, 3) as tag}
											<span class="font-mono text-[10px] text-zinc-500">#{tag}</span>
										{/each}
									</div>
								</div>
							</a>
						{/each}
					</div>
				{:else}
					<div class="mt-4 rounded-xl border border-dashed border-zinc-800 p-8 text-center">
						<Rocket class="mx-auto h-6 w-6 text-zinc-600" aria-hidden="true" />
						<p class="mt-2 text-xs text-zinc-400">
							No projects published by @{data.developer.username} yet.
						</p>
					</div>
				{/if}
			</section>

			<section class="surface-card p-6 lg:col-span-5">
				<div class="flex items-center justify-between gap-2">
					<h2 class="flex items-center gap-2 text-sm font-semibold text-zinc-100">
						<FileText class="h-4 w-4 text-emerald-400" aria-hidden="true" />
						<span>Engineering CVs</span>
					</h2>
					{#if data.isOwner}
						<a
							href="/cv"
							class="text-xs font-semibold text-emerald-400 transition hover:text-emerald-300"
						>
							Open CV Studio
						</a>
					{/if}
				</div>

				{#if data.publicCVs.length > 0}
					<div class="mt-4 space-y-2.5">
						{#each data.publicCVs as cv (cv.id)}
							<a
								href={`/cv/s/${cv.share_slug}`}
								class="group flex items-center justify-between gap-3 rounded-xl border border-white/[0.07] bg-zinc-950/75 px-4 py-3 transition hover:border-emerald-500/35 hover:bg-zinc-900/70"
							>
								<div class="min-w-0">
									<p class="truncate text-sm font-medium text-zinc-100 transition group-hover:text-emerald-300">
										{cv.title}
									</p>
									<p class="mt-0.5 font-mono text-[10px] uppercase tracking-wider text-zinc-500">
										{cv.template} template
									</p>
								</div>
								<span class="inline-flex shrink-0 items-center gap-1 font-mono text-[11px] text-emerald-400">
									View
									<ArrowUpRight class="h-3.5 w-3.5" aria-hidden="true" />
								</span>
							</a>
						{/each}
					</div>
				{:else}
					<div class="mt-4 rounded-xl border border-dashed border-zinc-800 p-8 text-center">
						<FileText class="mx-auto h-6 w-6 text-zinc-600" aria-hidden="true" />
						<p class="mt-2 text-xs text-zinc-400">No public CVs shared yet.</p>
					</div>
				{/if}
			</section>
		</div>
	</div>
</div>

<IntroModal
	bind:open={introOpen}
	recipientUsername={data.developer.username}
	recipientName={profile.display_name}
/>
