<script lang="ts">
	import { enhance } from '$app/forms';
	import type { ActionData } from './$types';
	import Logo from '$lib/components/Logo.svelte';
	import { ArrowRight, Eye, EyeOff, FileText, Rocket, Sparkles } from '@lucide/svelte';

	let { form }: { form: ActionData } = $props();
	let submitting = $state(false);
	let showPassword = $state(false);
</script>

<svelte:head>
	<title>Sign in — DevHub</title>
</svelte:head>

<div class="relative overflow-hidden">
	<div
		aria-hidden="true"
		class="page-glow pointer-events-none absolute inset-x-0 top-0 h-80 [mask-image:linear-gradient(to_bottom,black,transparent)]"
	></div>

	<div class="relative mx-auto flex min-h-[calc(100vh-11rem)] max-w-md flex-col justify-center px-4 py-12 sm:px-6">
		<div class="surface-card p-6 sm:p-8">
			<div class="flex items-center gap-3.5">
				<Logo size="md" showWordmark={false} />
				<div>
					<p class="font-mono text-[10px] font-semibold uppercase tracking-[0.16em] text-emerald-400">
						DevHub // Sign In
					</p>
					<h1 class="mt-0.5 text-xl font-bold tracking-[-0.02em] text-zinc-50">Welcome back</h1>
				</div>
			</div>
			<p class="mt-3 text-sm text-zinc-400">
				Continue building your AI engineering CV, shipping projects, and connecting with co-founders.
			</p>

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
					<label for="email" class="block text-xs font-medium text-zinc-200">Email address</label>
					<input
						id="email"
						name="email"
						type="email"
						autocomplete="email"
						inputmode="email"
						required
						value={form?.email ?? ''}
						placeholder="ada@example.com"
						class="field-input mt-1.5"
					/>
				</div>

				<div>
					<label for="password" class="block text-xs font-medium text-zinc-200">Password</label>
					<div class="relative mt-1.5">
						<input
							id="password"
							name="password"
							type={showPassword ? 'text' : 'password'}
							autocomplete="current-password"
							required
							placeholder="Enter your password"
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
				</div>

				<button
					type="submit"
					disabled={submitting}
					class="mt-2 inline-flex min-h-[44px] w-full items-center justify-center gap-2 rounded-xl bg-emerald-500 px-4 py-2.5 text-sm font-semibold text-zinc-950 shadow-[0_8px_24px_-8px_rgba(16,185,129,0.55)] transition hover:bg-emerald-400 active:scale-[0.99] disabled:opacity-60"
				>
					<span>{submitting ? 'Signing in...' : 'Sign in'}</span>
					<ArrowRight class="h-4 w-4" aria-hidden="true" />
				</button>
			</form>

			<p class="mt-6 text-center text-xs text-zinc-400">
				New to DevHub?
				<a
					href="/register"
					class="font-semibold text-emerald-400 transition hover:text-emerald-300"
				>
					Create your free account
				</a>
			</p>
		</div>

		<div class="mt-5 grid grid-cols-3 gap-2 text-center">
			<div class="rounded-xl border border-white/[0.06] bg-zinc-900/35 px-2.5 py-2.5">
				<FileText class="mx-auto h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
				<p class="mt-1 font-mono text-[10px] text-zinc-400">AI CV Studio</p>
			</div>
			<div class="rounded-xl border border-white/[0.06] bg-zinc-900/35 px-2.5 py-2.5">
				<Rocket class="mx-auto h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
				<p class="mt-1 font-mono text-[10px] text-zinc-400">Co-Founders</p>
			</div>
			<div class="rounded-xl border border-white/[0.06] bg-zinc-900/35 px-2.5 py-2.5">
				<Sparkles class="mx-auto h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
				<p class="mt-1 font-mono text-[10px] text-zinc-400">50k Free AI</p>
			</div>
		</div>
	</div>
</div>
