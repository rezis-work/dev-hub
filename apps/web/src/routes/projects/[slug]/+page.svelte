<script lang="ts">
	import { goto } from '$app/navigation';
	import type { PageData } from './$types';
	import IntroModal from '$lib/components/IntroModal.svelte';
	import { PROJECT_STAGE_META, type ProjectComment } from '$lib/types';
	import {
		ArrowBigUp,
		ArrowLeft,
		ArrowUpRight,
		Bookmark,
		Check,
		Code2,
		Copy,
		CornerDownRight,
		MessageSquare,
		Pencil,
		Send,
		Sparkles,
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
	let copied = $state(false);
	let introOpen = $state(false);
	let selectedRole = $state('');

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

	async function copyLink() {
		try {
			await navigator.clipboard.writeText(window.location.href);
			copied = true;
			setTimeout(() => (copied = false), 2000);
		} catch {
			// Ignore clipboard errors
		}
	}

	async function openPitchModal(role = '') {
		if (!data.user) {
			await goto('/login');
			return;
		}
		selectedRole = role || data.project.open_roles[0] || 'Technical Co-Founder';
		introOpen = true;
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

<div class="relative">
	<div
		aria-hidden="true"
		class="page-glow pointer-events-none absolute inset-x-0 top-0 h-72 [mask-image:linear-gradient(to_bottom,black,transparent)]"
	></div>

	<div class="relative mx-auto max-w-4xl px-4 pb-14 pt-7 sm:px-6">
		<a
			href="/"
			class="inline-flex items-center gap-1.5 rounded-lg px-2 py-1 text-xs font-medium text-zinc-400 transition hover:bg-zinc-900 hover:text-zinc-100"
		>
			<ArrowLeft class="h-3.5 w-3.5" aria-hidden="true" />
			Back to Feed
		</a>

		<article class="surface-card mt-3 overflow-hidden">
			{#if data.project.cover_image_url}
				<div class="relative max-h-[380px] w-full overflow-hidden border-b border-white/[0.07] bg-zinc-950">
					<img
						src={data.project.cover_image_url}
						alt={data.project.title}
						class="max-h-[380px] w-full object-cover"
					/>
					<div
						aria-hidden="true"
						class="pointer-events-none absolute inset-x-0 bottom-0 h-20 bg-gradient-to-t from-zinc-950/70 to-transparent"
					></div>
				</div>
			{/if}

			<div class="p-5 sm:p-8">
				<div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
					<div class="min-w-0 flex-1">
						<div class="flex flex-wrap items-center gap-2">
							<span class="rounded-full border px-2.5 py-0.5 text-xs font-medium {stageMeta.badgeClass}">
								{stageMeta.label}
							</span>
							{#if data.project.looking_for_cofounder}
								<span
									class="inline-flex items-center gap-1 rounded-full border border-emerald-500/40 bg-emerald-500/12 px-2.5 py-0.5 text-xs font-medium text-emerald-300"
								>
									<Users class="h-3.5 w-3.5" aria-hidden="true" />
									Looking for Co-Founder
								</span>
							{/if}
						</div>

						<h1 class="mt-3 text-2xl font-bold tracking-[-0.03em] text-zinc-50 sm:text-3xl">
							{data.project.title}
						</h1>
						<p class="mt-1.5 text-base leading-relaxed text-zinc-300">{data.project.tagline}</p>
					</div>

					<div class="flex flex-wrap items-center gap-2">
						<button
							type="button"
							onclick={toggleUpvote}
							aria-pressed={upvoted}
							aria-label={upvoted ? 'Remove upvote' : 'Upvote project'}
							class="inline-flex min-h-[40px] items-center gap-1.5 rounded-xl border px-3.5 py-2 text-xs font-semibold transition {upvoted
								? 'border-emerald-500/50 bg-emerald-500/15 text-emerald-300'
								: 'border-white/[0.1] bg-zinc-950/90 text-zinc-200 hover:border-white/20'}"
						>
							<ArrowBigUp class="h-4 w-4" aria-hidden="true" />
							<span class="font-mono">{upvotesCount}</span>
						</button>

						<button
							type="button"
							onclick={toggleBookmark}
							aria-pressed={bookmarked}
							aria-label={bookmarked ? 'Remove bookmark' : 'Bookmark project'}
							class="inline-flex h-10 w-10 items-center justify-center rounded-xl border transition {bookmarked
								? 'border-amber-500/40 bg-amber-500/15 text-amber-300'
								: 'border-white/[0.08] bg-zinc-950/90 text-zinc-400 hover:border-white/20 hover:text-zinc-100'}"
						>
							<Bookmark class="h-4 w-4" aria-hidden="true" />
						</button>

						<button
							type="button"
							onclick={copyLink}
							aria-label="Copy project link"
							class="inline-flex h-10 w-10 items-center justify-center rounded-xl border border-white/[0.08] bg-zinc-950/90 text-zinc-400 transition hover:border-white/20 hover:text-zinc-100"
						>
							{#if copied}
								<Check class="h-4 w-4 text-emerald-400" aria-hidden="true" />
							{:else}
								<Copy class="h-4 w-4" aria-hidden="true" />
							{/if}
						</button>

						{#if data.isOwner}
							<a
								href={`/projects/${data.project.slug}/edit`}
								aria-label="Edit project"
								class="inline-flex h-10 w-10 items-center justify-center rounded-xl border border-white/[0.08] bg-zinc-950/90 text-zinc-400 transition hover:border-white/20 hover:text-zinc-100"
							>
								<Pencil class="h-4 w-4" aria-hidden="true" />
							</a>
							<button
								type="button"
								onclick={removeProject}
								aria-label="Delete project"
								class="inline-flex h-10 w-10 items-center justify-center rounded-xl border border-white/[0.08] bg-zinc-950/90 text-zinc-500 transition hover:border-rose-500/40 hover:text-rose-300"
							>
								<Trash2 class="h-4 w-4" aria-hidden="true" />
							</button>
						{/if}
					</div>
				</div>

				<!-- Maker & Links Bar -->
				<div class="mt-5 flex flex-wrap items-center justify-between gap-3 border-y border-white/[0.07] py-4 text-xs">
					<a
						href={`/@${data.project.author.username}`}
						class="flex items-center gap-2.5 text-zinc-400 transition hover:text-zinc-100"
					>
						{#if data.project.author.avatar_url}
							<img
								src={data.project.author.avatar_url}
								alt={data.project.author.display_name}
								class="h-8 w-8 rounded-xl object-cover ring-1 ring-white/10"
							/>
						{:else}
							<span class="flex h-8 w-8 items-center justify-center rounded-xl bg-emerald-500/15 font-mono text-xs font-bold text-emerald-300">
								{data.project.author.display_name.slice(0, 2).toUpperCase()}
							</span>
						{/if}
						<div>
							<p class="font-semibold text-zinc-100">
								{data.project.author.display_name}
								<span class="ml-1 font-mono font-normal text-zinc-500">@{data.project.author.username}</span>
							</p>
							<p class="font-mono text-[10px] text-zinc-500">
								Shipped {new Date(data.project.created_at).toLocaleDateString()}
							</p>
						</div>
					</a>

					<div class="flex flex-wrap items-center gap-2">
						{#if data.project.repo_url}
							<a
								href={data.project.repo_url}
								target="_blank"
								rel="noopener noreferrer"
								class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl border border-white/[0.1] bg-zinc-950/90 px-3.5 py-1.5 font-medium text-zinc-200 transition hover:border-white/20 hover:bg-zinc-900"
							>
								<Code2 class="h-3.5 w-3.5" aria-hidden="true" />
								Repository
							</a>
						{/if}
						{#if data.project.demo_url}
							<a
								href={data.project.demo_url}
								target="_blank"
								rel="noopener noreferrer"
								class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl bg-emerald-500 px-3.5 py-1.5 font-semibold text-zinc-950 transition hover:bg-emerald-400"
							>
								Live Demo
								<ArrowUpRight class="h-3.5 w-3.5" aria-hidden="true" />
							</a>
						{/if}
					</div>
				</div>

				{#if data.project.description}
					<div class="mt-6 max-w-3xl whitespace-pre-line text-sm leading-[1.75] text-zinc-200">
						{data.project.description}
					</div>
				{/if}

				{#if data.project.tech_stack.length > 0}
					<div class="mt-6 flex flex-wrap gap-2">
						{#each data.project.tech_stack as tag}
							<a
								href={`/?tag=${encodeURIComponent(tag)}`}
								class="rounded-lg border border-white/[0.08] bg-zinc-950/90 px-2.5 py-1 font-mono text-xs text-zinc-300 transition hover:border-emerald-500/40 hover:text-emerald-300"
							>
								#{tag}
							</a>
						{/each}
					</div>
				{/if}

				{#if data.project.looking_for_cofounder || data.project.open_roles.length > 0}
					<div class="mt-7 rounded-2xl border border-emerald-500/30 bg-emerald-950/20 p-5">
						<div class="flex flex-wrap items-center justify-between gap-3">
							<div>
								<h2 class="flex items-center gap-2 text-sm font-semibold text-emerald-200">
									<Users class="h-4 w-4 text-emerald-400" aria-hidden="true" />
									<span>Collaborators &amp; Co-Founders Wanted</span>
								</h2>
								<p class="mt-1 text-xs leading-relaxed text-zinc-300">
									Interested in teaming up on {data.project.title}? Send a structured pitch directly to @{data.project.author.username}.
								</p>
							</div>
							{#if !data.isOwner}
								<button
									type="button"
									onclick={() => openPitchModal()}
									class="inline-flex min-h-[38px] items-center gap-1.5 rounded-xl bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
								>
									<Sparkles class="h-3.5 w-3.5" aria-hidden="true" />
									Pitch to Join
								</button>
							{/if}
						</div>

						{#if data.project.open_roles.length > 0}
							<div class="mt-3.5 flex flex-wrap gap-2">
								{#each data.project.open_roles as role}
									{#if !data.isOwner}
										<button
											type="button"
											onclick={() => openPitchModal(role)}
											class="rounded-full border border-emerald-500/35 bg-zinc-950/85 px-3 py-1 text-xs font-medium text-emerald-300 transition hover:border-emerald-400/60 hover:bg-emerald-500/15"
										>
											+ {role}
										</button>
									{:else}
										<span
											class="rounded-full border border-emerald-500/35 bg-zinc-950/85 px-3 py-1 text-xs font-medium text-emerald-300"
										>
											{role}
										</span>
									{/if}
								{/each}
							</div>
						{/if}
					</div>
				{/if}
			</div>
		</article>

		<!-- Threaded Discussion -->
		<section id="comments" class="surface-card mt-7 p-5 sm:p-8">
			<div class="flex items-center justify-between gap-2">
				<h2 class="flex items-center gap-2 text-base font-semibold text-zinc-100">
					<MessageSquare class="h-4 w-4 text-emerald-400" aria-hidden="true" />
					<span>Discussion</span>
					<span class="rounded-full bg-zinc-800 px-2 py-0.5 font-mono text-xs text-zinc-400">
						{comments.length}
					</span>
				</h2>
			</div>

			{#if actionError}
				<p
					role="alert"
					aria-live="assertive"
					class="mt-3 rounded-xl border border-rose-500/35 bg-rose-500/10 px-3.5 py-2.5 text-xs text-rose-200"
				>
					{actionError}
				</p>
			{/if}

			{#if data.user}
				<div class="mt-4 space-y-2.5">
					<textarea
						rows="3"
						bind:value={newComment}
						aria-label="Write a comment"
						placeholder="Share technical feedback, ask about architecture, or express interest in collaborating..."
						class="field-input"
					></textarea>
					<div class="flex justify-end">
						<button
							type="button"
							disabled={posting || newComment.trim().length < 2}
							onclick={() => submitComment()}
							class="inline-flex min-h-[38px] items-center gap-1.5 rounded-xl bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-55"
						>
							<Send class="h-3.5 w-3.5" aria-hidden="true" />
							{posting ? 'Posting...' : 'Post comment'}
						</button>
					</div>
				</div>
			{:else}
				<p class="mt-4 rounded-xl border border-white/[0.08] bg-zinc-950/80 p-4 text-xs text-zinc-400">
					<a href="/login" class="font-semibold text-emerald-400 hover:text-emerald-300">Sign in</a>
					to join the discussion, upvote, or pitch the founder.
				</p>
			{/if}

			<div class="mt-6 space-y-4">
				{#if topLevelComments.length === 0}
					<p class="py-4 text-center text-xs text-zinc-500">No comments yet. Start the technical discussion!</p>
				{:else}
					{#each topLevelComments as c (c.id)}
						<div class="rounded-xl border border-white/[0.07] bg-zinc-950/65 p-4">
							<div class="flex items-center justify-between gap-2 text-xs">
								<div class="flex items-center gap-2">
									{#if c.author.avatar_url}
										<img
											src={c.author.avatar_url}
											alt={c.author.display_name}
											class="h-6 w-6 rounded-full object-cover ring-1 ring-white/10"
										/>
									{/if}
									<a
										href={`/@${c.author.username}`}
										class="font-semibold text-zinc-100 hover:text-emerald-300"
									>
										{c.author.display_name}
									</a>
									<span class="font-mono text-[11px] text-zinc-500">@{c.author.username}</span>
									<span class="text-zinc-700">&middot;</span>
									<span class="text-zinc-500">{new Date(c.created_at).toLocaleDateString()}</span>
								</div>

								<div class="flex items-center gap-3">
									{#if data.user}
										<button
											type="button"
											onclick={() => (replyToId = replyToId === c.id ? null : c.id)}
											class="font-medium text-zinc-400 transition hover:text-emerald-300"
										>
											Reply
										</button>
									{/if}
									{#if data.user?.id === c.author.user_id}
										<button
											type="button"
											onclick={() => removeComment(c.id)}
											class="text-zinc-500 transition hover:text-rose-300"
										>
											Delete
										</button>
									{/if}
								</div>
							</div>

							<p class="mt-2.5 whitespace-pre-line text-sm leading-relaxed text-zinc-200">{c.body}</p>

							{#if replyToId === c.id}
								<div class="mt-3 flex gap-2">
									<input
										type="text"
										bind:value={replyText}
										aria-label={`Reply to ${c.author.display_name}`}
										placeholder={`Reply to @${c.author.username}...`}
										class="field-input flex-1 py-2 text-xs"
									/>
									<button
										type="button"
										disabled={posting}
										onclick={() => submitComment(c.id)}
										class="rounded-xl bg-emerald-500 px-3.5 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
									>
										Reply
									</button>
								</div>
							{/if}

							{#if repliesFor(c.id).length > 0}
								<div class="mt-3.5 space-y-2.5 border-l-2 border-white/[0.08] pl-4">
									{#each repliesFor(c.id) as reply (reply.id)}
										<div class="rounded-xl bg-zinc-900/70 p-3">
											<div class="flex items-center justify-between gap-2 text-xs">
												<div class="flex items-center gap-1.5">
													<CornerDownRight class="h-3 w-3 text-zinc-600" aria-hidden="true" />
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
														class="text-[11px] text-zinc-500 transition hover:text-rose-300"
													>
														Delete
													</button>
												{/if}
											</div>
											<p class="mt-1.5 whitespace-pre-line text-xs leading-relaxed text-zinc-300">
												{reply.body}
											</p>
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
</div>

{#if !data.isOwner}
	<IntroModal
		bind:open={introOpen}
		recipientUsername={data.project.author.username}
		recipientName={data.project.author.display_name}
		defaultProjectSlug={data.project.slug}
		defaultProjectTitle={data.project.title}
		defaultRole={selectedRole}
	/>
{/if}
