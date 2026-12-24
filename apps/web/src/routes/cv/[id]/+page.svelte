<script lang="ts">
	import { goto } from '$app/navigation';
	import type { PageData } from './$types';
	import CVPreview from '$lib/components/CVPreview.svelte';
	import type {
		CVContent,
		CVTemplate,
		EnhanceBulletResponse,
		TailorCVResponse
	} from '$lib/types';
	import {
		ArrowLeft,
		Check,
		ExternalLink,
		Globe,
		Lock,
		Plus,
		Printer,
		Save,
		Sparkles,
		Target,
		Trash2,
		X
	} from '@lucide/svelte';

	let { data }: { data: PageData } = $props();

	let title = $state('');
	let template = $state<CVTemplate>('classic');
	let isPublic = $state(false);
	let shareSlug = $state('');
	let content = $state<CVContent>({
		full_name: '',
		title: '',
		email: '',
		location: '',
		website: '',
		github: '',
		linkedin: '',
		summary: '',
		skills: [],
		experience: [],
		projects: [],
		education: []
	});

	let activeTab = $state<'editor' | 'tailor'>('editor');
	let saving = $state(false);
	let savedToast = $state<string | null>(null);
	let errorToast = $state<string | null>(null);

	// Skill tag input
	let newSkill = $state('');

	// Inline LangGraph Bullet Enhancer state (keyed by `${expIdx}:${bulletIdx}`)
	let enhancingKey = $state<string | null>(null);
	let enhanceResultKey = $state<string | null>(null);
	let enhanceResult = $state<EnhanceBulletResponse | null>(null);

	// LangGraph JD Tailor state
	let targetRole = $state('');
	let jobDescription = $state('');
	let tailoring = $state(false);
	let tailorResult = $state<TailorCVResponse | null>(null);

	$effect(() => {
		const initial = data.cv;
		title = initial.title;
		template = initial.template;
		isPublic = initial.is_public;
		shareSlug = initial.share_slug;
		content = structuredClone(initial.content);
	});

	async function saveCV(note = '') {
		saving = true;
		errorToast = null;
		savedToast = null;
		try {
			const res = await fetch(`/api/cvs/${data.cv.id}`, {
				method: 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					title,
					template,
					is_public: isPublic,
					content,
					note
				})
			});
			const body = (await res.json()) as { error?: string };
			if (!res.ok) {
				errorToast = body.error ?? 'Failed to save CV';
				return;
			}
			savedToast = 'Saved';
			setTimeout(() => {
				if (savedToast === 'Saved') savedToast = null;
			}, 2500);
		} catch (err) {
			errorToast = err instanceof Error ? err.message : 'Save failed';
		} finally {
			saving = false;
		}
	}

	async function removeCV() {
		if (!confirm('Delete this CV permanently?')) return;
		const res = await fetch(`/api/cvs/${data.cv.id}`, { method: 'DELETE' });
		if (res.ok) {
			await goto('/cv');
		} else {
			errorToast = 'Could not delete CV';
		}
	}

	function addSkill() {
		const trimmed = newSkill.trim();
		if (!trimmed) return;
		if (!content.skills.some((s) => s.toLowerCase() === trimmed.toLowerCase())) {
			content.skills = [...content.skills, trimmed];
		}
		newSkill = '';
	}

	function removeSkill(target: string) {
		content.skills = content.skills.filter((s) => s !== target);
	}

	function addExperience() {
		content.experience = [
			...content.experience,
			{
				id: `exp-${Date.now()}`,
				company: '',
				role: '',
				location: '',
				start_date: '',
				end_date: 'Present',
				highlights: ['']
			}
		];
	}

	function removeExperience(idx: number) {
		content.experience = content.experience.filter((_, i) => i !== idx);
	}

	function addBullet(expIdx: number) {
		content.experience[expIdx].highlights = [...content.experience[expIdx].highlights, ''];
	}

	function removeBullet(expIdx: number, bulletIdx: number) {
		content.experience[expIdx].highlights = content.experience[expIdx].highlights.filter(
			(_, i) => i !== bulletIdx
		);
	}

	function addProject() {
		content.projects = [
			...content.projects,
			{ id: `proj-${Date.now()}`, name: '', url: '', tech: [], description: '' }
		];
	}

	function removeProject(idx: number) {
		content.projects = content.projects.filter((_, i) => i !== idx);
	}

	function addEducation() {
		content.education = [
			...content.education,
			{ id: `edu-${Date.now()}`, school: '', degree: '', period: '' }
		];
	}

	function removeEducation(idx: number) {
		content.education = content.education.filter((_, i) => i !== idx);
	}

	async function runEnhanceBullet(expIdx: number, bulletIdx: number) {
		const exp = content.experience[expIdx];
		const bullet = exp.highlights[bulletIdx]?.trim();
		if (!bullet || bullet.length < 3) {
			errorToast = 'Write a short draft bullet first, then click Enhance.';
			return;
		}
		const key = `${expIdx}:${bulletIdx}`;
		enhancingKey = key;
		errorToast = null;
		try {
			const res = await fetch(`/api/cvs/${data.cv.id}/ai/enhance-bullet`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					bullet,
					role: exp.role,
					company: exp.company,
					tech_stack: content.skills
				})
			});
			const body = (await res.json()) as EnhanceBulletResponse & { error?: string };
			if (!res.ok) {
				errorToast = body.error ?? 'AI bullet enhancement failed';
				return;
			}
			enhanceResultKey = key;
			enhanceResult = body;
		} catch (err) {
			errorToast = err instanceof Error ? err.message : 'AI service unreachable';
		} finally {
			enhancingKey = null;
		}
	}

	function applyBulletVariant(expIdx: number, bulletIdx: number, nextText: string) {
		content.experience[expIdx].highlights[bulletIdx] = nextText;
		enhanceResultKey = null;
		enhanceResult = null;
	}

	async function runTailor() {
		if (jobDescription.trim().length < 20) {
			errorToast = 'Paste at least 20 characters of the target job description.';
			return;
		}
		tailoring = true;
		errorToast = null;
		try {
			const res = await fetch(`/api/cvs/${data.cv.id}/ai/tailor`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					target_role: targetRole,
					job_description: jobDescription,
					content
				})
			});
			const body = (await res.json()) as TailorCVResponse & { error?: string };
			if (!res.ok) {
				errorToast = body.error ?? 'AI JD tailoring failed';
				return;
			}
			tailorResult = body;
		} catch (err) {
			errorToast = err instanceof Error ? err.message : 'AI service unreachable';
		} finally {
			tailoring = false;
		}
	}

	function applyTailoredSummary() {
		if (!tailorResult?.tailored_summary) return;
		content.summary = tailorResult.tailored_summary;
		savedToast = 'Applied tailored summary';
	}

	function applySuggestedBullet(original: string, suggested: string) {
		for (const exp of content.experience) {
			const idx = exp.highlights.findIndex((h) => h.trim() === original.trim());
			if (idx !== -1) {
				exp.highlights[idx] = suggested;
				savedToast = 'Applied tailored bullet';
				return;
			}
		}
		if (content.experience.length > 0) {
			content.experience[0].highlights = [...content.experience[0].highlights, suggested];
			savedToast = 'Added tailored bullet to top role';
		}
	}
</script>

<svelte:head>
	<title>{title || 'CV Studio'} — DevHub</title>
</svelte:head>

<div class="mx-auto max-w-[1440px] px-4 py-5 sm:px-6">
	<!-- Studio Toolbar -->
	<div
		class="no-print mb-5 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-zinc-800 bg-zinc-900/70 px-4 py-3"
	>
		<div class="flex flex-wrap items-center gap-3">
			<a
				href="/cv"
				class="inline-flex items-center gap-1 rounded-lg border border-zinc-800 bg-zinc-950 px-2.5 py-1.5 text-xs text-zinc-300 hover:bg-zinc-800"
			>
				<ArrowLeft class="h-3.5 w-3.5" />
				CVs
			</a>

			<input
				type="text"
				bind:value={title}
				aria-label="CV Title"
				class="w-56 rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-1.5 text-sm font-semibold text-zinc-100 outline-none focus:border-emerald-500/60"
			/>

			<select
				bind:value={template}
				aria-label="CV Template"
				class="rounded-lg border border-zinc-800 bg-zinc-950 px-2.5 py-1.5 text-xs text-zinc-200 outline-none focus:border-emerald-500/60"
			>
				<option value="classic">Classic ATS</option>
				<option value="modern">Modern Engineer</option>
			</select>

			<button
				type="button"
				onclick={() => (isPublic = !isPublic)}
				class="inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1.5 text-xs font-medium transition {isPublic
					? 'border-emerald-500/40 bg-emerald-500/15 text-emerald-300'
					: 'border-zinc-800 bg-zinc-950 text-zinc-400 hover:text-zinc-200'}"
			>
				{#if isPublic}
					<Globe class="h-3.5 w-3.5" />
					Public
				{:else}
					<Lock class="h-3.5 w-3.5" />
					Private
				{/if}
			</button>

			{#if isPublic && shareSlug}
				<a
					href={`/cv/s/${shareSlug}`}
					target="_blank"
					class="inline-flex items-center gap-1 text-xs text-emerald-400 hover:text-emerald-300"
				>
					Share link
					<ExternalLink class="h-3 w-3" />
				</a>
			{/if}
		</div>

		<div class="flex items-center gap-2">
			{#if savedToast}
				<span class="inline-flex items-center gap-1 text-xs text-emerald-400">
					<Check class="h-3.5 w-3.5" />
					{savedToast}
				</span>
			{/if}
			<button
				type="button"
				onclick={() => saveCV()}
				disabled={saving}
				class="inline-flex items-center gap-1.5 rounded-lg bg-emerald-500 px-3.5 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-60"
			>
				<Save class="h-3.5 w-3.5" />
				{saving ? 'Saving...' : 'Save'}
			</button>
			<button
				type="button"
				onclick={() => window.print()}
				class="inline-flex items-center gap-1.5 rounded-lg border border-zinc-700 bg-zinc-800 px-3 py-1.5 text-xs font-medium text-zinc-100 transition hover:bg-zinc-700"
			>
				<Printer class="h-3.5 w-3.5" />
				Export PDF
			</button>
			<button
				type="button"
				onclick={removeCV}
				class="rounded-lg border border-zinc-800 p-1.5 text-zinc-500 transition hover:border-rose-500/40 hover:text-rose-300"
				title="Delete CV"
			>
				<Trash2 class="h-4 w-4" />
			</button>
		</div>
	</div>

	{#if errorToast}
		<div
			class="no-print mb-4 rounded-xl border border-rose-500/30 bg-rose-500/10 px-4 py-2.5 text-xs text-rose-200"
		>
			{errorToast}
		</div>
	{/if}

	<!-- Split-Screen Workspace -->
	<div class="grid gap-6 lg:grid-cols-12">
		<!-- Left Pane: Editor & AI Tailor -->
		<div class="no-print space-y-5 lg:col-span-6">
			<div class="flex gap-2 rounded-xl border border-zinc-800 bg-zinc-900/60 p-1">
				<button
					type="button"
					onclick={() => (activeTab = 'editor')}
					class="flex-1 rounded-lg px-3 py-2 text-xs font-semibold transition {activeTab ===
					'editor'
						? 'bg-zinc-800 text-zinc-100'
						: 'text-zinc-400 hover:text-zinc-200'}"
				>
					Structured Editor
				</button>
				<button
					type="button"
					onclick={() => (activeTab = 'tailor')}
					class="inline-flex flex-1 items-center justify-center gap-1.5 rounded-lg px-3 py-2 text-xs font-semibold transition {activeTab ===
					'tailor'
						? 'bg-emerald-500/20 text-emerald-300'
						: 'text-zinc-400 hover:text-zinc-200'}"
				>
					<Target class="h-3.5 w-3.5" />
					Tailor to Job Description (AI)
				</button>
			</div>

			{#if activeTab === 'editor'}
				<!-- Basics -->
				<section class="space-y-3 rounded-2xl border border-zinc-800 bg-zinc-900/50 p-5">
					<h2 class="text-xs font-semibold uppercase tracking-wider text-zinc-400">
						Header &amp; Summary
					</h2>
					<div class="grid gap-3 sm:grid-cols-2">
						<input
							type="text"
							bind:value={content.full_name}
							placeholder="Full name"
							class="rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 outline-none focus:border-emerald-500/60"
						/>
						<input
							type="text"
							bind:value={content.title}
							placeholder="Title (e.g. Senior Backend Engineer)"
							class="rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 outline-none focus:border-emerald-500/60"
						/>
						<input
							type="email"
							bind:value={content.email}
							placeholder="Email"
							class="rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-xs text-zinc-100 outline-none focus:border-emerald-500/60"
						/>
						<input
							type="text"
							bind:value={content.location}
							placeholder="Location / Remote"
							class="rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-xs text-zinc-100 outline-none focus:border-emerald-500/60"
						/>
						<input
							type="url"
							bind:value={content.github}
							placeholder="GitHub URL"
							class="rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-xs text-zinc-100 outline-none focus:border-emerald-500/60"
						/>
						<input
							type="url"
							bind:value={content.website}
							placeholder="Portfolio / Website URL"
							class="rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-xs text-zinc-100 outline-none focus:border-emerald-500/60"
						/>
					</div>
					<textarea
						rows="3"
						bind:value={content.summary}
						placeholder="Concise 2-3 sentence engineering summary highlighting systems scale, domain expertise, and impact..."
						class="w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-xs text-zinc-100 outline-none focus:border-emerald-500/60"
					></textarea>
				</section>

				<!-- Skills -->
				<section class="space-y-3 rounded-2xl border border-zinc-800 bg-zinc-900/50 p-5">
					<h2 class="text-xs font-semibold uppercase tracking-wider text-zinc-400">
						Technical Skills
					</h2>
					<div class="flex gap-2">
						<input
							type="text"
							bind:value={newSkill}
							onkeydown={(e) => {
								if (e.key === 'Enter' || e.key === ',') {
									e.preventDefault();
									addSkill();
								}
							}}
							placeholder="Add skill (Go, SvelteKit, PostgreSQL...) + Enter"
							class="flex-1 rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-1.5 text-xs text-zinc-100 outline-none focus:border-emerald-500/60"
						/>
						<button
							type="button"
							onclick={addSkill}
							class="rounded-lg border border-zinc-700 bg-zinc-800 px-3 py-1.5 text-xs text-zinc-200 hover:bg-zinc-700"
						>
							Add
						</button>
					</div>
					{#if content.skills.length > 0}
						<div class="flex flex-wrap gap-1.5">
							{#each content.skills as skill}
								<span
									class="inline-flex items-center gap-1 rounded-full border border-zinc-700 bg-zinc-950 px-2.5 py-0.5 font-mono text-[11px] text-zinc-200"
								>
									{skill}
									<button
										type="button"
										onclick={() => removeSkill(skill)}
										class="text-zinc-500 hover:text-rose-300"
									>
										<X class="h-3 w-3" />
									</button>
								</span>
							{/each}
						</div>
					{/if}
				</section>

				<!-- Experience with Inline LangGraph Bullet Enhancer -->
				<section class="space-y-4 rounded-2xl border border-zinc-800 bg-zinc-900/50 p-5">
					<div class="flex items-center justify-between">
						<h2 class="text-xs font-semibold uppercase tracking-wider text-zinc-400">
							Experience &amp; AI Bullet Enhancer
						</h2>
						<button
							type="button"
							onclick={addExperience}
							class="inline-flex items-center gap-1 rounded-lg border border-zinc-700 bg-zinc-800 px-2.5 py-1 text-xs text-zinc-200 hover:bg-zinc-700"
						>
							<Plus class="h-3.5 w-3.5" />
							Add Role
						</button>
					</div>

					{#each content.experience as exp, expIdx}
						<div class="space-y-3 rounded-xl border border-zinc-800 bg-zinc-950/70 p-4">
							<div class="flex items-center justify-between gap-2">
								<span class="font-mono text-[11px] text-zinc-500">Role #{expIdx + 1}</span>
								<button
									type="button"
									onclick={() => removeExperience(expIdx)}
									class="text-xs text-zinc-500 hover:text-rose-300"
								>
									Remove
								</button>
							</div>
							<div class="grid gap-2.5 sm:grid-cols-2">
								<input
									type="text"
									bind:value={exp.role}
									placeholder="Role (e.g. Staff Engineer)"
									class="rounded-lg border border-zinc-800 bg-zinc-900 px-2.5 py-1.5 text-xs text-zinc-100 outline-none focus:border-emerald-500/60"
								/>
								<input
									type="text"
									bind:value={exp.company}
									placeholder="Company"
									class="rounded-lg border border-zinc-800 bg-zinc-900 px-2.5 py-1.5 text-xs text-zinc-100 outline-none focus:border-emerald-500/60"
								/>
								<input
									type="text"
									bind:value={exp.start_date}
									placeholder="Start (e.g. 2022-03)"
									class="rounded-lg border border-zinc-800 bg-zinc-900 px-2.5 py-1.5 text-xs text-zinc-100 outline-none focus:border-emerald-500/60"
								/>
								<input
									type="text"
									bind:value={exp.end_date}
									placeholder="End (e.g. Present)"
									class="rounded-lg border border-zinc-800 bg-zinc-900 px-2.5 py-1.5 text-xs text-zinc-100 outline-none focus:border-emerald-500/60"
								/>
							</div>

							<div class="space-y-2 pt-1">
								{#each exp.highlights as _, bulletIdx}
									<div class="space-y-2">
										<div class="flex items-start gap-2">
											<textarea
												rows="2"
												bind:value={exp.highlights[bulletIdx]}
												placeholder="Quantified achievement bullet..."
												class="flex-1 rounded-lg border border-zinc-800 bg-zinc-900 px-2.5 py-1.5 text-xs text-zinc-100 outline-none focus:border-emerald-500/60"
											></textarea>
											<div class="flex flex-col gap-1">
												<button
													type="button"
													disabled={enhancingKey === `${expIdx}:${bulletIdx}`}
													onclick={() => runEnhanceBullet(expIdx, bulletIdx)}
													class="inline-flex items-center gap-1 rounded-lg border border-emerald-500/40 bg-emerald-500/15 px-2.5 py-1.5 text-[11px] font-medium text-emerald-300 transition hover:bg-emerald-500/25 disabled:opacity-50"
													title="Enhance this bullet with LangGraph"
												>
													<Sparkles class="h-3 w-3" />
													{enhancingKey === `${expIdx}:${bulletIdx}` ? '...' : 'Enhance'}
												</button>
												<button
													type="button"
													onclick={() => removeBullet(expIdx, bulletIdx)}
													class="rounded-lg border border-zinc-800 px-2 py-1 text-[11px] text-zinc-500 hover:text-rose-300"
												>
													Remove
												</button>
											</div>
										</div>

										{#if enhanceResultKey === `${expIdx}:${bulletIdx}` && enhanceResult}
											<div
												class="rounded-xl border border-emerald-500/30 bg-emerald-950/25 p-3 space-y-2"
											>
												<div class="flex items-start justify-between gap-2">
													<p class="text-[11px] text-emerald-200">
														<span class="font-semibold">AI Coach:</span>
														{enhanceResult.critique}
													</p>
													<button
														type="button"
														onclick={() => {
															enhanceResultKey = null;
															enhanceResult = null;
														}}
														class="text-zinc-400 hover:text-zinc-200"
													>
														<X class="h-3.5 w-3.5" />
													</button>
												</div>
												<div class="space-y-1.5">
													{#each enhanceResult.variants as v}
														<button
															type="button"
															onclick={() => applyBulletVariant(expIdx, bulletIdx, v.text)}
															class="w-full rounded-lg border border-zinc-800 bg-zinc-950/90 p-2.5 text-left transition hover:border-emerald-500/60"
														>
															<div class="flex items-center justify-between">
																<span class="font-mono text-[10px] font-semibold text-emerald-400">
																	{v.style}
																</span>
																<span class="text-[10px] text-zinc-500">Click to apply</span>
															</div>
															<p class="mt-1 text-xs text-zinc-100">{v.text}</p>
															<p class="mt-0.5 text-[11px] text-zinc-500">{v.rationale}</p>
														</button>
													{/each}
												</div>
											</div>
										{/if}
									</div>
								{/each}

								<button
									type="button"
									onclick={() => addBullet(expIdx)}
									class="inline-flex items-center gap-1 text-xs text-emerald-400 hover:text-emerald-300"
								>
									<Plus class="h-3.5 w-3.5" />
									Add bullet
								</button>
							</div>
						</div>
					{/each}
				</section>

				<!-- Projects -->
				<section class="space-y-3 rounded-2xl border border-zinc-800 bg-zinc-900/50 p-5">
					<div class="flex items-center justify-between">
						<h2 class="text-xs font-semibold uppercase tracking-wider text-zinc-400">Projects</h2>
						<button
							type="button"
							onclick={addProject}
							class="inline-flex items-center gap-1 rounded-lg border border-zinc-700 bg-zinc-800 px-2.5 py-1 text-xs text-zinc-200 hover:bg-zinc-700"
						>
							<Plus class="h-3.5 w-3.5" />
							Add Project
						</button>
					</div>
					{#each content.projects as proj, idx}
						<div class="space-y-2 rounded-xl border border-zinc-800 bg-zinc-950/70 p-3.5">
							<div class="flex justify-between">
								<span class="font-mono text-[11px] text-zinc-500">Project #{idx + 1}</span>
								<button
									type="button"
									onclick={() => removeProject(idx)}
									class="text-xs text-zinc-500 hover:text-rose-300"
								>
									Remove
								</button>
							</div>
							<div class="grid gap-2 sm:grid-cols-2">
								<input
									type="text"
									bind:value={proj.name}
									placeholder="Project name"
									class="rounded-lg border border-zinc-800 bg-zinc-900 px-2.5 py-1.5 text-xs text-zinc-100 outline-none"
								/>
								<input
									type="url"
									bind:value={proj.url}
									placeholder="Repo or Demo URL"
									class="rounded-lg border border-zinc-800 bg-zinc-900 px-2.5 py-1.5 text-xs text-zinc-100 outline-none"
								/>
							</div>
							<input
								type="text"
								value={proj.tech.join(', ')}
								oninput={(e) => {
									proj.tech = e.currentTarget.value
										.split(',')
										.map((s) => s.trim())
										.filter(Boolean);
								}}
								placeholder="Tech stack (comma-separated: Go, SvelteKit, Postgres)"
								class="w-full rounded-lg border border-zinc-800 bg-zinc-900 px-2.5 py-1.5 font-mono text-xs text-zinc-100 outline-none"
							/>
							<textarea
								rows="2"
								bind:value={proj.description}
								placeholder="What you built and why it matters..."
								class="w-full rounded-lg border border-zinc-800 bg-zinc-900 px-2.5 py-1.5 text-xs text-zinc-100 outline-none"
							></textarea>
						</div>
					{/each}
				</section>

				<!-- Education -->
				<section class="space-y-3 rounded-2xl border border-zinc-800 bg-zinc-900/50 p-5">
					<div class="flex items-center justify-between">
						<h2 class="text-xs font-semibold uppercase tracking-wider text-zinc-400">Education</h2>
						<button
							type="button"
							onclick={addEducation}
							class="inline-flex items-center gap-1 rounded-lg border border-zinc-700 bg-zinc-800 px-2.5 py-1 text-xs text-zinc-200 hover:bg-zinc-700"
						>
							<Plus class="h-3.5 w-3.5" />
							Add Education
						</button>
					</div>
					{#each content.education as edu, idx}
						<div class="grid gap-2 rounded-xl border border-zinc-800 bg-zinc-950/70 p-3.5 sm:grid-cols-3">
							<input
								type="text"
								bind:value={edu.school}
								placeholder="School / University"
								class="rounded-lg border border-zinc-800 bg-zinc-900 px-2.5 py-1.5 text-xs text-zinc-100 outline-none"
							/>
							<input
								type="text"
								bind:value={edu.degree}
								placeholder="Degree"
								class="rounded-lg border border-zinc-800 bg-zinc-900 px-2.5 py-1.5 text-xs text-zinc-100 outline-none"
							/>
							<div class="flex gap-1.5">
								<input
									type="text"
									bind:value={edu.period}
									placeholder="2018 – 2022"
									class="w-full rounded-lg border border-zinc-800 bg-zinc-900 px-2.5 py-1.5 text-xs text-zinc-100 outline-none"
								/>
								<button
									type="button"
									onclick={() => removeEducation(idx)}
									class="rounded-lg border border-zinc-800 px-2 text-zinc-500 hover:text-rose-300"
								>
									<X class="h-3.5 w-3.5" />
								</button>
							</div>
						</div>
					{/each}
				</section>
			{:else}
				<!-- LangGraph JD Tailoring Panel -->
				<section class="space-y-4 rounded-2xl border border-zinc-800 bg-zinc-900/50 p-5">
					<div>
						<h2 class="flex items-center gap-2 text-sm font-semibold text-zinc-100">
							<Target class="h-4 w-4 text-emerald-400" />
							<span>LangGraph Job Description Tailor</span>
						</h2>
						<p class="mt-1 text-xs text-zinc-400">
							Paste a target role and job description. LangGraph extracts key engineering signals, scores your current CV, and proposes tailored edits.
						</p>
					</div>

					<input
						type="text"
						bind:value={targetRole}
						placeholder="Target role (e.g. Founding Full-Stack & AI Engineer)"
						class="w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 outline-none focus:border-emerald-500/60"
					/>
					<textarea
						rows="7"
						bind:value={jobDescription}
						placeholder="Paste the job description here..."
						class="w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-xs text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60"
					></textarea>

					<button
						type="button"
						disabled={tailoring}
						onclick={runTailor}
						class="inline-flex w-full items-center justify-center gap-2 rounded-lg bg-emerald-500 px-4 py-2.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-60"
					>
						<Sparkles class="h-4 w-4" />
						<span>{tailoring ? 'Analyzing with LangGraph...' : 'Analyze & Tailor CV'}</span>
					</button>

					{#if tailorResult}
						<div class="space-y-4 border-t border-zinc-800 pt-4">
							<div class="flex items-center justify-between rounded-xl border border-zinc-800 bg-zinc-950 p-4">
								<div>
									<p class="text-xs font-medium text-zinc-400">Estimated Match Score</p>
									<p class="mt-0.5 font-mono text-[11px] text-zinc-500">
										provider: {tailorResult.provider}
									</p>
								</div>
								<span class="font-mono text-3xl font-bold text-emerald-400">
									{tailorResult.match_score}%
								</span>
							</div>

							<div class="grid gap-3 sm:grid-cols-2">
								<div class="rounded-xl border border-zinc-800 bg-zinc-950 p-3.5">
									<p class="text-[11px] font-semibold uppercase text-emerald-400">Matched Skills</p>
									<div class="mt-2 flex flex-wrap gap-1.5">
										{#each tailorResult.matched_skills as s}
											<span class="rounded bg-emerald-500/15 px-2 py-0.5 font-mono text-[11px] text-emerald-300">
												{s}
											</span>
										{/each}
									</div>
								</div>
								<div class="rounded-xl border border-zinc-800 bg-zinc-950 p-3.5">
									<p class="text-[11px] font-semibold uppercase text-amber-300">Gap / Missing Skills</p>
									<div class="mt-2 flex flex-wrap gap-1.5">
										{#each tailorResult.missing_skills as s}
											<span class="rounded bg-amber-500/15 px-2 py-0.5 font-mono text-[11px] text-amber-200">
												{s}
											</span>
										{/each}
									</div>
								</div>
							</div>

							<div class="rounded-xl border border-zinc-800 bg-zinc-950 p-4">
								<div class="flex items-center justify-between">
									<p class="text-xs font-semibold text-zinc-200">Tailored Summary</p>
									<button
										type="button"
										onclick={applyTailoredSummary}
										class="rounded-md bg-emerald-500/20 px-2.5 py-1 text-[11px] font-semibold text-emerald-300 hover:bg-emerald-500/30"
									>
										Apply to CV
									</button>
								</div>
								<p class="mt-2 text-xs leading-relaxed text-zinc-300">
									{tailorResult.tailored_summary}
								</p>
							</div>

							{#if tailorResult.bullet_suggestions.length > 0}
								<div class="space-y-2">
									<p class="text-xs font-semibold text-zinc-200">Suggested Bullet Upgrades</p>
									{#each tailorResult.bullet_suggestions as s}
										<div class="rounded-xl border border-zinc-800 bg-zinc-950 p-3.5 space-y-2">
											<div class="flex items-center justify-between">
												<span class="font-mono text-[11px] text-zinc-400">{s.company}</span>
												<button
													type="button"
													onclick={() => applySuggestedBullet(s.original, s.suggested)}
													class="rounded-md bg-emerald-500/20 px-2.5 py-1 text-[11px] font-semibold text-emerald-300 hover:bg-emerald-500/30"
												>
													Apply
												</button>
											</div>
											<p class="text-[11px] text-zinc-500 line-through">{s.original}</p>
											<p class="text-xs text-emerald-200">{s.suggested}</p>
											<p class="text-[11px] text-zinc-400">{s.reason}</p>
										</div>
									{/each}
								</div>
							{/if}

							{#if tailorResult.advice.length > 0}
								<ul class="list-disc space-y-1 pl-5 text-xs text-zinc-400">
									{#each tailorResult.advice as tip}
										<li>{tip}</li>
									{/each}
								</ul>
							{/if}
						</div>
					{/if}
				</section>
			{/if}
		</div>

		<!-- Right Pane: Live A4 Preview -->
		<div class="lg:col-span-6">
			<div class="lg:sticky lg:top-20">
				<CVPreview {content} {template} />
			</div>
		</div>
	</div>
</div>
