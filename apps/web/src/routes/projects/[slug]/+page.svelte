<script lang="ts">
	import { goto } from '$app/navigation';
	import type { PageData } from './$types';
	import { PROJECT_STAGE_META, type ProjectComment } from '$lib/types';
	import {
		ArrowBigUp,
		ArrowLeft,
		Bookmark,
		Code2,
		CornerDownRight,
		ExternalLink,
		MessageSquare,
		Pencil,
		Send,
		Trash2,
		Users
	} from '@lucide/svelte';

	let { data }: { data: PageData } = $props();

	let upvoted = $state(false);
	let upvotesCount = $state(0);
	let bookmarked = $state(false);
	let comments = $state<ProjectComment[]>([]);

	let newComment = $state('');
	let posting = $state(false);
	let replyToId = $state<string | null>(null);
	let replyText = $state('');
	let actionError = $state<string | null>(null);

	$effect(() => {
		upvoted = data.project.has_upvoted;
		upvotesCount = data.project.upvotes_count;
		bookmarked = data.project.has_bookmarked;
		comments = [...data.comments];
	});

	const stageMeta = $derived(PROJECT_STAGE_META[data.project.stage] ?? PROJECT_STAGE_META.building);
	const topLevelComments = $derived(comments.filter((c) => !c.parent_id));

	function repliesFor(parentId: string): ProjectComment[] {
		return comments.filter((c) => c.parent_id === parentId);
	}

	async function toggleUpvote() {
		if (!data.user) {
			await goto('/login');
			return;
		}
		const res = await fetch(`/api/projects/${encodeURIComponent(data.project.slug)}/upvote`, {
			method: 'POST'
		});
		if (res.ok) {
			const body = (await res.json()) as { active: boolean; count: number };
			upvoted = body.active;
			upvotesCount = body.count;
		}
	}

	async function toggleBookmark() {
		if (!data.user) {
			await goto('/login');
			return;
		}
		const res = await fetch(`/api/projects/${encodeURIComponent(data.project.slug)}/bookmark`, {
			method: 'POST'
		});
		if (res.ok) {
			const body = (await res.json()) as { active: boolean };
			bookmarked = body.active;
		}
	}

	async function submitComment(parentId?: string) {
		if (!data.user) {
			await goto('/login');
			return;
		}
		const text = (parentId ? replyText : newComment).trim();
		if (text.length < 2) {
			actionError = 'Write at least 2 characters.';
			return;
		}
		posting = true;
		actionError = null;
		try {
			const res = await fetch(`/api/projects/${encodeURIComponent(data.project.slug)}/comments`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ parent_id: parentId, body: text })
			});
			const body = (await res.json()) as { comment?: ProjectComment; error?: string };
			if (!res.ok || !body.comment) {
				actionError = body.error ?? 'Failed to post comment.';
				return;
			}
			comments = [...comments, body.comment];
			if (parentId) {
				replyText = '';
				replyToId = null;
			} else {
				newComment = '';
			}
		} catch (err) {
			actionError = err instanceof Error ? err.message : 'Network error';
		} finally {
			posting = false;
		}
	}

	async function removeComment(commentId: string) {
		const res = await fetch(
			`/api/projects/${encodeURIComponent(data.project.slug)}/comments/${encodeURIComponent(commentId)}`,
			{ method: 'DELETE' }
		);
		if (res.ok) {
			comments = comments.filter((c) => c.id !== commentId && c.parent_id !== commentId);
		}
	}

	async function removeProject() {
		if (!confirm('Delete this project permanently?')) return;
		const res = await fetch(`/api/projects/${encodeURIComponent(data.project.slug)}`, {
			method: 'DELETE'
		});
		if (res.ok) {
			await goto('/');
		}
	}
</script>

<svelte:head>
	<title>{data.project.title} — DevHub</title>
	<meta name="description" content={data.project.tagline} />
</svelte:head>

<div class="mx-auto max-w-4xl px-4 py-8 sm:px-6">
	<a
		href="/"
		class="inline-flex items-center gap-1.5 text-xs font-medium text-zinc-400 hover:text-zinc-100"
	>
		<ArrowLeft class="h-3.5 w-3.5" />
		Back to Feed
	</a>

	<article class="mt-4 rounded-2xl border border-zinc-800 bg-zinc-900/50 p-6 sm:p-8">
		<div class="flex flex-wrap items-start justify-between gap-4">
			<div class="min-w-0 flex-1">
				<div class="flex flex-wrap items-center gap-2">
					<span class="rounded-full border px-2.5 py-0.5 text-xs font-medium {stageMeta.badgeClass}">
						{stageMeta.label}
					</span>
					{#if data.project.looking_for_cofounder}
						<span
							class="inline-flex items-center gap-1 rounded-full border border-emerald-500/40 bg-emerald-500/15 px-2.5 py-0.5 text-xs font-medium text-emerald-300"
						>
							<Users class="h-3.5 w-3.5" />
							Looking for Co-Founder
						</span>
					{/if}
				</div>

				<h1 class="mt-3 text-2xl font-bold tracking-tight text-zinc-50 sm:text-3xl">
					{data.project.title}
				</h1>
				<p class="mt-1.5 text-base text-zinc-300">{data.project.tagline}</p>
			</div>

			<div class="flex items-center gap-2">
				<button
					type="button"
					onclick={toggleUpvote}
					class="inline-flex items-center gap-1.5 rounded-xl border px-3.5 py-2 text-xs font-semibold transition {upvoted
						? 'border-emerald-500/50 bg-emerald-500/15 text-emerald-300'
						: 'border-zinc-700 bg-zinc-950 text-zinc-200 hover:border-zinc-600'}"
				>
					<ArrowBigUp class="h-4 w-4" />
					<span class="font-mono">{upvotesCount}</span>
				</button>

				<button
					type="button"
					onclick={toggleBookmark}
					class="inline-flex items-center justify-center rounded-xl border p-2 transition {bookmarked
						? 'border-amber-500/40 bg-amber-500/15 text-amber-300'
						: 'border-zinc-800 bg-zinc-950 text-zinc-400 hover:text-zinc-100'}"
					title="Bookmark"
				>
					<Bookmark class="h-4 w-4" />
				</button>

				{#if data.isOwner}
					<a
						href={`/projects/${data.project.slug}/edit`}
						class="inline-flex items-center justify-center rounded-xl border border-zinc-800 bg-zinc-950 p-2 text-zinc-400 hover:border-zinc-700 hover:text-zinc-100"
						title="Edit project & cover image"
					>
						<Pencil class="h-4 w-4" />
					</a>
					<button
						type="button"
						onclick={removeProject}
						class="inline-flex items-center justify-center rounded-xl border border-zinc-800 bg-zinc-950 p-2 text-zinc-500 hover:border-rose-500/40 hover:text-rose-300"
						title="Delete project"
					>
						<Trash2 class="h-4 w-4" />
					</button>
				{/if}
			</div>
		</div>

		<!-- Maker & Links Bar -->
		<div
			class="mt-5 flex flex-wrap items-center justify-between gap-3 border-y border-zinc-800/80 py-3.5 text-xs"
		>
			<div class="flex items-center gap-2 text-zinc-400">
				<span>Built by</span>
				<a
					href={`/@${data.project.author.username}`}
					class="font-semibold text-zinc-100 hover:text-emerald-300"
				>
					{data.project.author.display_name}
					<span class="font-mono font-normal text-zinc-500">@{data.project.author.username}</span>
				</a>
				<span class="text-zinc-600">&middot;</span>
				<span>{new Date(data.project.created_at).toLocaleDateString()}</span>
			</div>

			<div class="flex items-center gap-2">
				{#if data.project.repo_url}
					<a
						href={data.project.repo_url}
						target="_blank"
						rel="noopener noreferrer"
						class="inline-flex items-center gap-1.5 rounded-lg border border-zinc-700 bg-zinc-950 px-3 py-1.5 font-medium text-zinc-200 hover:border-zinc-600"
					>
						<Code2 class="h-3.5 w-3.5" />
						View Repository
					</a>
				{/if}
				{#if data.project.demo_url}
					<a
						href={data.project.demo_url}
						target="_blank"
						rel="noopener noreferrer"
						class="inline-flex items-center gap-1.5 rounded-lg bg-emerald-500 px-3 py-1.5 font-semibold text-zinc-950 hover:bg-emerald-400"
					>
						<ExternalLink class="h-3.5 w-3.5" />
						Live Demo
					</a>
				{/if}
			</div>
		</div>

		{#if data.project.cover_image_url}
			<div class="mt-6 overflow-hidden rounded-xl border border-zinc-800">
				<img
					src={data.project.cover_image_url}
					alt={data.project.title}
					class="max-h-96 w-full object-cover"
				/>
			</div>
		{/if}

		{#if data.project.description}
			<div class="mt-6 whitespace-pre-line text-sm leading-relaxed text-zinc-200">
				{data.project.description}
			</div>
		{/if}

		{#if data.project.tech_stack.length > 0}
			<div class="mt-6 flex flex-wrap gap-2">
				{#each data.project.tech_stack as tag}
					<a
						href={`/?tag=${encodeURIComponent(tag)}`}
						class="rounded-md border border-zinc-800 bg-zinc-950 px-2.5 py-1 font-mono text-xs text-zinc-300 hover:border-emerald-500/40 hover:text-emerald-300"
					>
						#{tag}
					</a>
				{/each}
			</div>
		{/if}

		{#if data.project.looking_for_cofounder || data.project.open_roles.length > 0}
			<div class="mt-6 rounded-xl border border-emerald-500/30 bg-emerald-950/20 p-5">
				<div class="flex flex-wrap items-center justify-between gap-3">
					<div>
						<h2 class="flex items-center gap-2 text-sm font-semibold text-emerald-200">
							<Users class="h-4 w-4 text-emerald-400" />
							<span>Collaborators &amp; Co-Founders Wanted</span>
						</h2>
						<p class="mt-1 text-xs text-zinc-300">
							Interested in teaming up on {data.project.title}? Leave a note in the discussion below or check out @{data.project.author.username}'s profile.
						</p>
					</div>
					<a
						href={`/@${data.project.author.username}`}
						class="rounded-lg border border-emerald-500/40 bg-emerald-500/15 px-3 py-1.5 text-xs font-semibold text-emerald-200 hover:bg-emerald-500/25"
					>
						View Founder Profile
					</a>
				</div>
				{#if data.project.open_roles.length > 0}
					<div class="mt-3 flex flex-wrap gap-2">
						{#each data.project.open_roles as role}
							<span
								class="rounded-full border border-emerald-500/35 bg-zinc-950/80 px-3 py-1 text-xs font-medium text-emerald-300"
							>
								{role}
							</span>
						{/each}
					</div>
				{/if}
			</div>
		{/if}
	</article>

	<!-- Threaded Discussion -->
	<section id="comments" class="mt-8 rounded-2xl border border-zinc-800 bg-zinc-900/50 p-6 sm:p-8">
		<div class="flex items-center gap-2">
			<MessageSquare class="h-4 w-4 text-emerald-400" />
			<h2 class="text-base font-semibold text-zinc-100">
				Discussion ({comments.length})
			</h2>
		</div>

		{#if actionError}
			<p class="mt-3 rounded-lg border border-rose-500/30 bg-rose-500/10 px-3 py-2 text-xs text-rose-200">
				{actionError}
			</p>
		{/if}

		{#if data.user}
			<div class="mt-4 space-y-2">
				<textarea
					rows="3"
					bind:value={newComment}
					placeholder="Share technical feedback, ask about architecture, or express interest in collaborating..."
					class="w-full rounded-xl border border-zinc-800 bg-zinc-950 px-3.5 py-2.5 text-sm text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60"
				></textarea>
				<div class="flex justify-end">
					<button
						type="button"
						disabled={posting}
						onclick={() => submitComment()}
						class="inline-flex items-center gap-1.5 rounded-lg bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 hover:bg-emerald-400 disabled:opacity-60"
					>
						<Send class="h-3.5 w-3.5" />
						{posting ? 'Posting...' : 'Post comment'}
					</button>
				</div>
			</div>
		{:else}
			<p class="mt-4 rounded-xl border border-zinc-800 bg-zinc-950/70 p-4 text-xs text-zinc-400">
				<a href="/login" class="font-semibold text-emerald-400 hover:text-emerald-300">Sign in</a>
				to join the discussion, upvote, or connect with the founder.
			</p>
		{/if}

		<div class="mt-6 space-y-4">
			{#if topLevelComments.length === 0}
				<p class="text-xs text-zinc-500">No comments yet. Start the conversation!</p>
			{:else}
				{#each topLevelComments as c (c.id)}
					<div class="rounded-xl border border-zinc-800/80 bg-zinc-950/60 p-4">
						<div class="flex items-center justify-between gap-2 text-xs">
							<div class="flex items-center gap-2">
								<a
									href={`/@${c.author.username}`}
									class="font-semibold text-zinc-100 hover:text-emerald-300"
								>
									{c.author.display_name}
								</a>
								<span class="font-mono text-[11px] text-zinc-500">@{c.author.username}</span>
								<span class="text-zinc-600">&middot;</span>
								<span class="text-zinc-500">{new Date(c.created_at).toLocaleDateString()}</span>
							</div>

							<div class="flex items-center gap-2">
								{#if data.user}
									<button
										type="button"
										onclick={() => (replyToId = replyToId === c.id ? null : c.id)}
										class="text-zinc-400 hover:text-emerald-300"
									>
										Reply
									</button>
								{/if}
								{#if data.user?.id === c.author.user_id}
									<button
										type="button"
										onclick={() => removeComment(c.id)}
										class="text-zinc-500 hover:text-rose-300"
									>
										Delete
									</button>
								{/if}
							</div>
						</div>

						<p class="mt-2 whitespace-pre-line text-sm text-zinc-200">{c.body}</p>

						{#if replyToId === c.id}
							<div class="mt-3 flex gap-2">
								<input
									type="text"
									bind:value={replyText}
									placeholder={`Reply to @${c.author.username}...`}
									class="flex-1 rounded-lg border border-zinc-800 bg-zinc-900 px-3 py-1.5 text-xs text-zinc-100 outline-none focus:border-emerald-500/60"
								/>
								<button
									type="button"
									disabled={posting}
									onclick={() => submitComment(c.id)}
									class="rounded-lg bg-emerald-500 px-3 py-1.5 text-xs font-semibold text-zinc-950 hover:bg-emerald-400"
								>
									Reply
								</button>
							</div>
						{/if}

						{#if repliesFor(c.id).length > 0}
							<div class="mt-3 space-y-2.5 border-l-2 border-zinc-800 pl-4">
								{#each repliesFor(c.id) as reply (reply.id)}
									<div class="rounded-lg bg-zinc-900/60 p-3">
										<div class="flex items-center justify-between gap-2 text-xs">
											<div class="flex items-center gap-1.5">
												<CornerDownRight class="h-3 w-3 text-zinc-600" />
												<a
													href={`/@${reply.author.username}`}
													class="font-semibold text-zinc-200 hover:text-emerald-300"
												>
													{reply.author.display_name}
												</a>
												<span class="font-mono text-[11px] text-zinc-500">
													@{reply.author.username}
												</span>
											</div>
											{#if data.user?.id === reply.author.user_id}
												<button
													type="button"
													onclick={() => removeComment(reply.id)}
													class="text-[11px] text-zinc-500 hover:text-rose-300"
												>
													Delete
												</button>
											{/if}
										</div>
										<p class="mt-1.5 whitespace-pre-line text-xs text-zinc-300">{reply.body}</p>
									</div>
								{/each}
							</div>
						{/if}
					</div>
				{/each}
			{/if}
		</div>
	</section>
</div>
