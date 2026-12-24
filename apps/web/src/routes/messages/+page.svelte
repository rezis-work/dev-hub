<script lang="ts">
	import { browser } from '$app/environment';
	import type { PageData } from './$types';
	import type { ConnectionRequest, ConversationSummary, Message } from '$lib/types';
	import {
		Check,
		MessageSquare,
		Radio,
		Send,
		Sparkles,
		Users,
		X
	} from '@lucide/svelte';

	let { data }: { data: PageData } = $props();

	let incoming = $state<ConnectionRequest[]>([]);
	let outgoing = $state<ConnectionRequest[]>([]);
	let conversations = $state<ConversationSummary[]>([]);
	let activeConvId = $state<string | null>(null);
	let messages = $state<Message[]>([]);

	let draft = $state('');
	let sending = $state(false);
	let sseConnected = $state(false);
	let errorMsg = $state<string | null>(null);

	$effect(() => {
		incoming = [...data.incoming];
		outgoing = [...data.outgoing];
		conversations = [...data.conversations];
		activeConvId = data.activeConversationId;
		messages = [...data.initialMessages];
	});

	const pendingIncoming = $derived(incoming.filter((r) => r.status === 'pending'));
	const activeConversation = $derived(conversations.find((c) => c.id === activeConvId) ?? null);

	// Live SSE subscription for real-time DMs and co-founder intro requests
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
								? { ...c, last_message: msg.body, last_message_at: msg.created_at, updated_at: msg.created_at }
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
	<title>Messages &amp; Intros — DevHub</title>
</svelte:head>

<div class="mx-auto max-w-6xl px-4 py-8 sm:px-6">
	<div class="mb-5 flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="text-2xl font-bold tracking-tight text-zinc-50">Messages &amp; Co-Founder Intros</h1>
			<p class="mt-0.5 text-xs text-zinc-400">
				Review startup intro pitches and chat 1:1 in real time.
			</p>
		</div>

		<span
			class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1 font-mono text-[11px] {sseConnected
				? 'border-emerald-500/40 bg-emerald-500/15 text-emerald-300'
				: 'border-zinc-700 bg-zinc-900 text-zinc-400'}"
		>
			<Radio class="h-3 w-3" />
			{sseConnected ? 'SSE Live' : 'Connecting...'}
		</span>
	</div>

	{#if errorMsg}
		<div
			class="mb-4 rounded-xl border border-rose-500/30 bg-rose-500/10 px-4 py-2.5 text-xs text-rose-200"
		>
			{errorMsg}
		</div>
	{/if}

	<div class="grid min-h-[560px] gap-5 lg:grid-cols-12">
		<!-- Left Pane: Pending Intros + Conversations -->
		<aside class="space-y-4 lg:col-span-4">
			{#if pendingIncoming.length > 0}
				<section class="rounded-2xl border border-emerald-500/30 bg-emerald-950/15 p-4">
					<h2 class="flex items-center gap-1.5 text-xs font-semibold uppercase tracking-wider text-emerald-300">
						<Sparkles class="h-3.5 w-3.5" />
						Pending Intros ({pendingIncoming.length})
					</h2>
					<div class="mt-3 space-y-3">
						{#each pendingIncoming as req (req.id)}
							<div class="rounded-xl border border-zinc-800 bg-zinc-950/90 p-3.5">
								<div class="flex items-center justify-between gap-2 text-xs">
									<a
										href={`/@${req.sender.username}`}
										class="font-semibold text-zinc-100 hover:text-emerald-300"
									>
										{req.sender.display_name}
										<span class="font-mono font-normal text-zinc-500">@{req.sender.username}</span>
									</a>
								</div>
								{#if req.role_title || req.project_title}
									<p class="mt-1 font-mono text-[11px] text-emerald-400">
										{req.role_title}{req.project_title ? ` · ${req.project_title}` : ''}
									</p>
								{/if}
								<p class="mt-1.5 text-xs text-zinc-300">{req.pitch}</p>
								<div class="mt-3 flex gap-2">
									<button
										type="button"
										onclick={() => respondIntro(req.id, 'accept')}
										class="inline-flex flex-1 items-center justify-center gap-1 rounded-lg bg-emerald-500 px-2.5 py-1.5 text-xs font-semibold text-zinc-950 hover:bg-emerald-400"
									>
										<Check class="h-3.5 w-3.5" />
										Accept &amp; Chat
									</button>
									<button
										type="button"
										onclick={() => respondIntro(req.id, 'decline')}
										class="inline-flex items-center justify-center gap-1 rounded-lg border border-zinc-700 px-2.5 py-1.5 text-xs text-zinc-300 hover:bg-zinc-800"
									>
										<X class="h-3.5 w-3.5" />
									</button>
								</div>
							</div>
						{/each}
					</div>
				</section>
			{/if}

			<section class="rounded-2xl border border-zinc-800 bg-zinc-900/50 p-4">
				<h2 class="flex items-center gap-1.5 text-xs font-semibold uppercase tracking-wider text-zinc-400">
					<MessageSquare class="h-3.5 w-3.5" />
					Conversations ({conversations.length})
				</h2>

				{#if conversations.length === 0}
					<div class="mt-4 rounded-xl border border-dashed border-zinc-800 p-5 text-center">
						<Users class="mx-auto h-6 w-6 text-zinc-600" />
						<p class="mt-2 text-xs text-zinc-400">No conversations yet.</p>
						<a
							href="/builders"
							class="mt-2 inline-block text-xs font-medium text-emerald-400 hover:text-emerald-300"
						>
							Discover engineers &rarr;
						</a>
					</div>
				{:else}
					<div class="mt-3 space-y-1.5">
						{#each conversations as conv (conv.id)}
							<button
								type="button"
								onclick={() => selectConversation(conv.id)}
								class="w-full rounded-xl border px-3.5 py-3 text-left transition {activeConvId ===
								conv.id
									? 'border-emerald-500/50 bg-emerald-500/10'
									: 'border-zinc-800/80 bg-zinc-950/60 hover:border-zinc-700'}"
							>
								<div class="flex items-center justify-between gap-2">
									<span class="truncate text-sm font-semibold text-zinc-100">
										{conv.peer.display_name}
									</span>
									<span class="font-mono text-[11px] text-zinc-500">@{conv.peer.username}</span>
								</div>
								{#if conv.project_title}
									<p class="mt-0.5 truncate font-mono text-[10px] text-emerald-400">
										re: {conv.project_title}
									</p>
								{/if}
								<p class="mt-1 truncate text-xs text-zinc-400">
									{conv.last_message || 'Start the conversation...'}
								</p>
							</button>
						{/each}
					</div>
				{/if}
			</section>

			{#if outgoing.length > 0}
				<section class="rounded-2xl border border-zinc-800/80 bg-zinc-900/30 p-4">
					<h2 class="text-[11px] font-semibold uppercase tracking-wider text-zinc-500">
						Sent Intros ({outgoing.length})
					</h2>
					<div class="mt-2.5 space-y-2">
						{#each outgoing.slice(0, 5) as req (req.id)}
							<div class="flex items-center justify-between text-xs">
								<span class="truncate text-zinc-300">
									@{req.recipient.username}
									{#if req.role_title}
										<span class="text-zinc-500">&middot; {req.role_title}</span>
									{/if}
								</span>
								<span
									class="rounded-full px-2 py-0.5 font-mono text-[10px] {req.status === 'accepted'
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

		<!-- Right Pane: Live 1:1 Chat -->
		<section
			class="flex flex-col rounded-2xl border border-zinc-800 bg-zinc-900/50 lg:col-span-8"
		>
			{#if activeConversation}
				<header class="flex items-center justify-between border-b border-zinc-800 px-5 py-3.5">
					<div>
						<a
							href={`/@${activeConversation.peer.username}`}
							class="text-sm font-semibold text-zinc-100 hover:text-emerald-300"
						>
							{activeConversation.peer.display_name}
							<span class="font-mono text-xs font-normal text-zinc-500">
								@{activeConversation.peer.username}
							</span>
						</a>
						{#if activeConversation.peer.headline}
							<p class="text-xs text-zinc-400">{activeConversation.peer.headline}</p>
						{/if}
					</div>
					{#if activeConversation.project_slug}
						<a
							href={`/projects/${activeConversation.project_slug}`}
							class="rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-2.5 py-1 text-xs text-emerald-300 hover:bg-emerald-500/20"
						>
							{activeConversation.project_title}
						</a>
					{/if}
				</header>

				<div class="flex-1 space-y-3 overflow-y-auto p-5 max-h-[440px]">
					{#if messages.length === 0}
						<p class="py-12 text-center text-xs text-zinc-500">
							Say hello to @{activeConversation.peer.username}!
						</p>
					{:else}
						{#each messages as msg (msg.id)}
							<div
								class="flex flex-col {msg.sender.user_id === data.user.id
									? 'items-end'
									: 'items-start'}"
							>
								<div
									class="max-w-[80%] rounded-2xl px-4 py-2.5 text-sm {msg.sender.user_id ===
									data.user.id
										? 'bg-emerald-500 text-zinc-950'
										: 'border border-zinc-800 bg-zinc-950 text-zinc-100'}"
								>
									<p class="whitespace-pre-line">{msg.body}</p>
								</div>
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
					class="flex items-center gap-2 border-t border-zinc-800 p-3.5"
				>
					<input
						type="text"
						bind:value={draft}
						placeholder={`Message @${activeConversation.peer.username}...`}
						class="flex-1 rounded-xl border border-zinc-800 bg-zinc-950 px-3.5 py-2 text-sm text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60"
					/>
					<button
						type="submit"
						disabled={sending || !draft.trim()}
						class="inline-flex items-center gap-1.5 rounded-xl bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-50"
					>
						<Send class="h-3.5 w-3.5" />
						Send
					</button>
				</form>
			{:else}
				<div class="flex flex-1 flex-col items-center justify-center p-10 text-center">
					<MessageSquare class="h-10 w-10 text-zinc-700" />
					<h2 class="mt-3 text-base font-semibold text-zinc-200">Select a conversation</h2>
					<p class="mt-1 max-w-sm text-xs text-zinc-400">
						Accept a pending co-founder intro on the left or start a conversation from the
						<a href="/builders" class="text-emerald-400 hover:underline">Builders directory</a>.
					</p>
				</div>
			{/if}
		</section>
	</div>
</div>
