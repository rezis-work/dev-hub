<script lang="ts">
	import { enhance } from '$app/forms';
	import type { ActionData } from './$types';
	import ImageUploader from '$lib/components/ImageUploader.svelte';
	import { PROJECT_STAGE_META, type ProjectStage } from '$lib/types';
	import { ArrowLeft, Code2, Image, Layers, Plus, Rocket, Users, X } from '@lucide/svelte';

	let { form }: { form: ActionData } = $props();

	let submitting = $state(false);
	let title = $state('');
	let tagline = $state('');
	let stage = $state<ProjectStage>('building');
	let lookingForCofounder = $state(false);
	let coverImageUrl = $state('');

	let techStack = $state<string[]>(['Go', 'SvelteKit']);
	let techInput = $state('');
	const quickTags = ['TypeScript', 'Python', 'Rust', 'PostgreSQL', 'LangGraph', 'Docker', 'Redis'];

	let openRoles = $state<string[]>([]);
	let roleInput = $state('');

	const stageOptions = Object.entries(PROJECT_STAGE_META) as [
		ProjectStage,
		(typeof PROJECT_STAGE_META)[ProjectStage]
	][];

	function addTech(preset?: string) {
		const v = (preset ?? techInput).trim();
		if (v && !techStack.some((t) => t.toLowerCase() === v.toLowerCase()) && techStack.length < 15) {
			techStack = [...techStack, v];
		}
		if (!preset) techInput = '';
	}

	function addRole() {
		const v = roleInput.trim();
		if (v && !openRoles.some((r) => r.toLowerCase() === v.toLowerCase()) && openRoles.length < 10) {
			openRoles = [...openRoles, v];
		}
		roleInput = '';
	}
</script>

<svelte:head>
	<title>Ship a Project — DevHub</title>
</svelte:head>

<div class="relative">
	<div
		aria-hidden="true"
		class="page-glow pointer-events-none absolute inset-x-0 top-0 h-64 [mask-image:linear-gradient(to_bottom,black,transparent)]"
	></div>

	<div class="relative mx-auto max-w-3xl px-4 pb-14 pt-7 sm:px-6">
		<a
			href="/"
			class="inline-flex items-center gap-1.5 rounded-lg px-2 py-1 text-xs font-medium text-zinc-400 transition hover:bg-zinc-900 hover:text-zinc-100"
		>
			<ArrowLeft class="h-3.5 w-3.5" aria-hidden="true" />
			Back to Feed
		</a>

		<header class="mt-3">
			<div class="flex items-center gap-2 font-mono text-[11px] uppercase tracking-[0.14em] text-zinc-500">
				<span class="h-1.5 w-1.5 rounded-full bg-emerald-400"></span>
				<span>Publish</span>
				<span class="text-zinc-700">/</span>
				<span>New Project or Startup</span>
			</div>
			<h1 class="mt-2 text-2xl font-bold tracking-[-0.03em] text-zinc-50 sm:text-3xl">
				Ship to the DevHub feed.
			</h1>
			<p class="mt-1 text-sm text-zinc-400">
				Share your architecture, get sharp engineering feedback, or recruit a technical co-founder.
			</p>
		</header>

		{#if form?.error}
			<div
				role="alert"
				aria-live="assertive"
				class="mt-5 rounded-xl border border-rose-500/35 bg-rose-500/10 px-4 py-3 text-sm text-rose-200"
			>
				{form.error}
			</div>
		{/if}

		<form
			method="POST"
			class="mt-6 space-y-5"
			{@attach (formEl) =>
				enhance(formEl, () => {
					submitting = true;
					return async ({ update }) => {
						submitting = false;
						await update();
					};
				}).destroy}
		>
			<!-- Section 1: Core Pitch -->
			<section class="surface-card space-y-4 p-5 sm:p-7">
				<div class="flex items-center gap-2 border-b border-white/[0.06] pb-3">
					<Layers class="h-4 w-4 text-emerald-400" aria-hidden="true" />
					<h2 class="text-sm font-semibold text-zinc-100">Core Pitch &amp; Stage</h2>
				</div>

				<div>
					<div class="flex items-center justify-between">
						<label for="title" class="block text-xs font-medium text-zinc-200">Project title *</label>
						<span class="font-mono text-[10px] text-zinc-500">{title.length}/100</span>
					</div>
					<input
						id="title"
						name="title"
						type="text"
						required
						maxlength="100"
						bind:value={title}
						placeholder="e.g. TraceForge — Distributed Profiler for AI Agents"
						class="field-input mt-1.5"
					/>
				</div>

				<div>
					<div class="flex items-center justify-between">
						<label for="tagline" class="block text-xs font-medium text-zinc-200">One-line pitch *</label>
						<span class="font-mono text-[10px] text-zinc-500">{tagline.length}/160</span>
					</div>
					<input
						id="tagline"
						name="tagline"
						type="text"
						required
						maxlength="160"
						bind:value={tagline}
						placeholder="Sub-millisecond tracing for Go microservices + LangGraph workflows."
						class="field-input mt-1.5"
					/>
				</div>

				<div>
					<span class="block text-xs font-medium text-zinc-200">Project stage</span>
					<div class="mt-2 grid grid-cols-2 gap-2 sm:grid-cols-4">
						{#each stageOptions as [value, meta]}
							<label
								class="flex cursor-pointer items-center justify-center rounded-xl border px-3 py-2.5 text-xs font-semibold transition {stage ===
								value
									? 'border-emerald-500/55 bg-emerald-500/15 text-emerald-200 ring-1 ring-emerald-500/20'
									: 'border-white/[0.08] bg-zinc-950/80 text-zinc-400 hover:border-white/15 hover:text-zinc-200'}"
							>
								<input type="radio" name="stage" {value} bind:group={stage} class="sr-only" />
								{meta.label}
							</label>
						{/each}
					</div>
				</div>

				<div>
					<label for="description" class="block text-xs font-medium text-zinc-200">
						Problem, architecture &amp; progress
					</label>
					<textarea
						id="description"
						name="description"
						rows="6"
						maxlength="12000"
						placeholder="Explain what problem you're solving, how you built it, interesting engineering trade-offs, and what kind of feedback or collaborators you're looking for..."
						class="field-input mt-1.5"
					></textarea>
				</div>
			</section>

			<!-- Section 2: Co-Founder & Roles -->
			<section class="rounded-2xl border border-emerald-500/25 bg-emerald-950/15 p-5 sm:p-7 space-y-4">
				<label class="flex cursor-pointer items-center gap-2.5 text-sm font-semibold text-emerald-200">
					<input
						type="checkbox"
						name="lookingForCofounder"
						bind:checked={lookingForCofounder}
						class="h-4 w-4 accent-emerald-500"
					/>
					<Users class="h-4 w-4 text-emerald-400" aria-hidden="true" />
					<span>Looking for a Co-Founder or early collaborators</span>
				</label>

				<div>
					<input type="hidden" name="openRolesCsv" value={openRoles.join(',')} />
					<div class="flex gap-2">
						<input
							type="text"
							bind:value={roleInput}
							aria-label="Add open role"
							onkeydown={(e) => {
								if (e.key === 'Enter' || e.key === ',') {
									e.preventDefault();
									addRole();
								}
							}}
							placeholder="Add open role (e.g. Technical Co-Founder, Design Engineer)"
							class="field-input flex-1 text-xs"
						/>
						<button
							type="button"
							onclick={addRole}
							class="inline-flex min-h-[42px] shrink-0 items-center gap-1 rounded-xl border border-white/10 bg-zinc-800 px-3.5 py-2 text-xs font-medium text-zinc-100 transition hover:bg-zinc-700"
						>
							<Plus class="h-3.5 w-3.5" aria-hidden="true" />
							Add
						</button>
					</div>
					{#if openRoles.length > 0}
						<div class="mt-3 flex flex-wrap gap-2">
							{#each openRoles as role}
								<span
									class="inline-flex items-center gap-1.5 rounded-full border border-emerald-500/35 bg-emerald-500/15 px-3 py-1 text-xs text-emerald-200"
								>
									{role}
									<button
										type="button"
										aria-label={`Remove ${role}`}
										onclick={() => (openRoles = openRoles.filter((r) => r !== role))}
										class="rounded-full p-0.5 hover:text-rose-300"
									>
										<X class="h-3 w-3" aria-hidden="true" />
									</button>
								</span>
							{/each}
						</div>
					{/if}
				</div>
			</section>

			<!-- Section 3: Stack & Links -->
			<section class="surface-card space-y-5 p-5 sm:p-7">
				<div class="flex items-center gap-2 border-b border-white/[0.06] pb-3">
					<Code2 class="h-4 w-4 text-emerald-400" aria-hidden="true" />
					<h2 class="text-sm font-semibold text-zinc-100">Tech Stack &amp; Links</h2>
				</div>

				<div>
					<div class="flex items-center justify-between">
						<span class="block text-xs font-medium text-zinc-200">Tech stack tags</span>
						<span class="font-mono text-[10px] text-zinc-500">{techStack.length}/15</span>
					</div>
					<input type="hidden" name="techStackCsv" value={techStack.join(',')} />
					<div class="mt-1.5 flex gap-2">
						<input
							type="text"
							bind:value={techInput}
							aria-label="Add tech stack tag"
							onkeydown={(e) => {
								if (e.key === 'Enter' || e.key === ',') {
									e.preventDefault();
									addTech();
								}
							}}
							placeholder="Add tag (Go, SvelteKit, PostgreSQL...) + Enter"
							class="field-input flex-1 text-xs"
						/>
						<button
							type="button"
							onclick={() => addTech()}
							class="inline-flex min-h-[42px] shrink-0 items-center rounded-xl border border-white/10 bg-zinc-800 px-3.5 py-2 text-xs font-medium text-zinc-200 transition hover:bg-zinc-700"
						>
							Add
						</button>
					</div>

					<div class="mt-2 flex flex-wrap items-center gap-1.5">
						<span class="text-[11px] text-zinc-500">Quick add:</span>
						{#each quickTags as qt}
							{#if !techStack.some((t) => t.toLowerCase() === qt.toLowerCase())}
								<button
									type="button"
									onclick={() => addTech(qt)}
									class="rounded-md border border-white/[0.07] bg-zinc-950 px-2 py-0.5 font-mono text-[11px] text-zinc-400 transition hover:border-emerald-500/40 hover:text-emerald-300"
								>
									+ {qt}
								</button>
							{/if}
						{/each}
					</div>

					{#if techStack.length > 0}
						<div class="mt-3 flex flex-wrap gap-1.5">
							{#each techStack as tag}
								<span
									class="inline-flex items-center gap-1.5 rounded-full border border-white/10 bg-zinc-950 px-3 py-1 font-mono text-xs text-zinc-200"
								>
									#{tag}
									<button
										type="button"
										aria-label={`Remove ${tag}`}
										onclick={() => (techStack = techStack.filter((t) => t !== tag))}
										class="text-zinc-500 hover:text-rose-300"
									>
										<X class="h-3 w-3" aria-hidden="true" />
									</button>
								</span>
							{/each}
						</div>
					{/if}
				</div>

				<div class="grid gap-4 border-t border-white/[0.06] pt-5 sm:grid-cols-2">
					<div>
						<label for="repoUrl" class="block text-xs font-medium text-zinc-200">GitHub / Repo URL</label>
						<input
							id="repoUrl"
							name="repoUrl"
							type="url"
							placeholder="https://github.com/you/project"
							class="field-input mt-1.5"
						/>
					</div>
					<div>
						<label for="demoUrl" class="block text-xs font-medium text-zinc-200">Live Demo URL</label>
						<input
							id="demoUrl"
							name="demoUrl"
							type="url"
							placeholder="https://yourproject.dev"
							class="field-input mt-1.5"
						/>
					</div>
				</div>
			</section>

			<!-- Section 4: Cover Media -->
			<section class="surface-card space-y-4 p-5 sm:p-7">
				<div class="flex items-center gap-2 border-b border-white/[0.06] pb-3">
					<Image class="h-4 w-4 text-emerald-400" aria-hidden="true" />
					<h2 class="text-sm font-semibold text-zinc-100">Cover Image (Tigris CDN)</h2>
				</div>
				<ImageUploader
					bind:value={coverImageUrl}
					name="coverImageUrl"
					kind="project_cover"
					variant="cover"
					label="Project / Startup Cover Image (optional)"
				/>
			</section>

			<div class="flex items-center justify-end gap-3 pt-1">
				<a
					href="/"
					class="inline-flex min-h-[44px] items-center rounded-xl border border-white/[0.08] bg-zinc-900/70 px-4 py-2 text-xs font-medium text-zinc-300 transition hover:bg-zinc-800 hover:text-zinc-100"
				>
					Cancel
				</a>
				<button
					type="submit"
					disabled={submitting}
					class="inline-flex min-h-[44px] items-center gap-2 rounded-xl bg-emerald-500 px-6 py-2.5 text-sm font-semibold text-zinc-950 shadow-[0_8px_24px_-8px_rgba(16,185,129,0.55)] transition hover:bg-emerald-400 active:scale-[0.99] disabled:opacity-60"
				>
					<Rocket class="h-4 w-4" aria-hidden="true" />
					<span>{submitting ? 'Publishing...' : 'Publish to Feed'}</span>
				</button>
			</div>
		</form>
	</div>
</div>
