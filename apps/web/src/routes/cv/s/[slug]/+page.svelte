<script lang="ts">
	import type { PageData } from './$types';
	import CVPreview from '$lib/components/CVPreview.svelte';
	import { ArrowLeft, Printer } from '@lucide/svelte';

	let { data }: { data: PageData } = $props();
</script>

<svelte:head>
	<title>{data.cv.content.full_name || data.cv.title} — CV on DevHub</title>
	<meta
		name="description"
		content={data.cv.content.summary || `${data.cv.title} on DevHub`}
	/>
</svelte:head>

<div class="mx-auto max-w-4xl px-4 py-8 sm:px-6">
	<div class="no-print mb-6 flex flex-wrap items-center justify-between gap-3">
		{#if data.cv.author_username}
			<a
				href={`/@${data.cv.author_username}`}
				class="inline-flex items-center gap-1.5 text-xs font-medium text-zinc-400 hover:text-zinc-100"
			>
				<ArrowLeft class="h-3.5 w-3.5" />
				Back to @{data.cv.author_username}
			</a>
		{:else}
			<a href="/" class="inline-flex items-center gap-1.5 text-xs text-zinc-400 hover:text-zinc-100">
				<ArrowLeft class="h-3.5 w-3.5" />
				DevHub
			</a>
		{/if}

		<button
			type="button"
			onclick={() => window.print()}
			class="inline-flex items-center gap-1.5 rounded-lg bg-emerald-500 px-3.5 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
		>
			<Printer class="h-3.5 w-3.5" />
			Download / Print PDF
		</button>
	</div>

	<CVPreview content={data.cv.content} template={data.cv.template} />
</div>
