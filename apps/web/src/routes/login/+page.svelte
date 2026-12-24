<script lang="ts">
	import { enhance } from '$app/forms';
	import type { ActionData } from './$types';
	import { ArrowRight, Code2 } from '@lucide/svelte';

	let { form }: { form: ActionData } = $props();
	let submitting = $state(false);
</script>

<svelte:head>
	<title>Sign in — DevHub</title>
</svelte:head>

<div class="mx-auto flex max-w-md flex-col justify-center px-4 py-16 sm:px-6">
	<div class="rounded-2xl border border-zinc-800 bg-zinc-900/60 p-7 shadow-xl">
		<div class="flex items-center gap-2.5">
			<span
				class="flex h-9 w-9 items-center justify-center rounded-lg bg-emerald-500/15 text-emerald-400 ring-1 ring-emerald-500/30"
			>
				<Code2 class="h-4 w-4" />
			</span>
			<div>
				<h1 class="text-lg font-semibold text-zinc-50">Welcome back</h1>
				<p class="text-xs text-zinc-400">Sign in to your DevHub builder account.</p>
			</div>
		</div>

		{#if form?.error}
			<div
				class="mt-5 rounded-lg border border-rose-500/30 bg-rose-500/10 px-3.5 py-2.5 text-xs text-rose-200"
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
				<label for="email" class="block text-xs font-medium text-zinc-300">Email</label>
				<input
					id="email"
					name="email"
					type="email"
					required
					value={form?.email ?? ''}
					placeholder="ada@example.com"
					class="mt-1.5 w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60 focus:ring-1 focus:ring-emerald-500/40"
				/>
			</div>

			<div>
				<label for="password" class="block text-xs font-medium text-zinc-300">Password</label>
				<input
					id="password"
					name="password"
					type="password"
					required
					placeholder="••••••••"
					class="mt-1.5 w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60 focus:ring-1 focus:ring-emerald-500/40"
				/>
			</div>

			<button
				type="submit"
				disabled={submitting}
				class="mt-2 inline-flex w-full items-center justify-center gap-2 rounded-lg bg-emerald-500 px-4 py-2.5 text-sm font-semibold text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-60"
			>
				<span>{submitting ? 'Signing in...' : 'Sign in'}</span>
				<ArrowRight class="h-4 w-4" />
			</button>
		</form>

		<p class="mt-5 text-center text-xs text-zinc-400">
			New to DevHub?
			<a href="/register" class="font-medium text-emerald-400 hover:text-emerald-300">
				Create an account
			</a>
		</p>
	</div>
</div>
