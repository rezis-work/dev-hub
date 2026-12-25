<script lang="ts">
	import { goto } from '$app/navigation';
	import type { ActionData, PageData } from './$types';
	import {
		ArrowUpRight,
		Check,
		Copy,
		FileText,
		Globe,
		Lock,
		Plus,
		Sparkles,
		Wand2
	} from '@lucide/svelte';

	let { data, form }: { data: PageData; form: ActionData } = $props();

	let showBootstrap = $state(false);
	let importTitle = $state('Imported Engineering CV');
	let importText = $state('');
	let importing = $state(false);
	let importError = $state<string | null>(null);
	let copiedSlug = $state<string | null>(null);

	async function runBootstrap() {
		if (importText.trim().length < 20) {
			importError = 'Paste at least 20 characters of your resume, LinkedIn bio, or career notes.';
			return;
		}
		importing = true;
		importError = null;
		try {
			const res = await fetch('/api/cvs/ai/bootstrap', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ title: importTitle, raw_text: importText })
			});
			const body = (await res.json()) as { cv?: { id: string }; error?: string };
			if (!res.ok || !body.cv) {
				importError = body.error ?? 'AI import failed.';
				return;
			}
			await goto(`/cv/${body.cv.id}`);
		} catch (err) {
			importError = err instanceof Error ? err.message : 'Network error';
		} finally {
			importing = false;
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

	<div class="relative mx-auto max-w-5xl px-4 pb-14 pt-8 sm:px-6">
		<header class="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
			<div>
				<div class="flex items-center gap-2 font-mono text-[11px] uppercase tracking-[0.14em] text-zinc-500">
					<span class="h-1.5 w-1.5 rounded-full bg-emerald-400"></span>
					<span>CV Studio</span>
					<span class="text-zinc-700">/</span>
					<span>LangGraph Powered</span>
				</div>
				<h1 class="mt-2 text-2xl font-bold tracking-[-0.03em] text-zinc-50 sm:text-[32px] sm:leading-tight">
					Engineering CVs built to pass technical screens.
				</h1>
				<p class="mt-1.5 max-w-2xl text-sm text-zinc-400">
					Quantify impact bullets with LangGraph, tailor to any job description, and export crisp ATS-ready PDFs.
				</p>
			</div>

			<button
				type="button"
				onclick={() => (showBootstrap = !showBootstrap)}
				aria-expanded={showBootstrap}
				class="inline-flex min-h-[42px] shrink-0 items-center justify-center gap-2 rounded-xl border border-emerald-500/40 bg-emerald-500/12 px-4 py-2 text-xs font-semibold text-emerald-200 transition hover:bg-emerald-500/20"
			>
				<Wand2 class="h-4 w-4" aria-hidden="true" />
				<span>{showBootstrap ? 'Close AI Importer' : 'Import raw text with AI'}</span>
			</button>
		</header>

		{#if form?.error || data.loadError}
			<div
				role="alert"
				class="mt-6 rounded-xl border border-rose-500/35 bg-rose-500/10 px-4 py-3 text-sm text-rose-200"
			>
				{form?.error ?? data.loadError}
			</div>
		{/if}

		{#if showBootstrap}
			<section class="mt-6 rounded-2xl border border-emerald-500/35 bg-emerald-950/15 p-5 sm:p-6">
				<div class="flex items-center gap-2 text-sm font-semibold text-emerald-300">
					<Sparkles class="h-4 w-4" aria-hidden="true" />
					<span>LangGraph CV Bootstrapper</span>
				</div>
				<p class="mt-1 text-xs leading-relaxed text-zinc-400">
					Paste your existing resume text, LinkedIn summary, or bullet notes — LangGraph structures it into an editable engineering CV.
				</p>

				{#if importError}
					<p
						role="alert"
						class="mt-3 rounded-xl border border-rose-500/35 bg-rose-500/10 px-3.5 py-2 text-xs text-rose-200"
					>
						{importError}
					</p>
				{/if}

				<div class="mt-4 space-y-3">
					<input
						type="text"
						bind:value={importTitle}
						aria-label="Imported CV Title"
						placeholder="CV Title (e.g. Staff Backend CV)"
						class="field-input"
					/>
					<textarea
						rows="6"
						bind:value={importText}
						aria-label="Raw resume text"
						placeholder="Paste raw resume text, projects, skills, and experience..."
						class="field-input font-mono text-xs"
					></textarea>
					<div class="flex justify-end gap-2">
						<button
							type="button"
							onclick={() => (showBootstrap = false)}
							class="inline-flex min-h-[38px] items-center rounded-xl border border-white/10 px-3.5 py-1.5 text-xs font-medium text-zinc-300 transition hover:bg-zinc-800"
						>
							Cancel
						</button>
						<button
							type="button"
							disabled={importing}
							onclick={runBootstrap}
							class="inline-flex min-h-[38px] items-center gap-1.5 rounded-xl bg-emerald-500 px-4 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-60"
						>
							<Sparkles class="h-3.5 w-3.5" aria-hidden="true" />
							<span>{importing ? 'Structuring with AI...' : 'Generate CV'}</span>
						</button>
					</div>
				</div>
			</section>
		{/if}

		<!-- Quick Create Studio Bar -->
		<form
			method="POST"
			action="?/create"
			class="surface-card mt-6 flex flex-col gap-3 p-4 sm:flex-row sm:items-center"
		>
			<input
				name="title"
				type="text"
				aria-label="New CV title"
				placeholder="New CV title (e.g. Founding Full-Stack Engineer CV)"
				class="field-input flex-1"
			/>
			<select name="template" aria-label="CV template" class="field-input sm:w-52">
				<option value="classic">Classic ATS Template</option>
				<option value="modern">Modern Engineer Template</option>
			</select>
			<button
				type="submit"
				class="inline-flex min-h-[42px] shrink-0 items-center justify-center gap-1.5 rounded-xl bg-emerald-500 px-5 py-2 text-xs font-semibold text-zinc-950 shadow-[0_6px_20px_-6px_rgba(16,185,129,0.5)] transition hover:bg-emerald-400"
			>
				<Plus class="h-4 w-4" aria-hidden="true" />
				<span>Create CV</span>
			</button>
		</form>

		<!-- Existing CVs -->
		<section class="mt-8 grid gap-4 sm:grid-cols-2">
			{#if data.cvs.length === 0}
				<div class="surface-card col-span-full p-12 text-center">
					<div class="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl border border-white/[0.08] bg-zinc-900 text-zinc-500">
						<FileText class="h-6 w-6" aria-hidden="true" />
					</div>
					<h2 class="mt-4 text-base font-semibold text-zinc-100">No CVs yet</h2>
					<p class="mx-auto mt-1.5 max-w-sm text-xs leading-relaxed text-zinc-400">
						Create your first CV above (auto-seeded from your developer profile) or import raw text with AI.
					</p>
				</div>
			{:else}
				{#each data.cvs as cv (cv.id)}
					<article class="surface-card-interactive flex flex-col justify-between p-5 sm:p-6">
						<div>
							<div class="flex items-start justify-between gap-3">
								<div class="min-w-0">
									<h2 class="truncate text-base font-bold tracking-[-0.01em] text-zinc-50">
										{cv.title}
									</h2>
									<p class="mt-1 font-mono text-[11px] text-zinc-500">
										{cv.template} &middot; updated {new Date(cv.updated_at).toLocaleDateString()}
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
									{#each cv.content.skills.slice(0, 5) as sk}
										<span class="rounded-md border border-white/[0.07] bg-zinc-950 px-2 py-0.5 font-mono text-[10px] text-zinc-400">
											{sk}
										</span>
									{/each}
									{#if cv.content.skills.length > 5}
										<span class="font-mono text-[10px] text-zinc-500">
											+{cv.content.skills.length - 5}
										</span>
									{/if}
								</div>
							{/if}
						</div>

						<div class="mt-5 flex flex-wrap items-center justify-between gap-2 border-t border-white/[0.06] pt-4">
							<a
								href={`/cv/${cv.id}`}
								class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl bg-zinc-100 px-3.5 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-white"
							>
								<FileText class="h-3.5 w-3.5" aria-hidden="true" />
								Open Studio
							</a>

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
											<span>Copy</span>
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
		</section>
	</div>
</div>
