<script lang="ts">
	import { browser } from '$app/environment';
	import { onDestroy } from 'svelte';
	import type { PageData } from './$types';
	import {
		hasScreenShare,
		StreamVideoClient,
		type Call,
		type StreamVideoParticipant
	} from '@stream-io/video-client';
	import CallVideoTile from '$lib/components/CallVideoTile.svelte';
	import Logo from '$lib/components/Logo.svelte';
	import { MEETING_TYPE_META, parseCallInviteMessage } from '$lib/types';
	import {
		ArrowLeft,
		Calendar,
		Check,
		Clock,
		Copy,
		Loader2,
		MessageSquare,
		Mic,
		MicOff,
		MonitorOff,
		MonitorUp,
		PhoneOff,
		Send,
		Users,
		Video,
		VideoOff,
		X
	} from '@lucide/svelte';

	let { data }: { data: PageData } = $props();

	interface InCallChatMsg {
		id: string;
		senderId: string;
		senderName: string;
		senderUsername: string;
		body: string;
		createdAt: string;
	}

	// Pre-join & call lifecycle state
	let phase = $state<'lobby' | 'joining' | 'joined' | 'left'>('lobby');
	let errorMsg = $state<string | null>(null);
	let micEnabled = $state(true);
	let camEnabled = $state(true);
	let screenSharing = $state(false);
	let copied = $state(false);

	// Local pre-join camera preview
	let previewVideoEl = $state<HTMLVideoElement | null>(null);
	let previewStream: MediaStream | null = null;
	let previewBlocked = $state(false);

	// Stream Video live instances
	let client: StreamVideoClient | null = null;
	let call = $state<Call | null>(null);
	let stageEl = $state<HTMLElement | null>(null);
	let participants = $state<StreamVideoParticipant[]>([]);
	let elapsedSec = $state(0);
	let timerHandle: number | null = null;
	let unsubs: (() => void)[] = [];

	// In-call live chat state
	let chatOpen = $state(true);
	let unreadCount = $state(0);
	let chatDraft = $state('');
	let sendingChat = $state(false);
	let chatMessages = $state<InCallChatMsg[]>([]);
	let chatListEl = $state<HTMLElement | null>(null);

	const meetingMeta = $derived(
		MEETING_TYPE_META[data.meeting.meeting_type] ?? MEETING_TYPE_META.cofounder_sync
	);
	const screenSharer = $derived(participants.find((p) => hasScreenShare(p)) ?? null);
	const elapsedLabel = $derived(
		`${String(Math.floor(elapsedSec / 60)).padStart(2, '0')}:${String(elapsedSec % 60).padStart(2, '0')}`
	);

	// Seed in-call chat from linked 1:1 conversation history (skipping call invite banners)
	$effect(() => {
		chatMessages = data.initialMessages
			.filter((m) => !parseCallInviteMessage(m.body))
			.map((m) => ({
				id: m.id,
				senderId: m.sender.user_id,
				senderName: m.sender.display_name,
				senderUsername: m.sender.username,
				body: m.body,
				createdAt: m.created_at
			}));
	});

	// Default chat closed on narrow mobile screens so video gets full canvas
	$effect(() => {
		if (!browser) return;
		if (window.innerWidth < 1024) {
			chatOpen = false;
		}
	});

	// Auto-scroll in-call chat when messages arrive
	$effect(() => {
		void chatMessages.length;
		if (chatOpen && chatListEl) {
			chatListEl.scrollTop = chatListEl.scrollHeight;
		}
	});

	// Pre-join local camera preview
	$effect(() => {
		if (!browser || phase !== 'lobby') return;
		if (!camEnabled) {
			stopPreviewStream();
			return;
		}
		let cancelled = false;
		void (async () => {
			try {
				if (!navigator.mediaDevices?.getUserMedia) {
					previewBlocked = true;
					return;
				}
				const stream = await navigator.mediaDevices.getUserMedia({ video: true, audio: false });
				if (cancelled) {
					stream.getTracks().forEach((t) => t.stop());
					return;
				}
				previewStream = stream;
				previewBlocked = false;
				if (previewVideoEl) {
					previewVideoEl.srcObject = stream;
				}
			} catch {
				previewBlocked = true;
			}
		})();

		return () => {
			cancelled = true;
			stopPreviewStream();
		};
	});

	// Bind Stream viewport observer once in call
	$effect(() => {
		if (phase === 'joined' && call && stageEl) {
			const cleanup = call.setViewport(stageEl);
			return () => {
				if (typeof cleanup === 'function') cleanup();
			};
		}
	});

	function stopPreviewStream() {
		if (previewStream) {
			previewStream.getTracks().forEach((t) => t.stop());
			previewStream = null;
		}
		if (previewVideoEl) {
			previewVideoEl.srcObject = null;
		}
	}

	function pushChatMessage(msg: InCallChatMsg) {
		if (chatMessages.some((m) => m.id === msg.id)) return;
		chatMessages = [...chatMessages, msg];
		if (!chatOpen && msg.senderId !== data.user.id) {
			unreadCount += 1;
		}
	}

	async function joinCall() {
		if (!browser || phase === 'joining' || phase === 'joined') return;
		errorMsg = null;
		phase = 'joining';
		stopPreviewStream();

		try {
			const streamClient = new StreamVideoClient({
				apiKey: data.stream.api_key,
				token: data.stream.token,
				user: {
					id: data.stream.user.id,
					name: data.stream.user.name,
					image: data.stream.user.image || undefined
				}
			});
			client = streamClient;

			const callInstance = streamClient.call('default', data.meeting.call_id);
			await callInstance.join({ create: true });

			// Apply pre-join mic / camera choices gracefully
			try {
				if (camEnabled) {
					await callInstance.camera.enable();
				} else {
					await callInstance.camera.disable();
				}
			} catch {
				camEnabled = false;
			}

			try {
				if (micEnabled) {
					await callInstance.microphone.enable();
				} else {
					await callInstance.microphone.disable();
				}
			} catch {
				micEnabled = false;
			}

			// Subscribe to participants, camera, mic, screen share
			const subParticipants = callInstance.state.participants$.subscribe((list) => {
				participants = [...list];
			});
			const subCam = callInstance.camera.state.status$.subscribe((st) => {
				camEnabled = st === 'enabled';
			});
			const subMic = callInstance.microphone.state.status$.subscribe((st) => {
				micEnabled = st === 'enabled';
			});
			const subScreen = callInstance.screenShare.state.status$.subscribe((st) => {
				screenSharing = st === 'enabled';
			});

			// Real-time in-call chat via Stream custom call events
			const offCustom = callInstance.on('custom', (event) => {
				const custom = event.custom as Record<string, unknown> | undefined;
				if (!custom || custom.kind !== 'devhub_chat') return;
				pushChatMessage({
					id: String(custom.id || `evt-${Date.now()}`),
					senderId: String(custom.sender_id || ''),
					senderName: String(custom.sender_name || 'Engineer'),
					senderUsername: String(custom.sender_username || ''),
					body: String(custom.body || ''),
					createdAt: String(custom.created_at || new Date().toISOString())
				});
			});

			unsubs = [
				() => subParticipants.unsubscribe(),
				() => subCam.unsubscribe(),
				() => subMic.unsubscribe(),
				() => subScreen.unsubscribe(),
				offCustom
			];

			call = callInstance;
			phase = 'joined';
			elapsedSec = 0;
			timerHandle = window.setInterval(() => {
				elapsedSec += 1;
			}, 1000);

			// Mark meeting live on backend if it was scheduled
			if (data.meeting.status === 'scheduled') {
				void fetch(`/api/calls/meetings/${encodeURIComponent(data.meeting.call_id)}`, {
					method: 'PATCH',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({ status: 'live' })
				});
			}
		} catch (err) {
			errorMsg =
				err instanceof Error
					? err.message
					: 'Could not connect to Stream Video call. Check camera/mic permissions and retry.';
			await teardownCall();
			phase = 'lobby';
		}
	}

	async function teardownCall() {
		if (timerHandle !== null) {
			window.clearInterval(timerHandle);
			timerHandle = null;
		}
		for (const fn of unsubs) {
			try {
				fn();
			} catch {
				// Ignore cleanup errors
			}
		}
		unsubs = [];

		if (call) {
			try {
				await call.leave();
			} catch {
				// Ignore leave errors on already-closed call
			}
			call = null;
		}
		if (client) {
			try {
				await client.disconnectUser();
			} catch {
				// Ignore disconnect errors
			}
			client = null;
		}
		participants = [];
		screenSharing = false;
	}

	async function leaveCall(endMeeting = false) {
		await teardownCall();
		if (endMeeting) {
			void fetch(`/api/calls/meetings/${encodeURIComponent(data.meeting.call_id)}`, {
				method: 'PATCH',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ status: 'ended' })
			});
		}
		phase = 'left';
	}

	async function toggleMic() {
		if (phase === 'lobby') {
			micEnabled = !micEnabled;
			return;
		}
		if (!call) return;
		try {
			await call.microphone.toggle();
		} catch (err) {
			errorMsg = err instanceof Error ? err.message : 'Microphone access blocked';
		}
	}

	async function toggleCamera() {
		if (phase === 'lobby') {
			camEnabled = !camEnabled;
			return;
		}
		if (!call) return;
		try {
			await call.camera.toggle();
		} catch (err) {
			errorMsg = err instanceof Error ? err.message : 'Camera access blocked';
		}
	}

	async function toggleScreenShare() {
		if (!call) return;
		try {
			await call.screenShare.toggle();
		} catch (err) {
			errorMsg = err instanceof Error ? err.message : 'Screen sharing cancelled or blocked';
		}
	}

	function toggleChat() {
		chatOpen = !chatOpen;
		if (chatOpen) {
			unreadCount = 0;
		}
	}

	async function copyInviteLink() {
		try {
			await navigator.clipboard.writeText(window.location.href);
			copied = true;
			setTimeout(() => (copied = false), 2000);
		} catch {
			// Ignore clipboard errors
		}
	}

	async function sendInCallChat(e: SubmitEvent) {
		e.preventDefault();
		const text = chatDraft.trim();
		if (!text || sendingChat) return;

		sendingChat = true;
		chatDraft = '';

		const msgId = `call-msg-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;
		const nowIso = new Date().toISOString();
		const localMsg: InCallChatMsg = {
			id: msgId,
			senderId: data.user.id,
			senderName: data.stream.user.name,
			senderUsername: data.user.username,
			body: text,
			createdAt: nowIso
		};
		pushChatMessage(localMsg);

		try {
			// 1. Broadcast instantaneously to everyone in the Stream Video room
			if (call) {
				await call.sendCustomEvent({
					kind: 'devhub_chat',
					id: msgId,
					sender_id: localMsg.senderId,
					sender_name: localMsg.senderName,
					sender_username: localMsg.senderUsername,
					body: localMsg.body,
					created_at: localMsg.createdAt
				});
			}

			// 2. Also persist into the founders' DevHub 1:1 conversation if linked
			if (data.meeting.conversation_id) {
				void fetch(
					`/api/messages/conversations/${encodeURIComponent(data.meeting.conversation_id)}`,
					{
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify({ body: text })
					}
				);
			}
		} catch {
			errorMsg = 'Could not deliver chat message';
		} finally {
			sendingChat = false;
		}
	}

	onDestroy(() => {
		stopPreviewStream();
		void teardownCall();
	});
</script>

<svelte:head>
	<title>{data.meeting.title} · DevHub Video</title>
</svelte:head>

{#if phase === 'lobby' || phase === 'joining'}
	<!-- Pre-Join Studio Lobby -->
	<div class="relative min-h-[calc(100vh-4rem)]">
		<div
			aria-hidden="true"
			class="page-glow pointer-events-none absolute inset-x-0 top-0 h-72 [mask-image:linear-gradient(to_bottom,black,transparent)]"
		></div>

		<div class="relative mx-auto max-w-5xl px-4 py-8 sm:px-6">
			<a
				href={data.meeting.conversation_id ? `/messages?c=${data.meeting.conversation_id}` : '/messages'}
				class="inline-flex items-center gap-1.5 rounded-lg px-2 py-1 text-xs font-medium text-zinc-400 transition hover:bg-zinc-900 hover:text-zinc-100"
			>
				<ArrowLeft class="h-3.5 w-3.5" aria-hidden="true" />
				Back to Messages
			</a>

			<div class="mt-5 grid gap-6 lg:grid-cols-12">
				<!-- Camera Preview Stage -->
				<div class="lg:col-span-7">
					<div class="surface-card relative aspect-video overflow-hidden bg-zinc-950">
						{#if camEnabled && !previewBlocked}
							<video
								bind:this={previewVideoEl}
								autoplay
								playsinline
								muted
								class="h-full w-full -scale-x-100 object-cover"
							></video>
						{:else}
							<div class="flex h-full w-full flex-col items-center justify-center gap-3 p-6 text-center">
								{#if data.user.profile.avatar_url}
									<img
										src={data.user.profile.avatar_url}
										alt={data.stream.user.name}
										class="h-20 w-20 rounded-full object-cover ring-2 ring-emerald-500/35"
									/>
								{:else}
									<div class="flex h-20 w-20 items-center justify-center rounded-full border border-emerald-500/35 bg-emerald-500/15 font-mono text-2xl font-bold text-emerald-300">
										{data.stream.user.name.slice(0, 2).toUpperCase()}
									</div>
								{/if}
								<p class="text-xs text-zinc-400">
									{previewBlocked ? 'Camera preview unavailable — you can still join with audio' : 'Camera is off'}
								</p>
							</div>
						{/if}

						<!-- Pre-join Mic / Cam Floating Controls -->
						<div class="absolute bottom-4 left-1/2 flex -translate-x-1/2 items-center gap-2.5 rounded-full border border-white/15 bg-zinc-950/80 px-3 py-2 backdrop-blur-xl">
							<button
								type="button"
								onclick={toggleMic}
								aria-label={micEnabled ? 'Mute microphone' : 'Unmute microphone'}
								class="inline-flex h-10 w-10 items-center justify-center rounded-full border transition {micEnabled
									? 'border-white/15 bg-zinc-800 text-zinc-100 hover:bg-zinc-700'
									: 'border-rose-500/50 bg-rose-500/20 text-rose-200'}"
							>
								{#if micEnabled}
									<Mic class="h-4 w-4" aria-hidden="true" />
								{:else}
									<MicOff class="h-4 w-4" aria-hidden="true" />
								{/if}
							</button>
							<button
								type="button"
								onclick={toggleCamera}
								aria-label={camEnabled ? 'Turn off camera' : 'Turn on camera'}
								class="inline-flex h-10 w-10 items-center justify-center rounded-full border transition {camEnabled
									? 'border-white/15 bg-zinc-800 text-zinc-100 hover:bg-zinc-700'
									: 'border-rose-500/50 bg-rose-500/20 text-rose-200'}"
							>
								{#if camEnabled}
									<Video class="h-4 w-4" aria-hidden="true" />
								{:else}
									<VideoOff class="h-4 w-4" aria-hidden="true" />
								{/if}
							</button>
						</div>
					</div>
				</div>

				<!-- Meeting Details & Join CTA -->
				<div class="surface-card flex flex-col justify-between p-6 lg:col-span-5">
					<div>
						<div class="flex flex-wrap items-center gap-2">
							<span class="rounded-full border px-2.5 py-0.5 text-[11px] font-medium {meetingMeta.badgeClass}">
								{meetingMeta.label}
							</span>
							{#if data.meeting.status === 'live'}
								<span class="inline-flex items-center gap-1.5 rounded-full border border-emerald-500/40 bg-emerald-500/15 px-2.5 py-0.5 font-mono text-[10px] font-semibold uppercase text-emerald-300">
									<span class="h-1.5 w-1.5 rounded-full bg-emerald-400 animate-pulse"></span>
									Live Room
								</span>
							{/if}
						</div>

						<h1 class="mt-3 text-2xl font-bold tracking-[-0.02em] text-zinc-50">
							{data.meeting.title}
						</h1>

						<div class="mt-3 flex flex-wrap items-center gap-3 text-xs text-zinc-400">
							{#if data.meeting.scheduled_for}
								<span class="inline-flex items-center gap-1.5">
									<Calendar class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
									{new Date(data.meeting.scheduled_for).toLocaleString([], {
										month: 'short',
										day: 'numeric',
										hour: '2-digit',
										minute: '2-digit'
									})}
								</span>
							{/if}
							<span class="inline-flex items-center gap-1.5">
								<Clock class="h-3.5 w-3.5 text-zinc-500" aria-hidden="true" />
								{data.meeting.duration_minutes} min
							</span>
						</div>

						{#if data.meeting.agenda}
							<div class="mt-4 rounded-xl border border-white/[0.07] bg-zinc-950/80 p-3.5">
								<p class="font-mono text-[10px] font-semibold uppercase tracking-wider text-zinc-500">
									Agenda
								</p>
								<p class="mt-1 whitespace-pre-line text-xs leading-relaxed text-zinc-300">
									{data.meeting.agenda}
								</p>
							</div>
						{/if}

						<div class="mt-4 space-y-2 border-t border-white/[0.06] pt-4 text-xs">
							<p class="font-mono text-[10px] uppercase tracking-wider text-zinc-500">Participants</p>
							<div class="flex flex-wrap gap-2">
								<span class="inline-flex items-center gap-1.5 rounded-full border border-white/10 bg-zinc-950 px-2.5 py-1 text-zinc-200">
									<span class="h-1.5 w-1.5 rounded-full bg-emerald-400"></span>
									{data.meeting.host.display_name} <span class="font-mono text-zinc-500">Host</span>
								</span>
								{#if data.meeting.guest}
									<span class="inline-flex items-center gap-1.5 rounded-full border border-white/10 bg-zinc-950 px-2.5 py-1 text-zinc-200">
										{data.meeting.guest.display_name}
									</span>
								{/if}
							</div>
						</div>
					</div>

					<div class="mt-6 space-y-2.5">
						{#if errorMsg}
							<div role="alert" class="rounded-xl border border-rose-500/35 bg-rose-500/10 px-3.5 py-2.5 text-xs text-rose-200">
								{errorMsg}
							</div>
						{/if}

						<button
							type="button"
							disabled={phase === 'joining'}
							onclick={joinCall}
							class="inline-flex min-h-[46px] w-full items-center justify-center gap-2 rounded-xl bg-emerald-500 px-5 py-3 text-sm font-semibold text-zinc-950 shadow-[0_10px_28px_-8px_rgba(16,185,129,0.6)] transition hover:bg-emerald-400 active:scale-[0.99] disabled:opacity-60"
						>
							{#if phase === 'joining'}
								<Loader2 class="h-4 w-4 animate-spin" aria-hidden="true" />
								<span>Connecting to Stream Video...</span>
							{:else}
								<Video class="h-4 w-4" aria-hidden="true" />
								<span>Join Video Call</span>
							{/if}
						</button>

						<button
							type="button"
							onclick={copyInviteLink}
							class="inline-flex min-h-[40px] w-full items-center justify-center gap-1.5 rounded-xl border border-white/[0.1] bg-zinc-950/90 px-4 py-2 text-xs font-medium text-zinc-200 transition hover:border-white/20 hover:bg-zinc-900"
						>
							{#if copied}
								<Check class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
								<span class="text-emerald-300">Invite link copied!</span>
							{:else}
								<Copy class="h-3.5 w-3.5" aria-hidden="true" />
								<span>Copy room invite link</span>
							{/if}
						</button>
					</div>
				</div>
			</div>
		</div>
	</div>
{:else if phase === 'joined' && call}
	<!-- Active Full-Viewport Studio Call Experience -->
	<div class="fixed inset-0 z-50 flex flex-col bg-[#070709] text-zinc-100">
		<!-- Top Glass Studio Bar -->
		<header
			class="flex shrink-0 items-center justify-between gap-3 border-b border-white/[0.08] bg-zinc-950/85 px-4 py-3 backdrop-blur-xl sm:px-5"
			style="padding-top: calc(env(safe-area-inset-top, 0px) + 10px);"
		>
			<div class="flex min-w-0 items-center gap-3">
				<Logo size="sm" showWordmark={false} />
				<div class="min-w-0">
					<div class="flex items-center gap-2">
						<h1 class="truncate text-sm font-semibold text-zinc-50">{data.meeting.title}</h1>
						<span class="hidden rounded-full border px-2 py-0.5 text-[10px] font-medium sm:inline-flex {meetingMeta.badgeClass}">
							{meetingMeta.label}
						</span>
					</div>
					<div class="flex items-center gap-2 font-mono text-[11px] text-zinc-400">
						<span class="inline-flex items-center gap-1 text-emerald-400">
							<span class="h-1.5 w-1.5 rounded-full bg-emerald-400 animate-pulse"></span>
							LIVE
						</span>
						<span>&middot;</span>
						<span>{elapsedLabel}</span>
						<span>&middot;</span>
						<span class="inline-flex items-center gap-1">
							<Users class="h-3 w-3" aria-hidden="true" />
							{participants.length || 1}
						</span>
					</div>
				</div>
			</div>

			<div class="flex items-center gap-2">
				<button
					type="button"
					onclick={copyInviteLink}
					class="inline-flex min-h-[34px] items-center gap-1.5 rounded-xl border border-white/[0.1] bg-zinc-900/90 px-3 py-1.5 text-xs font-medium text-zinc-200 transition hover:border-white/20"
				>
					{#if copied}
						<Check class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
						<span class="hidden sm:inline text-emerald-300">Copied</span>
					{:else}
						<Copy class="h-3.5 w-3.5" aria-hidden="true" />
						<span class="hidden sm:inline">Invite</span>
					{/if}
				</button>
			</div>
		</header>

		{#if errorMsg}
			<div
				role="alert"
				class="mx-4 mt-3 flex items-center justify-between rounded-xl border border-rose-500/35 bg-rose-500/15 px-3.5 py-2 text-xs text-rose-200"
			>
				<span>{errorMsg}</span>
				<button type="button" onclick={() => (errorMsg = null)} aria-label="Dismiss error">
					<X class="h-3.5 w-3.5" aria-hidden="true" />
				</button>
			</div>
		{/if}

		<!-- Main Video Stage + Split In-Call Live Chat -->
		<div class="relative flex min-h-0 flex-1 overflow-hidden">
			<div bind:this={stageEl} class="relative flex min-w-0 flex-1 flex-col p-3 pb-24 sm:p-4 sm:pb-24">
				{#if screenSharer}
					<!-- Screen-Share Spotlight Layout -->
					<div class="flex min-h-0 flex-1 flex-col gap-3 lg:flex-row">
						<div class="min-h-0 flex-1">
							<CallVideoTile {call} participant={screenSharer} trackType="screenShareTrack" />
						</div>
						<div class="flex shrink-0 gap-2 overflow-x-auto lg:w-56 lg:flex-col lg:overflow-y-auto">
							{#each participants as p (p.sessionId)}
								<div class="h-28 w-44 shrink-0 lg:h-36 lg:w-full">
									<CallVideoTile {call} participant={p} compact={true} />
								</div>
							{/each}
						</div>
					</div>
				{:else}
					<!-- Adaptive Responsive Video Grid -->
					<div
						class="grid min-h-0 flex-1 gap-3 {participants.length <= 1
							? 'grid-cols-1'
							: participants.length === 2
								? 'grid-cols-1 md:grid-cols-2'
								: 'grid-cols-1 sm:grid-cols-2 lg:grid-cols-3'}"
					>
						{#each participants as p (p.sessionId)}
							<div class="min-h-[220px]">
								<CallVideoTile {call} participant={p} />
							</div>
						{/each}
					</div>
				{/if}

				<!-- Floating macOS-Style Glass Control Dock -->
				<div
					class="pointer-events-none absolute inset-x-0 bottom-0 flex justify-center px-3"
					style="padding-bottom: calc(env(safe-area-inset-bottom, 0px) + 14px);"
				>
					<div class="pointer-events-auto flex items-center gap-2 rounded-[26px] border border-white/[0.14] bg-zinc-950/85 px-3 py-2 shadow-[0_22px_50px_-10px_rgba(0,0,0,0.95),inset_0_1px_0_rgba(255,255,255,0.14)] backdrop-blur-2xl">
						<button
							type="button"
							onclick={toggleMic}
							aria-label={micEnabled ? 'Mute microphone' : 'Unmute microphone'}
							class="inline-flex h-11 w-11 items-center justify-center rounded-2xl border transition active:scale-90 {micEnabled
								? 'border-white/[0.1] bg-zinc-800/90 text-zinc-100 hover:bg-zinc-700'
								: 'border-rose-500/50 bg-rose-500/20 text-rose-200 hover:bg-rose-500/30'}"
						>
							{#if micEnabled}
								<Mic class="h-5 w-5" aria-hidden="true" />
							{:else}
								<MicOff class="h-5 w-5" aria-hidden="true" />
							{/if}
						</button>

						<button
							type="button"
							onclick={toggleCamera}
							aria-label={camEnabled ? 'Turn off camera' : 'Turn on camera'}
							class="inline-flex h-11 w-11 items-center justify-center rounded-2xl border transition active:scale-90 {camEnabled
								? 'border-white/[0.1] bg-zinc-800/90 text-zinc-100 hover:bg-zinc-700'
								: 'border-rose-500/50 bg-rose-500/20 text-rose-200 hover:bg-rose-500/30'}"
						>
							{#if camEnabled}
								<Video class="h-5 w-5" aria-hidden="true" />
							{:else}
								<VideoOff class="h-5 w-5" aria-hidden="true" />
							{/if}
						</button>

						<button
							type="button"
							onclick={toggleScreenShare}
							aria-label={screenSharing ? 'Stop screen share' : 'Share screen'}
							class="hidden h-11 w-11 items-center justify-center rounded-2xl border transition active:scale-90 sm:inline-flex {screenSharing
								? 'border-emerald-400/50 bg-emerald-500/20 text-emerald-200'
								: 'border-white/[0.1] bg-zinc-800/90 text-zinc-100 hover:bg-zinc-700'}"
						>
							{#if screenSharing}
								<MonitorOff class="h-5 w-5" aria-hidden="true" />
							{:else}
								<MonitorUp class="h-5 w-5" aria-hidden="true" />
							{/if}
						</button>

						<div aria-hidden="true" class="mx-0.5 h-6 w-px bg-white/[0.12]"></div>

						<button
							type="button"
							onclick={toggleChat}
							aria-label="Toggle in-call chat"
							aria-pressed={chatOpen}
							class="relative inline-flex h-11 w-11 items-center justify-center rounded-2xl border transition active:scale-90 {chatOpen
								? 'border-emerald-400/45 bg-emerald-500/20 text-emerald-200'
								: 'border-white/[0.1] bg-zinc-800/90 text-zinc-100 hover:bg-zinc-700'}"
						>
							<MessageSquare class="h-5 w-5" aria-hidden="true" />
							{#if unreadCount > 0}
								<span class="absolute -right-1 -top-1 flex h-5 min-w-[20px] items-center justify-center rounded-full bg-emerald-500 px-1 font-mono text-[10px] font-bold text-zinc-950">
									{unreadCount}
								</span>
							{/if}
						</button>

						<button
							type="button"
							onclick={() => leaveCall(data.meeting.host.user_id === data.user.id && participants.length <= 1)}
							aria-label="Leave call"
							class="inline-flex h-11 items-center gap-1.5 rounded-2xl bg-rose-500 px-4 text-xs font-semibold text-white shadow-[0_8px_22px_-6px_rgba(244,63,94,0.65)] transition hover:bg-rose-400 active:scale-95"
						>
							<PhoneOff class="h-4 w-4" aria-hidden="true" />
							<span class="hidden sm:inline">Leave</span>
						</button>
					</div>
				</div>
			</div>

			<!-- Live In-Call Chat Panel (Split side pane on desktop, slide-over on mobile) -->
			{#if chatOpen}
				<aside
					aria-label="In-call chat"
					class="fixed inset-0 z-10 flex flex-col border-l border-white/[0.08] bg-zinc-950/96 backdrop-blur-2xl lg:static lg:w-88 lg:shrink-0 xl:w-96"
				>
					<div
						class="flex items-center justify-between border-b border-white/[0.08] px-4 py-3"
						style="padding-top: calc(env(safe-area-inset-top, 0px) + 10px);"
					>
						<div>
							<h2 class="flex items-center gap-2 text-sm font-semibold text-zinc-100">
								<MessageSquare class="h-4 w-4 text-emerald-400" aria-hidden="true" />
								<span>In-Call Chat</span>
							</h2>
							<p class="font-mono text-[10px] text-zinc-500">
								{data.meeting.conversation_id
									? 'Synced live with your DevHub thread'
									: 'Live room chat for all participants'}
							</p>
						</div>
						<button
							type="button"
							onclick={toggleChat}
							aria-label="Close in-call chat"
							class="inline-flex h-8 w-8 items-center justify-center rounded-xl text-zinc-400 transition hover:bg-zinc-900 hover:text-zinc-100"
						>
							<X class="h-4 w-4" aria-hidden="true" />
						</button>
					</div>

					<div
						bind:this={chatListEl}
						aria-live="polite"
						class="flex-1 space-y-3 overflow-y-auto p-4"
					>
						{#if chatMessages.length === 0}
							<div class="flex h-full flex-col items-center justify-center px-4 text-center">
								<p class="text-xs text-zinc-400">
									Share links, code notes, or interview questions right inside the call.
								</p>
							</div>
						{:else}
							{#each chatMessages as msg (msg.id)}
								<div class="flex flex-col {msg.senderId === data.user.id ? 'items-end' : 'items-start'}">
									<div
										class="max-w-[88%] rounded-2xl px-3.5 py-2 text-xs leading-relaxed {msg.senderId ===
										data.user.id
											? 'rounded-br-md bg-emerald-500 font-medium text-zinc-950'
											: 'rounded-bl-md border border-white/[0.08] bg-zinc-900/90 text-zinc-100'}"
									>
										<p class="whitespace-pre-line break-words">{msg.body}</p>
									</div>
									<span class="mt-1 px-1 font-mono text-[10px] text-zinc-500">
										{msg.senderId === data.user.id ? 'You' : msg.senderName} &middot;
										{new Date(msg.createdAt).toLocaleTimeString([], {
											hour: '2-digit',
											minute: '2-digit'
										})}
									</span>
								</div>
							{/each}
						{/if}
					</div>

					<form
						onsubmit={sendInCallChat}
						class="flex items-center gap-2 border-t border-white/[0.08] bg-zinc-950 p-3"
						style="padding-bottom: calc(env(safe-area-inset-bottom, 0px) + 12px);"
					>
						<input
							type="text"
							bind:value={chatDraft}
							aria-label="Send in-call chat message"
							placeholder="Message everyone in this call..."
							class="field-input flex-1 py-2 text-xs"
						/>
						<button
							type="submit"
							disabled={sendingChat || !chatDraft.trim()}
							aria-label="Send chat message"
							class="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-emerald-500 text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-50"
						>
							<Send class="h-4 w-4" aria-hidden="true" />
						</button>
					</form>
				</aside>
			{/if}
		</div>
	</div>
{:else}
	<!-- Post-Call Screen -->
	<div class="mx-auto flex min-h-[70vh] max-w-md flex-col items-center justify-center px-4 text-center">
		<div class="surface-card w-full p-8">
			<div class="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl border border-emerald-500/35 bg-emerald-500/15 text-emerald-300">
				<Video class="h-6 w-6" aria-hidden="true" />
			</div>
			<h1 class="mt-4 text-xl font-bold tracking-[-0.02em] text-zinc-50">You left the call</h1>
			<p class="mt-1.5 text-xs text-zinc-400">
				{data.meeting.title} · Call duration {elapsedLabel}
			</p>

			<div class="mt-6 flex flex-col gap-2.5 sm:flex-row sm:justify-center">
				<button
					type="button"
					onclick={() => (phase = 'lobby')}
					class="inline-flex min-h-[42px] items-center justify-center gap-1.5 rounded-xl border border-white/[0.1] bg-zinc-900 px-4 py-2 text-xs font-medium text-zinc-200 transition hover:bg-zinc-800"
				>
					Rejoin Call
				</button>
				<a
					href={data.meeting.conversation_id ? `/messages?c=${data.meeting.conversation_id}` : '/messages'}
					class="inline-flex min-h-[42px] items-center justify-center gap-1.5 rounded-xl bg-emerald-500 px-5 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
				>
					Back to Messages
				</a>
			</div>
		</div>
	</div>
{/if}
