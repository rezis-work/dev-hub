<script lang="ts">
	import {
		hasAudio,
		hasScreenShare,
		hasVideo,
		type Call,
		type StreamVideoParticipant
	} from '@stream-io/video-client';
	import { MicOff, Monitor, User } from '@lucide/svelte';

	let {
		call,
		participant,
		trackType = 'videoTrack',
		compact = false
	}: {
		call: Call;
		participant: StreamVideoParticipant;
		trackType?: 'videoTrack' | 'screenShareTrack';
		compact?: boolean;
	} = $props();

	let videoEl = $state<HTMLVideoElement | null>(null);
	let audioEl = $state<HTMLAudioElement | null>(null);

	const isScreen = $derived(trackType === 'screenShareTrack');
	const showVideo = $derived(
		isScreen ? hasScreenShare(participant) : hasVideo(participant)
	);
	const isMuted = $derived(!hasAudio(participant));
	const displayName = $derived(participant.name || participant.userId || 'Engineer');
	const initials = $derived(
		displayName
			.split(' ')
			.map((p) => p[0])
			.join('')
			.slice(0, 2)
			.toUpperCase()
	);

	// Bind video track reactively via Stream Video SDK
	$effect(() => {
		const el = videoEl;
		const sessionId = participant.sessionId;
		const t = trackType;
		if (!el || !sessionId || !showVideo) return;

		const cleanup = call.bindVideoElement(el, sessionId, t);
		return () => {
			if (typeof cleanup === 'function') cleanup();
		};
	});

	// Bind remote audio track (skip local participant to avoid echo)
	$effect(() => {
		const el = audioEl;
		const sessionId = participant.sessionId;
		if (!el || !sessionId || participant.isLocalParticipant || isScreen) return;

		const cleanup = call.bindAudioElement(el, sessionId);
		return () => {
			if (typeof cleanup === 'function') cleanup();
		};
	});
</script>

<div
	class="relative flex h-full w-full items-center justify-center overflow-hidden rounded-2xl border bg-zinc-950 transition-[border-color,box-shadow] duration-200 {participant.isSpeaking &&
	!isScreen
		? 'border-emerald-400/70 shadow-[0_0_0_1px_rgba(52,211,153,0.35),0_0_28px_-6px_rgba(16,185,129,0.45)]'
		: 'border-white/[0.09]'}"
>
	<!-- Hidden remote audio sink (mounts only after user explicitly joins call) -->
	{#if !participant.isLocalParticipant && !isScreen}
		<!-- svelte-ignore a11y_autoplay -->
		<audio bind:this={audioEl} autoplay playsinline></audio>
	{/if}

	{#if showVideo}
		<video
			bind:this={videoEl}
			autoplay
			playsinline
			muted={participant.isLocalParticipant || isScreen}
			class="h-full w-full {isScreen ? 'bg-black object-contain' : 'object-cover'} {participant.isLocalParticipant &&
			!isScreen
				? '-scale-x-100'
				: ''}"
		></video>
	{:else}
		<div class="flex flex-col items-center justify-center gap-3 p-6 text-center">
			{#if participant.image}
				<img
					src={participant.image}
					alt={displayName}
					class="{compact ? 'h-12 w-12' : 'h-20 w-20 sm:h-24 sm:w-24'} rounded-full object-cover ring-2 {participant.isSpeaking
						? 'ring-emerald-400'
						: 'ring-white/15'}"
				/>
			{:else}
				<div
					class="flex {compact ? 'h-12 w-12 text-sm' : 'h-20 w-20 text-xl sm:h-24 sm:w-24 sm:text-2xl'} items-center justify-center rounded-full border border-emerald-500/30 bg-gradient-to-br from-emerald-500/20 to-zinc-900 font-mono font-bold text-emerald-300"
				>
					{initials || ''}
					{#if !initials}
						<User class="h-7 w-7" aria-hidden="true" />
					{/if}
				</div>
			{/if}
			{#if !compact}
				<p class="text-xs text-zinc-400">Camera off</p>
			{/if}
		</div>
	{/if}

	<!-- Bottom-left participant glass nameplate -->
	<div class="pointer-events-none absolute bottom-3 left-3 flex max-w-[calc(100%-24px)] items-center gap-1.5 rounded-full border border-white/15 bg-zinc-950/75 px-3 py-1 text-xs font-medium text-zinc-100 backdrop-blur-xl">
		{#if isScreen}
			<Monitor class="h-3.5 w-3.5 shrink-0 text-emerald-400" aria-hidden="true" />
		{:else if isMuted}
			<MicOff class="h-3.5 w-3.5 shrink-0 text-rose-400" aria-hidden="true" />
		{:else if participant.isSpeaking}
			<span class="h-2 w-2 shrink-0 rounded-full bg-emerald-400 animate-pulse"></span>
		{/if}
		<span class="truncate">
			{displayName}{participant.isLocalParticipant ? ' (You)' : ''}{isScreen ? ' · Screen' : ''}
		</span>
	</div>
</div>
