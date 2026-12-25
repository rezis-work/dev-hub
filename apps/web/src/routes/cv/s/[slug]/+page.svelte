<script lang="ts">
	import type { PageData } from './$types';
	import CVPreview from '$lib/components/CVPreview.svelte';
	import { ArrowLeft, Check, Copy, Printer } from '@lucide/svelte';

	let { data }: { data: PageData } = $props();
	let copied = $state(false);

	async function copyShareUrl() {
		try {
			await navigator.clipboard.writeText(window.location.href);
			copied = true;
			setTimeout(() => (copied = false), 2000);
		} catch {
			// Ignore clipboard errors
		}
	}
</script>

<svelte:head>
	<title>{data.cv.content.full_name || data.cv.title} — CV on DevHub</title>
	<meta
		name="description"
		content={data.cv.content.summary || `${data.cv.title} on DevHub`}
	/>
</svelte:head>

<div class="mx-auto max-w-4xl px-4 pb-12 pt-7 sm:px-6">
	<div class="surface-card no-print mb-6 flex flex-wrap items-center justify-between gap-3 px-4 py-3">
		{#if data.cv.author_username}
			<a
				href={`/@${data.cv.author_username}`}
				class="inline-flex items-center gap-1.5 text-xs font-medium text-zinc-300 transition hover:text-emerald-300"
			>
				<ArrowLeft class="h-3.5 w-3.5" aria-hidden="true" />
				Back to @{data.cv.author_username}
			</a>
		{:else}
			<a
				href="/"
				class="inline-flex items-center gap-1.5 text-xs font-medium text-zinc-300 transition hover:text-emerald-300"
			>
				<ArrowLeft class="h-3.5 w-3.5" aria-hidden="true" />
				Back to DevHub
			</a>
		{/if}

		<div class="flex items-center gap-2">
			<button
				type="button"
				onclick={copyShareUrl}
				class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl border border-white/[0.1] bg-zinc-950 px-3 py-1.5 text-xs font-medium text-zinc-200 transition hover:border-white/20"
			>
				{#if copied}
					<Check class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
					<span class="text-emerald-300">Copied</span>
				{:else}
					<Copy class="h-3.5 w-3.5" aria-hidden="true" />
					<span>Copy Link</span>
				{/if}
			</button>

			<button
				type="button"
				onclick={() => window.print()}
				class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl bg-emerald-500 px-4 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
			>
				<Printer class="h-3.5 w-3.5" aria-hidden="true" />
				Download / Print PDF
			</button>
		</div>
	</div>

	<CVPreview content={data.cv.content} template={data.cv.template} />
</div>
