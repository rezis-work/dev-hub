<script lang="ts">
	import { enhance } from '$app/forms';
	import type { ActionData, PageData } from './$types';
	import ImageUploader from '$lib/components/ImageUploader.svelte';
	import { PROJECT_STAGE_META, type ProjectStage } from '$lib/types';
	import { ArrowLeft, Plus, Save, Users, X } from '@lucide/svelte';

	let { data, form }: { data: PageData; form: ActionData } = $props();

	let saving = $state(false);
	let stage = $state<ProjectStage>('building');
	let lookingForCofounder = $state(false);
	let coverImageUrl = $state('');
	let techStack = $state<string[]>([]);
	let techInput = $state('');
	let openRoles = $state<string[]>([]);
	let roleInput = $state('');

	$effect(() => {
		stage = data.project.stage;
		lookingForCofounder = data.project.looking_for_cofounder;
		coverImageUrl = data.project.cover_image_url ?? '';
		techStack = [...(data.project.tech_stack ?? [])];
		openRoles = [...(data.project.open_roles ?? [])];
	});

	const stageOptions = Object.entries(PROJECT_STAGE_META) as [
		ProjectStage,
		(typeof PROJECT_STAGE_META)[ProjectStage]
	][];

	function addTech() {
		const v = techInput.trim();
		if (v && !techStack.some((t) => t.toLowerCase() === v.toLowerCase()) && techStack.length < 15) {
			techStack = [...techStack, v];
		}
		techInput = '';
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
	<title>Edit {data.project.title} — DevHub</title>
</svelte:head>

<div class="mx-auto max-w-3xl px-4 py-10 sm:px-6">
	<a
		href={`/projects/${data.project.slug}`}
		class="inline-flex items-center gap-1.5 text-xs font-medium text-zinc-400 hover:text-zinc-100"
	>
		<ArrowLeft class="h-3.5 w-3.5" />
		Back to {data.project.title}
	</a>

	<h1 class="mt-4 text-2xl font-bold tracking-tight text-zinc-50">Edit Project / Startup</h1>

	{#if form?.error}
		<div
			class="mt-5 rounded-xl border border-rose-500/30 bg-rose-500/10 px-4 py-3 text-sm text-rose-200"
		>
			{form.error}
		</div>
	{/if}

	<form
		method="POST"
		class="mt-6 space-y-6 rounded-2xl border border-zinc-800 bg-zinc-900/50 p-6 sm:p-8"
		{@attach (formEl) =>
			enhance(formEl, () => {
				saving = true;
				return async ({ update }) => {
					saving = false;
					await update();
				};
			}).destroy}
	>
		<ImageUploader
			bind:value={coverImageUrl}
			name="coverImageUrl"
			kind="project_cover"
			variant="cover"
			label="Project / Startup Cover Image"
		/>

		<div class="space-y-4">
			<div>
				<label for="title" class="block text-xs font-medium text-zinc-300">Project title *</label>
				<input
					id="title"
					name="title"
					type="text"
					required
					maxlength="100"
					value={data.project.title}
					class="mt-1.5 w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 outline-none focus:border-emerald-500/60"
				/>
			</div>

			<div>
				<label for="tagline" class="block text-xs font-medium text-zinc-300">One-line pitch *</label>
				<input
					id="tagline"
					name="tagline"
					type="text"
					required
					maxlength="160"
					value={data.project.tagline}
					class="mt-1.5 w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 outline-none focus:border-emerald-500/60"
				/>
			</div>

			<div>
				<span class="block text-xs font-medium text-zinc-300">Project stage</span>
				<div class="mt-2 grid grid-cols-2 gap-2 sm:grid-cols-4">
					{#each stageOptions as [value, meta]}
						<label
							class="flex cursor-pointer items-center justify-center rounded-xl border px-3 py-2.5 text-xs font-semibold transition {stage ===
							value
								? 'border-emerald-500/60 bg-emerald-500/15 text-emerald-200'
								: 'border-zinc-800 bg-zinc-950 text-zinc-400 hover:border-zinc-700'}"
						>
							<input type="radio" name="stage" {value} bind:group={stage} class="sr-only" />
							{meta.label}
						</label>
					{/each}
				</div>
			</div>

			<div>
				<label for="description" class="block text-xs font-medium text-zinc-300">Description</label>
				<textarea
					id="description"
					name="description"
					rows="6"
					maxlength="12000"
					class="mt-1.5 w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 outline-none focus:border-emerald-500/60"
				>{data.project.description}</textarea>
			</div>
		</div>

		<div class="space-y-3 rounded-xl border border-emerald-500/25 bg-emerald-950/15 p-4">
			<label class="flex cursor-pointer items-center gap-2.5 text-sm font-semibold text-emerald-200">
				<input
					type="checkbox"
					name="lookingForCofounder"
					bind:checked={lookingForCofounder}
					class="h-4 w-4 accent-emerald-500"
				/>
				<Users class="h-4 w-4 text-emerald-400" />
				<span>Looking for a Co-Founder or early collaborators</span>
			</label>

			<div>
				<input type="hidden" name="openRolesCsv" value={openRoles.join(',')} />
				<div class="flex gap-2">
					<input
						type="text"
						bind:value={roleInput}
						onkeydown={(e) => {
							if (e.key === 'Enter' || e.key === ',') {
								e.preventDefault();
								addRole();
							}
						}}
						placeholder="Add open role..."
						class="flex-1 rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-1.5 text-xs text-zinc-100 outline-none focus:border-emerald-500/60"
					/>
					<button
						type="button"
						onclick={addRole}
						class="inline-flex items-center gap-1 rounded-lg border border-zinc-700 bg-zinc-800 px-3 py-1.5 text-xs text-zinc-100 hover:bg-zinc-700"
					>
						<Plus class="h-3.5 w-3.5" />
						Add
					</button>
				</div>
				{#if openRoles.length > 0}
					<div class="mt-2.5 flex flex-wrap gap-1.5">
						{#each openRoles as role}
							<span
								class="inline-flex items-center gap-1 rounded-full border border-emerald-500/35 bg-emerald-500/15 px-2.5 py-0.5 text-xs text-emerald-200"
							>
								{role}
								<button
									type="button"
									onclick={() => (openRoles = openRoles.filter((r) => r !== role))}
									class="hover:text-rose-300"
								>
									<X class="h-3 w-3" />
								</button>
							</span>
						{/each}
					</div>
				{/if}
			</div>
		</div>

		<div>
			<span class="block text-xs font-medium text-zinc-300">Tech stack tags</span>
			<input type="hidden" name="techStackCsv" value={techStack.join(',')} />
			<div class="mt-1.5 flex gap-2">
				<input
					type="text"
					bind:value={techInput}
					onkeydown={(e) => {
						if (e.key === 'Enter' || e.key === ',') {
							e.preventDefault();
							addTech();
						}
					}}
					placeholder="Add tag + Enter"
					class="flex-1 rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-xs text-zinc-100 outline-none focus:border-emerald-500/60"
				/>
				<button
					type="button"
					onclick={addTech}
					class="rounded-lg border border-zinc-700 bg-zinc-800 px-3 py-2 text-xs text-zinc-200 hover:bg-zinc-700"
				>
					Add
				</button>
			</div>
			{#if techStack.length > 0}
				<div class="mt-2.5 flex flex-wrap gap-1.5">
					{#each techStack as tag}
						<span
							class="inline-flex items-center gap-1 rounded-full border border-zinc-700 bg-zinc-950 px-2.5 py-0.5 font-mono text-xs text-zinc-200"
						>
							#{tag}
							<button
								type="button"
								onclick={() => (techStack = techStack.filter((t) => t !== tag))}
								class="text-zinc-500 hover:text-rose-300"
							>
								<X class="h-3 w-3" />
							</button>
						</span>
					{/each}
				</div>
			{/if}
		</div>

		<div class="grid gap-4 border-t border-zinc-800 pt-5 sm:grid-cols-2">
			<div>
				<label for="repoUrl" class="block text-xs font-medium text-zinc-300">GitHub / Repo URL</label>
				<input
					id="repoUrl"
					name="repoUrl"
					type="url"
					value={data.project.repo_url}
					class="mt-1.5 w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-xs text-zinc-100 outline-none focus:border-emerald-500/60"
				/>
			</div>
			<div>
				<label for="demoUrl" class="block text-xs font-medium text-zinc-300">Live Demo URL</label>
				<input
					id="demoUrl"
					name="demoUrl"
					type="url"
					value={data.project.demo_url}
					class="mt-1.5 w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-xs text-zinc-100 outline-none focus:border-emerald-500/60"
				/>
			</div>
		</div>

		<div class="flex justify-end pt-2">
			<button
				type="submit"
				disabled={saving}
				class="inline-flex items-center gap-2 rounded-lg bg-emerald-500 px-5 py-2.5 text-sm font-semibold text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-60"
			>
				<Save class="h-4 w-4" />
				<span>{saving ? 'Saving...' : 'Save changes'}</span>
			</button>
		</div>
	</form>
</div>
