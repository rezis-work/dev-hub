<script lang="ts">
	import Logo from '$lib/components/Logo.svelte';
	import { RefreshCw, WifiOff } from '@lucide/svelte';

	function reloadPage() {
		window.location.reload();
	}
</script>

<svelte:head>
	<title>Offline · DevHub</title>
</svelte:head>

<div class="mx-auto flex min-h-[70vh] max-w-md flex-col items-center justify-center px-6 text-center">
	<div class="mb-6 flex flex-col items-center gap-4">
		<Logo size="lg" showBadge={false} />
		<span
			class="inline-flex items-center gap-1.5 rounded-full border border-amber-500/30 bg-amber-500/10 px-3 py-1 text-xs font-medium text-amber-300"
		>
			<WifiOff class="h-3.5 w-3.5" />
			You're offline
		</span>
	</div>

	<h1 class="text-xl font-semibold tracking-tight text-zinc-100">Connection interrupted</h1>
	<p class="mt-2 text-sm leading-relaxed text-zinc-400">
		DevHub couldn't reach the network right now. Previously visited pages stay cached — reconnect
		and tap retry to pick up right where you left off.
	</p>

	<div class="mt-6 flex items-center gap-3">
		<button
			type="button"
			onclick={reloadPage}
			class="inline-flex items-center gap-2 rounded-xl bg-emerald-500 px-4 py-2.5 text-sm font-semibold text-zinc-950 transition hover:bg-emerald-400 active:scale-95"
		>
			<RefreshCw class="h-4 w-4" />
			Try again
		</button>
		<a
			href="/"
			class="inline-flex items-center gap-2 rounded-xl border border-zinc-800 bg-zinc-900 px-4 py-2.5 text-sm font-medium text-zinc-200 transition hover:border-zinc-700 hover:bg-zinc-800"
		>
			Back to Feed
		</a>
	</div>
</div>
