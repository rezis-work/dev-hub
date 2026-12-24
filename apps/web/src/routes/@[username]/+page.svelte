<script lang="ts">
	import { goto } from '$app/navigation';
	import type { PageData } from './$types';
	import IntroModal from '$lib/components/IntroModal.svelte';
	import { AVAILABILITY_META } from '$lib/types';
	import {
		Briefcase,
		Calendar,
		Code2,
		FileText,
		Globe,
		MapPin,
		Rocket,
		Settings,
		Sparkles
	} from '@lucide/svelte';

	let { data }: { data: PageData } = $props();
	let introOpen = $state(false);

	const profile = $derived(data.developer.profile);
	const availability = $derived(
		AVAILABILITY_META[profile.availability] ?? AVAILABILITY_META.open_to_side_projects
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
</script>

<svelte:head>
	<title>{profile.display_name} (@{data.developer.username}) — DevHub</title>
	<meta
		name="description"
		content={profile.headline || `${profile.display_name}'s developer profile on DevHub`}
	/>
</svelte:head>

<div class="mx-auto max-w-4xl px-4 py-10 sm:px-6">
	<section class="rounded-2xl border border-zinc-800 bg-zinc-900/50 p-6 sm:p-8">
		<div class="flex flex-col gap-6 sm:flex-row sm:items-start sm:justify-between">
			<div class="flex items-start gap-4">
				{#if profile.avatar_url}
					<img
						src={profile.avatar_url}
						alt={profile.display_name}
						class="h-16 w-16 rounded-2xl border border-zinc-700 object-cover"
					/>
				{:else}
					<div
						class="flex h-16 w-16 shrink-0 items-center justify-center rounded-2xl border border-emerald-500/30 bg-emerald-500/15 font-mono text-lg font-bold text-emerald-300"
					>
						{initials}
					</div>
				{/if}

				<div>
					<div class="flex flex-wrap items-center gap-2.5">
						<h1 class="text-2xl font-bold tracking-tight text-zinc-50">{profile.display_name}</h1>
						<span class="font-mono text-sm text-zinc-400">@{data.developer.username}</span>
					</div>

					{#if profile.headline}
						<p class="mt-1 text-sm text-zinc-200">{profile.headline}</p>
					{/if}

					<div class="mt-3 flex flex-wrap items-center gap-2">
						<span
							class="inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium {availability.badgeClass}"
						>
							{availability.label}
						</span>
						{#if profile.location}
							<span class="inline-flex items-center gap-1 text-xs text-zinc-400">
								<MapPin class="h-3.5 w-3.5" />
								{profile.location}
							</span>
						{/if}
						{#if profile.years_experience > 0}
							<span class="inline-flex items-center gap-1 text-xs text-zinc-400">
								<Briefcase class="h-3.5 w-3.5" />
								{profile.years_experience}+ yrs
							</span>
						{/if}
						<span class="inline-flex items-center gap-1 text-xs text-zinc-500">
							<Calendar class="h-3.5 w-3.5" />
							Joined {joinedLabel}
						</span>
					</div>
				</div>
			</div>

			{#if data.isOwner}
				<a
					href="/settings/profile"
					class="inline-flex items-center gap-1.5 self-start rounded-lg border border-zinc-700 bg-zinc-800 px-3 py-1.5 text-xs font-medium text-zinc-100 transition hover:bg-zinc-700"
				>
					<Settings class="h-3.5 w-3.5" />
					Edit profile
				</a>
			{:else}
				<button
					type="button"
					onclick={() => {
						if (!data.user) {
							void goto('/login');
							return;
						}
						introOpen = true;
					}}
					class="inline-flex items-center gap-1.5 self-start rounded-lg bg-emerald-500 px-3.5 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
				>
					<Sparkles class="h-3.5 w-3.5" />
					Send Intro
				</button>
			{/if}
		</div>

		{#if profile.bio}
			<p class="mt-6 whitespace-pre-line text-sm leading-relaxed text-zinc-300">{profile.bio}</p>
		{/if}

		{#if profile.skills.length > 0}
			<div class="mt-6 border-t border-zinc-800/80 pt-5">
				<h2 class="text-xs font-semibold uppercase tracking-wider text-zinc-500">Tech Stack</h2>
				<div class="mt-2.5 flex flex-wrap gap-2">
					{#each profile.skills as skill}
						<span
							class="rounded-md border border-zinc-800 bg-zinc-950 px-2.5 py-1 font-mono text-xs text-zinc-200"
						>
							{skill}
						</span>
					{/each}
				</div>
			</div>
		{/if}

		{#if profile.github_url || profile.linkedin_url || profile.website_url}
			<div class="mt-6 flex flex-wrap gap-3 border-t border-zinc-800/80 pt-5 text-xs">
				{#if profile.github_url}
					<a
						href={profile.github_url}
						target="_blank"
						rel="noopener noreferrer"
						class="inline-flex items-center gap-1.5 rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-1.5 text-zinc-300 transition hover:border-zinc-700 hover:text-zinc-100"
					>
						<Code2 class="h-3.5 w-3.5" />
						GitHub
					</a>
				{/if}
				{#if profile.linkedin_url}
					<a
						href={profile.linkedin_url}
						target="_blank"
						rel="noopener noreferrer"
						class="inline-flex items-center gap-1.5 rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-1.5 text-zinc-300 transition hover:border-zinc-700 hover:text-zinc-100"
					>
						<Briefcase class="h-3.5 w-3.5" />
						LinkedIn
					</a>
				{/if}
				{#if profile.website_url}
					<a
						href={profile.website_url}
						target="_blank"
						rel="noopener noreferrer"
						class="inline-flex items-center gap-1.5 rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-1.5 text-zinc-300 transition hover:border-zinc-700 hover:text-zinc-100"
					>
						<Globe class="h-3.5 w-3.5" />
						Website
					</a>
				{/if}
			</div>
		{/if}
	</section>

	<section class="mt-6 grid gap-4 sm:grid-cols-2">
		<div class="rounded-2xl border border-zinc-800 bg-zinc-900/40 p-6">
			<div class="flex items-center justify-between gap-2">
				<div class="flex items-center gap-2 text-sm font-semibold text-zinc-200">
					<FileText class="h-4 w-4 text-emerald-400" />
					<span>Engineering CVs</span>
				</div>
				{#if data.isOwner}
					<a href="/cv" class="text-xs font-medium text-emerald-400 hover:text-emerald-300">
						Open CV Studio
					</a>
				{/if}
			</div>

			{#if data.publicCVs.length > 0}
				<div class="mt-3 space-y-2">
					{#each data.publicCVs as cv}
						<a
							href={`/cv/s/${cv.share_slug}`}
							class="flex items-center justify-between rounded-xl border border-zinc-800 bg-zinc-950/70 px-3.5 py-2.5 text-xs transition hover:border-emerald-500/40"
						>
							<span class="font-medium text-zinc-100">{cv.title}</span>
							<span class="font-mono text-[11px] text-emerald-400">View CV &rarr;</span>
						</a>
					{/each}
				</div>
			{:else}
				<p class="mt-2 text-xs text-zinc-400">
					No public CVs shared yet.
				</p>
			{/if}
		</div>

		<div class="rounded-2xl border border-zinc-800 bg-zinc-900/40 p-6">
			<div class="flex items-center justify-between gap-2">
				<div class="flex items-center gap-2 text-sm font-semibold text-zinc-200">
					<Rocket class="h-4 w-4 text-emerald-400" />
					<span>Published Projects &amp; Startups ({data.projects.length})</span>
				</div>
				{#if data.isOwner}
					<a href="/projects/new" class="text-xs font-medium text-emerald-400 hover:text-emerald-300">
						+ Publish
					</a>
				{/if}
			</div>

			{#if data.projects.length > 0}
				<div class="mt-3 space-y-2">
					{#each data.projects as proj}
						<a
							href={`/projects/${proj.slug}`}
							class="block rounded-xl border border-zinc-800 bg-zinc-950/70 px-3.5 py-2.5 transition hover:border-emerald-500/40"
						>
							<div class="flex items-center justify-between gap-2">
								<span class="text-xs font-semibold text-zinc-100">{proj.title}</span>
								<span class="font-mono text-[11px] text-zinc-500">&uarr; {proj.upvotes_count}</span>
							</div>
							<p class="mt-0.5 line-clamp-1 text-[11px] text-zinc-400">{proj.tagline}</p>
						</a>
					{/each}
				</div>
			{:else}
				<p class="mt-2 text-xs text-zinc-400">
					No projects published by @{data.developer.username} yet.
				</p>
			{/if}
		</div>
	</section>
</div>

<IntroModal
	bind:open={introOpen}
	recipientUsername={data.developer.username}
	recipientName={profile.display_name}
/>
