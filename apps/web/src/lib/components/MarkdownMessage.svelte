<script lang="ts">
	import { parseMarkdown, type InlineToken } from '$lib/markdown';
	import { Check, Copy } from '@lucide/svelte';

	let {
		content,
		onNavigate
	}: {
		content: string;
		onNavigate?: () => void;
	} = $props();

	let copiedBlockIdx = $state<number | null>(null);
	const blocks = $derived(parseMarkdown(content));

	async function copyCode(code: string, idx: number) {
		try {
			await navigator.clipboard.writeText(code);
			copiedBlockIdx = idx;
			setTimeout(() => {
				if (copiedBlockIdx === idx) copiedBlockIdx = null;
			}, 1800);
		} catch {
			// Ignore clipboard permission errors
		}
	}
</script>

{#snippet inlineTokens(tokens: InlineToken[])}
	{#each tokens as tok}
		{#if tok.type === 'strong'}
			<strong class="font-semibold text-zinc-50">{tok.text}</strong>
		{:else if tok.type === 'em'}
			<em class="italic text-zinc-200">{tok.text}</em>
		{:else if tok.type === 'code'}
			<code
				class="rounded-md border border-white/[0.08] bg-zinc-950/90 px-1.5 py-0.5 font-mono text-[11px] text-emerald-300"
			>
				{tok.text}
			</code>
		{:else if tok.type === 'link'}
			{#if tok.href.startsWith('/')}
				<a
					href={tok.href}
					onclick={() => onNavigate?.()}
					class="font-medium text-emerald-400 underline decoration-emerald-500/40 underline-offset-2 transition hover:text-emerald-300"
				>
					{tok.text}
				</a>
			{:else}
				<a
					href={tok.href}
					target="_blank"
					rel="noopener noreferrer"
					class="font-medium text-emerald-400 underline decoration-emerald-500/40 underline-offset-2 transition hover:text-emerald-300"
				>
					{tok.text}
				</a>
			{/if}
		{:else}
			{tok.text}
		{/if}
	{/each}
{/snippet}

<div class="space-y-2.5 text-[13px] leading-[1.6] text-zinc-200">
	{#each blocks as block, idx}
		{#if block.type === 'heading'}
			{#if block.level === 1}
				<h3 class="pt-1 text-sm font-bold tracking-[-0.01em] text-zinc-50">
					{@render inlineTokens(block.tokens)}
				</h3>
			{:else if block.level === 2}
				<h4 class="flex items-center gap-2 pt-1 text-[13px] font-bold tracking-[-0.01em] text-zinc-50">
					<span aria-hidden="true" class="h-1.5 w-1.5 rounded-full bg-emerald-400"></span>
					<span>{@render inlineTokens(block.tokens)}</span>
				</h4>
			{:else}
				<h5 class="flex items-center gap-1.5 pt-1 font-mono text-[11px] font-semibold uppercase tracking-[0.08em] text-emerald-300">
					<span aria-hidden="true" class="h-1.5 w-1.5 rounded-full bg-emerald-400/80"></span>
					<span>{@render inlineTokens(block.tokens)}</span>
				</h5>
			{/if}
		{:else if block.type === 'paragraph'}
			<p class="text-zinc-200">{@render inlineTokens(block.tokens)}</p>
		{:else if block.type === 'ul'}
			<ul class="space-y-1.5 pl-1">
				{#each block.items as item}
					<li class="flex items-start gap-2">
						<span aria-hidden="true" class="mt-[7px] h-1.5 w-1.5 shrink-0 rounded-full bg-emerald-400/75"></span>
						<span class="flex-1">{@render inlineTokens(item)}</span>
					</li>
				{/each}
			</ul>
		{:else if block.type === 'ol'}
			<ol class="space-y-1.5 pl-0.5">
				{#each block.items as item, itemIdx}
					<li class="flex items-start gap-2">
						<span
							class="mt-0.5 flex h-4 w-4 shrink-0 items-center justify-center rounded-full border border-emerald-500/35 bg-emerald-500/12 font-mono text-[10px] font-semibold text-emerald-300"
						>
							{itemIdx + 1}
						</span>
						<span class="flex-1">{@render inlineTokens(item)}</span>
					</li>
				{/each}
			</ol>
		{:else if block.type === 'blockquote'}
			<blockquote class="rounded-r-xl border-l-2 border-emerald-400/70 bg-emerald-500/[0.06] px-3 py-2 text-xs text-zinc-300">
				{@render inlineTokens(block.tokens)}
			</blockquote>
		{:else if block.type === 'code'}
			<div class="overflow-hidden rounded-xl border border-white/[0.08] bg-zinc-950">
				<div class="flex items-center justify-between border-b border-white/[0.06] bg-zinc-900/70 px-3 py-1.5">
					<span class="font-mono text-[10px] uppercase tracking-wider text-zinc-400">
						{block.lang || 'code'}
					</span>
					<button
						type="button"
						onclick={() => copyCode(block.code, idx)}
						class="inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 font-mono text-[10px] text-zinc-400 transition hover:bg-zinc-800 hover:text-zinc-100"
					>
						{#if copiedBlockIdx === idx}
							<Check class="h-3 w-3 text-emerald-400" aria-hidden="true" />
							<span class="text-emerald-300">Copied</span>
						{:else}
							<Copy class="h-3 w-3" aria-hidden="true" />
							<span>Copy</span>
						{/if}
					</button>
				</div>
				<pre class="overflow-x-auto p-3 font-mono text-[11px] leading-relaxed text-zinc-200"><code>{block.code}</code></pre>
			</div>
		{:else if block.type === 'hr'}
			<hr class="border-white/[0.08]" />
		{/if}
	{/each}
</div>
