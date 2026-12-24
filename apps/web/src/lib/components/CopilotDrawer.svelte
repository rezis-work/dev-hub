<script lang="ts">
	import type {
		AIQuota,
		AuthenticatedUser,
		CopilotCard,
		CopilotMessage,
		CopilotThread,
		CopilotToolEvent
	} from '$lib/types';
	import {
		ExternalLink,
		FileText,
		Loader2,
		MessageSquarePlus,
		Rocket,
		Send,
		Sparkles,
		Trash2,
		Users,
		X,
		Zap
	} from '@lucide/svelte';

	let {
		open = $bindable(false),
		user
	}: {
		open: boolean;
		user: AuthenticatedUser | null;
	} = $props();

	let threads = $state<CopilotThread[]>([]);
	let activeThreadId = $state<string | null>(null);
	let messages = $state<CopilotMessage[]>([]);
	let quota = $state<AIQuota | null>(null);

	let loading = $state(false);
	let streaming = $state(false);
	let statusLabel = $state<string | null>(null);
	let errorMsg = $state<string | null>(null);
	let input = $state('');
	let loadedOnce = $state(false);

	const quickPrompts = [
		'Review my CV and suggest quantified upgrades',
		'Find a Rust or Go co-founder open to building a startup',
		'Show me active startup pitches on DevHub',
		'Help me brainstorm a 2-week MVP pitch for an AI devtool'
	];

	const quotaPct = $derived(
		quota && quota.token_limit > 0
			? Math.min(100, Math.round((quota.tokens_used / quota.token_limit) * 100))
			: 0
	);

	$effect(() => {
		if (open && user && !loadedOnce) {
			void loadThreadsAndQuota();
		}
		if (!user) {
			loadedOnce = false;
			threads = [];
			messages = [];
			activeThreadId = null;
			quota = null;
		}
	});

	async function loadThreadsAndQuota() {
		loading = true;
		errorMsg = null;
		try {
			const res = await fetch('/api/ai/threads');
			if (!res.ok) return;
			const body = (await res.json()) as { threads: CopilotThread[]; quota: AIQuota | null };
			threads = body.threads ?? [];
			quota = body.quota ?? null;
			loadedOnce = true;

			if (threads.length > 0 && !activeThreadId) {
				await selectThread(threads[0].id);
			}
		} finally {
			loading = false;
		}
	}

	async function selectThread(threadId: string) {
		activeThreadId = threadId;
		errorMsg = null;
		const res = await fetch(`/api/ai/threads/${encodeURIComponent(threadId)}`);
		if (res.ok) {
			const body = (await res.json()) as { messages: CopilotMessage[] };
			messages = body.messages ?? [];
		}
	}

	async function startNewThread(): Promise<string | null> {
		const res = await fetch('/api/ai/threads', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ title: 'New Copilot Chat' })
		});
		if (!res.ok) {
			errorMsg = 'Could not create Copilot thread';
			return null;
		}
		const body = (await res.json()) as { thread: CopilotThread };
		threads = [body.thread, ...threads];
		activeThreadId = body.thread.id;
		messages = [];
		return body.thread.id;
	}

	async function removeThread(threadId: string) {
		const res = await fetch(`/api/ai/threads/${encodeURIComponent(threadId)}`, {
			method: 'DELETE'
		});
		if (!res.ok) return;
		threads = threads.filter((t) => t.id !== threadId);
		if (activeThreadId === threadId) {
			activeThreadId = threads[0]?.id ?? null;
			messages = [];
			if (activeThreadId) {
				await selectThread(activeThreadId);
			}
		}
	}

	async function sendPrompt(customPrompt?: string) {
		if (!user || streaming) return;
		const text = (customPrompt ?? input).trim();
		if (!text) return;

		errorMsg = null;
		input = '';

		let tid = activeThreadId;
		if (!tid) {
			tid = await startNewThread();
			if (!tid) return;
		}

		const userMsg: CopilotMessage = {
			id: `local-u-${Date.now()}`,
			thread_id: tid,
			role: 'user',
			content: text,
			cards: [],
			tool_events: [],
			tokens_used: 0,
			created_at: new Date().toISOString()
		};

		const assistantId = `local-a-${Date.now() + 1}`;
		const assistantPlaceholder: CopilotMessage = {
			id: assistantId,
			thread_id: tid,
			role: 'assistant',
			content: '',
			cards: [],
			tool_events: [],
			tokens_used: 0,
			created_at: new Date().toISOString()
		};

		messages = [...messages, userMsg, assistantPlaceholder];
		streaming = true;
		statusLabel = 'Hub Copilot is thinking...';

		try {
			const res = await fetch(`/api/ai/threads/${encodeURIComponent(tid)}/messages`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ message: text })
			});

			if (!res.ok || !res.body) {
				let errText = 'Helper AI request failed.';
				try {
					const errJson = (await res.json()) as { error?: string; quota?: AIQuota };
					if (errJson.error) errText = errJson.error;
					if (errJson.quota) quota = errJson.quota;
				} catch {
					// Keep default error
				}
				errorMsg = errText;
				messages = messages.filter((m) => m.id !== assistantId);
				return;
			}

			const reader = res.body.getReader();
			const decoder = new TextDecoder();
			let buffer = '';

			while (true) {
				const { value, done } = await reader.read();
				if (done) break;
				buffer += decoder.decode(value, { stream: true });

				const frames = buffer.split('\n\n');
				buffer = frames.pop() ?? '';

				for (const frame of frames) {
					let eventType = 'message';
					let dataStr = '';
					for (const line of frame.split('\n')) {
						if (line.startsWith('event:')) {
							eventType = line.slice(6).trim();
						} else if (line.startsWith('data:')) {
							dataStr += line.slice(5).trim();
						}
					}
					if (!dataStr) continue;

					try {
						const payload = JSON.parse(dataStr) as Record<string, unknown>;
						if (eventType === 'status') {
							statusLabel = String(payload.label ?? 'Working...');
							if (payload.step === 'tool_done' && payload.tool) {
								const ev: CopilotToolEvent = {
									tool: String(payload.tool),
									label: String(payload.label ?? payload.tool)
								};
								messages = messages.map((m) =>
									m.id === assistantId ? { ...m, tool_events: [...m.tool_events, ev] } : m
								);
							}
						} else if (eventType === 'cards') {
							const cards = (payload.cards as CopilotCard[]) ?? [];
							messages = messages.map((m) => (m.id === assistantId ? { ...m, cards } : m));
						} else if (eventType === 'token') {
							const chunk = String(payload.text ?? '');
							messages = messages.map((m) =>
								m.id === assistantId ? { ...m, content: m.content + chunk } : m
							);
						} else if (eventType === 'done') {
							messages = messages.map((m) =>
								m.id === assistantId
									? {
											...m,
											content: String(payload.content ?? m.content),
											tokens_used: Number(payload.total_tokens ?? 0),
											model: String(payload.model ?? '')
										}
									: m
							);
							// Refresh thread title locally if it was a brand new chat
							threads = threads.map((t) =>
								t.id === tid && t.title === 'New Copilot Chat'
									? { ...t, title: text.slice(0, 56) }
									: t
							);
						} else if (eventType === 'quota') {
							quota = payload as unknown as AIQuota;
						}
					} catch {
						// Ignore malformed frame
					}
				}
			}
		} catch (err) {
			errorMsg = err instanceof Error ? err.message : 'Streaming connection interrupted';
		} finally {
			streaming = false;
			statusLabel = null;
		}
	}

	function formatNum(n: number): string {
		return n.toLocaleString('en-US');
	}
</script>

{#if open}
	<div
		class="no-print fixed inset-0 z-50 flex justify-end bg-black/60 backdrop-blur-[2px]"
		role="dialog"
		aria-modal="true"
		aria-label="Helper AI Hub Copilot"
	>
		<!-- Backdrop click-to-close -->
		<button
			type="button"
			class="flex-1 cursor-default"
			aria-label="Close Copilot"
			onclick={() => (open = false)}
		></button>

		<!-- Slide-over Copilot Panel -->
		<aside
			class="flex h-full w-full max-w-lg flex-col border-l border-zinc-800 bg-zinc-950 shadow-2xl"
		>
			<!-- Header -->
			<header class="flex items-center justify-between border-b border-zinc-800 px-5 py-3.5">
				<div class="flex items-center gap-2.5">
					<span
						class="flex h-8 w-8 items-center justify-center rounded-lg bg-emerald-500/15 text-emerald-400 ring-1 ring-emerald-500/30"
					>
						<Sparkles class="h-4 w-4" />
					</span>
					<div>
						<h2 class="text-sm font-semibold text-zinc-100">Hub Copilot</h2>
						<p class="font-mono text-[10px] text-zinc-400">LangGraph Agent &middot; Cmd+K</p>
					</div>
				</div>

				<div class="flex items-center gap-1.5">
					{#if user}
						<button
							type="button"
							onclick={() => startNewThread()}
							class="inline-flex items-center gap-1 rounded-lg border border-zinc-800 bg-zinc-900 px-2.5 py-1.5 text-xs text-zinc-300 hover:bg-zinc-800 hover:text-zinc-100"
							title="Start a new Copilot thread"
						>
							<MessageSquarePlus class="h-3.5 w-3.5" />
							New
						</button>
					{/if}
					<button
						type="button"
						onclick={() => (open = false)}
						class="rounded-lg p-1.5 text-zinc-400 hover:bg-zinc-900 hover:text-zinc-100"
						aria-label="Close"
					>
						<X class="h-4 w-4" />
					</button>
				</div>
			</header>

			{#if !user}
				<div class="flex flex-1 flex-col items-center justify-center p-8 text-center">
					<Sparkles class="h-9 w-9 text-emerald-400" />
					<h3 class="mt-3 text-base font-semibold text-zinc-100">
						Meet your Software Engineering Copilot
					</h3>
					<p class="mt-1.5 max-w-xs text-xs leading-relaxed text-zinc-400">
						Sign in to get <span class="font-semibold text-emerald-300">50,000 free AI tokens</span>
						to critique your CV, search co-founders semantically, and brainstorm startup MVPs.
					</p>
					<div class="mt-5 flex gap-2.5">
						<a
							href="/register"
							onclick={() => (open = false)}
							class="rounded-lg bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 hover:bg-emerald-400"
						>
							Join Free (50k Tokens)
						</a>
						<a
							href="/login"
							onclick={() => (open = false)}
							class="rounded-lg border border-zinc-700 px-4 py-2 text-xs text-zinc-200 hover:bg-zinc-900"
						>
							Sign in
						</a>
					</div>
				</div>
			{:else}
				<!-- 50k Free-Plan Token Meter -->
				{#if quota}
					<div class="border-b border-zinc-800/80 bg-zinc-900/40 px-5 py-2.5">
						<div class="flex items-center justify-between text-[11px]">
							<span class="inline-flex items-center gap-1 font-medium text-zinc-300">
								<Zap class="h-3 w-3 text-emerald-400" />
								<span class="uppercase">{quota.plan} plan</span>
							</span>
							<span class="font-mono text-zinc-400">
								<span class="font-semibold text-emerald-300">
									{formatNum(quota.tokens_remaining)}
								</span>
								/ {formatNum(quota.token_limit)} tokens left
							</span>
						</div>
						<div class="mt-1.5 h-1.5 w-full overflow-hidden rounded-full bg-zinc-800">
							<div
								class="h-full rounded-full transition-all duration-300 {quotaPct >= 90
									? 'bg-rose-500'
									: quotaPct >= 70
										? 'bg-amber-400'
										: 'bg-emerald-500'}"
								style={`width: ${Math.max(2, 100 - quotaPct)}%`}
							></div>
						</div>
					</div>
				{/if}

				<!-- Thread Switcher -->
				{#if threads.length > 0}
					<div class="flex items-center gap-2 border-b border-zinc-800/70 px-5 py-2">
						<select
							value={activeThreadId ?? ''}
							onchange={(e) => {
								const id = e.currentTarget.value;
								if (id) void selectThread(id);
							}}
							aria-label="Copilot conversation threads"
							class="flex-1 truncate rounded-lg border border-zinc-800 bg-zinc-900 px-2.5 py-1 text-xs text-zinc-200 outline-none focus:border-emerald-500/60"
						>
							{#each threads as t}
								<option value={t.id}>{t.title}</option>
							{/each}
						</select>
						{#if activeThreadId}
							<button
								type="button"
								onclick={() => activeThreadId && removeThread(activeThreadId)}
								class="rounded-lg p-1 text-zinc-500 hover:text-rose-300"
								title="Delete current thread"
							>
								<Trash2 class="h-3.5 w-3.5" />
							</button>
						{/if}
					</div>
				{/if}

				<!-- Messages Stream -->
				<div class="flex-1 space-y-4 overflow-y-auto px-5 py-4">
					{#if loading}
						<div class="flex items-center justify-center py-12 text-xs text-zinc-500">
							<Loader2 class="mr-2 h-4 w-4 animate-spin" />
							Loading Copilot...
						</div>
					{:else if messages.length === 0}
						<div class="space-y-4 py-4">
							<div class="rounded-xl border border-zinc-800 bg-zinc-900/50 p-4">
								<p class="text-xs font-semibold text-zinc-100">
									Hi @{user.username} — how can I help you build today?
								</p>
								<p class="mt-1 text-xs text-zinc-400">
									I can inspect your CV, run semantic co-founder searches across DevHub, and help scope startup MVPs.
								</p>
							</div>

							<div class="grid gap-2">
								{#each quickPrompts as chip}
									<button
										type="button"
										onclick={() => sendPrompt(chip)}
										class="rounded-xl border border-zinc-800 bg-zinc-900/40 px-3.5 py-2.5 text-left text-xs text-zinc-300 transition hover:border-emerald-500/40 hover:bg-emerald-500/10 hover:text-emerald-200"
									>
										{chip}
									</button>
								{/each}
							</div>
						</div>
					{:else}
						{#each messages as msg (msg.id)}
							<div class="flex flex-col {msg.role === 'user' ? 'items-end' : 'items-start'}">
								{#if msg.role === 'assistant' && msg.tool_events.length > 0}
									<div class="mb-1.5 flex flex-wrap gap-1.5">
										{#each msg.tool_events as ev}
											<span
												class="inline-flex items-center gap-1 rounded-full border border-emerald-500/25 bg-emerald-500/10 px-2 py-0.5 font-mono text-[10px] text-emerald-300"
											>
												<Sparkles class="h-2.5 w-2.5" />
												{ev.label}
											</span>
										{/each}
									</div>
								{/if}

								<div
									class="max-w-[92%] rounded-2xl px-4 py-2.5 text-xs leading-relaxed {msg.role ===
									'user'
										? 'bg-emerald-500 font-medium text-zinc-950'
										: 'border border-zinc-800 bg-zinc-900/80 text-zinc-100'}"
								>
									<p class="whitespace-pre-line">{msg.content || '...'}</p>
								</div>

								{#if msg.role === 'assistant' && msg.cards.length > 0}
									<div class="mt-2 grid w-full gap-2">
										{#each msg.cards as card}
											<a
												href={card.href}
												onclick={() => (open = false)}
												class="flex items-center justify-between gap-3 rounded-xl border border-zinc-800 bg-zinc-900/60 px-3.5 py-2.5 transition hover:border-emerald-500/50"
											>
												<div class="flex min-w-0 items-center gap-2.5">
													<span
														class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-zinc-800 text-emerald-400"
													>
														{#if card.kind === 'builder'}
															<Users class="h-3.5 w-3.5" />
														{:else if card.kind === 'project'}
															<Rocket class="h-3.5 w-3.5" />
														{:else}
															<FileText class="h-3.5 w-3.5" />
														{/if}
													</span>
													<div class="min-w-0">
														<p class="truncate text-xs font-semibold text-zinc-100">
															{card.title}
														</p>
														<p class="truncate text-[11px] text-zinc-400">{card.subtitle}</p>
													</div>
												</div>
												<ExternalLink class="h-3.5 w-3.5 shrink-0 text-zinc-500" />
											</a>
										{/each}
									</div>
								{/if}

								{#if msg.role === 'assistant' && msg.tokens_used > 0}
									<span class="mt-1 px-1 font-mono text-[10px] text-zinc-500">
										{msg.tokens_used} tokens{msg.model ? ` · ${msg.model}` : ''}
									</span>
								{/if}
							</div>
						{/each}
					{/if}

					{#if statusLabel}
						<div class="flex items-center gap-2 text-xs text-emerald-300">
							<Loader2 class="h-3.5 w-3.5 animate-spin" />
							<span>{statusLabel}</span>
						</div>
					{/if}

					{#if errorMsg}
						<div
							class="rounded-xl border border-rose-500/30 bg-rose-500/10 px-3.5 py-2.5 text-xs text-rose-200"
						>
							{errorMsg}
						</div>
					{/if}
				</div>

				<!-- Prompt Input -->
				<form
					onsubmit={(e) => {
						e.preventDefault();
						void sendPrompt();
					}}
					class="border-t border-zinc-800 p-3.5"
				>
					<div class="flex items-center gap-2">
						<input
							type="text"
							bind:value={input}
							disabled={streaming}
							placeholder="Ask about your CV, co-founders, or startup ideas..."
							class="flex-1 rounded-xl border border-zinc-800 bg-zinc-900 px-3.5 py-2 text-xs text-zinc-100 placeholder-zinc-500 outline-none focus:border-emerald-500/60"
						/>
						<button
							type="submit"
							disabled={streaming || !input.trim()}
							class="inline-flex items-center gap-1 rounded-xl bg-emerald-500 px-3.5 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-50"
						>
							<Send class="h-3.5 w-3.5" />
						</button>
					</div>
				</form>
			{/if}
		</aside>
	</div>
{/if}
