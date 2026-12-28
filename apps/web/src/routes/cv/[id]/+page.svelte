<script lang="ts">
	import { goto } from '$app/navigation';
	import type { PageData } from './$types';
	import CVPreview from '$lib/components/CVPreview.svelte';
	import SectionAIBar from '$lib/components/SectionAIBar.svelte';
	import TailorJobModal from '$lib/components/TailorJobModal.svelte';
	import VoiceInputButton from '$lib/components/VoiceInputButton.svelte';
	import type {
		AssistCVResponse,
		CVContent,
		CVTemplate,
		EnhanceBulletResponse,
		FetchJobResponse,
		TailorCVResponse
	} from '$lib/types';
	import {
		AlertTriangle,
		ArrowLeft,
		Briefcase,
		Check,
		Copy,
		ExternalLink,
		Eye,
		Globe,
		Link2,
		Loader2,
		Lock,
		Plus,
		Printer,
		RotateCcw,
		Save,
		Sparkles,
		Target,
		Trash2,
		Wand2,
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

	let activeTab = $state<'editor' | 'tailor' | 'preview'>('editor');
	let saving = $state(false);
	let savedToast = $state<string | null>(null);
	let errorToast = $state<string | null>(null);

	let newSkill = $state('');

	let enhancingKey = $state<string | null>(null);
	let enhanceResultKey = $state<string | null>(null);
	let enhanceResult = $state<EnhanceBulletResponse | null>(null);

	let targetRole = $state('');
	let jobDescription = $state('');
	let tailorUrl = $state('');
	let fetchingTailorUrl = $state(false);
	let tailorUrlNote = $state<string | null>(null);
	let tailoring = $state(false);
	let tailorResult = $state<TailorCVResponse | null>(null);

	let assistPrompt = $state('');
	let assisting = $state(false);
	let assistingSection = $state<string | null>(null);
	let assistChanges = $state<string[]>([]);
	let undoSnapshot = $state<CVContent | null>(null);

	let jobModalOpen = $state(false);
	let showJobReport = $state(true);
	let copiedPitch = $state(false);

	const isJobTailored = $derived(
		Boolean(data.cv.parent_cv_id || data.cv.target_company || data.cv.target_role)
	);

	const assistQuickActions = [
		'Fill missing summary & skills from my DevHub profile and projects',
		'Quantify my experience bullets using the Google XYZ impact formula',
		'Tighten wording so the entire CV reads crisp and senior-level',
		'Reorganize skills with my strongest backend & AI stack first'
	];

	$effect(() => {
		const initial = data.cv;
		title = initial.title;
		template = initial.template;
		isPublic = initial.is_public;
		shareSlug = initial.share_slug;
		content = structuredClone(initial.content);
		targetRole = initial.target_role ?? '';
		jobDescription = initial.job_description ?? '';
		tailorUrl = initial.job_url ?? '';
		assistChanges = [];
		undoSnapshot = null;
	});

	async function saveCV(note = '') {
		saving = true;
		errorToast = null;
		savedToast = null;
		try {
			const res = await fetch(`/api/resumes/${data.cv.id}`, {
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
		const res = await fetch(`/api/resumes/${data.cv.id}`, { method: 'DELETE' });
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
			const res = await fetch(`/api/resumes/${data.cv.id}/ai/enhance-bullet`, {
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
			const res = await fetch(`/api/resumes/${data.cv.id}/ai/tailor`, {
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

	async function runAssistCV(customInstruction?: string, section = '') {
		const instruction = (customInstruction ?? assistPrompt).trim();
		if (instruction.length < 5) {
			errorToast = 'Tell or speak to the AI what to fill in, add, or rewrite (at least 5 characters).';
			return;
		}
		assisting = true;
		assistingSection = section || 'all';
		errorToast = null;
		try {
			const res = await fetch(`/api/resumes/${data.cv.id}/ai/assist`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ instruction, content, section })
			});
			const body = (await res.json()) as AssistCVResponse & { error?: string };
			if (!res.ok || !body.content) {
				errorToast = body.error ?? 'AI CV assistant failed';
				return;
			}
			undoSnapshot = structuredClone($state.snapshot(content));
			content = body.content;
			assistChanges = body.changes_summary ?? ['Updated CV based on your instruction.'];
			if (!section) assistPrompt = '';
			savedToast = section ? `AI updated ${section} — click Save` : 'AI updated CV — click Save to persist';
		} catch (err) {
			errorToast = err instanceof Error ? err.message : 'AI service unreachable';
		} finally {
			assisting = false;
			assistingSection = null;
		}
	}

	function undoAssist() {
		if (!undoSnapshot) return;
		content = undoSnapshot;
		undoSnapshot = null;
		assistChanges = [];
		savedToast = 'Reverted AI changes';
	}

	async function fetchTailorTabUrl() {
		const url = tailorUrl.trim();
		if (!url) return;
		fetchingTailorUrl = true;
		tailorUrlNote = null;
		errorToast = null;
		try {
			const res = await fetch('/api/resumes/ai/fetch-job', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ url })
			});
			const body = (await res.json()) as FetchJobResponse & { error?: string };
			if (body.ok && body.description) {
				jobDescription = body.description;
				if (body.role && !targetRole.trim()) targetRole = body.role;
				tailorUrlNote = `Imported job posting (${body.description.length.toLocaleString()} chars).`;
			} else {
				tailorUrlNote =
					body.reason ||
					body.error ||
					"Couldn't read that URL directly — paste the job description below instead!";
			}
		} catch {
			tailorUrlNote = 'Could not fetch URL — paste the job description below instead!';
		} finally {
			fetchingTailorUrl = false;
		}
	}

	async function copyCoverPitch(text: string) {
		try {
			await navigator.clipboard.writeText(text);
			copiedPitch = true;
			setTimeout(() => (copiedPitch = false), 1800);
		} catch {
			// Ignore clipboard errors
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

<div class="mx-auto max-w-[1440px] px-4 pb-10 pt-5 sm:px-6">
	<!-- Studio Toolbar -->
	<div class="surface-card no-print mb-5 flex flex-wrap items-center justify-between gap-3 px-4 py-3">
		<div class="flex flex-wrap items-center gap-2.5">
			<a
				href="/cv"
				class="inline-flex min-h-[36px] items-center gap-1 rounded-xl border border-white/[0.08] bg-zinc-950 px-3 py-1.5 text-xs font-medium text-zinc-300 transition hover:border-white/20 hover:text-zinc-100"
			>
				<ArrowLeft class="h-3.5 w-3.5" aria-hidden="true" />
				CVs
			</a>

			<input
				type="text"
				bind:value={title}
				aria-label="CV Title"
				class="w-48 rounded-xl border border-white/[0.08] bg-zinc-950 px-3 py-1.5 text-sm font-semibold text-zinc-100 outline-none focus:border-emerald-500/60 sm:w-56"
			/>

			<select
				bind:value={template}
				aria-label="CV Template"
				class="rounded-xl border border-white/[0.08] bg-zinc-950 px-2.5 py-1.5 text-xs text-zinc-200 outline-none focus:border-emerald-500/60"
			>
				<option value="classic">Classic ATS</option>
				<option value="modern">Modern Engineer</option>
			</select>

			<button
				type="button"
				onclick={() => (isPublic = !isPublic)}
				aria-pressed={isPublic}
				class="inline-flex min-h-[34px] items-center gap-1.5 rounded-xl border px-3 py-1.5 text-xs font-medium transition {isPublic
					? 'border-emerald-500/40 bg-emerald-500/12 text-emerald-300'
					: 'border-white/[0.08] bg-zinc-950 text-zinc-400 hover:text-zinc-200'}"
			>
				{#if isPublic}
					<Globe class="h-3.5 w-3.5" aria-hidden="true" />
					Public
				{:else}
					<Lock class="h-3.5 w-3.5" aria-hidden="true" />
					Private
				{/if}
			</button>

			{#if isPublic && shareSlug}
				<a
					href={`/cv/s/${shareSlug}`}
					target="_blank"
					class="inline-flex items-center gap-1 text-xs font-medium text-emerald-400 hover:text-emerald-300"
				>
					Share link
					<ExternalLink class="h-3 w-3" aria-hidden="true" />
				</a>
			{/if}
		</div>

		<div class="flex flex-wrap items-center gap-2">
			{#if savedToast}
				<span role="status" aria-live="polite" class="inline-flex items-center gap-1 font-mono text-xs text-emerald-400">
					<Check class="h-3.5 w-3.5" aria-hidden="true" />
					{savedToast}
				</span>
			{/if}
			<button
				type="button"
				onclick={() => (jobModalOpen = true)}
				class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl border border-emerald-500/40 bg-emerald-500/12 px-3 py-1.5 text-xs font-semibold text-emerald-200 transition hover:bg-emerald-500/20"
			>
				<Target class="h-3.5 w-3.5" aria-hidden="true" />
				<span>Tailor for Job</span>
			</button>
			<button
				type="button"
				onclick={() => saveCV()}
				disabled={saving}
				class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl bg-emerald-500 px-3.5 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-60"
			>
				<Save class="h-3.5 w-3.5" aria-hidden="true" />
				{saving ? 'Saving...' : 'Save'}
			</button>
			<button
				type="button"
				onclick={() => window.print()}
				class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl border border-white/10 bg-zinc-800 px-3 py-1.5 text-xs font-medium text-zinc-100 transition hover:bg-zinc-700"
			>
				<Printer class="h-3.5 w-3.5" aria-hidden="true" />
				<span class="hidden sm:inline">Export PDF</span>
			</button>
			<button
				type="button"
				onclick={removeCV}
				aria-label="Delete CV"
				class="inline-flex h-9 w-9 items-center justify-center rounded-xl border border-white/[0.08] text-zinc-500 transition hover:border-rose-500/40 hover:text-rose-300"
			>
				<Trash2 class="h-4 w-4" aria-hidden="true" />
			</button>
		</div>
	</div>

	{#if errorToast}
		<div
			role="alert"
			aria-live="assertive"
			class="no-print mb-4 rounded-xl border border-rose-500/35 bg-rose-500/10 px-4 py-2.5 text-xs text-rose-200"
		>
			{errorToast}
		</div>
	{/if}

	<!-- Job-Tailored Intelligence Banner (when viewing a per-job personalized CV) -->
	{#if isJobTailored}
		<section class="no-print mb-5 rounded-2xl border border-emerald-500/30 bg-gradient-to-r from-emerald-950/35 via-zinc-950/90 to-zinc-950 p-4 sm:p-5">
			<div class="flex flex-wrap items-center justify-between gap-3">
				<div class="flex flex-wrap items-center gap-2.5">
					<span class="inline-flex items-center gap-1.5 rounded-full border border-emerald-500/40 bg-emerald-500/15 px-2.5 py-0.5 font-mono text-[11px] font-semibold text-emerald-300">
						<Briefcase class="h-3 w-3" aria-hidden="true" />
						{data.cv.target_role || 'Tailored Role'}{data.cv.target_company ? ` @ ${data.cv.target_company}` : ''}
					</span>
					{#if data.cv.match_score !== null && data.cv.match_score !== undefined}
						<span class="rounded-full border border-emerald-400/40 bg-zinc-900 px-2.5 py-0.5 font-mono text-xs font-bold text-emerald-300 tabular-nums">
							{data.cv.match_score}% ATS Match
						</span>
					{/if}
					{#if data.cv.parent_cv_id}
						<a
							href={`/cv/${data.cv.parent_cv_id}`}
							class="text-xs font-medium text-zinc-400 underline-offset-4 transition hover:text-zinc-100 hover:underline"
						>
							Open Master CV
						</a>
					{/if}
					{#if data.cv.job_url}
						<a
							href={data.cv.job_url}
							target="_blank"
							rel="noopener noreferrer"
							class="inline-flex items-center gap-1 text-xs font-medium text-sky-400 transition hover:text-sky-300"
						>
							Original Job Post
							<ExternalLink class="h-3 w-3" aria-hidden="true" />
						</a>
					{/if}
				</div>

				{#if data.cv.tailor_summary}
					<button
						type="button"
						onclick={() => (showJobReport = !showJobReport)}
						class="rounded-lg border border-white/10 bg-zinc-900 px-2.5 py-1 text-[11px] font-medium text-zinc-300 transition hover:border-white/20 hover:text-zinc-100"
					>
						{showJobReport ? 'Hide Match Brief' : 'Show Match Brief'}
					</button>
				{/if}
			</div>

			{#if data.cv.tailor_summary && showJobReport}
				<div class="mt-4 grid gap-3 border-t border-white/[0.07] pt-4 lg:grid-cols-3">
					<div class="space-y-2 rounded-xl border border-white/[0.07] bg-zinc-950/80 p-3.5">
						<p class="font-mono text-[10px] font-semibold uppercase tracking-wider text-emerald-400">
							Keyword Coverage
						</p>
						{#if data.cv.tailor_summary.matched_skills && data.cv.tailor_summary.matched_skills.length > 0}
							<div class="flex flex-wrap gap-1">
								{#each data.cv.tailor_summary.matched_skills as sk}
									<span class="rounded bg-emerald-500/15 px-1.5 py-0.5 font-mono text-[10px] text-emerald-300">
										{sk}
									</span>
								{/each}
							</div>
						{/if}
						{#if data.cv.tailor_summary.missing_skills && data.cv.tailor_summary.missing_skills.length > 0}
							<div class="flex flex-wrap gap-1 pt-1">
								{#each data.cv.tailor_summary.missing_skills as sk}
									<span class="rounded bg-amber-500/12 px-1.5 py-0.5 font-mono text-[10px] text-amber-200">
										Gap: {sk}
									</span>
								{/each}
							</div>
						{/if}
					</div>

					{#if data.cv.tailor_summary.key_changes && data.cv.tailor_summary.key_changes.length > 0}
						<div class="rounded-xl border border-white/[0.07] bg-zinc-950/80 p-3.5">
							<p class="font-mono text-[10px] font-semibold uppercase tracking-wider text-sky-400">
								What AI Personalized
							</p>
							<ul class="mt-2 list-disc space-y-1 pl-4 text-xs text-zinc-300">
								{#each data.cv.tailor_summary.key_changes as ch}
									<li>{ch}</li>
								{/each}
							</ul>
						</div>
					{/if}

					{#if data.cv.tailor_summary.cover_pitch}
						<div class="rounded-xl border border-white/[0.07] bg-zinc-950/80 p-3.5">
							<div class="flex items-center justify-between gap-2">
								<p class="font-mono text-[10px] font-semibold uppercase tracking-wider text-violet-300">
									Application Pitch
								</p>
								<button
									type="button"
									onclick={() => copyCoverPitch(data.cv.tailor_summary?.cover_pitch ?? '')}
									class="inline-flex items-center gap-1 rounded-md border border-white/10 px-2 py-0.5 text-[10px] font-medium text-zinc-300 transition hover:border-emerald-500/40 hover:text-emerald-300"
								>
									{#if copiedPitch}
										<Check class="h-3 w-3 text-emerald-400" aria-hidden="true" />
										Copied
									{:else}
										<Copy class="h-3 w-3" aria-hidden="true" />
										Copy
									{/if}
								</button>
							</div>
							<p class="mt-2 text-xs leading-relaxed text-zinc-300">
								{data.cv.tailor_summary.cover_pitch}
							</p>
						</div>
					{/if}
				</div>
			{/if}
		</section>
	{/if}

	<!-- Mobile 3-Tab Switcher (Editor / AI Tailor / Live Preview) -->
	<div class="no-print mb-4 flex gap-1.5 rounded-xl border border-white/[0.08] bg-zinc-900/70 p-1 lg:hidden">
		<button
			type="button"
			onclick={() => (activeTab = 'editor')}
			class="flex-1 rounded-lg px-2.5 py-2 text-xs font-semibold transition {activeTab === 'editor'
				? 'bg-zinc-800 text-zinc-100'
				: 'text-zinc-400'}"
		>
			Editor
		</button>
		<button
			type="button"
			onclick={() => (activeTab = 'tailor')}
			class="inline-flex flex-1 items-center justify-center gap-1 rounded-lg px-2.5 py-2 text-xs font-semibold transition {activeTab ===
			'tailor'
				? 'bg-emerald-500/20 text-emerald-300'
				: 'text-zinc-400'}"
		>
			<Target class="h-3.5 w-3.5" aria-hidden="true" />
			AI Tailor
		</button>
		<button
			type="button"
			onclick={() => (activeTab = 'preview')}
			class="inline-flex flex-1 items-center justify-center gap-1 rounded-lg px-2.5 py-2 text-xs font-semibold transition {activeTab ===
			'preview'
				? 'bg-zinc-800 text-zinc-100'
				: 'text-zinc-400'}"
		>
			<Eye class="h-3.5 w-3.5" aria-hidden="true" />
			Preview
		</button>
	</div>

	<!-- Split-Screen Workspace -->
	<div class="grid gap-6 lg:grid-cols-12">
		<!-- Left Pane: Editor & AI Tailor -->
		<div class="no-print space-y-5 lg:col-span-6 {activeTab === 'preview' ? 'hidden lg:block' : 'block'}">
			<!-- Desktop Mode Switcher -->
			<div class="hidden gap-1.5 rounded-xl border border-white/[0.08] bg-zinc-900/60 p-1 lg:flex">
				<button
					type="button"
					onclick={() => (activeTab = 'editor')}
					class="flex-1 rounded-lg px-3 py-2 text-xs font-semibold transition {activeTab !== 'tailor'
						? 'bg-zinc-800 text-zinc-100 shadow-sm'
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
					<Target class="h-3.5 w-3.5" aria-hidden="true" />
					Tailor to Job Description (AI)
				</button>
			</div>

			{#if activeTab !== 'tailor'}
				<!-- Tell AI to Fill / Edit This CV -->
				<section class="rounded-2xl border border-emerald-500/30 bg-emerald-950/15 p-4 sm:p-5">
					<div class="flex items-center justify-between gap-2">
						<div class="flex items-center gap-2 text-xs font-semibold text-emerald-300">
							<Wand2 class="h-4 w-4" aria-hidden="true" />
							<span>Tell AI to Fill or Update This CV</span>
						</div>
						{#if undoSnapshot}
							<button
								type="button"
								onclick={undoAssist}
								class="inline-flex items-center gap-1 rounded-lg border border-amber-500/40 bg-amber-500/12 px-2.5 py-1 text-[11px] font-medium text-amber-200 transition hover:bg-amber-500/20"
							>
								<RotateCcw class="h-3 w-3" aria-hidden="true" />
								Undo AI Edit
							</button>
						{/if}
					</div>

					<div class="mt-2.5 flex flex-col gap-2 sm:flex-row">
						<input
							type="text"
							bind:value={assistPrompt}
							onkeydown={(e) => {
								if (e.key === 'Enter' && !e.shiftKey) {
									e.preventDefault();
									void runAssistCV();
								}
							}}
							placeholder="Type or click Talk: 'Add my role at Acme (2023-Present) building Go APIs...'"
							aria-label="Tell or speak to AI how to update this CV"
							class="field-input flex-1 text-xs"
						/>
						<div class="flex items-center gap-2">
							<VoiceInputButton
								bind:value={assistPrompt}
								label="Talk"
								disabled={assisting}
								onVoiceError={(msg) => (errorToast = msg)}
							/>
							<button
								type="button"
								disabled={assisting}
								onclick={() => runAssistCV()}
								class="inline-flex min-h-[38px] shrink-0 items-center justify-center gap-1.5 rounded-xl bg-emerald-500 px-4 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-60"
							>
								{#if assisting && assistingSection === 'all'}
									<Loader2 class="h-3.5 w-3.5 animate-spin" aria-hidden="true" />
									<span>Updating…</span>
								{:else}
									<Sparkles class="h-3.5 w-3.5" aria-hidden="true" />
									<span>Apply with AI</span>
								{/if}
							</button>
						</div>
					</div>

					<div class="mt-2.5 flex flex-wrap gap-1.5">
						{#each assistQuickActions as q}
							<button
								type="button"
								disabled={assisting}
								onclick={() => runAssistCV(q)}
								class="inline-flex items-center gap-1 rounded-full border border-white/[0.08] bg-zinc-950/80 px-2.5 py-1 text-[10px] font-medium text-zinc-300 transition hover:border-emerald-500/40 hover:text-emerald-200 disabled:opacity-50"
							>
								<Sparkles class="h-2.5 w-2.5 text-emerald-400" aria-hidden="true" />
								<span>{q}</span>
							</button>
						{/each}
					</div>

					{#if assistChanges.length > 0}
						<div class="mt-3 rounded-xl border border-emerald-500/30 bg-zinc-950/85 p-3">
							<p class="font-mono text-[10px] font-semibold uppercase tracking-wider text-emerald-400">
								AI Applied Changes (remember to click Save)
							</p>
							<ul class="mt-1.5 list-disc space-y-0.5 pl-4 text-xs text-zinc-300">
								{#each assistChanges as ch}
									<li>{ch}</li>
								{/each}
							</ul>
						</div>
					{/if}
				</section>

				<!-- Basics -->
				<section class="surface-card space-y-3 p-5">
					<div class="flex flex-wrap items-center justify-between gap-2">
						<h2 class="font-mono text-[11px] font-semibold uppercase tracking-[0.14em] text-zinc-400">
							Header &amp; Summary
						</h2>
					</div>
					<SectionAIBar
						section="summary"
						sectionLabel="Header & Summary"
						placeholder="Talk or type: 'Write a sharp 2-sentence summary for a Senior Go & AI Engineer...'"
						quickPrompts={[
							'Generate summary from my experience & profile',
							'Make summary sharper and senior-level',
							'Focus summary on startups & 0-to-1 shipping'
						]}
						busy={assisting && assistingSection === 'summary'}
						onApply={(sec, inst) => runAssistCV(inst, sec)}
						onVoiceError={(msg) => (errorToast = msg)}
					/>
					<div class="grid gap-3 sm:grid-cols-2">
						<input type="text" bind:value={content.full_name} placeholder="Full name" class="field-input" />
						<input type="text" bind:value={content.title} placeholder="Title (e.g. Senior Backend Engineer)" class="field-input" />
						<input type="email" bind:value={content.email} placeholder="Email" class="field-input text-xs" />
						<input type="text" bind:value={content.location} placeholder="Location / Remote" class="field-input text-xs" />
						<input type="url" bind:value={content.github} placeholder="GitHub URL" class="field-input text-xs" />
						<input type="url" bind:value={content.website} placeholder="Portfolio / Website URL" class="field-input text-xs" />
					</div>
					<textarea
						rows="3"
						bind:value={content.summary}
						placeholder="Concise 2-3 sentence engineering summary highlighting systems scale, domain expertise, and impact..."
						class="field-input text-xs"
					></textarea>
				</section>

				<!-- Skills -->
				<section class="surface-card space-y-3 p-5">
					<h2 class="font-mono text-[11px] font-semibold uppercase tracking-[0.14em] text-zinc-400">
						Technical Skills
					</h2>
					<SectionAIBar
						section="skills"
						sectionLabel="Technical Skills"
						placeholder="Talk or type: 'Add Go, Kubernetes, Redis, LangGraph and put backend first...'"
						quickPrompts={[
							'Extract all skills from my experience & projects',
							'Put core backend & AI stack first',
							'Deduplicate and clean up skills'
						]}
						busy={assisting && assistingSection === 'skills'}
						onApply={(sec, inst) => runAssistCV(inst, sec)}
						onVoiceError={(msg) => (errorToast = msg)}
					/>
					<div class="flex gap-2">
						<input
							type="text"
							bind:value={newSkill}
							aria-label="Add technical skill"
							onkeydown={(e) => {
								if (e.key === 'Enter' || e.key === ',') {
									e.preventDefault();
									addSkill();
								}
							}}
							placeholder="Add skill (Go, SvelteKit, PostgreSQL...) + Enter"
							class="field-input flex-1 text-xs"
						/>
						<button
							type="button"
							onclick={addSkill}
							class="rounded-xl border border-white/10 bg-zinc-800 px-3.5 py-2 text-xs font-medium text-zinc-200 transition hover:bg-zinc-700"
						>
							Add
						</button>
					</div>
					{#if content.skills.length > 0}
						<div class="flex flex-wrap gap-1.5">
							{#each content.skills as skill}
								<span
									class="inline-flex items-center gap-1.5 rounded-full border border-white/10 bg-zinc-950 px-2.5 py-0.5 font-mono text-[11px] text-zinc-200"
								>
									{skill}
									<button
										type="button"
										aria-label={`Remove ${skill}`}
										onclick={() => removeSkill(skill)}
										class="text-zinc-500 hover:text-rose-300"
									>
										<X class="h-3 w-3" aria-hidden="true" />
									</button>
								</span>
							{/each}
						</div>
					{/if}
				</section>

				<!-- Experience with Inline LangGraph Bullet Enhancer -->
				<section class="surface-card space-y-4 p-5">
					<div class="flex items-center justify-between">
						<h2 class="font-mono text-[11px] font-semibold uppercase tracking-[0.14em] text-zinc-400">
							Experience &amp; AI Bullet Enhancer
						</h2>
						<button
							type="button"
							onclick={addExperience}
							class="inline-flex items-center gap-1 rounded-xl border border-white/10 bg-zinc-800 px-3 py-1.5 text-xs font-medium text-zinc-200 transition hover:bg-zinc-700"
						>
							<Plus class="h-3.5 w-3.5" aria-hidden="true" />
							Add Role
						</button>
					</div>
					<SectionAIBar
						section="experience"
						sectionLabel="Experience"
						placeholder="Talk or type: 'Add my role as Senior Go Engineer at Acme 2022-2025 scaling payments API...'"
						quickPrompts={[
							'Quantify all experience bullets with XYZ metrics',
							'Make bullets more concise and senior-level',
							'Highlight architecture & leadership ownership'
						]}
						busy={assisting && assistingSection === 'experience'}
						onApply={(sec, inst) => runAssistCV(inst, sec)}
						onVoiceError={(msg) => (errorToast = msg)}
					/>

					{#each content.experience as exp, expIdx}
						<div class="space-y-3 rounded-xl border border-white/[0.07] bg-zinc-950/75 p-4">
							<div class="flex items-center justify-between gap-2">
								<span class="font-mono text-[11px] text-zinc-500">Role #{expIdx + 1}</span>
								<button
									type="button"
									onclick={() => removeExperience(expIdx)}
									class="text-xs text-zinc-500 transition hover:text-rose-300"
								>
									Remove
								</button>
							</div>
							<div class="grid gap-2.5 sm:grid-cols-2">
								<input type="text" bind:value={exp.role} placeholder="Role (e.g. Staff Engineer)" class="field-input py-2 text-xs" />
								<input type="text" bind:value={exp.company} placeholder="Company" class="field-input py-2 text-xs" />
								<input type="text" bind:value={exp.start_date} placeholder="Start (e.g. 2022-03)" class="field-input py-2 text-xs" />
								<input type="text" bind:value={exp.end_date} placeholder="End (e.g. Present)" class="field-input py-2 text-xs" />
							</div>

							<div class="space-y-2.5 pt-1">
								{#each exp.highlights as _, bulletIdx}
									<div class="space-y-2">
										<div class="flex items-start gap-2">
											<textarea
												rows="2"
												bind:value={exp.highlights[bulletIdx]}
												placeholder="Quantified achievement bullet..."
												class="field-input flex-1 py-2 text-xs"
											></textarea>
											<div class="flex flex-col gap-1.5">
												<button
													type="button"
													disabled={enhancingKey === `${expIdx}:${bulletIdx}`}
													onclick={() => runEnhanceBullet(expIdx, bulletIdx)}
													class="inline-flex items-center gap-1 rounded-xl border border-emerald-500/40 bg-emerald-500/15 px-2.5 py-1.5 text-[11px] font-semibold text-emerald-300 transition hover:bg-emerald-500/25 disabled:opacity-50"
												>
													<Sparkles class="h-3 w-3" aria-hidden="true" />
													{enhancingKey === `${expIdx}:${bulletIdx}` ? '...' : 'Enhance'}
												</button>
												<button
													type="button"
													onclick={() => removeBullet(expIdx, bulletIdx)}
													class="rounded-xl border border-white/[0.08] px-2 py-1 text-[11px] text-zinc-500 transition hover:text-rose-300"
												>
													Remove
												</button>
											</div>
										</div>

										{#if enhanceResultKey === `${expIdx}:${bulletIdx}` && enhanceResult}
											<div class="space-y-2 rounded-xl border border-emerald-500/35 bg-emerald-950/25 p-3.5">
												<div class="flex items-start justify-between gap-2">
													<p class="text-[11px] leading-relaxed text-emerald-200">
														<span class="font-semibold">AI Coach:</span>
														{enhanceResult.critique}
													</p>
													<button
														type="button"
														aria-label="Dismiss AI suggestions"
														onclick={() => {
															enhanceResultKey = null;
															enhanceResult = null;
														}}
														class="text-zinc-400 hover:text-zinc-200"
													>
														<X class="h-3.5 w-3.5" aria-hidden="true" />
													</button>
												</div>
												<div class="space-y-1.5">
													{#each enhanceResult.variants as v}
														<button
															type="button"
															onclick={() => applyBulletVariant(expIdx, bulletIdx, v.text)}
															class="w-full rounded-xl border border-white/[0.08] bg-zinc-950/90 p-3 text-left transition hover:border-emerald-500/55"
														>
															<div class="flex items-center justify-between">
																<span class="font-mono text-[10px] font-semibold uppercase text-emerald-400">
																	{v.style}
																</span>
																<span class="text-[10px] text-zinc-500">Click to apply</span>
															</div>
															<p class="mt-1 text-xs leading-relaxed text-zinc-100">{v.text}</p>
															<p class="mt-0.5 text-[11px] text-zinc-400">{v.rationale}</p>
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
									class="inline-flex items-center gap-1 text-xs font-medium text-emerald-400 hover:text-emerald-300"
								>
									<Plus class="h-3.5 w-3.5" aria-hidden="true" />
									Add bullet
								</button>
							</div>
						</div>
					{/each}
				</section>

				<!-- Projects -->
				<section class="surface-card space-y-3 p-5">
					<div class="flex items-center justify-between">
						<h2 class="font-mono text-[11px] font-semibold uppercase tracking-[0.14em] text-zinc-400">
							Projects
						</h2>
						<button
							type="button"
							onclick={addProject}
							class="inline-flex items-center gap-1 rounded-xl border border-white/10 bg-zinc-800 px-3 py-1.5 text-xs font-medium text-zinc-200 transition hover:bg-zinc-700"
						>
							<Plus class="h-3.5 w-3.5" aria-hidden="true" />
							Add Project
						</button>
					</div>
					<SectionAIBar
						section="projects"
						sectionLabel="Projects"
						placeholder="Talk or type: 'Add my DevHub project built with Go, SvelteKit, and LangGraph...'"
						quickPrompts={[
							'Pull my shipped DevHub projects into this CV',
							'Sharpen project descriptions with architecture & impact',
							'Tag key technologies on every project'
						]}
						busy={assisting && assistingSection === 'projects'}
						onApply={(sec, inst) => runAssistCV(inst, sec)}
						onVoiceError={(msg) => (errorToast = msg)}
					/>
					{#each content.projects as proj, idx}
						<div class="space-y-2.5 rounded-xl border border-white/[0.07] bg-zinc-950/75 p-4">
							<div class="flex justify-between">
								<span class="font-mono text-[11px] text-zinc-500">Project #{idx + 1}</span>
								<button
									type="button"
									onclick={() => removeProject(idx)}
									class="text-xs text-zinc-500 transition hover:text-rose-300"
								>
									Remove
								</button>
							</div>
							<div class="grid gap-2 sm:grid-cols-2">
								<input type="text" bind:value={proj.name} placeholder="Project name" class="field-input py-2 text-xs" />
								<input type="url" bind:value={proj.url} placeholder="Repo or Demo URL" class="field-input py-2 text-xs" />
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
								class="field-input py-2 font-mono text-xs"
							/>
							<textarea
								rows="2"
								bind:value={proj.description}
								placeholder="What you built and why it matters..."
								class="field-input py-2 text-xs"
							></textarea>
						</div>
					{/each}
				</section>

				<!-- Education -->
				<section class="surface-card space-y-3 p-5">
					<div class="flex items-center justify-between">
						<h2 class="font-mono text-[11px] font-semibold uppercase tracking-[0.14em] text-zinc-400">
							Education
						</h2>
						<button
							type="button"
							onclick={addEducation}
							class="inline-flex items-center gap-1 rounded-xl border border-white/10 bg-zinc-800 px-3 py-1.5 text-xs font-medium text-zinc-200 transition hover:bg-zinc-700"
						>
							<Plus class="h-3.5 w-3.5" aria-hidden="true" />
							Add Education
						</button>
					</div>
					<SectionAIBar
						section="education"
						sectionLabel="Education"
						placeholder="Talk or type: 'Add B.S. Computer Science at Tbilisi State University 2019-2023...'"
						quickPrompts={[
							'Clean up degree & date formatting',
							'Make education section concise & ATS-ready'
						]}
						busy={assisting && assistingSection === 'education'}
						onApply={(sec, inst) => runAssistCV(inst, sec)}
						onVoiceError={(msg) => (errorToast = msg)}
					/>
					{#each content.education as edu, idx}
						<div class="grid gap-2 rounded-xl border border-white/[0.07] bg-zinc-950/75 p-4 sm:grid-cols-3">
							<input type="text" bind:value={edu.school} placeholder="School / University" class="field-input py-2 text-xs" />
							<input type="text" bind:value={edu.degree} placeholder="Degree" class="field-input py-2 text-xs" />
							<div class="flex gap-1.5">
								<input type="text" bind:value={edu.period} placeholder="2018 – 2022" class="field-input w-full py-2 text-xs" />
								<button
									type="button"
									aria-label="Remove education"
									onclick={() => removeEducation(idx)}
									class="rounded-xl border border-white/[0.08] px-2.5 text-zinc-500 transition hover:text-rose-300"
								>
									<X class="h-3.5 w-3.5" aria-hidden="true" />
								</button>
							</div>
						</div>
					{/each}
				</section>
			{:else}
				<!-- LangGraph JD Tailoring Panel -->
				<section class="surface-card space-y-4 p-5 sm:p-6">
					<div class="flex flex-wrap items-start justify-between gap-2">
						<div>
							<h2 class="flex items-center gap-2 text-sm font-semibold text-zinc-100">
								<Target class="h-4 w-4 text-emerald-400" aria-hidden="true" />
								<span>LangGraph Job Description Tailor</span>
							</h2>
							<p class="mt-1 text-xs leading-relaxed text-zinc-400">
								Drop a job URL or paste the JD to analyze gaps in-place, or spawn a dedicated personalized copy for this job.
							</p>
						</div>
						<button
							type="button"
							onclick={() => (jobModalOpen = true)}
							class="inline-flex items-center gap-1.5 rounded-xl border border-emerald-500/40 bg-emerald-500/12 px-3 py-1.5 text-[11px] font-semibold text-emerald-200 transition hover:bg-emerald-500/20"
						>
							<Sparkles class="h-3.5 w-3.5" aria-hidden="true" />
							Save as Dedicated Job CV
						</button>
					</div>

					<!-- Optional URL Fetcher inside Tailor tab -->
					<div class="flex flex-col gap-2 sm:flex-row">
						<div class="relative flex-1">
							<Link2
								class="pointer-events-none absolute top-1/2 left-3 h-3.5 w-3.5 -translate-y-1/2 text-zinc-500"
								aria-hidden="true"
							/>
							<input
								type="url"
								bind:value={tailorUrl}
								aria-label="Job posting URL"
								placeholder="Drop a job posting URL (optional)..."
								class="field-input pl-9 text-xs"
							/>
						</div>
						<button
							type="button"
							disabled={fetchingTailorUrl || !tailorUrl.trim()}
							onclick={fetchTailorTabUrl}
							class="inline-flex min-h-[38px] shrink-0 items-center justify-center gap-1.5 rounded-xl border border-white/10 bg-zinc-900 px-3.5 text-xs font-medium text-zinc-200 transition hover:border-emerald-500/40 hover:text-emerald-200 disabled:opacity-50"
						>
							{#if fetchingTailorUrl}
								<Loader2 class="h-3.5 w-3.5 animate-spin" aria-hidden="true" />
								<span>Fetching…</span>
							{:else}
								<Globe class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
								<span>Fetch URL</span>
							{/if}
						</button>
					</div>

					{#if tailorUrlNote}
						<p class="flex items-center gap-1.5 text-[11px] text-amber-200">
							<AlertTriangle class="h-3.5 w-3.5 shrink-0 text-amber-400" aria-hidden="true" />
							<span>{tailorUrlNote}</span>
						</p>
					{/if}

					<input
						type="text"
						bind:value={targetRole}
						aria-label="Target role"
						placeholder="Target role (e.g. Founding Full-Stack & AI Engineer)"
						class="field-input"
					/>
					<textarea
						rows="7"
						bind:value={jobDescription}
						aria-label="Job description"
						placeholder="Paste the job description here..."
						class="field-input text-xs"
					></textarea>

					<button
						type="button"
						disabled={tailoring}
						onclick={runTailor}
						class="inline-flex min-h-[42px] w-full items-center justify-center gap-2 rounded-xl bg-emerald-500 px-4 py-2.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-60"
					>
						<Sparkles class="h-4 w-4" aria-hidden="true" />
						<span>{tailoring ? 'Analyzing with LangGraph...' : 'Analyze & Tailor CV'}</span>
					</button>

					{#if tailorResult}
						<div class="space-y-4 border-t border-white/[0.07] pt-5">
							<div class="rounded-xl border border-white/[0.08] bg-zinc-950 p-4">
								<div class="flex items-center justify-between">
									<div>
										<p class="text-xs font-medium text-zinc-300">Estimated ATS &amp; Role Match</p>
										<p class="mt-0.5 font-mono text-[10px] text-zinc-500">
											provider: {tailorResult.provider}
										</p>
									</div>
									<span class="font-mono text-3xl font-bold text-emerald-400">
										{tailorResult.match_score}%
									</span>
								</div>
								<div class="mt-3 h-2 w-full overflow-hidden rounded-full bg-zinc-800">
									<div
										class="h-full rounded-full bg-gradient-to-r from-emerald-500 to-cyan-400 transition-all duration-500"
										style={`width: ${Math.min(100, Math.max(4, tailorResult.match_score))}%`}
									></div>
								</div>
							</div>

							<div class="grid gap-3 sm:grid-cols-2">
								<div class="rounded-xl border border-white/[0.08] bg-zinc-950 p-4">
									<p class="font-mono text-[10px] font-semibold uppercase tracking-wider text-emerald-400">
										Matched Skills
									</p>
									<div class="mt-2 flex flex-wrap gap-1.5">
										{#each tailorResult.matched_skills as s}
											<span class="rounded-md bg-emerald-500/15 px-2 py-0.5 font-mono text-[11px] text-emerald-300">
												{s}
											</span>
										{/each}
									</div>
								</div>
								<div class="rounded-xl border border-white/[0.08] bg-zinc-950 p-4">
									<p class="font-mono text-[10px] font-semibold uppercase tracking-wider text-amber-300">
										Missing / Gap Skills
									</p>
									<div class="mt-2 flex flex-wrap gap-1.5">
										{#each tailorResult.missing_skills as s}
											<span class="rounded-md bg-amber-500/15 px-2 py-0.5 font-mono text-[11px] text-amber-200">
												{s}
											</span>
										{/each}
									</div>
								</div>
							</div>

							<div class="rounded-xl border border-white/[0.08] bg-zinc-950 p-4">
								<div class="flex items-center justify-between gap-2">
									<p class="text-xs font-semibold text-zinc-200">Tailored Summary</p>
									<button
										type="button"
										onclick={applyTailoredSummary}
										class="rounded-lg bg-emerald-500/20 px-3 py-1 text-[11px] font-semibold text-emerald-300 transition hover:bg-emerald-500/30"
									>
										Apply to CV
									</button>
								</div>
								<p class="mt-2 text-xs leading-relaxed text-zinc-300">
									{tailorResult.tailored_summary}
								</p>
							</div>

							{#if tailorResult.bullet_suggestions.length > 0}
								<div class="space-y-2.5">
									<p class="text-xs font-semibold text-zinc-200">Suggested Bullet Upgrades</p>
									{#each tailorResult.bullet_suggestions as s}
										<div class="space-y-2 rounded-xl border border-white/[0.08] bg-zinc-950 p-4">
											<div class="flex items-center justify-between gap-2">
												<span class="font-mono text-[11px] text-zinc-400">{s.company}</span>
												<button
													type="button"
													onclick={() => applySuggestedBullet(s.original, s.suggested)}
													class="rounded-lg bg-emerald-500/20 px-3 py-1 text-[11px] font-semibold text-emerald-300 transition hover:bg-emerald-500/30"
												>
													Apply
												</button>
											</div>
											<p class="text-[11px] text-zinc-500 line-through">{s.original}</p>
											<p class="text-xs leading-relaxed text-emerald-200">{s.suggested}</p>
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
		<div class="lg:col-span-6 {activeTab === 'preview' ? 'block' : 'hidden lg:block'}">
			<div class="lg:sticky lg:top-20">
				<CVPreview {content} {template} />
			</div>
		</div>
	</div>
</div>

<TailorJobModal
	bind:open={jobModalOpen}
	masterCVs={[data.cv]}
	initialMasterId={data.cv.id}
/>
