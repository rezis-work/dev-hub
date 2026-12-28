<script lang="ts">
	import VoiceInputButton from '$lib/components/VoiceInputButton.svelte';
	import { Loader2, Mic, Sparkles, X } from '@lucide/svelte';

	let {
		section,
		sectionLabel,
		placeholder,
		quickPrompts = [],
		busy = false,
		onApply,
		onVoiceError
	}: {
		section: 'summary' | 'skills' | 'experience' | 'projects' | 'education';
		sectionLabel: string;
		placeholder: string;
		quickPrompts?: string[];
		busy?: boolean;
		onApply: (section: 'summary' | 'skills' | 'experience' | 'projects' | 'education', instruction: string) => Promise<void> | void;
		onVoiceError?: (msg: string) => void;
	} = $props();

	let open = $state(false);
	let prompt = $state('');

	async function submit(custom?: string) {
		const text = (custom ?? prompt).trim();
		if (text.length < 5 || busy) return;
		await onApply(section, text);
		if (!custom) prompt = '';
	}
</script>

<div class="w-full">
	{#if !open}
		<button
			type="button"
			onclick={() => (open = true)}
			class="inline-flex items-center gap-1.5 rounded-full border border-emerald-500/30 bg-emerald-500/10 px-2.5 py-1 text-[11px] font-medium text-emerald-300 transition hover:border-emerald-400/55 hover:bg-emerald-500/18"
		>
			<Sparkles class="h-3 w-3" aria-hidden="true" />
			<span>AI</span>
			<span class="text-emerald-500/60" aria-hidden="true">·</span>
			<Mic class="h-3 w-3" aria-hidden="true" />
			<span>Talk</span>
		</button>
	{:else}
		<div class="mt-2.5 rounded-xl border border-emerald-500/30 bg-emerald-950/20 p-3">
			<div class="flex items-center justify-between gap-2">
				<span class="inline-flex items-center gap-1.5 font-mono text-[10px] font-semibold uppercase tracking-wider text-emerald-300">
					<Sparkles class="h-3 w-3" aria-hidden="true" />
					AI Assistant · {sectionLabel}
				</span>
				<button
					type="button"
					onclick={() => (open = false)}
					aria-label={`Close AI assistant for ${sectionLabel}`}
					class="rounded-md p-1 text-zinc-400 transition hover:bg-zinc-800 hover:text-zinc-100"
				>
					<X class="h-3.5 w-3.5" aria-hidden="true" />
				</button>
			</div>

			<div class="mt-2 flex flex-col gap-2 sm:flex-row">
				<input
					type="text"
					bind:value={prompt}
					onkeydown={(e) => {
						if (e.key === 'Enter' && !e.shiftKey) {
							e.preventDefault();
							void submit();
						}
					}}
					{placeholder}
					aria-label={`Tell or speak to AI for ${sectionLabel}`}
					class="field-input flex-1 py-2 text-xs"
				/>
				<div class="flex items-center gap-1.5">
					<VoiceInputButton
						bind:value={prompt}
						compact={true}
						label="Talk"
						disabled={busy}
						{onVoiceError}
					/>
					<button
						type="button"
						disabled={busy || prompt.trim().length < 5}
						onclick={() => submit()}
						class="inline-flex h-9 shrink-0 items-center justify-center gap-1.5 rounded-xl bg-emerald-500 px-3.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-50"
					>
						{#if busy}
							<Loader2 class="h-3.5 w-3.5 animate-spin" aria-hidden="true" />
							<span>Working…</span>
						{:else}
							<Sparkles class="h-3.5 w-3.5" aria-hidden="true" />
							<span>Fill</span>
						{/if}
					</button>
				</div>
			</div>

			{#if quickPrompts.length > 0}
				<div class="mt-2 flex flex-wrap gap-1.5">
					{#each quickPrompts as qp}
						<button
							type="button"
							disabled={busy}
							onclick={() => submit(qp)}
							class="rounded-full border border-white/[0.08] bg-zinc-950/85 px-2.5 py-0.5 text-[10px] font-medium text-zinc-300 transition hover:border-emerald-500/45 hover:text-emerald-200 disabled:opacity-50"
						>
							+ {qp}
						</button>
					{/each}
				</div>
			{/if}
		</div>
	{/if}
</div>
