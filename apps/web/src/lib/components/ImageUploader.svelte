<script lang="ts">
	import { Camera, ImagePlus, Link2, Loader2, Trash2, Upload } from '@lucide/svelte';

	let {
		value = $bindable(''),
		name,
		kind = 'general',
		variant = 'cover',
		label = 'Image',
		fallbackText = 'DH'
	}: {
		value: string;
		name: string;
		kind?: 'avatar' | 'project_cover' | 'general';
		variant?: 'avatar' | 'cover';
		label?: string;
		fallbackText?: string;
	} = $props();

	let uploading = $state(false);
	let dragOver = $state(false);
	let errorMsg = $state<string | null>(null);
	let showUrlInput = $state(false);
	let fileInputEl = $state<HTMLInputElement | null>(null);

	const MAX_BYTES = 5 * 1024 * 1024;
	const ALLOWED_TYPES = ['image/png', 'image/jpeg', 'image/webp', 'image/gif'];

	async function handleFile(file: File | undefined) {
		if (!file) return;
		errorMsg = null;

		if (!ALLOWED_TYPES.includes(file.type)) {
			errorMsg = 'Please upload a PNG, JPG, WebP, or GIF image.';
			return;
		}
		if (file.size > MAX_BYTES) {
			errorMsg = 'Image must be 5 MB or smaller.';
			return;
		}

		uploading = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			fd.append('kind', kind);

			const res = await fetch('/api/uploads/image', {
				method: 'POST',
				body: fd
			});
			const body = (await res.json()) as { url?: string; error?: string };
			if (!res.ok || !body.url) {
				errorMsg = body.error ?? 'Upload failed. Please try again.';
				return;
			}
			value = body.url;
		} catch (err) {
			errorMsg = err instanceof Error ? err.message : 'Network error during upload.';
		} finally {
			uploading = false;
			if (fileInputEl) fileInputEl.value = '';
		}
	}

	function onInputChange(e: Event) {
		const target = e.currentTarget as HTMLInputElement;
		void handleFile(target.files?.[0]);
	}

	function onDrop(e: DragEvent) {
		e.preventDefault();
		dragOver = false;
		void handleFile(e.dataTransfer?.files?.[0]);
	}
</script>

<div class="space-y-2">
	<div class="flex items-center justify-between gap-2">
		<span class="text-xs font-medium text-zinc-300">{label}</span>
		<button
			type="button"
			onclick={() => (showUrlInput = !showUrlInput)}
			class="inline-flex items-center gap-1 text-[11px] text-zinc-500 transition hover:text-zinc-200"
		>
			<Link2 class="h-3 w-3" />
			<span>{showUrlInput ? 'Hide URL' : 'Or paste URL'}</span>
		</button>
	</div>

	<input type="hidden" {name} {value} />
	<input
		bind:this={fileInputEl}
		type="file"
		accept="image/png,image/jpeg,image/webp,image/gif"
		onchange={onInputChange}
		class="hidden"
	/>

	{#if variant === 'avatar'}
		<div
			role="region"
			aria-label="Avatar image upload"
			ondragover={(e) => {
				e.preventDefault();
				dragOver = true;
			}}
			ondragleave={() => (dragOver = false)}
			ondrop={onDrop}
			class="flex flex-wrap items-center gap-4 rounded-xl border p-4 transition {dragOver
				? 'border-emerald-400/70 bg-emerald-500/10'
				: 'border-zinc-800 bg-zinc-950/70'}"
		>
			<button
				type="button"
				disabled={uploading}
				onclick={() => fileInputEl?.click()}
				class="group relative flex h-20 w-20 shrink-0 items-center justify-center overflow-hidden rounded-2xl border border-zinc-700/90 bg-zinc-900 transition hover:border-emerald-500/60"
				title="Upload profile photo"
			>
				{#if value}
					<img src={value} alt="Profile avatar" class="h-full w-full object-cover" />
				{:else}
					<span class="font-mono text-lg font-bold text-emerald-300">{fallbackText}</span>
				{/if}

				<span
					class="absolute inset-0 flex items-center justify-center bg-black/55 opacity-0 transition group-hover:opacity-100"
				>
					{#if uploading}
						<Loader2 class="h-5 w-5 animate-spin text-emerald-300" />
					{:else}
						<Camera class="h-5 w-5 text-white" />
					{/if}
				</span>
			</button>

			<div class="min-w-0 flex-1 space-y-2">
				<p class="text-xs font-medium text-zinc-200">
					{uploading ? 'Uploading photo...' : 'Upload or drag a profile photo'}
				</p>
				<p class="text-[11px] text-zinc-500">PNG, JPG, WebP, or GIF up to 5 MB. Square works best.</p>
				<div class="flex flex-wrap items-center gap-2 pt-0.5">
					<button
						type="button"
						disabled={uploading}
						onclick={() => fileInputEl?.click()}
						class="inline-flex items-center gap-1.5 rounded-lg border border-zinc-700 bg-zinc-900 px-3 py-1.5 text-xs font-medium text-zinc-100 transition hover:border-emerald-500/50 hover:bg-zinc-800 disabled:opacity-60"
					>
						{#if uploading}
							<Loader2 class="h-3.5 w-3.5 animate-spin" />
							Uploading...
						{:else}
							<Upload class="h-3.5 w-3.5 text-emerald-400" />
							Choose Photo
						{/if}
					</button>
					{#if value}
						<button
							type="button"
							onclick={() => (value = '')}
							class="inline-flex items-center gap-1 rounded-lg border border-zinc-800 px-2.5 py-1.5 text-xs text-zinc-400 transition hover:border-rose-500/40 hover:text-rose-300"
						>
							<Trash2 class="h-3.5 w-3.5" />
							Remove
						</button>
					{/if}
				</div>
			</div>
		</div>
	{:else}
		<div
			role="region"
			aria-label="Cover image upload"
			ondragover={(e) => {
				e.preventDefault();
				dragOver = true;
			}}
			ondragleave={() => (dragOver = false)}
			ondrop={onDrop}
			class="overflow-hidden rounded-xl border transition {dragOver
				? 'border-emerald-400/70 bg-emerald-500/10'
				: 'border-zinc-800 bg-zinc-950/70'}"
		>
			{#if value}
				<div class="relative aspect-[16/9] max-h-60 w-full overflow-hidden bg-zinc-950">
					<img src={value} alt="Project cover preview" class="h-full w-full object-cover" />
					<div class="absolute right-3 top-3 flex items-center gap-1.5">
						<button
							type="button"
							disabled={uploading}
							onclick={() => fileInputEl?.click()}
							class="inline-flex items-center gap-1 rounded-lg border border-zinc-700/80 bg-zinc-950/85 px-2.5 py-1.5 text-xs font-medium text-zinc-100 backdrop-blur-sm transition hover:bg-zinc-900"
						>
							{#if uploading}
								<Loader2 class="h-3.5 w-3.5 animate-spin" />
							{:else}
								<Upload class="h-3.5 w-3.5 text-emerald-400" />
							{/if}
							Replace
						</button>
						<button
							type="button"
							onclick={() => (value = '')}
							class="inline-flex items-center justify-center rounded-lg border border-zinc-700/80 bg-zinc-950/85 p-1.5 text-zinc-300 backdrop-blur-sm transition hover:text-rose-300"
							title="Remove image"
						>
							<Trash2 class="h-3.5 w-3.5" />
						</button>
					</div>
				</div>
			{:else}
				<button
					type="button"
					disabled={uploading}
					onclick={() => fileInputEl?.click()}
					class="flex w-full flex-col items-center justify-center px-6 py-8 text-center transition hover:bg-zinc-900/60"
				>
					<span
						class="flex h-10 w-10 items-center justify-center rounded-xl border border-zinc-800 bg-zinc-900 text-emerald-400"
					>
						{#if uploading}
							<Loader2 class="h-5 w-5 animate-spin" />
						{:else}
							<ImagePlus class="h-5 w-5" />
						{/if}
					</span>
					<p class="mt-3 text-xs font-semibold text-zinc-200">
						{uploading ? 'Uploading screenshot...' : 'Click or drag & drop startup cover image'}
					</p>
					<p class="mt-1 text-[11px] text-zinc-500">
						PNG, JPG, WebP, or GIF &middot; up to 5 MB &middot; 16:9 recommended
					</p>
				</button>
			{/if}
		</div>
	{/if}

	{#if showUrlInput}
		<input
			type="text"
			bind:value
			placeholder="https://... or /api/media/..."
			class="w-full rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-1.5 font-mono text-xs text-zinc-200 placeholder-zinc-500 outline-none focus:border-emerald-500/60"
		/>
	{/if}

	{#if errorMsg}
		<p class="text-xs text-rose-300">{errorMsg}</p>
	{/if}
</div>
