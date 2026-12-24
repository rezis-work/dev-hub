<script lang="ts">
	import { enhance } from '$app/forms';
	import type { ActionData, PageData } from './$types';
	import ImageUploader from '$lib/components/ImageUploader.svelte';
	import { AVAILABILITY_META, type AvailabilityStatus } from '$lib/types';
	import { CheckCircle2, ExternalLink, Plus, Save, X } from '@lucide/svelte';

	let { data, form }: { data: PageData; form: ActionData } = $props();

	let saving = $state(false);
	let avatarUrl = $state('');
	let skills = $state<string[]>([]);
	let skillInput = $state('');
	let selectedAvailability = $state<AvailabilityStatus>('open_to_side_projects');

	$effect(() => {
		avatarUrl = data.user.profile.avatar_url ?? '';
		skills = [...(data.user.profile.skills ?? [])];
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

	function addSkill() {
		const trimmed = skillInput.trim();
		if (!trimmed) return;
		if (!skills.some((s) => s.toLowerCase() === trimmed.toLowerCase()) && skills.length < 25) {
			skills = [...skills, trimmed];
		}
		skillInput = '';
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

<div class="mx-auto max-w-3xl px-4 py-10 sm:px-6">
	<div class="mb-6 flex flex-wrap items-center justify-between gap-4">
		<div>
			<h1 class="text-2xl font-bold tracking-tight text-zinc-50">Developer Profile</h1>
			<p class="mt-1 text-sm text-zinc-400">
				Customize your public builder profile, availability, and tech stack.
			</p>
		</div>
		<a
			href={`/@${data.user.username}`}
			class="inline-flex items-center gap-1.5 rounded-lg border border-zinc-800 bg-zinc-900 px-3 py-1.5 text-xs font-medium text-zinc-200 transition hover:border-zinc-700 hover:bg-zinc-800"
		>
			<span>View /@{data.user.username}</span>
			<ExternalLink class="h-3.5 w-3.5" />
		</a>
	</div>

	{#if form?.saved}
		<div
			class="mb-6 flex items-center gap-2 rounded-xl border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-200"
		>
			<CheckCircle2 class="h-4 w-4 text-emerald-400" />
			<span>Profile saved! Your public page is updated.</span>
		</div>
	{/if}

	{#if form?.error}
		<div
			class="mb-6 rounded-xl border border-rose-500/30 bg-rose-500/10 px-4 py-3 text-sm text-rose-200"
		>
			{form.error}
		</div>
	{/if}

	<form
		method="POST"
		class="space-y-6 rounded-2xl border border-zinc-800 bg-zinc-900/50 p-6 sm:p-8"
		{@attach (formEl) =>
			enhance(formEl, () => {
				saving = true;
				return async ({ update }) => {
					saving = false;
					await update({ reset: false });
				};
			}).destroy}
	>
		<ImageUploader
			bind:value={avatarUrl}
			name="avatarUrl"
			kind="avatar"
			variant="avatar"
			label="Profile Photo"
			fallbackText={initials}
		/>

		<div class="grid gap-4 sm:grid-cols-2">
			<div>
				<label for="displayName" class="block text-xs font-medium text-zinc-300">Display name</label>
				<input
					id="displayName"
					name="displayName"
					type="text"
					required
					value={data.user.profile.display_name}
					class="mt-1.5 w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 outline-none focus:border-emerald-500/60"
				/>
			</div>

			<div>
				<label for="location" class="block text-xs font-medium text-zinc-300">Location / Timezone</label>
				<input
					id="location"
					name="location"
					type="text"
					value={data.user.profile.location}
					placeholder="Tbilisi / Remote (UTC+4)"
					class="mt-1.5 w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60"
				/>
			</div>
		</div>

		<div class="grid gap-4 sm:grid-cols-3">
			<div class="sm:col-span-2">
				<label for="headline" class="block text-xs font-medium text-zinc-300">Engineering headline</label>
				<input
					id="headline"
					name="headline"
					type="text"
					maxlength="140"
					value={data.user.profile.headline}
					placeholder="Full-Stack & AI Engineer · SvelteKit, Go, LangGraph"
					class="mt-1.5 w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60"
				/>
			</div>
			<div>
				<label for="yearsExperience" class="block text-xs font-medium text-zinc-300">
					Years of experience
				</label>
				<input
					id="yearsExperience"
					name="yearsExperience"
					type="number"
					min="0"
					max="70"
					value={data.user.profile.years_experience}
					class="mt-1.5 w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 outline-none focus:border-emerald-500/60"
				/>
			</div>
		</div>

		<div>
			<label for="bio" class="block text-xs font-medium text-zinc-300">Bio &amp; what you're building</label>
			<textarea
				id="bio"
				name="bio"
				rows="4"
				maxlength="2000"
				placeholder="Share your engineering background, favorite systems, and what kinds of startups or side projects excite you..."
				class="mt-1.5 w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60"
			>{data.user.profile.bio}</textarea>
		</div>

		<div>
			<span class="block text-xs font-medium text-zinc-300">Availability status</span>
			<div class="mt-2 grid gap-2.5 sm:grid-cols-2">
				{#each availabilityOptions as [value, meta]}
					<label
						class="flex cursor-pointer items-start gap-2.5 rounded-xl border p-3 transition {selectedAvailability ===
						value
							? 'border-emerald-500/60 bg-emerald-500/10'
							: 'border-zinc-800 bg-zinc-950/60 hover:border-zinc-700'}"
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
							<p class="mt-0.5 text-[11px] text-zinc-400">{meta.description}</p>
						</div>
					</label>
				{/each}
			</div>
		</div>

		<div>
			<label for="skillInput" class="block text-xs font-medium text-zinc-300">
				Core tech stack ({skills.length}/25)
			</label>
			<input type="hidden" name="skillsCsv" value={skills.join(',')} />
			<div class="mt-1.5 flex gap-2">
				<input
					id="skillInput"
					type="text"
					bind:value={skillInput}
					onkeydown={onSkillKeydown}
					placeholder="Add skill (e.g. Go, SvelteKit, PostgreSQL, LangGraph) and press Enter"
					class="flex-1 rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60"
				/>
				<button
					type="button"
					onclick={addSkill}
					class="inline-flex items-center gap-1 rounded-lg border border-zinc-700 bg-zinc-800 px-3 py-2 text-xs font-medium text-zinc-100 hover:bg-zinc-700"
				>
					<Plus class="h-3.5 w-3.5" />
					Add
				</button>
			</div>

			{#if skills.length > 0}
				<div class="mt-3 flex flex-wrap gap-2">
					{#each skills as skill}
						<span
							class="inline-flex items-center gap-1.5 rounded-full border border-zinc-700 bg-zinc-800/80 px-2.5 py-1 font-mono text-xs text-zinc-200"
						>
							{skill}
							<button
								type="button"
								onclick={() => removeSkill(skill)}
								class="text-zinc-400 hover:text-rose-300"
								aria-label={`Remove ${skill}`}
							>
								<X class="h-3 w-3" />
							</button>
						</span>
					{/each}
				</div>
			{/if}
		</div>

		<div class="grid gap-4 border-t border-zinc-800 pt-6 sm:grid-cols-2">
			<div>
				<label for="githubUrl" class="block text-xs font-medium text-zinc-300">GitHub URL</label>
				<input
					id="githubUrl"
					name="githubUrl"
					type="url"
					value={data.user.profile.github_url}
					placeholder="https://github.com/username"
					class="mt-1.5 w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60"
				/>
			</div>
			<div>
				<label for="linkedinUrl" class="block text-xs font-medium text-zinc-300">LinkedIn URL</label>
				<input
					id="linkedinUrl"
					name="linkedinUrl"
					type="url"
					value={data.user.profile.linkedin_url}
					placeholder="https://linkedin.com/in/username"
					class="mt-1.5 w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60"
				/>
			</div>
			<div class="sm:col-span-2">
				<label for="websiteUrl" class="block text-xs font-medium text-zinc-300">Personal website</label>
				<input
					id="websiteUrl"
					name="websiteUrl"
					type="url"
					value={data.user.profile.website_url}
					placeholder="https://yourdomain.dev"
					class="mt-1.5 w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60"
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
				<span>{saving ? 'Saving...' : 'Save profile'}</span>
			</button>
		</div>
	</form>
</div>
