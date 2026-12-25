<script lang="ts">
	import { enhance } from '$app/forms';
	import type { ActionData } from './$types';
	import Logo from '$lib/components/Logo.svelte';
	import { ArrowRight, Check, Eye, EyeOff } from '@lucide/svelte';

	let { form }: { form: ActionData } = $props();
	let submitting = $state(false);
	let showPassword = $state(false);
</script>

<svelte:head>
	<title>Join DevHub — Software Engineers Hub</title>
</svelte:head>

<div class="relative overflow-hidden">
	<div
		aria-hidden="true"
		class="page-glow pointer-events-none absolute inset-x-0 top-0 h-80 [mask-image:linear-gradient(to_bottom,black,transparent)]"
	></div>

	<div class="relative mx-auto flex min-h-[calc(100vh-11rem)] max-w-md flex-col justify-center px-4 py-10 sm:px-6">
		<div class="surface-card p-6 sm:p-8">
			<div class="flex items-center gap-3.5">
				<Logo size="md" showWordmark={false} />
				<div>
					<p class="font-mono text-[10px] font-semibold uppercase tracking-[0.16em] text-emerald-400">
						DevHub // New Builder
					</p>
					<h1 class="mt-0.5 text-xl font-bold tracking-[-0.02em] text-zinc-50">
						Create your engineer profile
					</h1>
				</div>
			</div>

			<div class="mt-4 flex flex-wrap gap-2">
				<span class="inline-flex items-center gap-1 rounded-full border border-emerald-500/25 bg-emerald-500/10 px-2.5 py-0.5 font-mono text-[10px] text-emerald-300">
					<Check class="h-3 w-3" aria-hidden="true" />
					50,000 free AI tokens
				</span>
				<span class="inline-flex items-center gap-1 rounded-full border border-white/[0.08] bg-zinc-900/70 px-2.5 py-0.5 font-mono text-[10px] text-zinc-300">
					<Check class="h-3 w-3 text-emerald-400" aria-hidden="true" />
					Public /@handle + PDF CV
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
						placeholder="Ada Lovelace"
						class="field-input mt-1.5"
					/>
					{#if form?.fieldErrors?.displayName?.[0]}
						<p id="displayName-error" class="mt-1 text-xs text-rose-300">
							{form.fieldErrors.displayName[0]}
						</p>
					{/if}
				</div>

				<div>
					<label for="username" class="block text-xs font-medium text-zinc-200">
						Developer handle
					</label>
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
							placeholder="ada_dev"
							class="field-input pl-8 font-mono"
						/>
					</div>
					{#if form?.fieldErrors?.username?.[0]}
						<p id="username-error" class="mt-1 text-xs text-rose-300">
							{form.fieldErrors.username[0]}
						</p>
					{:else}
						<p id="username-hint" class="mt-1 font-mono text-[11px] text-zinc-500">
							Your profile will live at devhub/@handle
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
						placeholder="ada@example.com"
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
					class="mt-2 inline-flex min-h-[44px] w-full items-center justify-center gap-2 rounded-xl bg-emerald-500 px-4 py-2.5 text-sm font-semibold text-zinc-950 shadow-[0_8px_24px_-8px_rgba(16,185,129,0.55)] transition hover:bg-emerald-400 active:scale-[0.99] disabled:opacity-60"
				>
					<span>{submitting ? 'Creating account...' : 'Create account'}</span>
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
