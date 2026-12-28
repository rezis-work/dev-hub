<script lang="ts">
	import { goto } from '$app/navigation';
	import VoiceInputButton from '$lib/components/VoiceInputButton.svelte';
	import type { CV, CVTemplate, FetchJobResponse } from '$lib/types';
	import {
		AlertTriangle,
		Briefcase,
		CheckCircle2,
		Globe,
		Link2,
		Loader2,
		Sparkles,
		Target,
		X
	} from '@lucide/svelte';

	let {
		open = $bindable(false),
		masterCVs,
		initialMasterId = ''
	}: {
		open: boolean;
		masterCVs: CV[];
		initialMasterId?: string;
	} = $props();

	let selectedMasterId = $state('');
	let jobUrl = $state('');
	let jobDescription = $state('');
	let targetCompany = $state('');
	let targetRole = $state('');
	let instructions = $state('');
	let template = $state<CVTemplate>('classic');

	let fetchingUrl = $state(false);
	let fetchBanner = $state<{ kind: 'success' | 'fallback'; text: string } | null>(null);
	let generating = $state(false);
	let errorMsg = $state<string | null>(null);
	let jdTextareaEl = $state<HTMLTextAreaElement | null>(null);

	$effect(() => {
		if (open) {
			if (initialMasterId) {
				selectedMasterId = initialMasterId;
			} else if (!selectedMasterId && masterCVs.length > 0) {
				selectedMasterId = masterCVs[0].id;
			}
			const chosen = masterCVs.find((c) => c.id === selectedMasterId);
			if (chosen) {
				template = chosen.template;
			}
		}
	});

	function close() {
		if (generating) return;
		open = false;
	}

	function handleWindowKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && open && !generating) {
			close();
		}
	}

	async function handleFetchUrl() {
		const url = jobUrl.trim();
		if (!url) {
			errorMsg = 'Paste a job posting URL first, or paste the job description directly below.';
			return;
		}
		fetchingUrl = true;
		errorMsg = null;
		fetchBanner = null;
		try {
			const res = await fetch('/api/resumes/ai/fetch-job', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ url })
			});
			const body = (await res.json()) as FetchJobResponse & { error?: string };
			if (body.ok && body.description) {
				jobDescription = body.description;
				if (body.company && !targetCompany.trim()) targetCompany = body.company;
				if (body.role && !targetRole.trim()) targetRole = body.role;
				const label = [body.role, body.company ? `@ ${body.company}` : '']
					.filter(Boolean)
					.join(' ');
				fetchBanner = {
					kind: 'success',
					text: `Imported ${label || 'job posting'} (${body.description.length.toLocaleString()} chars). Review or tweak below before generating.`
				};
			} else {
				if (body.company && !targetCompany.trim()) targetCompany = body.company;
				if (body.role && !targetRole.trim()) targetRole = body.role;
				fetchBanner = {
					kind: 'fallback',
					text:
						body.reason ||
						body.error ||
						"Couldn't read that URL directly (site blocked automated access or requires login). Just paste the job description below!"
				};
				setTimeout(() => jdTextareaEl?.focus(), 60);
			}
		} catch {
			fetchBanner = {
				kind: 'fallback',
				text: 'Could not reach that URL automatically — copy and paste the job description below!'
			};
			setTimeout(() => jdTextareaEl?.focus(), 60);
		} finally {
			fetchingUrl = false;
		}
	}

	async function handleGenerate(e: SubmitEvent) {
		e.preventDefault();
		if (!selectedMasterId) {
			errorMsg = 'Create a Master CV first before tailoring for a job.';
			return;
		}
		if (!jobDescription.trim() && !jobUrl.trim()) {
			errorMsg = 'Drop a job posting URL or paste the job description below.';
			return;
		}

		generating = true;
		errorMsg = null;
		try {
			const res = await fetch(`/api/resumes/${encodeURIComponent(selectedMasterId)}/ai/create-tailored`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					job_url: jobUrl.trim(),
					job_description: jobDescription.trim(),
					target_company: targetCompany.trim(),
					target_role: targetRole.trim(),
					instructions: instructions.trim(),
					template
				})
			});
			const body = (await res.json()) as {
				cv?: CV;
				error?: string;
				fallback_needed?: boolean;
			};
			if (!res.ok || !body.cv) {
				if (body.fallback_needed) {
					fetchBanner = {
						kind: 'fallback',
						text:
							body.error ??
							"Couldn't read that URL automatically — paste the job description below and click Generate!"
					};
					setTimeout(() => jdTextareaEl?.focus(), 60);
				} else {
					errorMsg = body.error ?? 'Failed to generate personalized CV.';
				}
				return;
			}

			open = false;
			jobUrl = '';
			jobDescription = '';
			targetCompany = '';
			targetRole = '';
			instructions = '';
			fetchBanner = null;
			await goto(`/cv/${body.cv.id}`);
		} catch (err) {
			errorMsg = err instanceof Error ? err.message : 'Network error while tailoring CV.';
		} finally {
			generating = false;
		}
	}
</script>

<svelte:window onkeydown={handleWindowKeydown} />

{#if open}
	<div class="fixed inset-0 z-50 flex items-end justify-center p-3 sm:items-center sm:p-4">
		<button
			type="button"
			aria-label="Close job tailoring modal"
			onclick={close}
			class="absolute inset-0 bg-black/75 backdrop-blur-sm"
		></button>

		<div
			role="dialog"
			aria-modal="true"
			aria-labelledby="tailor-job-modal-title"
			class="relative max-h-[90vh] w-full max-w-2xl overflow-y-auto rounded-2xl border border-white/[0.12] bg-zinc-950 p-5 shadow-[0_28px_80px_-16px_rgba(0,0,0,0.95)] sm:p-6"
		>
			<!-- Header -->
			<div class="flex items-start justify-between gap-3 border-b border-white/[0.08] pb-4">
				<div>
					<div class="inline-flex items-center gap-1.5 rounded-full border border-emerald-500/30 bg-emerald-500/10 px-2.5 py-0.5 font-mono text-[10px] font-semibold uppercase tracking-wider text-emerald-300">
						<Target class="h-3 w-3" aria-hidden="true" />
						<span>Per-Job Personalized CV</span>
					</div>
					<h2 id="tailor-job-modal-title" class="mt-2 text-lg font-bold tracking-[-0.02em] text-zinc-50">
						Tailor a dedicated CV for this job
					</h2>
					<p class="mt-0.5 text-xs text-zinc-400">
						Drop a job posting URL (we'll read it if accessible) or paste the description. Your Master CV stays untouched.
					</p>
				</div>
				<button
					type="button"
					disabled={generating}
					onclick={close}
					aria-label="Close"
					class="rounded-xl p-1.5 text-zinc-400 transition hover:bg-zinc-900 hover:text-zinc-100 disabled:opacity-40"
				>
					<X class="h-4 w-4" aria-hidden="true" />
				</button>
			</div>

			<form onsubmit={handleGenerate} class="mt-5 space-y-4">
				{#if errorMsg}
					<div
						role="alert"
						class="flex items-start gap-2 rounded-xl border border-rose-500/35 bg-rose-500/10 px-3.5 py-2.5 text-xs text-rose-200"
					>
						<AlertTriangle class="mt-0.5 h-4 w-4 shrink-0 text-rose-400" aria-hidden="true" />
						<span>{errorMsg}</span>
					</div>
				{/if}

				<!-- Source Master CV Picker -->
				<div class="grid gap-3 sm:grid-cols-3">
					<div class="sm:col-span-2">
						<label for="tailor-master-select" class="block font-mono text-[11px] font-medium uppercase tracking-wider text-zinc-400">
							Base Master CV
						</label>
						<select
							id="tailor-master-select"
							bind:value={selectedMasterId}
							class="field-input mt-1.5 text-xs"
						>
							{#each masterCVs as m (m.id)}
								<option value={m.id}>{m.title}</option>
							{/each}
						</select>
					</div>

					<div>
						<label for="tailor-template-select" class="block font-mono text-[11px] font-medium uppercase tracking-wider text-zinc-400">
							PDF Template
						</label>
						<select
							id="tailor-template-select"
							bind:value={template}
							class="field-input mt-1.5 text-xs"
						>
							<option value="classic">Classic ATS</option>
							<option value="modern">Modern Engineer</option>
						</select>
					</div>
				</div>

				<!-- Drop Job Posting URL -->
				<div class="rounded-xl border border-white/[0.08] bg-zinc-900/50 p-3.5">
					<label for="tailor-job-url" class="flex items-center gap-1.5 font-mono text-[11px] font-medium uppercase tracking-wider text-zinc-300">
						<Globe class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
						<span>Option 1 · Drop Job URL</span>
					</label>
					<p class="mt-0.5 text-[11px] text-zinc-500">
						Works great on Greenhouse, Lever, Ashby, Workable, YC Jobs, and public career pages.
					</p>
					<div class="mt-2.5 flex flex-col gap-2 sm:flex-row">
						<div class="relative flex-1">
							<Link2
								class="pointer-events-none absolute top-1/2 left-3 h-3.5 w-3.5 -translate-y-1/2 text-zinc-500"
								aria-hidden="true"
							/>
							<input
								id="tailor-job-url"
								type="url"
								bind:value={jobUrl}
								placeholder="https://boards.greenhouse.io/company/jobs/..."
								class="field-input pl-9 text-xs"
							/>
						</div>
						<button
							type="button"
							disabled={fetchingUrl || !jobUrl.trim()}
							onclick={handleFetchUrl}
							class="inline-flex min-h-[40px] shrink-0 items-center justify-center gap-1.5 rounded-xl border border-emerald-500/40 bg-emerald-500/12 px-4 text-xs font-semibold text-emerald-200 transition hover:bg-emerald-500/20 disabled:opacity-50"
						>
							{#if fetchingUrl}
								<Loader2 class="h-3.5 w-3.5 animate-spin" aria-hidden="true" />
								<span>Reading URL…</span>
							{:else}
								<Globe class="h-3.5 w-3.5" aria-hidden="true" />
								<span>Fetch Job</span>
							{/if}
						</button>
					</div>

					{#if fetchBanner}
						<div
							role="status"
							class="mt-2.5 flex items-start gap-2 rounded-xl border px-3 py-2 text-xs {fetchBanner.kind ===
							'success'
								? 'border-emerald-500/35 bg-emerald-500/10 text-emerald-200'
								: 'border-amber-500/35 bg-amber-500/10 text-amber-200'}"
						>
							{#if fetchBanner.kind === 'success'}
								<CheckCircle2 class="mt-0.5 h-3.5 w-3.5 shrink-0 text-emerald-400" aria-hidden="true" />
							{:else}
								<AlertTriangle class="mt-0.5 h-3.5 w-3.5 shrink-0 text-amber-400" aria-hidden="true" />
							{/if}
							<span>{fetchBanner.text}</span>
						</div>
					{/if}
				</div>

				<!-- Option 2 · Paste or Dictate Job Description -->
				<div>
					<div class="flex flex-wrap items-center justify-between gap-2">
						<label for="tailor-jd-text" class="flex items-center gap-1.5 font-mono text-[11px] font-medium uppercase tracking-wider text-zinc-300">
							<Briefcase class="h-3.5 w-3.5 text-sky-400" aria-hidden="true" />
							<span>Option 2 · Job Description</span>
						</label>
						<div class="flex items-center gap-2">
							<span class="font-mono text-[10px] text-zinc-500">
								{jobDescription.trim().length > 0
									? `${jobDescription.trim().length.toLocaleString()} chars`
									: 'Auto-filled, pasted, or spoken'}
							</span>
							<VoiceInputButton
								bind:value={jobDescription}
								compact={true}
								label="Talk"
								disabled={generating}
								onVoiceError={(msg) => (errorMsg = msg)}
							/>
						</div>
					</div>
					<textarea
						id="tailor-jd-text"
						bind:this={jdTextareaEl}
						bind:value={jobDescription}
						rows="6"
						placeholder="Paste the full job description, requirements, and tech stack here (if the URL couldn't be read or you prefer pasting directly)..."
						class="field-input mt-1.5 text-xs leading-relaxed"
					></textarea>
				</div>

				<!-- Optional Company / Role / AI Steering -->
				<div class="grid gap-3 sm:grid-cols-2">
					<div>
						<label for="tailor-company" class="block font-mono text-[11px] font-medium uppercase tracking-wider text-zinc-400">
							Company (optional)
						</label>
						<input
							id="tailor-company"
							type="text"
							bind:value={targetCompany}
							placeholder="Auto-detected (e.g. Linear, Stripe)"
							class="field-input mt-1.5 text-xs"
						/>
					</div>
					<div>
						<label for="tailor-role" class="block font-mono text-[11px] font-medium uppercase tracking-wider text-zinc-400">
							Role Title (optional)
						</label>
						<input
							id="tailor-role"
							type="text"
							bind:value={targetRole}
							placeholder="Auto-detected (e.g. Staff Backend Engineer)"
							class="field-input mt-1.5 text-xs"
						/>
					</div>
				</div>

				<div>
					<label for="tailor-instructions" class="block font-mono text-[11px] font-medium uppercase tracking-wider text-zinc-400">
						Extra AI instructions (optional — type or talk)
					</label>
					<div class="mt-1.5 flex flex-col gap-2 sm:flex-row">
						<input
							id="tailor-instructions"
							type="text"
							bind:value={instructions}
							placeholder="e.g. Emphasize my Go distributed systems, AI agents, and founding-engineer ownership"
							class="field-input flex-1 text-xs"
						/>
						<VoiceInputButton
							bind:value={instructions}
							compact={true}
							label="Talk"
							disabled={generating}
							onVoiceError={(msg) => (errorMsg = msg)}
						/>
					</div>
				</div>

				<!-- Footer CTAs -->
				<div class="flex flex-wrap items-center justify-end gap-2 border-t border-white/[0.08] pt-4">
					<button
						type="button"
						disabled={generating}
						onclick={close}
						class="rounded-xl border border-white/10 bg-zinc-900 px-4 py-2.5 text-xs font-medium text-zinc-300 transition hover:bg-zinc-800 disabled:opacity-50"
					>
						Cancel
					</button>
					<button
						type="submit"
						disabled={generating || (!jobDescription.trim() && !jobUrl.trim())}
						class="inline-flex min-h-[42px] items-center gap-2 rounded-xl bg-gradient-to-b from-emerald-400 to-emerald-500 px-5 py-2.5 text-xs font-semibold text-zinc-950 shadow-[0_10px_24px_-8px_rgba(16,185,129,0.7)] transition hover:brightness-105 disabled:opacity-55"
					>
						{#if generating}
							<Loader2 class="h-4 w-4 animate-spin" aria-hidden="true" />
							<span>Personalizing CV with LangGraph…</span>
						{:else}
							<Sparkles class="h-4 w-4" aria-hidden="true" />
							<span>Generate Personalized CV</span>
						{/if}
					</button>
				</div>
			</form>
		</div>
	</div>
{/if}
