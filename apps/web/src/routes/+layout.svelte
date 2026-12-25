<script lang="ts">
	import '../app.css';
	import type { Snippet } from 'svelte';
	import type { LayoutData } from './$types';
	import { navigating } from '$app/state';
	import { pwa } from '$lib/pwa.svelte';
	import CopilotDrawer from '$lib/components/CopilotDrawer.svelte';
	import Footer from '$lib/components/Footer.svelte';
	import MobileDock from '$lib/components/MobileDock.svelte';
	import PWAControls from '$lib/components/PWAControls.svelte';
	import TopNav from '$lib/components/TopNav.svelte';

	let { data, children }: { data: LayoutData; children: Snippet } = $props();
	let copilotOpen = $state(false);

	$effect(() => {
		pwa.init();
	});

	function handleGlobalKeydown(e: KeyboardEvent) {
		if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
			e.preventDefault();
			copilotOpen = !copilotOpen;
		}
	}
</script>

<svelte:window onkeydown={handleGlobalKeydown} />

<!-- Ultra-crisp top navigation progress bar for instant app-like route feedback -->
{#if navigating.to}
	<div
		aria-hidden="true"
		class="no-print pointer-events-none fixed inset-x-0 top-0 z-50 h-[2px] overflow-hidden bg-emerald-500/15"
	>
		<div
			class="animate-route-progress h-full w-full bg-gradient-to-r from-transparent via-emerald-400 to-cyan-400"
		></div>
	</div>
{/if}

<div class="min-h-screen flex flex-col">
	<TopNav
		user={data.user}
		{copilotOpen}
		onOpenCopilot={() => (copilotOpen = true)}
	/>

	<main class="flex-1">
		{@render children()}
	</main>

	<div class="pb-28 md:pb-0">
		<Footer onOpenCopilot={() => (copilotOpen = true)} />
	</div>
</div>

<MobileDock
	user={data.user}
	{copilotOpen}
	onOpenCopilot={() => (copilotOpen = true)}
/>

<PWAControls />

<CopilotDrawer bind:open={copilotOpen} user={data.user} />
