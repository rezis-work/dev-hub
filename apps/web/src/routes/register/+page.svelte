<script lang="ts">
	import { enhance } from '$app/forms';
	import type { ActionData } from './$types';
	import Logo from '$lib/components/Logo.svelte';
	import type { RoleDomain } from '$lib/types';
	import { ArrowRight, Check, Code2, Eye, EyeOff, Megaphone } from '@lucide/svelte';

	let { form }: { form: ActionData } = $props();
	let submitting = $state(false);
	let showPassword = $state(false);
	let roleDomain = $state<RoleDomain>('engineering');
	let selectedSpecialties = $state<string[]>([]);

	const marketingSpecialties = [
		'GTM & Launch',
		'Product Marketing',
		'DevRel & Content',
		'SEO & Organic',
		'Paid Acquisition',
		'Community Growth',
		'Brand & Copy'
	];

	$effect(() => {
		if (form?.values?.roleDomain === 'marketing' || form?.values?.roleDomain === 'engineering') {
			roleDomain = form.values.roleDomain;
		}
	});

	function toggleSpecialty(spec: string) {
		if (selectedSpecialties.includes(spec)) {
			selectedSpecialties = selectedSpecialties.filter((s) => s !== spec);
		} else if (selectedSpecialties.length < 6) {
			selectedSpecialties = [...selectedSpecialties, spec];
		}
	}
</script>

<svelte:head>
	<title>Join DevHub — Engineers, Founders &amp; Marketing Specialists</title>
</svelte:head>

<div class="relative overflow-hidden">
	<div
		aria-hidden="true"
		class="page-glow pointer-events-none absolute inset-x-0 top-0 h-80 [mask-image:linear-gradient(to_bottom,black,transparent)]"
	></div>

	<div class="relative mx-auto flex min-h-[calc(100vh-11rem)] max-w-lg flex-col justify-center px-4 py-10 sm:px-6">
		<div class="surface-card p-6 sm:p-8">
			<div class="flex items-center gap-3.5">
				<Logo size="md" showWordmark={false} />
				<div>
					<p class="font-mono text-[10px] font-semibold uppercase tracking-[0.16em] text-emerald-400">
						DevHub // New Member
					</p>
					<h1 class="mt-0.5 text-xl font-bold tracking-[-0.02em] text-zinc-50">
						Create your DevHub account
					</h1>
				</div>
			</div>

			<div class="mt-4 flex flex-wrap gap-2">
				<span class="inline-flex items-center gap-1 rounded-full border border-emerald-500/25 bg-emerald-500/10 px-2.5 py-0.5 font-mono text-[10px] text-emerald-300">
					<Check class="h-3 w-3" aria-hidden="true" />
					50,000 free AI tokens
				</span>
				<span class="inline-flex items-center gap-1 rounded-full border border-fuchsia-500/30 bg-fuchsia-500/10 px-2.5 py-0.5 font-mono text-[10px] text-fuchsia-300">
					<Check class="h-3 w-3" aria-hidden="true" />
					Swipe-match with startups &amp; founders
				</span>
			</div>

			{#if form?.error}
				<div
					role="alert"
					aria-live="assertive"
					class="mt-5 rounded-xl border border-rose-500/35 bg-rose-500/10 px-4 py-3 text-xs font-medium text-rose-200"
				>
					{form.error}
				</div>
			{/if}

			<form
				method="POST"
				class="mt-6 space-y-4"
				{@attach (formEl) =>
					enhance(formEl, () => {
						submitting = true;
						return async ({ update }) => {
							submitting = false;
							await update();
						};
					}).destroy}
			>
				<!-- Domain Selector: Engineering vs Marketing & Growth -->
				<div>
					<span class="block text-xs font-medium text-zinc-200">Register under your domain</span>
					<input type="hidden" name="roleDomain" value={roleDomain} />
					<input type="hidden" name="skillsCsv" value={roleDomain === 'marketing' ? selectedSpecialties.join(',') : ''} />
					<div class="mt-2 grid grid-cols-2 gap-2.5">
						<button
							type="button"
							onclick={() => (roleDomain = 'engineering')}
							class="flex flex-col items-start rounded-2xl border p-3.5 text-left transition {roleDomain ===
							'engineering'
								? 'border-emerald-500/55 bg-emerald-500/12 ring-1 ring-emerald-500/25'
								: 'border-white/[0.08] bg-zinc-950/80 hover:border-white/15'}"
						>
							<span class="flex h-8 w-8 items-center justify-center rounded-xl bg-emerald-500/15 text-emerald-300">
								<Code2 class="h-4 w-4" aria-hidden="true" />
							</span>
							<p class="mt-2.5 text-xs font-semibold text-zinc-100">Engineer / Founder</p>
							<p class="mt-0.5 text-[11px] leading-snug text-zinc-400">
								Ship startups, build AI CVs, request growth partners
							</p>
						</button>

						<button
							type="button"
							onclick={() => (roleDomain = 'marketing')}
							class="flex flex-col items-start rounded-2xl border p-3.5 text-left transition {roleDomain ===
							'marketing'
								? 'border-fuchsia-500/55 bg-fuchsia-500/12 ring-1 ring-fuchsia-500/25'
								: 'border-white/[0.08] bg-zinc-950/80 hover:border-white/15'}"
						>
							<span class="flex h-8 w-8 items-center justify-center rounded-xl bg-fuchsia-500/15 text-fuchsia-300">
								<Megaphone class="h-4 w-4" aria-hidden="true" />
							</span>
							<p class="mt-2.5 text-xs font-semibold text-zinc-100">Marketing &amp; Growth</p>
							<p class="mt-0.5 text-[11px] leading-snug text-zinc-400">
								Apply to startups &amp; match with founders Tinder-style
							</p>
						</button>
					</div>
				</div>

				{#if roleDomain === 'marketing'}
					<div class="rounded-2xl border border-fuchsia-500/25 bg-fuchsia-950/15 p-3.5">
						<p class="font-mono text-[10px] font-semibold uppercase tracking-wider text-fuchsia-300">
							Pick your marketing specialties (optional)
						</p>
						<div class="mt-2 flex flex-wrap gap-1.5">
							{#each marketingSpecialties as spec}
								<button
									type="button"
									onclick={() => toggleSpecialty(spec)}
									class="rounded-full border px-2.5 py-1 text-[11px] font-medium transition {selectedSpecialties.includes(
										spec
									)
										? 'border-fuchsia-400/60 bg-fuchsia-500/25 text-fuchsia-100'
										: 'border-white/10 bg-zinc-950 text-zinc-400 hover:border-fuchsia-500/40 hover:text-fuchsia-200'}"
								>
									{selectedSpecialties.includes(spec) ? '✓ ' : '+ '}{spec}
								</button>
							{/each}
						</div>
					</div>
				{/if}

				<div>
					<label for="displayName" class="block text-xs font-medium text-zinc-200">Display name</label>
					<input
						id="displayName"
						name="displayName"
						type="text"
						autocomplete="name"
						required
						aria-invalid={Boolean(form?.fieldErrors?.displayName?.[0])}
						aria-describedby={form?.fieldErrors?.displayName?.[0] ? 'displayName-error' : undefined}
						value={form?.values?.displayName ?? ''}
						placeholder={roleDomain === 'marketing' ? 'Maya Chen' : 'Ada Lovelace'}
						class="field-input mt-1.5"
					/>
					{#if form?.fieldErrors?.displayName?.[0]}
						<p id="displayName-error" class="mt-1 text-xs text-rose-300">
							{form.fieldErrors.displayName[0]}
						</p>
					{/if}
				</div>

				<div>
					<label for="username" class="block text-xs font-medium text-zinc-200">Handle</label>
					<div class="relative mt-1.5">
						<span
							aria-hidden="true"
							class="pointer-events-none absolute inset-y-0 left-3.5 flex items-center font-mono text-sm text-zinc-500"
						>
							@
						</span>
						<input
							id="username"
							name="username"
							type="text"
							autocomplete="username"
							autocapitalize="none"
							spellcheck="false"
							required
							aria-invalid={Boolean(form?.fieldErrors?.username?.[0])}
							aria-describedby={form?.fieldErrors?.username?.[0] ? 'username-error' : 'username-hint'}
							value={form?.values?.username ?? ''}
							placeholder={roleDomain === 'marketing' ? 'maya_growth' : 'ada_dev'}
							class="field-input pl-8 font-mono"
						/>
					</div>
					{#if form?.fieldErrors?.username?.[0]}
						<p id="username-error" class="mt-1 text-xs text-rose-300">
							{form.fieldErrors.username[0]}
						</p>
					{:else}
						<p id="username-hint" class="mt-1 font-mono text-[11px] text-zinc-500">
							Your public profile will live at /@handle
						</p>
					{/if}
				</div>

				<div>
					<label for="email" class="block text-xs font-medium text-zinc-200">Email address</label>
					<input
						id="email"
						name="email"
						type="email"
						autocomplete="email"
						inputmode="email"
						required
						aria-invalid={Boolean(form?.fieldErrors?.email?.[0])}
						aria-describedby={form?.fieldErrors?.email?.[0] ? 'email-error' : undefined}
						value={form?.values?.email ?? ''}
						placeholder="you@example.com"
						class="field-input mt-1.5"
					/>
					{#if form?.fieldErrors?.email?.[0]}
						<p id="email-error" class="mt-1 text-xs text-rose-300">{form.fieldErrors.email[0]}</p>
					{/if}
				</div>

				<div>
					<label for="password" class="block text-xs font-medium text-zinc-200">Password</label>
					<div class="relative mt-1.5">
						<input
							id="password"
							name="password"
							type={showPassword ? 'text' : 'password'}
							autocomplete="new-password"
							required
							minlength="8"
							aria-invalid={Boolean(form?.fieldErrors?.password?.[0])}
							aria-describedby={form?.fieldErrors?.password?.[0] ? 'password-error' : 'password-hint'}
							placeholder="At least 8 characters"
							class="field-input pr-11"
						/>
						<button
							type="button"
							onclick={() => (showPassword = !showPassword)}
							aria-label={showPassword ? 'Hide password' : 'Show password'}
							class="absolute inset-y-0 right-1.5 my-auto inline-flex h-8 w-8 items-center justify-center rounded-lg text-zinc-400 transition hover:bg-zinc-800 hover:text-zinc-200"
						>
							{#if showPassword}
								<EyeOff class="h-4 w-4" aria-hidden="true" />
							{:else}
								<Eye class="h-4 w-4" aria-hidden="true" />
							{/if}
						</button>
					</div>
					{#if form?.fieldErrors?.password?.[0]}
						<p id="password-error" class="mt-1 text-xs text-rose-300">
							{form.fieldErrors.password[0]}
						</p>
					{:else}
						<p id="password-hint" class="mt-1 text-[11px] text-zinc-500">
							Minimum 8 characters · password managers supported.
						</p>
					{/if}
				</div>

				<button
					type="submit"
					disabled={submitting}
					class="mt-2 inline-flex min-h-[44px] w-full items-center justify-center gap-2 rounded-xl px-4 py-2.5 text-sm font-semibold text-zinc-950 transition active:scale-[0.99] disabled:opacity-60 {roleDomain ===
					'marketing'
						? 'bg-gradient-to-r from-fuchsia-400 to-emerald-400 shadow-[0_8px_24px_-8px_rgba(232,121,249,0.5)] hover:opacity-95'
						: 'bg-emerald-500 shadow-[0_8px_24px_-8px_rgba(16,185,129,0.55)] hover:bg-emerald-400'}"
				>
					<span>
						{submitting
							? 'Creating account...'
							: roleDomain === 'marketing'
								? 'Join as Marketing Specialist'
								: 'Create Engineer Account'}
					</span>
					<ArrowRight class="h-4 w-4" aria-hidden="true" />
				</button>
			</form>

			<p class="mt-6 text-center text-xs text-zinc-400">
				Already have an account?
				<a href="/login" class="font-semibold text-emerald-400 transition hover:text-emerald-300">
					Sign in
				</a>
			</p>
		</div>
	</div>
</div>
