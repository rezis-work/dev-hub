<script lang="ts">
	import { goto } from '$app/navigation';
	import { PROJECT_STAGE_META, type Project } from '$lib/types';
	import {
		ArrowBigUp,
		Bookmark,
		Code2,
		ExternalLink,
		MessageSquare,
		Users
	} from '@lucide/svelte';

	let {
		project,
		isAuthenticated = false,
		onTagClick
	}: {
		project: Project;
		isAuthenticated?: boolean;
		onTagClick?: (tag: string) => void;
	} = $props();

	let upvoted = $state(false);
	let upvotesCount = $state(0);
	let bookmarked = $state(false);
	let busyUpvote = $state(false);
	let busyBookmark = $state(false);

	$effect(() => {
		upvoted = project.has_upvoted;
		upvotesCount = project.upvotes_count;
		bookmarked = project.has_bookmarked;
	});

	const stageMeta = $derived(PROJECT_STAGE_META[project.stage] ?? PROJECT_STAGE_META.building);

	async function handleUpvote() {
		if (!isAuthenticated) {
			await goto('/login');
			return;
		}
		if (busyUpvote) return;
		busyUpvote = true;
		const prevUpvoted = upvoted;
		const prevCount = upvotesCount;
		upvoted = !upvoted;
		upvotesCount = Math.max(0, upvotesCount + (upvoted ? 1 : -1));

		try {
			const res = await fetch(`/api/projects/${encodeURIComponent(project.slug)}/upvote`, {
				method: 'POST'
			});
			if (!res.ok) {
				upvoted = prevUpvoted;
				upvotesCount = prevCount;
				return;
			}
			const body = (await res.json()) as { active: boolean; count: number };
			upvoted = body.active;
			upvotesCount = body.count;
		} catch {
			upvoted = prevUpvoted;
			upvotesCount = prevCount;
		} finally {
			busyUpvote = false;
		}
	}

	async function handleBookmark() {
		if (!isAuthenticated) {
			await goto('/login');
			return;
		}
		if (busyBookmark) return;
		busyBookmark = true;
		const prev = bookmarked;
		bookmarked = !bookmarked;
		try {
			const res = await fetch(`/api/projects/${encodeURIComponent(project.slug)}/bookmark`, {
				method: 'POST'
			});
			if (!res.ok) {
				bookmarked = prev;
				return;
			}
			const body = (await res.json()) as { active: boolean };
			bookmarked = body.active;
		} catch {
			bookmarked = prev;
		} finally {
			busyBookmark = false;
		}
	}
</script>

<article
	class="group flex gap-4 rounded-2xl border border-zinc-800/90 bg-zinc-900/50 p-5 transition hover:border-zinc-700"
>
	<!-- Upvote Column -->
	<div class="flex flex-col items-center gap-2">
		<button
			type="button"
			onclick={handleUpvote}
			disabled={busyUpvote}
			class="flex w-12 flex-col items-center justify-center rounded-xl border py-2 transition {upvoted
				? 'border-emerald-500/50 bg-emerald-500/15 text-emerald-300'
				: 'border-zinc-800 bg-zinc-950 text-zinc-400 hover:border-zinc-700 hover:text-zinc-100'}"
			title="Upvote project"
		>
			<ArrowBigUp class="h-5 w-5" />
			<span class="font-mono text-xs font-semibold">{upvotesCount}</span>
		</button>

		<button
			type="button"
			onclick={handleBookmark}
			disabled={busyBookmark}
			class="flex h-8 w-12 items-center justify-center rounded-lg border transition {bookmarked
				? 'border-amber-500/40 bg-amber-500/15 text-amber-300'
				: 'border-zinc-800/80 bg-zinc-950/60 text-zinc-500 hover:border-zinc-700 hover:text-zinc-200'}"
			title={bookmarked ? 'Remove bookmark' : 'Bookmark project'}
		>
			<Bookmark class="h-3.5 w-3.5" />
		</button>
	</div>

	<!-- Project Content -->
	<div class="min-w-0 flex-1">
		<div class="flex flex-wrap items-center gap-2">
			<a
				href={`/projects/${project.slug}`}
				class="text-base font-semibold tracking-tight text-zinc-100 transition group-hover:text-emerald-300"
			>
				{project.title}
			</a>

			<span
				class="rounded-full border px-2 py-0.5 text-[11px] font-medium {stageMeta.badgeClass}"
			>
				{stageMeta.label}
			</span>

			{#if project.looking_for_cofounder}
				<span
					class="inline-flex items-center gap-1 rounded-full border border-emerald-500/40 bg-emerald-500/15 px-2 py-0.5 text-[11px] font-medium text-emerald-300"
				>
					<Users class="h-3 w-3" />
					Looking for Co-Founder
				</span>
			{/if}
		</div>

		<p class="mt-1 text-sm text-zinc-300">{project.tagline}</p>

		{#if project.cover_image_url}
			<a href={`/projects/${project.slug}`} class="mt-3 block overflow-hidden rounded-xl border border-zinc-800">
				<img
					src={project.cover_image_url}
					alt={project.title}
					class="max-h-56 w-full object-cover transition duration-300 group-hover:scale-[1.01]"
				/>
			</a>
		{/if}

		{#if project.open_roles.length > 0}
			<div class="mt-3 flex flex-wrap items-center gap-1.5 text-[11px]">
				<span class="font-medium text-zinc-500">Open roles:</span>
				{#each project.open_roles as role}
					<span
						class="rounded-md border border-emerald-500/25 bg-emerald-500/10 px-2 py-0.5 font-medium text-emerald-200"
					>
						{role}
					</span>
				{/each}
			</div>
		{/if}

		{#if project.tech_stack.length > 0}
			<div class="mt-3 flex flex-wrap gap-1.5">
				{#each project.tech_stack as tag}
					{#if onTagClick}
						<button
							type="button"
							onclick={() => onTagClick(tag)}
							class="rounded-md border border-zinc-800 bg-zinc-950 px-2 py-0.5 font-mono text-[11px] text-zinc-400 transition hover:border-emerald-500/40 hover:text-emerald-300"
						>
							#{tag}
						</button>
					{:else}
						<span
							class="rounded-md border border-zinc-800 bg-zinc-950 px-2 py-0.5 font-mono text-[11px] text-zinc-400"
						>
							#{tag}
						</span>
					{/if}
				{/each}
			</div>
		{/if}

		<!-- Meta Footer -->
		<div class="mt-4 flex flex-wrap items-center justify-between gap-3 border-t border-zinc-800/70 pt-3 text-xs text-zinc-400">
			<div class="flex flex-wrap items-center gap-3">
				<a
					href={`/@${project.author.username}`}
					class="font-medium text-zinc-300 hover:text-emerald-300"
				>
					{project.author.display_name}
					<span class="font-mono text-[11px] text-zinc-500">@{project.author.username}</span>
				</a>
				<span class="text-zinc-600">&middot;</span>
				<a
					href={`/projects/${project.slug}#comments`}
					class="inline-flex items-center gap-1 text-zinc-400 hover:text-zinc-100"
				>
					<MessageSquare class="h-3.5 w-3.5" />
					<span>{project.comments_count}</span>
				</a>
			</div>

			<div class="flex items-center gap-2">
				{#if project.repo_url}
					<a
						href={project.repo_url}
						target="_blank"
						rel="noopener noreferrer"
						class="inline-flex items-center gap-1 rounded-md border border-zinc-800 bg-zinc-950 px-2 py-1 text-[11px] text-zinc-300 hover:border-zinc-700 hover:text-zinc-100"
					>
						<Code2 class="h-3 w-3" />
						Code
					</a>
				{/if}
				{#if project.demo_url}
					<a
						href={project.demo_url}
						target="_blank"
						rel="noopener noreferrer"
						class="inline-flex items-center gap-1 rounded-md border border-zinc-800 bg-zinc-950 px-2 py-1 text-[11px] text-zinc-300 hover:border-zinc-700 hover:text-zinc-100"
					>
						<ExternalLink class="h-3 w-3" />
						Live
					</a>
				{/if}
			</div>
		</div>
	</div>
</article>
