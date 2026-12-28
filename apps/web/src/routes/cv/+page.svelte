<script lang="ts">
	import { goto, invalidateAll } from '$app/navigation';
	import TailorJobModal from '$lib/components/TailorJobModal.svelte';
	import VoiceInputButton from '$lib/components/VoiceInputButton.svelte';
	import type { CV, CVTemplate } from '$lib/types';
	import type { ActionData, PageData } from './$types';
	import {
		ArrowUpRight,
		Briefcase,
		Check,
		Copy,
		ExternalLink,
		FileText,
		Globe,
		Layers,
		Loader2,
		Lock,
		Plus,
		Sparkles,
		Target,
		Trash2,
		Wand2
	} from '@lucide/svelte';

	let { data, form }: { data: PageData; form: ActionData } = $props();

	let showAIBuilder = $state(false);
	let aiPrompt = $state('');
	let aiTitle = $state('');
	let aiTemplate = $state<CVTemplate>('classic');
	let useProfile = $state(true);
	let generatingAI = $state(false);
	let aiError = $state<string | null>(null);

	let tailorModalOpen = $state(false);
	let tailorMasterId = $state('');

	let copiedSlug = $state<string | null>(null);
	let deletingId = $state<string | null>(null);

	const masterCVs = $derived(
		data.cvs.filter((cv) => !cv.parent_cv_id && !cv.target_company && !cv.target_role)
	);
	const tailoredCVs = $derived(
		data.cvs.filter((cv) => Boolean(cv.parent_cv_id || cv.target_company || cv.target_role))
	);
	const allSourceCVs = $derived(masterCVs.length > 0 ? masterCVs : data.cvs);

	const starterPrompts = [
		{
			label: 'Full-Stack Go + TypeScript',
			text: 'Build a sharp Senior Full-Stack Engineer CV. Highlight backend APIs in Go & PostgreSQL, modern TypeScript/SvelteKit frontends, low-latency architecture, and shipping end-to-end products.'
		},
		{
			label: 'AI & LangGraph Engineer',
			text: 'Create an AI Systems Engineer CV focused on LLM agents with LangGraph/Python, RAG pipelines with pgvector, streaming UX, and production reliability.'
		},
		{
			label: 'Founding Engineer / Startup',
			text: 'Build a Founding Engineer CV emphasizing 0-to-1 product shipping, wearing multiple hats across infra/backend/UI, rapid iteration, and scaling early user growth.'
		},
		{
			label: 'Growth & Product Marketing',
			text: 'Build a Startup Growth & Product Marketing CV highlighting GTM launches, DevRel, developer community building, SEO, and measurable funnel conversion.'
		}
	];

	function tailoredCountFor(masterId: string): number {
		return tailoredCVs.filter((c) => c.parent_cv_id === masterId).length;
	}

	function parentTitleFor(parentId?: string | null): string | null {
		if (!parentId) return null;
		return data.cvs.find((c) => c.id === parentId)?.title ?? null;
	}

	function openTailorFor(masterId?: string) {
		if (allSourceCVs.length === 0) {
			showAIBuilder = true;
			return;
		}
		tailorMasterId = masterId || allSourceCVs[0].id;
		tailorModalOpen = true;
	}

	async function runAIGenerate() {
		if (aiPrompt.trim().length < 10) {
			aiError = 'Tell the AI a little about your background, stack, or paste resume notes (at least 10 characters).';
			return;
		}
		generatingAI = true;
		aiError = null;
		try {
			const res = await fetch('/api/resumes/ai/generate', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					instruction: aiPrompt.trim(),
					title: aiTitle.trim(),
					template: aiTemplate,
					use_profile: useProfile
				})
			});
			const body = (await res.json()) as { cv?: CV; error?: string };
			if (!res.ok || !body.cv) {
				aiError = body.error ?? 'AI CV generation failed.';
				return;
			}
			await goto(`/cv/${body.cv.id}`);
		} catch (err) {
			aiError = err instanceof Error ? err.message : 'Network error';
		} finally {
			generatingAI = false;
		}
	}

	async function deleteCV(cv: CV) {
		if (deletingId) return;
		if (!confirm(`Delete "${cv.title}" permanently?`)) return;
		deletingId = cv.id;
		try {
			const res = await fetch(`/api/resumes/${encodeURIComponent(cv.id)}`, { method: 'DELETE' });
			if (res.ok) {
				await invalidateAll();
			}
		} finally {
			deletingId = null;
		}
	}

	async function copyShareUrl(slug: string) {
		try {
			const url = `${window.location.origin}/cv/s/${slug}`;
			await navigator.clipboard.writeText(url);
			copiedSlug = slug;
			setTimeout(() => {
				if (copiedSlug === slug) copiedSlug = null;
			}, 2000);
		} catch {
			// Ignore clipboard errors
		}
	}
</script>

<svelte:head>
	<title>AI CV Studio — DevHub</title>
</svelte:head>

<div class="relative">
	<div
		aria-hidden="true"
		class="page-glow pointer-events-none absolute inset-x-0 top-0 h-72 [mask-image:linear-gradient(to_bottom,black,transparent)]"
	></div>

	<div class="relative mx-auto max-w-5xl px-4 pb-16 pt-8 sm:px-6">
		<!-- Editorial Masthead -->
		<header class="flex flex-col justify-between gap-5 sm:flex-row sm:items-end">
			<div>
				<div class="flex items-center gap-2 font-mono text-[11px] uppercase tracking-[0.14em] text-zinc-500">
					<span class="h-1.5 w-1.5 rounded-full bg-emerald-400"></span>
					<span>AI CV Studio</span>
					<span class="text-zinc-700">/</span>
					<span>Master + Per-Job Tailoring</span>
				</div>
				<h1 class="mt-2 text-2xl font-bold tracking-[-0.03em] text-zinc-50 sm:text-[34px] sm:leading-tight">
					Build once. Tailor for every job in seconds.
				</h1>
				<p class="mt-1.5 max-w-2xl text-sm text-zinc-400">
					Tell AI to craft your Master CV (or build it yourself), then drop any job posting URL or paste the JD to generate a personalized, ATS-ready CV for each role.
				</p>
			</div>

			<div class="flex flex-wrap items-center gap-2.5">
				<button
					type="button"
					onclick={() => (showAIBuilder = !showAIBuilder)}
					aria-expanded={showAIBuilder}
					class="inline-flex min-h-[42px] items-center justify-center gap-2 rounded-xl border border-white/[0.12] bg-zinc-900/90 px-4 py-2 text-xs font-semibold text-zinc-100 transition hover:border-emerald-500/45 hover:text-emerald-200"
				>
					<Wand2 class="h-4 w-4 text-emerald-400" aria-hidden="true" />
					<span>{showAIBuilder ? 'Hide AI Builder' : 'Tell AI to Build CV'}</span>
				</button>

				<button
					type="button"
					onclick={() => openTailorFor()}
					class="inline-flex min-h-[42px] items-center justify-center gap-2 rounded-xl bg-gradient-to-b from-emerald-400 to-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 shadow-[0_10px_24px_-8px_rgba(16,185,129,0.7)] transition hover:brightness-105"
				>
					<Target class="h-4 w-4" aria-hidden="true" />
					<span>Tailor for a Job</span>
				</button>
			</div>
		</header>

		{#if form?.error || data.loadError}
			<div
				role="alert"
				class="mt-6 rounded-xl border border-rose-500/35 bg-rose-500/10 px-4 py-3 text-sm text-rose-200"
			>
				{form?.error ?? data.loadError}
			</div>
		{/if}

		<!-- Conversational "Tell AI to Build Your CV" Studio Panel -->
		{#if showAIBuilder || data.cvs.length === 0}
			<section class="mt-6 overflow-hidden rounded-2xl border border-emerald-500/35 bg-gradient-to-b from-emerald-950/25 via-zinc-950/90 to-zinc-950 p-5 shadow-[0_20px_50px_-20px_rgba(16,185,129,0.2)] sm:p-6">
				<div class="flex flex-wrap items-start justify-between gap-3">
					<div>
						<div class="flex items-center gap-2 text-sm font-semibold text-emerald-300">
							<Sparkles class="h-4 w-4" aria-hidden="true" />
							<span>Tell or Talk to AI to Build Your Master CV</span>
						</div>
						<p class="mt-1 text-xs leading-relaxed text-zinc-400">
							Type or click <strong class="text-zinc-200">Talk to AI</strong> to speak about your roles, projects, and achievements — or paste an old resume. LangGraph builds a complete structured CV you can tailor to every job.
						</p>
					</div>
					<VoiceInputButton
						bind:value={aiPrompt}
						label="Talk to AI"
						disabled={generatingAI}
						onVoiceError={(msg) => (aiError = msg)}
					/>
				</div>

				<!-- Starter prompt chips -->
				<div class="mt-3.5 flex flex-wrap gap-1.5">
					{#each starterPrompts as preset (preset.label)}
						<button
							type="button"
							onclick={() => (aiPrompt = preset.text)}
							class="rounded-full border border-white/[0.09] bg-zinc-900/90 px-3 py-1 text-[11px] font-medium text-zinc-300 transition hover:border-emerald-500/45 hover:bg-emerald-500/10 hover:text-emerald-200"
						>
							+ {preset.label}
						</button>
					{/each}
				</div>

				{#if aiError}
					<p
						role="alert"
						class="mt-3 rounded-xl border border-rose-500/35 bg-rose-500/10 px-3.5 py-2 text-xs text-rose-200"
					>
						{aiError}
					</p>
				{/if}

				<div class="mt-4 space-y-3">
					<textarea
						rows="5"
						bind:value={aiPrompt}
						aria-label="Tell AI about your experience or paste resume notes"
						placeholder="Example: I'm a Senior Go & SvelteKit engineer with 4 years of experience. At Acme (2022-Present) I built a real-time payments API handling 15k RPS, cut p99 latency by 45%, and mentored 3 engineers. Include my DevHub startup projects and focus on distributed systems..."
						class="field-input text-xs leading-relaxed"
					></textarea>

					<div class="grid gap-3 sm:grid-cols-3">
						<input
							type="text"
							bind:value={aiTitle}
							aria-label="Master CV Title"
							placeholder="CV Title (optional — AI names it automatically)"
							class="field-input text-xs sm:col-span-2"
						/>
						<select bind:value={aiTemplate} aria-label="CV template" class="field-input text-xs">
							<option value="classic">Classic ATS Template</option>
							<option value="modern">Modern Engineer Template</option>
						</select>
					</div>

					<div class="flex flex-wrap items-center justify-between gap-3 pt-1">
						<label class="inline-flex cursor-pointer items-center gap-2 text-xs text-zinc-300">
							<input
								type="checkbox"
								bind:checked={useProfile}
								class="h-4 w-4 rounded border-zinc-700 bg-zinc-900 accent-emerald-500"
							/>
							<span>Include my DevHub profile, stack &amp; shipped projects</span>
						</label>

						<div class="flex items-center gap-2">
							{#if data.cvs.length > 0}
								<button
									type="button"
									onclick={() => (showAIBuilder = false)}
									class="inline-flex min-h-[38px] items-center rounded-xl border border-white/10 px-3.5 py-1.5 text-xs font-medium text-zinc-300 transition hover:bg-zinc-800"
								>
									Cancel
								</button>
							{/if}
							<button
								type="button"
								disabled={generatingAI}
								onclick={runAIGenerate}
								class="inline-flex min-h-[40px] items-center gap-2 rounded-xl bg-emerald-500 px-5 py-2 text-xs font-semibold text-zinc-950 shadow-[0_8px_22px_-8px_rgba(16,185,129,0.65)] transition hover:bg-emerald-400 disabled:opacity-60"
							>
								{#if generatingAI}
									<Loader2 class="h-3.5 w-3.5 animate-spin" aria-hidden="true" />
									<span>Building CV with AI…</span>
								{:else}
									<Sparkles class="h-3.5 w-3.5" aria-hidden="true" />
									<span>Generate Master CV</span>
								{/if}
							</button>
						</div>
					</div>
				</div>
			</section>
		{/if}

		<!-- Quick Manual Create Bar -->
		<form
			method="POST"
			action="?/create"
			class="surface-card mt-6 flex flex-col gap-3 p-4 sm:flex-row sm:items-center"
		>
			<input
				name="title"
				type="text"
				aria-label="New manual CV title"
				placeholder="Or create a manual CV (e.g. Master Software Engineer CV)"
				class="field-input flex-1 text-xs"
			/>
			<select name="template" aria-label="CV template" class="field-input text-xs sm:w-48">
				<option value="classic">Classic ATS Template</option>
				<option value="modern">Modern Engineer Template</option>
			</select>
			<button
				type="submit"
				class="inline-flex min-h-[40px] shrink-0 items-center justify-center gap-1.5 rounded-xl border border-white/[0.12] bg-zinc-900 px-4 py-2 text-xs font-semibold text-zinc-100 transition hover:border-emerald-500/40 hover:bg-zinc-800"
			>
				<Plus class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
				<span>Create Blank CV</span>
			</button>
		</form>

		<!-- Job-Tailored CVs Section (Personalized Per Role) -->
		{#if tailoredCVs.length > 0}
			<section aria-label="Job-tailored CVs" class="mt-9">
				<div class="mb-4 flex flex-wrap items-center justify-between gap-2">
					<div class="flex items-center gap-2">
						<Target class="h-4 w-4 text-emerald-400" aria-hidden="true" />
						<h2 class="text-sm font-bold uppercase tracking-wider text-zinc-200">
							Personalized Job CVs
						</h2>
						<span class="rounded-full border border-emerald-500/30 bg-emerald-500/12 px-2 py-0.5 font-mono text-[11px] font-semibold text-emerald-300">
							{tailoredCVs.length}
						</span>
					</div>
					<button
						type="button"
						onclick={() => openTailorFor()}
						class="inline-flex items-center gap-1 text-xs font-semibold text-emerald-400 transition hover:text-emerald-300"
					>
						<Plus class="h-3.5 w-3.5" aria-hidden="true" />
						Tailor for another job
					</button>
				</div>

				<div class="grid gap-4 sm:grid-cols-2">
					{#each tailoredCVs as cv (cv.id)}
						<article class="surface-card-interactive flex flex-col justify-between border-emerald-500/20 p-5 sm:p-6">
							<div>
								<div class="flex items-start justify-between gap-3">
									<div class="min-w-0">
										<div class="flex flex-wrap items-center gap-1.5">
											{#if cv.target_company}
												<span class="inline-flex items-center gap-1 rounded-md border border-sky-500/35 bg-sky-500/12 px-2 py-0.5 font-mono text-[10px] font-semibold text-sky-300">
													<Briefcase class="h-2.5 w-2.5" aria-hidden="true" />
													{cv.target_company}
												</span>
											{/if}
											{#if cv.match_score !== null && cv.match_score !== undefined}
												<span
													class="rounded-md border px-2 py-0.5 font-mono text-[10px] font-bold tabular-nums {cv.match_score >=
													80
														? 'border-emerald-500/40 bg-emerald-500/15 text-emerald-300'
														: 'border-amber-500/40 bg-amber-500/15 text-amber-300'}"
												>
													{cv.match_score}% ATS Match
												</span>
											{/if}
										</div>
										<h3 class="mt-2 truncate text-base font-bold tracking-[-0.01em] text-zinc-50">
											{cv.title}
										</h3>
										<p class="mt-0.5 font-mono text-[11px] text-zinc-500">
											{cv.template} &middot; {new Date(cv.updated_at).toLocaleDateString()}
											{#if parentTitleFor(cv.parent_cv_id)}
												&middot; from {parentTitleFor(cv.parent_cv_id)}
											{/if}
										</p>
									</div>

									<button
										type="button"
										disabled={deletingId === cv.id}
										onclick={() => deleteCV(cv)}
										aria-label={`Delete ${cv.title}`}
										class="rounded-lg p-1.5 text-zinc-500 transition hover:bg-rose-500/10 hover:text-rose-300 disabled:opacity-40"
									>
										<Trash2 class="h-3.5 w-3.5" aria-hidden="true" />
									</button>
								</div>

								{#if cv.content.summary}
									<p class="mt-3 line-clamp-2 text-xs leading-relaxed text-zinc-400">
										{cv.content.summary}
									</p>
								{/if}

								{#if cv.tailor_summary?.matched_skills && cv.tailor_summary.matched_skills.length > 0}
									<div class="mt-3 flex flex-wrap gap-1.5">
										{#each cv.tailor_summary.matched_skills.slice(0, 5) as sk}
											<span class="rounded-md border border-emerald-500/25 bg-emerald-500/10 px-2 py-0.5 font-mono text-[10px] text-emerald-300">
												{sk}
											</span>
										{/each}
									</div>
								{/if}
							</div>

							<div class="mt-5 flex flex-wrap items-center justify-between gap-2 border-t border-white/[0.06] pt-4">
								<a
									href={`/cv/${cv.id}`}
									class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl bg-zinc-100 px-3.5 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-white"
								>
									<FileText class="h-3.5 w-3.5" aria-hidden="true" />
									Open &amp; Export PDF
								</a>

								<div class="flex items-center gap-1.5">
									{#if cv.job_url}
										<a
											href={cv.job_url}
											target="_blank"
											rel="noopener noreferrer"
											class="inline-flex min-h-[34px] items-center gap-1 rounded-xl border border-white/[0.08] bg-zinc-950 px-2.5 py-1 text-xs text-zinc-300 transition hover:border-white/20 hover:text-zinc-100"
										>
											Job Post
											<ExternalLink class="h-3 w-3" aria-hidden="true" />
										</a>
									{/if}
									{#if cv.is_public}
										<button
											type="button"
											onclick={() => copyShareUrl(cv.share_slug)}
											aria-label="Copy public CV link"
											class="inline-flex min-h-[34px] items-center gap-1 rounded-xl border border-white/[0.08] bg-zinc-950 px-2.5 py-1 text-xs text-zinc-300 transition hover:border-white/20 hover:text-zinc-100"
										>
											{#if copiedSlug === cv.share_slug}
												<Check class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
												<span class="text-emerald-300">Copied</span>
											{:else}
												<Copy class="h-3.5 w-3.5" aria-hidden="true" />
											{/if}
										</button>
									{/if}
								</div>
							</div>
						</article>
					{/each}
				</div>
			</section>
		{/if}

		<!-- Master CVs Section -->
		<section aria-label="Master CVs" class="mt-9">
			<div class="mb-4 flex items-center justify-between gap-2">
				<div class="flex items-center gap-2">
					<Layers class="h-4 w-4 text-zinc-400" aria-hidden="true" />
					<h2 class="text-sm font-bold uppercase tracking-wider text-zinc-200">
						Master CVs
					</h2>
					<span class="rounded-full bg-zinc-800 px-2 py-0.5 font-mono text-[11px] text-zinc-400">
						{masterCVs.length}
					</span>
				</div>
			</div>

			<div class="grid gap-4 sm:grid-cols-2">
				{#if masterCVs.length === 0}
					<div class="surface-card col-span-full p-10 text-center">
						<div class="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl border border-white/[0.08] bg-zinc-900 text-zinc-500">
							<FileText class="h-6 w-6" aria-hidden="true" />
						</div>
						<h3 class="mt-4 text-base font-semibold text-zinc-100">Create your first Master CV</h3>
						<p class="mx-auto mt-1.5 max-w-md text-xs leading-relaxed text-zinc-400">
							Use the AI Builder above to generate a complete Master CV from plain English, then tailor unlimited personalized versions for every job you apply to.
						</p>
					</div>
				{:else}
					{#each masterCVs as cv (cv.id)}
						<article class="surface-card-interactive flex flex-col justify-between p-5 sm:p-6">
							<div>
								<div class="flex items-start justify-between gap-3">
									<div class="min-w-0">
										<h3 class="truncate text-base font-bold tracking-[-0.01em] text-zinc-50">
											{cv.title}
										</h3>
										<p class="mt-1 font-mono text-[11px] text-zinc-500">
											{cv.template} &middot; updated {new Date(cv.updated_at).toLocaleDateString()}
											{#if tailoredCountFor(cv.id) > 0}
												&middot;
												<span class="text-emerald-400">
													{tailoredCountFor(cv.id)} tailored {tailoredCountFor(cv.id) === 1 ? 'job' : 'jobs'}
												</span>
											{/if}
										</p>
									</div>
									<span
										class="inline-flex shrink-0 items-center gap-1 rounded-full border px-2.5 py-0.5 text-[11px] font-medium {cv.is_public
											? 'border-emerald-500/35 bg-emerald-500/10 text-emerald-300'
											: 'border-white/10 bg-zinc-900 text-zinc-400'}"
									>
										{#if cv.is_public}
											<Globe class="h-3 w-3" aria-hidden="true" />
											Public
										{:else}
											<Lock class="h-3 w-3" aria-hidden="true" />
											Private
										{/if}
									</span>
								</div>

								{#if cv.content.summary}
									<p class="mt-3 line-clamp-2 text-xs leading-relaxed text-zinc-400">
										{cv.content.summary}
									</p>
								{/if}

								{#if cv.content.skills.length > 0}
									<div class="mt-3.5 flex flex-wrap gap-1.5">
										{#each cv.content.skills.slice(0, 6) as sk}
											<span class="rounded-md border border-white/[0.07] bg-zinc-950 px-2 py-0.5 font-mono text-[10px] text-zinc-400">
												{sk}
											</span>
										{/each}
										{#if cv.content.skills.length > 6}
											<span class="font-mono text-[10px] text-zinc-500">
												+{cv.content.skills.length - 6}
											</span>
										{/if}
									</div>
								{/if}
							</div>

							<div class="mt-5 flex flex-wrap items-center justify-between gap-2 border-t border-white/[0.06] pt-4">
								<div class="flex flex-wrap items-center gap-2">
									<a
										href={`/cv/${cv.id}`}
										class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl bg-zinc-100 px-3.5 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-white"
									>
										<FileText class="h-3.5 w-3.5" aria-hidden="true" />
										Edit Master
									</a>
									<button
										type="button"
										onclick={() => openTailorFor(cv.id)}
										class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl border border-emerald-500/40 bg-emerald-500/12 px-3.5 py-1.5 text-xs font-semibold text-emerald-200 transition hover:bg-emerald-500/20"
									>
										<Target class="h-3.5 w-3.5" aria-hidden="true" />
										Tailor for Job
									</button>
								</div>

								{#if cv.is_public}
									<div class="flex items-center gap-1.5">
										<button
											type="button"
											onclick={() => copyShareUrl(cv.share_slug)}
											aria-label="Copy public CV link"
											class="inline-flex min-h-[34px] items-center gap-1 rounded-xl border border-white/[0.08] bg-zinc-950 px-2.5 py-1 text-xs text-zinc-300 transition hover:border-white/20 hover:text-zinc-100"
										>
											{#if copiedSlug === cv.share_slug}
												<Check class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
												<span class="text-emerald-300">Copied</span>
											{:else}
												<Copy class="h-3.5 w-3.5" aria-hidden="true" />
											{/if}
										</button>
										<a
											href={`/cv/s/${cv.share_slug}`}
											class="inline-flex min-h-[34px] items-center gap-1 rounded-xl border border-emerald-500/30 bg-emerald-500/10 px-2.5 py-1 text-xs font-medium text-emerald-300 transition hover:bg-emerald-500/20"
										>
											View
											<ArrowUpRight class="h-3 w-3" aria-hidden="true" />
										</a>
									</div>
								{/if}
							</div>
						</article>
					{/each}
				{/if}
			</div>
		</section>
	</div>
</div>

<TailorJobModal
	bind:open={tailorModalOpen}
	masterCVs={allSourceCVs}
	initialMasterId={tailorMasterId}
/>
