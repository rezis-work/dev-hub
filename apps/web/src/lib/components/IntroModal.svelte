<script lang="ts">
	import { CheckCircle2, Send, Sparkles, X } from '@lucide/svelte';

	let {
		open = $bindable(false),
		recipientUsername,
		recipientName,
		defaultProjectSlug = '',
		defaultProjectTitle = '',
		defaultRole = ''
	}: {
		open: boolean;
		recipientUsername: string;
		recipientName: string;
		defaultProjectSlug?: string;
		defaultProjectTitle?: string;
		defaultRole?: string;
	} = $props();

	let roleTitle = $state('');
	let pitch = $state('');
	let sending = $state(false);
	let errorMsg = $state<string | null>(null);
	let sent = $state(false);

	$effect(() => {
		if (open) {
			roleTitle = defaultRole || 'Technical Co-Founder';
			pitch = defaultProjectTitle
				? `Hi ${recipientName}! I saw "${defaultProjectTitle}" on DevHub and would love to explore collaborating as ${defaultRole || 'a co-founder'}.`
				: `Hi ${recipientName}! I loved your profile on DevHub and would love to chat about building together.`;
			errorMsg = null;
			sent = false;
		}
	});

	async function submit() {
		if (pitch.trim().length < 10) {
			errorMsg = 'Write a short pitch of at least 10 characters.';
			return;
		}
		sending = true;
		errorMsg = null;
		try {
			const res = await fetch('/api/connections', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					recipient_username: recipientUsername,
					project_slug: defaultProjectSlug,
					role_title: roleTitle.trim(),
					pitch: pitch.trim()
				})
			});
			const body = (await res.json()) as { error?: string };
			if (!res.ok) {
				errorMsg = body.error ?? 'Failed to send intro request.';
				return;
			}
			sent = true;
		} catch (err) {
			errorMsg = err instanceof Error ? err.message : 'Network error';
		} finally {
			sending = false;
		}
	}
</script>

{#if open}
	<div
		class="fixed inset-0 z-50 flex items-center justify-center bg-black/70 p-4 backdrop-blur-sm"
		role="dialog"
		aria-modal="true"
	>
		<div class="w-full max-w-lg rounded-2xl border border-zinc-800 bg-zinc-950 p-6 shadow-2xl">
			<div class="flex items-start justify-between gap-3">
				<div>
					<h2 class="flex items-center gap-2 text-base font-semibold text-zinc-100">
						<Sparkles class="h-4 w-4 text-emerald-400" />
						<span>Send Co-Founder / Collaborator Intro</span>
					</h2>
					<p class="mt-0.5 text-xs text-zinc-400">
						To {recipientName} (<span class="font-mono">@{recipientUsername}</span>)
						{#if defaultProjectTitle}
							&middot; regarding <span class="text-emerald-300">{defaultProjectTitle}</span>
						{/if}
					</p>
				</div>
				<button
					type="button"
					onclick={() => (open = false)}
					class="rounded-lg p-1 text-zinc-500 hover:bg-zinc-900 hover:text-zinc-200"
				>
					<X class="h-4 w-4" />
				</button>
			</div>

			{#if sent}
				<div class="mt-5 rounded-xl border border-emerald-500/35 bg-emerald-500/10 p-5 text-center">
					<CheckCircle2 class="mx-auto h-7 w-7 text-emerald-400" />
					<p class="mt-2 text-sm font-semibold text-emerald-200">Intro sent to @{recipientUsername}!</p>
					<p class="mt-1 text-xs text-zinc-300">
						Once they accept, a 1:1 conversation opens automatically in your Messages inbox.
					</p>
					<div class="mt-4 flex justify-center gap-2">
						<a
							href="/messages"
							class="rounded-lg bg-emerald-500 px-3.5 py-1.5 text-xs font-semibold text-zinc-950 hover:bg-emerald-400"
						>
							Open Messages
						</a>
						<button
							type="button"
							onclick={() => (open = false)}
							class="rounded-lg border border-zinc-700 px-3.5 py-1.5 text-xs text-zinc-200 hover:bg-zinc-800"
						>
							Done
						</button>
					</div>
				</div>
			{:else}
				{#if errorMsg}
					<p
						class="mt-4 rounded-lg border border-rose-500/30 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
					>
						{errorMsg}
					</p>
				{/if}

				<div class="mt-5 space-y-4">
					<div>
						<label for="intro-role" class="block text-xs font-medium text-zinc-300">
							Target role / collaboration focus
						</label>
						<input
							id="intro-role"
							type="text"
							bind:value={roleTitle}
							maxlength="80"
							placeholder="e.g. Technical Co-Founder, Founding Frontend Engineer"
							class="mt-1.5 w-full rounded-lg border border-zinc-800 bg-zinc-900 px-3 py-2 text-sm text-zinc-100 outline-none focus:border-emerald-500/60"
						/>
					</div>

					<div>
						<label for="intro-pitch" class="block text-xs font-medium text-zinc-300">
							Your pitch &amp; background
						</label>
						<textarea
							id="intro-pitch"
							rows="4"
							bind:value={pitch}
							maxlength="2000"
							class="mt-1.5 w-full rounded-lg border border-zinc-800 bg-zinc-900 px-3 py-2 text-sm text-zinc-100 outline-none focus:border-emerald-500/60"
						></textarea>
					</div>

					<div class="flex justify-end gap-2 pt-1">
						<button
							type="button"
							onclick={() => (open = false)}
							class="rounded-lg border border-zinc-800 px-3.5 py-2 text-xs text-zinc-300 hover:bg-zinc-900"
						>
							Cancel
						</button>
						<button
							type="button"
							disabled={sending}
							onclick={submit}
							class="inline-flex items-center gap-1.5 rounded-lg bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-60"
						>
							<Send class="h-3.5 w-3.5" />
							{sending ? 'Sending...' : 'Send Intro'}
						</button>
					</div>
				</div>
			{/if}
		</div>
	</div>
{/if}
