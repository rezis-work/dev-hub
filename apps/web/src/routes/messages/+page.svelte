<script lang="ts">
	import { browser } from '$app/environment';
	import { goto } from '$app/navigation';
	import type { PageData } from './$types';
	import ScheduleMeetingModal from '$lib/components/ScheduleMeetingModal.svelte';
	import {
		MEETING_TYPE_META,
		parseCallInviteMessage,
		type ConnectionRequest,
		type ConversationSummary,
		type Meeting,
		type MeetingType,
		type Message
	} from '$lib/types';
	import {
		ArrowLeft,
		ArrowUpRight,
		Calendar,
		CalendarPlus,
		Check,
		Clock,
		Copy,
		MessageSquare,
		PhoneCall,
		Send,
		Sparkles,
		Users,
		Video,
		X
	} from '@lucide/svelte';

	let { data }: { data: PageData } = $props();

	let incoming = $state<ConnectionRequest[]>([]);
	let outgoing = $state<ConnectionRequest[]>([]);
	let conversations = $state<ConversationSummary[]>([]);
	let meetings = $state<Meeting[]>([]);
	let activeConvId = $state<string | null>(null);
	let messages = $state<Message[]>([]);
	let mobileShowChat = $state(false);
	let threadEl = $state<HTMLElement | null>(null);

	let draft = $state('');
	let sending = $state(false);
	let sseConnected = $state(false);
	let errorMsg = $state<string | null>(null);

	let scheduleOpen = $state(false);
	let startingCall = $state(false);
	let copiedCallId = $state<string | null>(null);

	$effect(() => {
		incoming = [...data.incoming];
		outgoing = [...data.outgoing];
		conversations = [...data.conversations];
		meetings = [...data.meetings];
		activeConvId = data.activeConversationId;
		messages = [...data.initialMessages];
		if (data.activeConversationId) {
			mobileShowChat = true;
		}
	});

	const pendingIncoming = $derived(incoming.filter((r) => r.status === 'pending'));
	const activeConversation = $derived(conversations.find((c) => c.id === activeConvId) ?? null);
	const upcomingMeetings = $derived(
		meetings.filter((m) => m.status === 'live' || m.status === 'scheduled')
	);
	const renderedMessages = $derived(
		messages.map((msg) => ({ msg, invite: parseCallInviteMessage(msg.body) }))
	);

	function meetingBadge(mt: MeetingType) {
		return MEETING_TYPE_META[mt] ?? MEETING_TYPE_META.cofounder_sync;
	}

	function formatConversationPreview(raw: string): string {
		const invite = parseCallInviteMessage(raw);
		if (invite) {
			return invite.scheduled_for ? `Scheduled call: ${invite.title}` : `Video call: ${invite.title}`;
		}
		return raw || 'Start the conversation...';
	}

	// Auto-scroll to newest message
	$effect(() => {
		void messages.length;
		if (threadEl) {
			threadEl.scrollTop = threadEl.scrollHeight;
		}
	});

	// Live SSE subscription for real-time DMs, intros, and meeting invites
	$effect(() => {
		if (!browser) return;
		const es = new EventSource('/api/messages/stream');

		es.addEventListener('ready', () => {
			sseConnected = true;
		});

		es.onmessage = (ev) => {
			try {
				const parsed = JSON.parse(ev.data) as {
					type: string;
					payload: unknown;
				};
				if (parsed.type === 'message') {
					const msg = parsed.payload as Message;
					if (msg.conversation_id === activeConvId) {
						if (!messages.some((m) => m.id === msg.id)) {
							messages = [...messages, msg];
						}
					}
					conversations = conversations
						.map((c) =>
							c.id === msg.conversation_id
								? {
										...c,
										last_message: msg.body,
										last_message_at: msg.created_at,
										updated_at: msg.created_at
									}
								: c
						)
						.sort((a, b) => b.updated_at.localeCompare(a.updated_at));
				} else if (parsed.type === 'connection_request') {
					const req = parsed.payload as ConnectionRequest;
					if (!incoming.some((i) => i.id === req.id)) {
						incoming = [req, ...incoming];
					}
				} else if (parsed.type === 'connection_updated') {
					const dataPayload = parsed.payload as {
						connection: ConnectionRequest;
						conversation?: ConversationSummary | null;
					};
					incoming = incoming.map((r) =>
						r.id === dataPayload.connection.id ? dataPayload.connection : r
					);
					outgoing = outgoing.map((r) =>
						r.id === dataPayload.connection.id ? dataPayload.connection : r
					);
					if (dataPayload.conversation) {
						const conv = dataPayload.conversation;
						if (!conversations.some((c) => c.id === conv.id)) {
							conversations = [conv, ...conversations];
						}
					}
				} else if (parsed.type === 'meeting_updated') {
					const m = parsed.payload as Meeting;
					const exists = meetings.some((x) => x.id === m.id);
					meetings = exists
						? meetings.map((x) => (x.id === m.id ? m : x))
						: [m, ...meetings];
				}
			} catch {
				// Ignore malformed keepalive frames
			}
		};

		es.onerror = () => {
			sseConnected = false;
		};

		return () => {
			es.close();
			sseConnected = false;
		};
	});

	async function selectConversation(convId: string) {
		activeConvId = convId;
		mobileShowChat = true;
		errorMsg = null;
		const res = await fetch(`/api/messages/conversations/${encodeURIComponent(convId)}`);
		if (res.ok) {
			const body = (await res.json()) as { messages: Message[] };
			messages = body.messages ?? [];
		}
	}

	async function handleSendMessage(e: SubmitEvent) {
		e.preventDefault();
		if (!activeConvId) return;
		const bodyText = draft.trim();
		if (!bodyText || sending) return;

		sending = true;
		errorMsg = null;
		try {
			const res = await fetch(`/api/messages/conversations/${encodeURIComponent(activeConvId)}`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ body: bodyText })
			});
			const body = (await res.json()) as { message?: Message; error?: string };
			if (!res.ok || !body.message) {
				errorMsg = body.error ?? 'Failed to send message';
				return;
			}
			if (!messages.some((m) => m.id === body.message!.id)) {
				messages = [...messages, body.message];
			}
			conversations = conversations.map((c) =>
				c.id === activeConvId
					? { ...c, last_message: body.message!.body, updated_at: body.message!.created_at }
					: c
			);
			draft = '';
		} finally {
			sending = false;
		}
	}

	async function startInstantCall(convId?: string, peerName?: string) {
		if (startingCall) return;
		startingCall = true;
		errorMsg = null;
		try {
			const res = await fetch('/api/calls/meetings', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					conversation_id: convId || undefined,
					meeting_type: 'instant',
					title: peerName ? `Call with ${peerName}` : 'Instant Founder Call',
					duration_minutes: 30
				})
			});
			const body = (await res.json()) as { meeting?: Meeting; error?: string };
			if (!res.ok || !body.meeting) {
				errorMsg = body.error ?? 'Could not start video call';
				return;
			}
			await goto(`/calls/${body.meeting.call_id}`);
		} catch (err) {
			errorMsg = err instanceof Error ? err.message : 'Failed to create call room';
		} finally {
			startingCall = false;
		}
	}

	async function cancelMeeting(callId: string) {
		const res = await fetch(`/api/calls/meetings/${encodeURIComponent(callId)}`, {
			method: 'PATCH',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ status: 'cancelled' })
		});
		if (res.ok) {
			meetings = meetings.map((m) => (m.call_id === callId ? { ...m, status: 'cancelled' } : m));
		}
	}

	async function copyCallLink(callId: string) {
		try {
			const url = `${window.location.origin}/calls/${callId}`;
			await navigator.clipboard.writeText(url);
			copiedCallId = callId;
			setTimeout(() => {
				if (copiedCallId === callId) copiedCallId = null;
			}, 1800);
		} catch {
			// Ignore clipboard errors
		}
	}

	function handleMeetingScheduled(meeting: Meeting, inviteMessage?: Message | null) {
		if (!meetings.some((m) => m.id === meeting.id)) {
			meetings = [meeting, ...meetings];
		}
		if (inviteMessage && inviteMessage.conversation_id === activeConvId) {
			if (!messages.some((m) => m.id === inviteMessage.id)) {
				messages = [...messages, inviteMessage];
			}
		}
	}

	async function respondIntro(requestId: string, action: 'accept' | 'decline') {
		errorMsg = null;
		const res = await fetch(`/api/connections/${encodeURIComponent(requestId)}/respond`, {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ action })
		});
		const body = (await res.json()) as {
			connection?: ConnectionRequest;
			conversation?: ConversationSummary | null;
			error?: string;
		};
		if (!res.ok) {
			errorMsg = body.error ?? 'Could not update request';
			return;
		}
		if (body.connection) {
			incoming = incoming.map((r) => (r.id === requestId ? body.connection! : r));
		}
		if (body.conversation) {
			const conv = body.conversation;
			if (!conversations.some((c) => c.id === conv.id)) {
				conversations = [conv, ...conversations];
			}
			await selectConversation(conv.id);
		}
	}
</script>

<svelte:head>
	<title>Messages, Calls &amp; Interviews — DevHub</title>
</svelte:head>

<div class="relative">
	<div
		aria-hidden="true"
		class="page-glow pointer-events-none absolute inset-x-0 top-0 h-56 [mask-image:linear-gradient(to_bottom,black,transparent)]"
	></div>

	<div class="relative mx-auto max-w-6xl px-4 pb-10 pt-7 sm:px-6">
		<header class="mb-5 flex flex-wrap items-end justify-between gap-3">
			<div>
				<div class="flex items-center gap-2 font-mono text-[11px] uppercase tracking-[0.14em] text-zinc-500">
					<span class="h-1.5 w-1.5 rounded-full bg-emerald-400"></span>
					<span>Inbox &amp; Video</span>
					<span class="text-zinc-700">/</span>
					<span>Stream Video + SSE</span>
				</div>
				<h1 class="mt-1.5 text-2xl font-bold tracking-[-0.03em] text-zinc-50 sm:text-3xl">
					Messages, Calls &amp; Interviews
				</h1>
			</div>

			<div class="flex flex-wrap items-center gap-2">
				<button
					type="button"
					disabled={startingCall}
					onclick={() => startInstantCall()}
					class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl bg-emerald-500 px-3.5 py-1.5 text-xs font-semibold text-zinc-950 shadow-[0_6px_20px_-6px_rgba(16,185,129,0.5)] transition hover:bg-emerald-400 disabled:opacity-60"
				>
					<Video class="h-3.5 w-3.5" aria-hidden="true" />
					<span>{startingCall ? 'Creating Room...' : 'New Instant Call'}</span>
				</button>

				<span
					role="status"
					aria-live="polite"
					class="inline-flex items-center gap-2 rounded-full border px-3 py-1 font-mono text-[11px] {sseConnected
						? 'border-emerald-500/35 bg-emerald-500/12 text-emerald-300'
						: 'border-white/10 bg-zinc-900/80 text-zinc-400'}"
				>
					<span
						aria-hidden="true"
						class="h-1.5 w-1.5 rounded-full {sseConnected ? 'bg-emerald-400 animate-pulse' : 'bg-zinc-500'}"
					></span>
					{sseConnected ? 'Live' : 'Connecting...'}
				</span>
			</div>
		</header>

		{#if errorMsg}
			<div
				role="alert"
				aria-live="assertive"
				class="mb-4 rounded-xl border border-rose-500/35 bg-rose-500/10 px-4 py-2.5 text-xs text-rose-200"
			>
				{errorMsg}
			</div>
		{/if}

		<div class="grid min-h-[580px] gap-5 lg:grid-cols-12">
			<!-- Left Pane: Pending Intros, Upcoming Meetings & Conversations -->
			<aside class="space-y-4 lg:col-span-4 {mobileShowChat && activeConversation ? 'hidden lg:block' : 'block'}">
				{#if upcomingMeetings.length > 0}
					<section class="rounded-2xl border border-emerald-500/30 bg-emerald-950/15 p-4">
						<h2 class="flex items-center justify-between font-mono text-[11px] font-semibold uppercase tracking-[0.12em] text-emerald-300">
							<span class="flex items-center gap-1.5">
								<Video class="h-3.5 w-3.5" aria-hidden="true" />
								Calls &amp; Meetings
							</span>
							<span class="rounded-full bg-emerald-500/20 px-2 py-0.5 text-[10px]">
								{upcomingMeetings.length}
							</span>
						</h2>

						<div class="mt-3 space-y-2.5">
							{#each upcomingMeetings.slice(0, 4) as mt (mt.id)}
								<div class="rounded-xl border border-white/[0.08] bg-zinc-950/90 p-3">
									<div class="flex items-start justify-between gap-2">
										<div class="min-w-0">
											<div class="flex items-center gap-1.5">
												{#if mt.status === 'live'}
													<span class="inline-flex items-center gap-1 rounded-full bg-emerald-500/20 px-2 py-0.5 font-mono text-[9px] font-semibold uppercase text-emerald-300">
														<span class="h-1.5 w-1.5 rounded-full bg-emerald-400 animate-pulse"></span>
														Live
													</span>
												{:else}
													<span class="rounded-full border px-2 py-0.5 text-[9px] font-medium {meetingBadge(mt.meeting_type).badgeClass}">
														{meetingBadge(mt.meeting_type).label}
													</span>
												{/if}
											</div>
											<p class="mt-1 truncate text-xs font-semibold text-zinc-100">{mt.title}</p>
											{#if mt.scheduled_for}
												<p class="mt-0.5 flex items-center gap-1 font-mono text-[10px] text-zinc-400">
													<Calendar class="h-3 w-3 text-emerald-400" aria-hidden="true" />
													{new Date(mt.scheduled_for).toLocaleString([], {
														month: 'short',
														day: 'numeric',
														hour: '2-digit',
														minute: '2-digit'
													})} · {mt.duration_minutes}m
												</p>
											{/if}
										</div>
										<button
											type="button"
											onclick={() => cancelMeeting(mt.call_id)}
											aria-label={`Cancel ${mt.title}`}
											class="rounded-lg p-1 text-zinc-500 transition hover:bg-rose-500/10 hover:text-rose-300"
										>
											<X class="h-3.5 w-3.5" aria-hidden="true" />
										</button>
									</div>

									<div class="mt-2.5 flex items-center gap-1.5">
										<a
											href={`/calls/${mt.call_id}`}
											class="inline-flex min-h-[32px] flex-1 items-center justify-center gap-1 rounded-lg bg-emerald-500 px-2.5 py-1 text-[11px] font-semibold text-zinc-950 transition hover:bg-emerald-400"
										>
											<PhoneCall class="h-3 w-3" aria-hidden="true" />
											Join Room
										</a>
										<button
											type="button"
											onclick={() => copyCallLink(mt.call_id)}
											aria-label="Copy call invite link"
											class="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-white/10 bg-zinc-900 text-zinc-300 transition hover:border-white/20"
										>
											{#if copiedCallId === mt.call_id}
												<Check class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
											{:else}
												<Copy class="h-3.5 w-3.5" aria-hidden="true" />
											{/if}
										</button>
									</div>
								</div>
							{/each}
						</div>
					</section>
				{/if}

				{#if pendingIncoming.length > 0}
					<section class="rounded-2xl border border-emerald-500/30 bg-emerald-950/20 p-4">
						<h2 class="flex items-center gap-1.5 font-mono text-[11px] font-semibold uppercase tracking-[0.12em] text-emerald-300">
							<Sparkles class="h-3.5 w-3.5" aria-hidden="true" />
							Pending Intros ({pendingIncoming.length})
						</h2>
						<div class="mt-3 space-y-3">
							{#each pendingIncoming as req (req.id)}
								<div class="rounded-xl border border-white/[0.08] bg-zinc-950/90 p-3.5">
									<div class="flex items-center gap-2.5">
										{#if req.sender.avatar_url}
											<img
												src={req.sender.avatar_url}
												alt={req.sender.display_name}
												class="h-8 w-8 rounded-xl object-cover ring-1 ring-white/10"
											/>
										{:else}
											<span class="flex h-8 w-8 items-center justify-center rounded-xl bg-emerald-500/15 font-mono text-[11px] font-bold text-emerald-300">
												{req.sender.display_name.slice(0, 2).toUpperCase()}
											</span>
										{/if}
										<div class="min-w-0">
											<a
												href={`/@${req.sender.username}`}
												class="block truncate text-xs font-semibold text-zinc-100 hover:text-emerald-300"
											>
												{req.sender.display_name}
											</a>
											<span class="font-mono text-[10px] text-zinc-500">@{req.sender.username}</span>
										</div>
									</div>
									{#if req.role_title || req.project_title}
										<p class="mt-2 font-mono text-[11px] text-emerald-400">
											{req.role_title}{req.project_title ? ` · ${req.project_title}` : ''}
										</p>
									{/if}
									<p class="mt-1.5 text-xs leading-relaxed text-zinc-300">{req.pitch}</p>
									<div class="mt-3 flex gap-2">
										<button
											type="button"
											onclick={() => respondIntro(req.id, 'accept')}
											class="inline-flex min-h-[36px] flex-1 items-center justify-center gap-1 rounded-xl bg-emerald-500 px-3 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
										>
											<Check class="h-3.5 w-3.5" aria-hidden="true" />
											Accept &amp; Chat
										</button>
										<button
											type="button"
											aria-label={`Decline intro from ${req.sender.display_name}`}
											onclick={() => respondIntro(req.id, 'decline')}
											class="inline-flex min-h-[36px] w-9 items-center justify-center rounded-xl border border-white/10 text-zinc-400 transition hover:border-rose-500/40 hover:bg-rose-500/10 hover:text-rose-300"
										>
											<X class="h-3.5 w-3.5" aria-hidden="true" />
										</button>
									</div>
								</div>
							{/each}
						</div>
					</section>
				{/if}

				<section class="surface-card p-4">
					<h2 class="flex items-center justify-between font-mono text-[11px] font-semibold uppercase tracking-[0.12em] text-zinc-400">
						<span class="flex items-center gap-1.5">
							<MessageSquare class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
							Conversations
						</span>
						<span class="rounded-full bg-zinc-800 px-2 py-0.5 text-[10px] text-zinc-300">
							{conversations.length}
						</span>
					</h2>

					{#if conversations.length === 0}
						<div class="mt-4 rounded-xl border border-dashed border-zinc-800 p-6 text-center">
							<Users class="mx-auto h-6 w-6 text-zinc-600" aria-hidden="true" />
							<p class="mt-2 text-xs text-zinc-400">No conversations yet.</p>
							<a
								href="/builders"
								class="mt-2 inline-flex items-center gap-1 text-xs font-semibold text-emerald-400 hover:text-emerald-300"
							>
								Discover engineers
								<ArrowUpRight class="h-3 w-3" aria-hidden="true" />
							</a>
						</div>
					{:else}
						<div class="mt-3 space-y-1.5">
							{#each conversations as conv (conv.id)}
								<button
									type="button"
									onclick={() => selectConversation(conv.id)}
									class="flex w-full items-start gap-3 rounded-xl border px-3 py-3 text-left transition {activeConvId ===
									conv.id
										? 'border-emerald-500/45 bg-emerald-500/10'
										: 'border-white/[0.06] bg-zinc-950/65 hover:border-white/15 hover:bg-zinc-900/70'}"
								>
									{#if conv.peer.avatar_url}
										<img
											src={conv.peer.avatar_url}
											alt={conv.peer.display_name}
											class="h-9 w-9 shrink-0 rounded-xl object-cover ring-1 ring-white/10"
										/>
									{:else}
										<span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-zinc-800 font-mono text-xs font-bold text-emerald-300">
											{conv.peer.display_name.slice(0, 2).toUpperCase()}
										</span>
									{/if}
									<div class="min-w-0 flex-1">
										<div class="flex items-center justify-between gap-2">
											<span class="truncate text-sm font-semibold text-zinc-100">
												{conv.peer.display_name}
											</span>
											<span class="shrink-0 font-mono text-[10px] text-zinc-500">
												@{conv.peer.username}
											</span>
										</div>
										{#if conv.project_title}
											<p class="mt-0.5 truncate font-mono text-[10px] text-emerald-400">
												re: {conv.project_title}
											</p>
										{/if}
										<p class="mt-1 truncate text-xs text-zinc-400">
											{formatConversationPreview(conv.last_message)}
										</p>
									</div>
								</button>
							{/each}
						</div>
					{/if}
				</section>

				{#if outgoing.length > 0}
					<section class="surface-card p-4">
						<h2 class="font-mono text-[10px] font-semibold uppercase tracking-[0.14em] text-zinc-500">
							Sent Intros ({outgoing.length})
						</h2>
						<div class="mt-3 space-y-2">
							{#each outgoing.slice(0, 5) as req (req.id)}
								<div class="flex items-center justify-between gap-2 text-xs">
									<span class="truncate text-zinc-300">
										@{req.recipient.username}
										{#if req.role_title}
											<span class="text-zinc-500">&middot; {req.role_title}</span>
										{/if}
									</span>
									<span
										class="shrink-0 rounded-full px-2 py-0.5 font-mono text-[10px] {req.status === 'accepted'
											? 'bg-emerald-500/15 text-emerald-300'
											: req.status === 'declined'
												? 'bg-rose-500/15 text-rose-300'
												: 'bg-zinc-800 text-zinc-400'}"
									>
										{req.status}
									</span>
								</div>
							{/each}
						</div>
					</section>
				{/if}
			</aside>

			<!-- Right Pane: Live 1:1 Chat + Call & Schedule Toolbar -->
			<section
				class="surface-card flex flex-col overflow-hidden lg:col-span-8 {!mobileShowChat && activeConversation ? 'hidden lg:flex' : 'flex'}"
			>
				{#if activeConversation}
					<header class="flex flex-wrap items-center justify-between gap-3 border-b border-white/[0.07] bg-zinc-950/50 px-4 py-3.5 sm:px-5">
						<div class="flex min-w-0 items-center gap-3">
							<button
								type="button"
								onclick={() => (mobileShowChat = false)}
								aria-label="Back to conversations"
								class="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-white/[0.08] bg-zinc-900 text-zinc-300 transition hover:bg-zinc-800 lg:hidden"
							>
								<ArrowLeft class="h-4 w-4" aria-hidden="true" />
							</button>

							{#if activeConversation.peer.avatar_url}
								<img
									src={activeConversation.peer.avatar_url}
									alt={activeConversation.peer.display_name}
									class="h-9 w-9 shrink-0 rounded-xl object-cover ring-1 ring-white/10"
								/>
							{:else}
								<span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-emerald-500/15 font-mono text-xs font-bold text-emerald-300">
									{activeConversation.peer.display_name.slice(0, 2).toUpperCase()}
								</span>
							{/if}

							<div class="min-w-0">
								<a
									href={`/@${activeConversation.peer.username}`}
									class="block truncate text-sm font-semibold text-zinc-100 hover:text-emerald-300"
								>
									{activeConversation.peer.display_name}
									<span class="ml-1 font-mono text-xs font-normal text-zinc-500">
										@{activeConversation.peer.username}
									</span>
								</a>
								{#if activeConversation.peer.headline}
									<p class="truncate text-xs text-zinc-400">{activeConversation.peer.headline}</p>
								{/if}
							</div>
						</div>

						<!-- In-Chat Video Call & Meeting Scheduler Controls -->
						<div class="flex items-center gap-2">
							<button
								type="button"
								onclick={() => (scheduleOpen = true)}
								class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl border border-white/[0.1] bg-zinc-900/90 px-3 py-1.5 text-xs font-medium text-zinc-200 transition hover:border-emerald-500/40 hover:text-emerald-300"
								title="Schedule a founder sync or interview"
							>
								<CalendarPlus class="h-3.5 w-3.5" aria-hidden="true" />
								<span class="hidden sm:inline">Schedule</span>
							</button>

							<button
								type="button"
								disabled={startingCall}
								onclick={() =>
									startInstantCall(activeConversation.id, activeConversation.peer.display_name)}
								class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl bg-emerald-500 px-3.5 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-60"
								title="Start instant Stream Video call"
							>
								<Video class="h-3.5 w-3.5" aria-hidden="true" />
								<span>Call</span>
							</button>
						</div>
					</header>

					<div
						bind:this={threadEl}
						aria-live="polite"
						class="flex-1 space-y-3 overflow-y-auto p-4 sm:p-5 max-h-[460px]"
					>
						{#if messages.length === 0}
							<div class="flex h-full min-h-[260px] flex-col items-center justify-center text-center">
								<p class="text-xs text-zinc-400">
									Say hello to <span class="font-mono text-emerald-300">@{activeConversation.peer.username}</span>, or tap <strong class="text-zinc-200">Call</strong> / <strong class="text-zinc-200">Schedule</strong> above to meet live!
								</p>
							</div>
						{:else}
							{#each renderedMessages as { msg, invite } (msg.id)}
								<div
									class="flex flex-col {msg.sender.user_id === data.user.id
										? 'items-end'
										: 'items-start'}"
								>
									{#if invite}
										<!-- Interactive Stream Video Call / Scheduled Interview Invite Card -->
										<div class="w-full max-w-sm rounded-2xl border border-emerald-500/35 bg-gradient-to-br from-emerald-950/40 via-zinc-950 to-zinc-950 p-4 shadow-lg">
											<div class="flex items-center justify-between gap-2">
												<span class="inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-[10px] font-semibold {meetingBadge(invite.meeting_type).badgeClass}">
													<Video class="h-3 w-3" aria-hidden="true" />
													{meetingBadge(invite.meeting_type).label}
												</span>
												<span class="inline-flex items-center gap-1 font-mono text-[10px] text-zinc-400">
													<Clock class="h-3 w-3" aria-hidden="true" />
													{invite.duration_minutes}m
												</span>
											</div>

											<p class="mt-2.5 text-sm font-bold text-zinc-50">{invite.title}</p>

											{#if invite.scheduled_for}
												<p class="mt-1 flex items-center gap-1.5 font-mono text-[11px] text-emerald-300">
													<Calendar class="h-3.5 w-3.5" aria-hidden="true" />
													{new Date(invite.scheduled_for).toLocaleString([], {
														weekday: 'short',
														month: 'short',
														day: 'numeric',
														hour: '2-digit',
														minute: '2-digit'
													})}
												</p>
											{:else}
												<p class="mt-1 flex items-center gap-1.5 font-mono text-[11px] text-emerald-300">
													<span class="h-1.5 w-1.5 rounded-full bg-emerald-400 animate-pulse"></span>
													Instant video room ready now
												</p>
											{/if}

											{#if invite.agenda}
												<p class="mt-2 line-clamp-2 text-xs text-zinc-400">{invite.agenda}</p>
											{/if}

											<div class="mt-3.5 flex items-center gap-2">
												<a
													href={`/calls/${invite.call_id}`}
													class="inline-flex min-h-[36px] flex-1 items-center justify-center gap-1.5 rounded-xl bg-emerald-500 px-3.5 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
												>
													<PhoneCall class="h-3.5 w-3.5" aria-hidden="true" />
													Join Video Call
												</a>
												<button
													type="button"
													onclick={() => copyCallLink(invite.call_id)}
													aria-label="Copy call link"
													class="inline-flex h-9 w-9 items-center justify-center rounded-xl border border-white/10 bg-zinc-900 text-zinc-300 transition hover:border-white/20"
												>
													{#if copiedCallId === invite.call_id}
														<Check class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
													{:else}
														<Copy class="h-3.5 w-3.5" aria-hidden="true" />
													{/if}
												</button>
											</div>
										</div>
									{:else}
										<div
											class="max-w-[85%] rounded-2xl px-4 py-2.5 text-sm leading-relaxed sm:max-w-[78%] {msg.sender.user_id ===
											data.user.id
												? 'rounded-br-md bg-emerald-500 text-zinc-950 font-medium'
												: 'rounded-bl-md border border-white/[0.08] bg-zinc-950/90 text-zinc-100'}"
										>
											<p class="whitespace-pre-line">{msg.body}</p>
										</div>
									{/if}
									<span class="mt-1 px-1 font-mono text-[10px] text-zinc-500">
										@{msg.sender.username} &middot;
										{new Date(msg.created_at).toLocaleTimeString([], {
											hour: '2-digit',
											minute: '2-digit'
										})}
									</span>
								</div>
							{/each}
						{/if}
					</div>

					<form
						onsubmit={handleSendMessage}
						class="flex items-center gap-2 border-t border-white/[0.07] bg-zinc-950/60 p-3.5"
					>
						<input
							type="text"
							bind:value={draft}
							aria-label={`Message ${activeConversation.peer.display_name}`}
							placeholder={`Message @${activeConversation.peer.username}...`}
							class="field-input flex-1"
						/>
						<button
							type="submit"
							disabled={sending || !draft.trim()}
							class="inline-flex min-h-[42px] shrink-0 items-center gap-1.5 rounded-xl bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-50"
						>
							<Send class="h-3.5 w-3.5" aria-hidden="true" />
							<span>Send</span>
						</button>
					</form>
				{:else}
					<div class="flex flex-1 flex-col items-center justify-center p-10 text-center">
						<div class="flex h-12 w-12 items-center justify-center rounded-2xl border border-white/[0.08] bg-zinc-900 text-zinc-500">
							<MessageSquare class="h-6 w-6" aria-hidden="true" />
						</div>
						<h2 class="mt-4 text-base font-semibold text-zinc-100">Select a conversation</h2>
						<p class="mt-1.5 max-w-sm text-xs leading-relaxed text-zinc-400">
							Start an instant video room above, accept a co-founder intro, or message engineers from the
							<a href="/builders" class="font-medium text-emerald-400 hover:underline">
								Builders directory
							</a>.
						</p>
					</div>
				{/if}
			</section>
		</div>
	</div>
</div>

{#if activeConversation}
	<ScheduleMeetingModal
		bind:open={scheduleOpen}
		conversationId={activeConversation.id}
		peerName={activeConversation.peer.display_name}
		onScheduled={handleMeetingScheduled}
	/>
{/if}
