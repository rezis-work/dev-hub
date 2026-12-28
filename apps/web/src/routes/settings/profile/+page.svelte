<script lang="ts">
	import { enhance } from '$app/forms';
	import type { ActionData, PageData } from './$types';
	import ImageUploader from '$lib/components/ImageUploader.svelte';
	import { AVAILABILITY_META, ROLE_DOMAIN_META, type AvailabilityStatus, type RoleDomain } from '$lib/types';
	import { CheckCircle2, Code2, ExternalLink, Link2, Megaphone, Plus, Save, User, Wrench, X } from '@lucide/svelte';

	let { data, form }: { data: PageData; form: ActionData } = $props();

	let saving = $state(false);
	let avatarUrl = $state('');
	let headline = $state('');
	let bio = $state('');
	let skills = $state<string[]>([]);
	let skillInput = $state('');
	let roleDomain = $state<RoleDomain>('engineering');
	let selectedAvailability = $state<AvailabilityStatus>('open_to_side_projects');

	const engSuggestedSkills = ['TypeScript', 'Go', 'SvelteKit', 'Python', 'PostgreSQL', 'LangGraph', 'Rust', 'Docker'];
	const mktSuggestedSkills = ['GTM & Launch', 'Product Marketing', 'DevRel', 'SEO', 'Paid Acquisition', 'Content Strategy', 'Community', 'Lifecycle CRM'];
	const suggestedSkills = $derived(roleDomain === 'marketing' ? mktSuggestedSkills : engSuggestedSkills);

	$effect(() => {
		avatarUrl = data.user.profile.avatar_url ?? '';
		headline = data.user.profile.headline ?? '';
		bio = data.user.profile.bio ?? '';
		skills = [...(data.user.profile.skills ?? [])];
		roleDomain = data.user.profile.role_domain ?? 'engineering';
		selectedAvailability = data.user.profile.availability;
	});

	const initials = $derived(
		data.user.profile.display_name
			.split(' ')
			.map((p) => p[0])
			.join('')
			.slice(0, 2)
			.toUpperCase()
	);

	const availabilityOptions = Object.entries(AVAILABILITY_META) as [
		AvailabilityStatus,
		(typeof AVAILABILITY_META)[AvailabilityStatus]
	][];

	function addSkill(value?: string) {
		const trimmed = (value ?? skillInput).trim();
		if (!trimmed) return;
		if (!skills.some((s) => s.toLowerCase() === trimmed.toLowerCase()) && skills.length < 25) {
			skills = [...skills, trimmed];
		}
		if (!value) skillInput = '';
	}

	function removeSkill(target: string) {
		skills = skills.filter((s) => s !== target);
	}

	function onSkillKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter' || e.key === ',') {
			e.preventDefault();
			addSkill();
		}
	}
</script>

<svelte:head>
	<title>Profile Settings — DevHub</title>
</svelte:head>

<div class="relative">
	<div
		aria-hidden="true"
		class="page-glow pointer-events-none absolute inset-x-0 top-0 h-64 [mask-image:linear-gradient(to_bottom,black,transparent)]"
	></div>

	<div class="relative mx-auto max-w-3xl px-4 pb-14 pt-8 sm:px-6">
		<header class="mb-7 flex flex-wrap items-end justify-between gap-4">
			<div>
				<div class="flex items-center gap-2 font-mono text-[11px] uppercase tracking-[0.14em] text-zinc-500">
					<span class="h-1.5 w-1.5 rounded-full bg-emerald-400"></span>
					<span>Workspace</span>
					<span class="text-zinc-700">/</span>
					<span>Profile Settings</span>
				</div>
				<h1 class="mt-2 text-2xl font-bold tracking-[-0.03em] text-zinc-50 sm:text-3xl">
					Developer Profile
				</h1>
				<p class="mt-1 text-sm text-zinc-400">
					Keep your builder card, stack, and co-founder availability sharp for AI matching.
				</p>
			</div>

			<a
				href={`/@${data.user.username}`}
				class="inline-flex min-h-[38px] items-center gap-1.5 rounded-xl border border-white/[0.1] bg-zinc-900/80 px-3.5 py-2 text-xs font-medium text-zinc-200 transition hover:border-white/20 hover:bg-zinc-800"
			>
				<span>View /@{data.user.username}</span>
				<ExternalLink class="h-3.5 w-3.5" aria-hidden="true" />
			</a>
		</header>

		{#if form?.saved}
			<div
				role="status"
				aria-live="polite"
				class="mb-6 flex items-center gap-2.5 rounded-xl border border-emerald-500/35 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-200"
			>
				<CheckCircle2 class="h-4 w-4 shrink-0 text-emerald-400" aria-hidden="true" />
				<span>Profile saved — your public builder page and semantic index are updated.</span>
			</div>
		{/if}

		{#if form?.error}
			<div
				role="alert"
				aria-live="assertive"
				class="mb-6 rounded-xl border border-rose-500/35 bg-rose-500/10 px-4 py-3 text-sm text-rose-200"
			>
				{form.error}
			</div>
		{/if}

		<form
			method="POST"
			class="space-y-5"
			{@attach (formEl) =>
				enhance(formEl, () => {
					saving = true;
					return async ({ update }) => {
						saving = false;
						await update({ reset: false });
					};
				}).destroy}
		>
			<!-- Section 1: Identity & Avatar -->
			<section class="surface-card space-y-5 p-5 sm:p-7">
				<div class="flex items-center gap-2 border-b border-white/[0.06] pb-3">
					<User class="h-4 w-4 text-emerald-400" aria-hidden="true" />
					<h2 class="text-sm font-semibold text-zinc-100">Identity &amp; Photo</h2>
				</div>

				<ImageUploader
					bind:value={avatarUrl}
					name="avatarUrl"
					kind="avatar"
					variant="avatar"
					label="Profile Photo & Character"
					fallbackText={initials}
					avatarSeed={data.user.username}
					{roleDomain}
				/>

				<div class="grid gap-4 sm:grid-cols-2">
					<div>
						<label for="displayName" class="block text-xs font-medium text-zinc-200">
							Display name
						</label>
						<input
							id="displayName"
							name="displayName"
							type="text"
							required
							value={data.user.profile.display_name}
							class="field-input mt-1.5"
						/>
					</div>

					<div>
						<label for="location" class="block text-xs font-medium text-zinc-200">
							Location / Timezone
						</label>
						<input
							id="location"
							name="location"
							type="text"
							value={data.user.profile.location}
							placeholder="Tbilisi / Remote (UTC+4)"
							class="field-input mt-1.5"
						/>
					</div>
				</div>

				<div class="grid gap-4 sm:grid-cols-3">
					<div class="sm:col-span-2">
						<div class="flex items-center justify-between">
							<label for="headline" class="block text-xs font-medium text-zinc-200">
								Engineering headline
							</label>
							<span class="font-mono text-[10px] text-zinc-500">{headline.length}/140</span>
						</div>
						<input
							id="headline"
							name="headline"
							type="text"
							maxlength="140"
							bind:value={headline}
							placeholder="Full-Stack & AI Engineer · SvelteKit, Go, LangGraph"
							class="field-input mt-1.5"
						/>
					</div>

					<div>
						<label for="yearsExperience" class="block text-xs font-medium text-zinc-200">
							Years experience
						</label>
						<input
							id="yearsExperience"
							name="yearsExperience"
							type="number"
							min="0"
							max="70"
							value={data.user.profile.years_experience}
							class="field-input mt-1.5 font-mono"
						/>
					</div>
				</div>

				<div>
					<div class="flex items-center justify-between">
						<label for="bio" class="block text-xs font-medium text-zinc-200">
							Bio &amp; what you're building
						</label>
						<span class="font-mono text-[10px] text-zinc-500">{bio.length}/2000</span>
					</div>
					<textarea
						id="bio"
						name="bio"
						rows="4"
						maxlength="2000"
						bind:value={bio}
						placeholder="Share your engineering background, favorite systems, and what kinds of startups or side projects excite you..."
						class="field-input mt-1.5"
					></textarea>
				</div>
			</section>

			<!-- Section 2: Availability & Tech Stack -->
			<section class="surface-card space-y-5 p-5 sm:p-7">
				<div class="flex items-center gap-2 border-b border-white/[0.06] pb-3">
					<Wrench class="h-4 w-4 text-emerald-400" aria-hidden="true" />
					<h2 class="text-sm font-semibold text-zinc-100">Domain, Availability &amp; Skills</h2>
				</div>

				<div>
					<span class="block text-xs font-medium text-zinc-200">Primary domain</span>
					<input type="hidden" name="roleDomain" value={roleDomain} />
					<div class="mt-2 grid gap-2.5 sm:grid-cols-2">
						<button
							type="button"
							onclick={() => (roleDomain = 'engineering')}
							class="flex items-start gap-3 rounded-xl border p-3.5 text-left transition {roleDomain ===
							'engineering'
								? 'border-emerald-500/55 bg-emerald-500/10 ring-1 ring-emerald-500/20'
								: 'border-white/[0.08] bg-zinc-950/70 hover:border-white/15'}"
						>
							<Code2 class="mt-0.5 h-4 w-4 shrink-0 text-emerald-400" aria-hidden="true" />
							<div>
								<p class="text-xs font-semibold text-zinc-100">{ROLE_DOMAIN_META.engineering.label}</p>
								<p class="mt-0.5 text-[11px] text-zinc-400">{ROLE_DOMAIN_META.engineering.description}</p>
							</div>
						</button>
						<button
							type="button"
							onclick={() => (roleDomain = 'marketing')}
							class="flex items-start gap-3 rounded-xl border p-3.5 text-left transition {roleDomain ===
							'marketing'
								? 'border-fuchsia-500/55 bg-fuchsia-500/10 ring-1 ring-fuchsia-500/20'
								: 'border-white/[0.08] bg-zinc-950/70 hover:border-white/15'}"
						>
							<Megaphone class="mt-0.5 h-4 w-4 shrink-0 text-fuchsia-400" aria-hidden="true" />
							<div>
								<p class="text-xs font-semibold text-zinc-100">{ROLE_DOMAIN_META.marketing.label}</p>
								<p class="mt-0.5 text-[11px] text-zinc-400">{ROLE_DOMAIN_META.marketing.description}</p>
							</div>
						</button>
					</div>
				</div>

				<div>
					<span class="block text-xs font-medium text-zinc-200">Availability status</span>
					<div class="mt-2 grid gap-2.5 sm:grid-cols-2">
						{#each availabilityOptions as [value, meta]}
							<label
								class="flex cursor-pointer items-start gap-2.5 rounded-xl border p-3.5 transition {selectedAvailability ===
								value
									? 'border-emerald-500/55 bg-emerald-500/10 ring-1 ring-emerald-500/20'
									: 'border-white/[0.08] bg-zinc-950/70 hover:border-white/15'}"
							>
								<input
									type="radio"
									name="availability"
									{value}
									bind:group={selectedAvailability}
									class="mt-0.5 accent-emerald-500"
								/>
								<div>
									<p class="text-xs font-semibold text-zinc-100">{meta.label}</p>
									<p class="mt-0.5 text-[11px] leading-relaxed text-zinc-400">{meta.description}</p>
								</div>
							</label>
						{/each}
					</div>
				</div>

				<div>
					<div class="flex items-center justify-between">
						<label for="skillInput" class="block text-xs font-medium text-zinc-200">
							Core tech stack
						</label>
						<span class="font-mono text-[10px] text-zinc-500">{skills.length}/25</span>
					</div>
					<input type="hidden" name="skillsCsv" value={skills.join(',')} />
					<div class="mt-1.5 flex gap-2">
						<input
							id="skillInput"
							type="text"
							bind:value={skillInput}
							onkeydown={onSkillKeydown}
							placeholder="Add skill (Go, SvelteKit, PostgreSQL...) + Enter"
							class="field-input flex-1"
						/>
						<button
							type="button"
							onclick={() => addSkill()}
							class="inline-flex min-h-[42px] shrink-0 items-center gap-1 rounded-xl border border-white/[0.1] bg-zinc-800 px-3.5 py-2 text-xs font-medium text-zinc-100 transition hover:bg-zinc-700"
						>
							<Plus class="h-3.5 w-3.5" aria-hidden="true" />
							Add
						</button>
					</div>

					<div class="mt-2.5 flex flex-wrap items-center gap-1.5">
						<span class="text-[11px] text-zinc-500">Quick add:</span>
						{#each suggestedSkills as suggestion}
							{#if !skills.some((s) => s.toLowerCase() === suggestion.toLowerCase())}
								<button
									type="button"
									onclick={() => addSkill(suggestion)}
									class="rounded-md border border-white/[0.07] bg-zinc-950 px-2 py-0.5 font-mono text-[11px] text-zinc-400 transition hover:border-emerald-500/40 hover:text-emerald-300"
								>
									+ {suggestion}
								</button>
							{/if}
						{/each}
					</div>

					{#if skills.length > 0}
						<div class="mt-3 flex flex-wrap gap-2">
							{#each skills as skill}
								<span
									class="inline-flex items-center gap-1.5 rounded-full border border-emerald-500/30 bg-emerald-500/10 px-3 py-1 font-mono text-xs text-emerald-200"
								>
									{skill}
									<button
										type="button"
										onclick={() => removeSkill(skill)}
										class="rounded-full p-0.5 text-emerald-300/70 transition hover:bg-rose-500/20 hover:text-rose-200"
										aria-label={`Remove ${skill}`}
									>
										<X class="h-3 w-3" aria-hidden="true" />
									</button>
								</span>
							{/each}
						</div>
					{/if}
				</div>
			</section>

			<!-- Section 3: Links -->
			<section class="surface-card space-y-4 p-5 sm:p-7">
				<div class="flex items-center gap-2 border-b border-white/[0.06] pb-3">
					<Link2 class="h-4 w-4 text-emerald-400" aria-hidden="true" />
					<h2 class="text-sm font-semibold text-zinc-100">External Links</h2>
				</div>

				<div class="grid gap-4 sm:grid-cols-2">
					<div>
						<label for="githubUrl" class="block text-xs font-medium text-zinc-200">GitHub URL</label>
						<input
							id="githubUrl"
							name="githubUrl"
							type="url"
							value={data.user.profile.github_url}
							placeholder="https://github.com/username"
							class="field-input mt-1.5"
						/>
					</div>
					<div>
						<label for="linkedinUrl" class="block text-xs font-medium text-zinc-200">LinkedIn URL</label>
						<input
							id="linkedinUrl"
							name="linkedinUrl"
							type="url"
							value={data.user.profile.linkedin_url}
							placeholder="https://linkedin.com/in/username"
							class="field-input mt-1.5"
						/>
					</div>
					<div class="sm:col-span-2">
						<label for="websiteUrl" class="block text-xs font-medium text-zinc-200">
							Personal website / portfolio
						</label>
						<input
							id="websiteUrl"
							name="websiteUrl"
							type="url"
							value={data.user.profile.website_url}
							placeholder="https://yourdomain.dev"
							class="field-input mt-1.5"
						/>
					</div>
				</div>
			</section>

			<div class="flex items-center justify-end gap-3 pt-1">
				<a
					href={`/@${data.user.username}`}
					class="inline-flex min-h-[44px] items-center rounded-xl border border-white/[0.08] bg-zinc-900/70 px-4 py-2 text-xs font-medium text-zinc-300 transition hover:bg-zinc-800 hover:text-zinc-100"
				>
					Cancel
				</a>
				<button
					type="submit"
					disabled={saving}
					class="inline-flex min-h-[44px] items-center gap-2 rounded-xl bg-emerald-500 px-6 py-2.5 text-sm font-semibold text-zinc-950 shadow-[0_8px_24px_-8px_rgba(16,185,129,0.55)] transition hover:bg-emerald-400 active:scale-[0.99] disabled:opacity-60"
				>
					<Save class="h-4 w-4" aria-hidden="true" />
					<span>{saving ? 'Saving...' : 'Save profile'}</span>
				</button>
			</div>
		</form>
	</div>
</div>
