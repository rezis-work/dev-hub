<script lang="ts">
	let {
		size = 'md',
		showWordmark = true,
		showBadge = false
	}: {
		size?: 'sm' | 'md' | 'lg';
		showWordmark?: boolean;
		showBadge?: boolean;
	} = $props();

	const dims = $derived(
		size === 'sm' ? 'h-7 w-7' : size === 'lg' ? 'h-10 w-10' : 'h-8 w-8'
	);
	const textSize = $derived(
		size === 'sm' ? 'text-sm' : size === 'lg' ? 'text-xl' : 'text-base'
	);
</script>

<span class="group inline-flex items-center gap-2.5 select-none">
	<span
		class="relative flex {dims} items-center justify-center rounded-xl shadow-[0_0_20px_-6px_rgba(16,185,129,0.55)] transition-transform duration-200 group-hover:scale-105"
	>
		<svg viewBox="0 0 64 64" fill="none" class="h-full w-full" aria-hidden="true">
			<defs>
				<linearGradient id="dh-bg" x1="6" y1="4" x2="58" y2="60" gradientUnits="userSpaceOnUse">
					<stop offset="0%" stop-color="#18181b" />
					<stop offset="100%" stop-color="#09090b" />
				</linearGradient>
				<linearGradient id="dh-accent" x1="10" y1="10" x2="54" y2="54" gradientUnits="userSpaceOnUse">
					<stop offset="0%" stop-color="#34d399" />
					<stop offset="55%" stop-color="#10b981" />
					<stop offset="100%" stop-color="#22d3ee" />
				</linearGradient>
				<linearGradient id="dh-ring" x1="0" y1="0" x2="64" y2="64" gradientUnits="userSpaceOnUse">
					<stop offset="0%" stop-color="#34d399" stop-opacity="0.75" />
					<stop offset="100%" stop-color="#22d3ee" stop-opacity="0.4" />
				</linearGradient>
			</defs>
			<rect
				x="2"
				y="2"
				width="60"
				height="60"
				rx="15"
				fill="url(#dh-bg)"
				stroke="url(#dh-ring)"
				stroke-width="2.5"
			/>
			<circle cx="32" cy="32" r="20" fill="#10b981" fill-opacity="0.1" />
			<path
				d="M23 20L12.5 32L23 44"
				stroke="url(#dh-accent)"
				stroke-width="4.5"
				stroke-linecap="round"
				stroke-linejoin="round"
			/>
			<path
				d="M41 20L51.5 32L41 44"
				stroke="url(#dh-accent)"
				stroke-width="4.5"
				stroke-linecap="round"
				stroke-linejoin="round"
			/>
			<path d="M32 19L37.5 32L32 45L26.5 32L32 19Z" fill="url(#dh-accent)" />
			<circle cx="32" cy="32" r="2.6" fill="#09090b" />
		</svg>
	</span>

	{#if showWordmark}
		<span class="flex items-center gap-1.5 font-bold tracking-tight {textSize}">
			<span class="text-zinc-50">Dev<span class="bg-gradient-to-r from-emerald-400 to-cyan-300 bg-clip-text text-transparent">Hub</span></span>
			{#if showBadge}
				<span
					class="rounded-md border border-emerald-500/30 bg-emerald-500/10 px-1.5 py-0.5 font-mono text-[10px] font-medium uppercase tracking-wider text-emerald-300"
				>
					beta
				</span>
			{/if}
		</span>
	{/if}
</span>
