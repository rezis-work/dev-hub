<script lang="ts">
	import { getDefaultCharacterAvatar, userInitials } from '$lib/avatars';
	import type { RoleDomain } from '$lib/types';

	let {
		src = '',
		name = '',
		username = '',
		roleDomain,
		size = 'md',
		shape = 'squircle',
		className = '',
		draggable = false
	}: {
		src?: string | null;
		name?: string | null;
		username?: string | null;
		roleDomain?: RoleDomain | string;
		size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl' | '2xl' | 'full';
		shape?: 'circle' | 'squircle' | 'rounded' | 'none';
		className?: string;
		draggable?: boolean;
	} = $props();

	let customFailed = $state(false);
	let presetFailed = $state(false);

	$effect(() => {
		void src;
		customFailed = false;
		presetFailed = false;
	});

	const seed = $derived((username || name || 'devhub').trim());
	const fallbackPreset = $derived(getDefaultCharacterAvatar(seed, roleDomain));
	const trimmedSrc = $derived((src ?? '').trim());

	const activeSrc = $derived.by(() => {
		if (trimmedSrc && !customFailed) return trimmedSrc;
		if (!presetFailed) return fallbackPreset.src;
		return '';
	});

	const sizeClass = $derived.by(() => {
		switch (size) {
			case 'xs':
				return 'h-5 w-5 text-[9px]';
			case 'sm':
				return 'h-7 w-7 text-[10px]';
			case 'md':
				return 'h-10 w-10 text-xs';
			case 'lg':
				return 'h-12 w-12 text-sm';
			case 'xl':
				return 'h-16 w-16 text-lg';
			case '2xl':
				return 'h-20 w-20 sm:h-24 sm:w-24 text-xl sm:text-2xl';
			case 'full':
				return 'h-full w-full text-sm';
		}
	});

	const shapeClass = $derived.by(() => {
		switch (shape) {
			case 'circle':
				return 'rounded-full';
			case 'rounded':
				return 'rounded-xl';
			case 'none':
				return '';
			default:
				return size === 'xs' || size === 'sm' ? 'rounded-lg' : 'rounded-2xl';
		}
	});

	function handleError() {
		if (trimmedSrc && !customFailed) {
			customFailed = true;
		} else {
			presetFailed = true;
		}
	}
</script>

<span
	class="relative inline-flex shrink-0 items-center justify-center overflow-hidden bg-zinc-900 select-none {sizeClass} {shapeClass} {className}"
>
	{#if activeSrc}
		<img
			src={activeSrc}
			alt={name || username || 'DevHub user'}
			{draggable}
			loading="lazy"
			decoding="async"
			onerror={handleError}
			class="h-full w-full object-cover object-top"
		/>
	{:else}
		<span
			class="flex h-full w-full items-center justify-center bg-gradient-to-br font-mono font-bold {roleDomain ===
			'marketing'
				? 'from-fuchsia-500/25 to-zinc-950 text-fuchsia-200'
				: 'from-emerald-500/25 to-zinc-950 text-emerald-200'}"
		>
			{userInitials(name, username)}
		</span>
	{/if}
</span>
