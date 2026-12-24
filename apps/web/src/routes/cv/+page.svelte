<script lang="ts">
	import { goto } from '$app/navigation';
	import type { ActionData, PageData } from './$types';
	import {
		ExternalLink,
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
</script>

<svelte:head>
	<title>CV Studio — DevHub</title>
</svelte:head>

<div class="mx-auto max-w-5xl px-4 py-10 sm:px-6">
	<div class="flex flex-wrap items-start justify-between gap-4">
		<div>
			<h1 class="text-2xl font-bold tracking-tight text-zinc-50">AI CV Studio</h1>
			<p class="mt-1 text-sm text-zinc-400">
				Build ATS-friendly engineering CVs, enhance bullets with LangGraph, tailor to job descriptions, and export clean PDFs.
			</p>
		</div>

		<button
			type="button"
			onclick={() => (showBootstrap = !showBootstrap)}
			class="inline-flex items-center gap-2 rounded-lg border border-emerald-500/40 bg-emerald-500/15 px-3.5 py-2 text-xs font-semibold text-emerald-200 transition hover:bg-emerald-500/25"
		>
			<Wand2 class="h-4 w-4" />
			<span>Import raw text with AI</span>
		</button>
	</div>

	{#if form?.error || data.loadError}
		<div
			class="mt-6 rounded-xl border border-rose-500/30 bg-rose-500/10 px-4 py-3 text-sm text-rose-200"
		>
			{form?.error ?? data.loadError}
		</div>
	{/if}

	{#if showBootstrap}
		<section class="mt-6 rounded-2xl border border-emerald-500/30 bg-zinc-900/70 p-6">
			<div class="flex items-center gap-2 text-sm font-semibold text-emerald-300">
				<Sparkles class="h-4 w-4" />
				<span>LangGraph CV Bootstrapper</span>
			</div>
			<p class="mt-1 text-xs text-zinc-400">
				Paste your existing resume text, LinkedIn summary, or bullet notes — our LangGraph pipeline will structure it into an editable engineering CV.
			</p>

			{#if importError}
				<p class="mt-3 rounded-lg border border-rose-500/30 bg-rose-500/10 px-3 py-2 text-xs text-rose-200">
					{importError}
				</p>
			{/if}

			<div class="mt-4 space-y-3">
				<input
					type="text"
					bind:value={importTitle}
					placeholder="CV Title (e.g. Staff Backend CV)"
					class="w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 outline-none focus:border-emerald-500/60"
				/>
				<textarea
					rows="6"
					bind:value={importText}
					placeholder="Paste raw resume text, projects, skills, and experience..."
					class="w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 font-mono text-xs text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60"
				></textarea>
				<div class="flex justify-end gap-2">
					<button
						type="button"
						onclick={() => (showBootstrap = false)}
						class="rounded-lg border border-zinc-800 px-3 py-1.5 text-xs text-zinc-300 hover:bg-zinc-800"
					>
						Cancel
					</button>
					<button
						type="button"
						disabled={importing}
						onclick={runBootstrap}
						class="inline-flex items-center gap-1.5 rounded-lg bg-emerald-500 px-4 py-1.5 text-xs font-semibold text-zinc-950 hover:bg-emerald-400 disabled:opacity-60"
					>
						<Sparkles class="h-3.5 w-3.5" />
						<span>{importing ? 'Structuring with AI...' : 'Generate CV'}</span>
					</button>
				</div>
			</div>
		</section>
	{/if}

	<!-- Quick create bar -->
	<form
		method="POST"
		action="?/create"
		class="mt-6 flex flex-wrap items-center gap-3 rounded-2xl border border-zinc-800 bg-zinc-900/50 p-4"
	>
		<input
			name="title"
			type="text"
			placeholder="New CV title (e.g. Founding Full-Stack Engineer CV)"
			class="min-w-[220px] flex-1 rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60"
		/>
		<select
			name="template"
			class="rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-xs text-zinc-200 outline-none focus:border-emerald-500/60"
		>
			<option value="classic">Classic ATS Template</option>
			<option value="modern">Modern Engineer Template</option>
		</select>
		<button
			type="submit"
			class="inline-flex items-center gap-1.5 rounded-lg bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
		>
			<Plus class="h-4 w-4" />
			<span>New CV</span>
		</button>
	</form>

	<!-- Existing CVs -->
	<section class="mt-8 grid gap-4 sm:grid-cols-2">
		{#if data.cvs.length === 0}
			<div
				class="col-span-full rounded-2xl border border-dashed border-zinc-800 bg-zinc-900/20 p-10 text-center"
			>
				<FileText class="mx-auto h-8 w-8 text-zinc-600" />
				<h2 class="mt-3 text-base font-semibold text-zinc-200">No CVs yet</h2>
				<p class="mt-1 text-xs text-zinc-400">
					Create your first CV above (pre-filled from your developer profile) or import raw text with AI.
				</p>
			</div>
		{:else}
			{#each data.cvs as cv}
				<div
					class="flex flex-col justify-between rounded-2xl border border-zinc-800 bg-zinc-900/50 p-5 transition hover:border-zinc-700"
				>
					<div>
						<div class="flex items-start justify-between gap-3">
							<h2 class="text-base font-semibold text-zinc-100">{cv.title}</h2>
							<span
								class="inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] {cv.is_public
									? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-300'
									: 'border-zinc-700 bg-zinc-800 text-zinc-400'}"
							>
								{#if cv.is_public}
									<Globe class="h-3 w-3" />
									Public
								{:else}
									<Lock class="h-3 w-3" />
									Private
								{/if}
							</span>
						</div>
						<p class="mt-1 font-mono text-xs text-zinc-500">
							template: {cv.template} &middot; updated {new Date(cv.updated_at).toLocaleDateString()}
						</p>
						{#if cv.content.summary}
							<p class="mt-3 line-clamp-2 text-xs text-zinc-400">{cv.content.summary}</p>
						{/if}
					</div>

					<div class="mt-5 flex items-center justify-between border-t border-zinc-800/80 pt-3">
						<a
							href={`/cv/${cv.id}`}
							class="inline-flex items-center gap-1.5 rounded-lg bg-zinc-100 px-3 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-white"
						>
							<FileText class="h-3.5 w-3.5" />
							Open in Studio
						</a>
						{#if cv.is_public}
							<a
								href={`/cv/s/${cv.share_slug}`}
								class="inline-flex items-center gap-1 text-xs text-emerald-400 hover:text-emerald-300"
							>
								Public link
								<ExternalLink class="h-3 w-3" />
							</a>
						{/if}
					</div>
				</div>
			{/each}
		{/if}
	</section>
</div>
