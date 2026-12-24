<script lang="ts">
	import { goto } from '$app/navigation';
	import type { Project, ProjectStage } from '$lib/types';
	import {
		ArrowUpRight,
		Bookmark,
		ChevronUp,
		Code2,
		MessageSquare,
		Users
	} from '@lucide/svelte';

	let {
		project,
		rank,
		isAuthenticated = false,
		onTagClick
	}: {
		project: Project;
		rank?: number;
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

	const stageDot: Record<ProjectStage, { label: string; dot: string; text: string }> = {
		idea: { label: 'Idea', dot: 'bg-violet-400', text: 'text-violet-300/90' },
		building: { label: 'Building', dot: 'bg-sky-400', text: 'text-sky-300/90' },
		launched: { label: 'Launched', dot: 'bg-emerald-400', text: 'text-emerald-300/90' },
		growing: { label: 'Growing', dot: 'bg-amber-400', text: 'text-amber-300/90' }
	};

	const stageInfo = $derived(stageDot[project.stage] ?? stageDot.building);

	const initials = $derived(
		project.author.display_name
			.split(' ')
			.map((p) => p[0])
			.join('')
			.slice(0, 2)
			.toUpperCase()
	);

	function relativeTime(iso: string): string {
		const diffSec = Math.max(0, Math.floor((Date.now() - new Date(iso).getTime()) / 1000));
		if (diffSec < 60) return 'just now';
		const mins = Math.floor(diffSec / 60);
		if (mins < 60) return `${mins}m ago`;
		const hrs = Math.floor(mins / 60);
		if (hrs < 24) return `${hrs}h ago`;
		const days = Math.floor(hrs / 24);
		if (days < 30) return `${days}d ago`;
		return new Date(iso).toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
	}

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
	class="group relative flex items-start gap-4 border-b border-zinc-800/75 px-4 py-5 transition-colors last:border-b-0 hover:bg-zinc-900/45 sm:px-5"
>
	<!-- Rank + Tactile Upvote Column -->
	<div class="flex shrink-0 items-start gap-2.5 pt-0.5">
		{#if rank !== undefined}
			<span
				class="hidden w-5 pt-2 text-right font-mono text-[11px] tabular-nums text-zinc-600 sm:inline-block"
			>
				{String(rank).padStart(2, '0')}
			</span>
		{/if}

		<button
			type="button"
			onclick={handleUpvote}
			disabled={busyUpvote}
			aria-label={`Upvote ${project.title}`}
			class="flex h-12 w-11 flex-col items-center justify-center rounded-xl border transition-all duration-150 active:scale-95 {upvoted
				? 'border-emerald-500/50 bg-emerald-500/12 text-emerald-300 shadow-[inset_0_1px_0_rgba(52,211,153,0.25)]'
				: 'border-zinc-800 bg-zinc-950/90 text-zinc-400 hover:border-zinc-700 hover:bg-zinc-900 hover:text-zinc-100'}"
		>
			<ChevronUp class="h-4 w-4 transition-transform group-hover:-translate-y-0.5" />
			<span class="font-mono text-xs font-semibold tabular-nums leading-none">
				{upvotesCount}
			</span>
		</button>
	</div>

	<!-- Primary Content -->
	<div class="min-w-0 flex-1">
		<!-- Title & Inline Stage Signal -->
		<div class="flex flex-wrap items-center gap-x-2.5 gap-y-1">
			<a
				href={`/projects/${project.slug}`}
				class="text-[15px] font-semibold tracking-[-0.01em] text-zinc-100 transition-colors group-hover:text-white"
			>
				{project.title}
			</a>

			<span class="inline-flex items-center gap-1.5 text-[11px] font-medium {stageInfo.text}">
				<span class="h-1.5 w-1.5 rounded-full {stageInfo.dot}"></span>
				{stageInfo.label}
			</span>

			{#if project.looking_for_cofounder}
				<span
					class="inline-flex items-center gap-1 rounded-md bg-emerald-500/10 px-1.5 py-0.5 font-mono text-[10px] font-medium text-emerald-300 ring-1 ring-inset ring-emerald-500/25"
				>
					<Users class="h-2.5 w-2.5" />
					Co-founder
				</span>
			{/if}
		</div>

		<!-- Crisp Tagline -->
		<p class="mt-1 line-clamp-2 text-sm leading-relaxed text-zinc-400">
			{project.tagline}
		</p>

		<!-- Open Roles Strip (High Signal, Low Noise) -->
		{#if project.open_roles.length > 0}
			<div class="mt-2.5 flex flex-wrap items-center gap-1.5 text-[11px]">
				<span class="font-mono text-[10px] uppercase tracking-wider text-zinc-500">Hiring / Co-building:</span>
				{#each project.open_roles.slice(0, 3) as role}
					<a
						href={`/projects/${project.slug}`}
						class="rounded bg-zinc-900 px-2 py-0.5 font-medium text-emerald-300/90 ring-1 ring-inset ring-zinc-800 transition hover:ring-emerald-500/40"
					>
						{role}
					</a>
				{/each}
			</div>
		{/if}

		<!-- Footer Metadata & Actions Row -->
		<div class="mt-3 flex flex-wrap items-center justify-between gap-x-4 gap-y-2 text-xs">
			<div class="flex flex-wrap items-center gap-x-3 gap-y-1.5 text-zinc-500">
				<!-- Maker Identity -->
				<a
					href={`/@${project.author.username}`}
					class="inline-flex items-center gap-1.5 text-zinc-300 transition hover:text-emerald-300"
				>
					{#if project.author.avatar_url}
						<img
							src={project.author.avatar_url}
							alt={project.author.display_name}
							class="h-4 w-4 rounded-full object-cover ring-1 ring-zinc-700"
						/>
					{:else}
						<span
							class="flex h-4 w-4 items-center justify-center rounded-full bg-zinc-800 font-mono text-[9px] font-semibold text-zinc-300 ring-1 ring-zinc-700/80"
						>
							{initials}
						</span>
					{/if}
					<span class="font-medium">{project.author.display_name}</span>
				</a>

				<span class="text-zinc-700">&middot;</span>
				<span class="font-mono text-[11px] tabular-nums text-zinc-500">
					{relativeTime(project.created_at)}
				</span>

				<span class="text-zinc-700">&middot;</span>
				<a
					href={`/projects/${project.slug}#comments`}
					class="inline-flex items-center gap-1 font-mono text-[11px] tabular-nums text-zinc-400 transition hover:text-zinc-100"
				>
					<MessageSquare class="h-3 w-3" />
					{project.comments_count}
				</a>

				{#if project.tech_stack.length > 0}
					<div class="hidden sm:flex items-center gap-1 pl-1">
						{#each project.tech_stack.slice(0, 4) as tag}
							{#if onTagClick}
								<button
									type="button"
									onclick={() => onTagClick(tag)}
									class="rounded px-1.5 py-0.5 font-mono text-[11px] text-zinc-500 transition hover:bg-zinc-800/80 hover:text-zinc-200"
								>
									{tag}
								</button>
							{:else}
								<span class="rounded px-1.5 py-0.5 font-mono text-[11px] text-zinc-500">
									{tag}
								</span>
							{/if}
						{/each}
					</div>
				{/if}
			</div>

			<!-- Quick Links & Bookmark -->
			<div class="flex items-center gap-1.5">
				{#if project.repo_url}
					<a
						href={project.repo_url}
						target="_blank"
						rel="noopener noreferrer"
						class="inline-flex items-center gap-1 rounded-md px-2 py-1 font-mono text-[11px] text-zinc-400 transition hover:bg-zinc-800/70 hover:text-zinc-100"
						title="Source repository"
					>
						<Code2 class="h-3 w-3" />
						<span>Repo</span>
					</a>
				{/if}
				{#if project.demo_url}
					<a
						href={project.demo_url}
						target="_blank"
						rel="noopener noreferrer"
						class="inline-flex items-center gap-0.5 rounded-md px-2 py-1 font-mono text-[11px] text-zinc-400 transition hover:bg-zinc-800/70 hover:text-emerald-300"
						title="Open live demo"
					>
						<span>Demo</span>
						<ArrowUpRight class="h-3 w-3" />
					</a>
				{/if}
				<button
					type="button"
					onclick={handleBookmark}
					disabled={busyBookmark}
					aria-label={bookmarked ? 'Remove bookmark' : 'Save project'}
					class="rounded-md p-1.5 transition {bookmarked
						? 'text-amber-300 hover:bg-amber-500/10'
						: 'text-zinc-600 hover:bg-zinc-800/70 hover:text-zinc-200'}"
					title={bookmarked ? 'Saved' : 'Save for later'}
				>
					<Bookmark class="h-3.5 w-3.5" />
				</button>
			</div>
		</div>
	</div>

	<!-- Optional Framed Right Thumbnail (Keeps Feed Scannable & Dense) -->
	{#if project.cover_image_url}
		<a
			href={`/projects/${project.slug}`}
			class="hidden sm:block h-20 w-32 shrink-0 overflow-hidden rounded-lg border border-zinc-800/90 bg-zinc-950"
		>
			<img
				src={project.cover_image_url}
				alt={project.title}
				class="h-full w-full object-cover transition duration-300 group-hover:scale-105"
			/>
		</a>
	{/if}
</article>
