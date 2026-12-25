<script lang="ts">
	import type {
		AIQuota,
		AuthenticatedUser,
		CopilotCard,
		CopilotMessage,
		CopilotThread,
		CopilotToolEvent
	} from '$lib/types';
	import MarkdownMessage from '$lib/components/MarkdownMessage.svelte';
	import {
		ArrowUpRight,
		Check,
		Copy,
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
	let copiedMsgId = $state<string | null>(null);
	let scrollContainer = $state<HTMLElement | null>(null);

	const quickPrompts = [
		{
			icon: FileText,
			label: 'Deep CV & Profile Audit',
			prompt: 'Review my CV and profile and give specific bullet rewrites'
		},
		{
			icon: Users,
			label: 'Find Technical Co-Founder',
			prompt: 'Find a Go or SvelteKit co-founder open to building a startup'
		},
		{
			icon: Rocket,
			label: 'Active Startup Pitches',
			prompt: 'Show me active startup pitches looking for engineers on DevHub'
		},
		{
			icon: Sparkles,
			label: '2-Week MVP Architecture',
			prompt: 'Help me brainstorm a 2-week MVP pitch for an AI devtool'
		}
	];

	const followUps = [
		'Rewrite my weakest CV bullet with metrics',
		'Match me with builders for a startup',
		'Suggest skills to add to my profile'
	];

	const quotaPct = $derived(
		quota && quota.token_limit > 0
			? Math.min(100, Math.round((quota.tokens_used / quota.token_limit) * 100))
			: 0
	);

	// Auto-scroll smoothly as tokens stream in
	$effect(() => {
		const last = messages[messages.length - 1];
		void messages.length;
		void last?.content.length;
		void statusLabel;
		if (scrollContainer) {
			scrollContainer.scrollTop = scrollContainer.scrollHeight;
		}
	});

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

	async function copyAssistantMessage(id: string, text: string) {
		try {
			await navigator.clipboard.writeText(text);
			copiedMsgId = id;
			setTimeout(() => {
				if (copiedMsgId === id) copiedMsgId = null;
			}, 1800);
		} catch {
			// Ignore clipboard permission errors
		}
	}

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

	function handleComposerKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter' && !e.shiftKey) {
			e.preventDefault();
			void sendPrompt();
		}
	}

	function formatNum(n: number): string {
		return n.toLocaleString('en-US');
	}

	function displayModelLabel(model?: string): string {
		if (!model) return '';
		if (model.includes('local-fallback') || model === 'mock-devhub-llm') {
			return 'DevHub Advisor';
		}
		return model;
	}
</script>

{#if open}
	<div
		class="no-print fixed inset-0 z-50 flex justify-end bg-black/65 backdrop-blur-sm"
		role="dialog"
		aria-modal="true"
		aria-label="Helper AI Hub Copilot"
	>
		<button
			type="button"
			class="flex-1 cursor-default"
			aria-label="Close Copilot"
			onclick={() => (open = false)}
		></button>

		<aside
			class="flex h-full w-full max-w-lg flex-col border-l border-white/[0.1] bg-[#09090b]/95 shadow-2xl backdrop-blur-2xl"
			style="padding-top: env(safe-area-inset-top, 0px);"
		>
			<!-- Header -->
			<header class="flex items-center justify-between border-b border-white/[0.08] px-5 py-3.5">
				<div class="flex items-center gap-2.5">
					<span
						class="flex h-8 w-8 items-center justify-center rounded-xl bg-gradient-to-br from-emerald-500/25 to-cyan-500/20 text-emerald-300 ring-1 ring-emerald-400/35"
					>
						<Sparkles class="h-4 w-4" aria-hidden="true" />
					</span>
					<div>
						<h2 class="text-sm font-semibold text-zinc-50">Hub Copilot</h2>
						<p class="font-mono text-[10px] text-zinc-400">LangGraph Career &amp; Startup Coach &middot; ⌘K</p>
					</div>
				</div>

				<div class="flex items-center gap-1.5">
					{#if user}
						<button
							type="button"
							onclick={() => startNewThread()}
							class="inline-flex min-h-[34px] items-center gap-1 rounded-xl border border-white/[0.08] bg-zinc-900 px-2.5 py-1.5 text-xs font-medium text-zinc-300 transition hover:border-white/15 hover:bg-zinc-800 hover:text-zinc-100"
							title="Start a new Copilot thread"
						>
							<MessageSquarePlus class="h-3.5 w-3.5" aria-hidden="true" />
							New
						</button>
					{/if}
					<button
						type="button"
						onclick={() => (open = false)}
						class="inline-flex h-8 w-8 items-center justify-center rounded-xl text-zinc-400 transition hover:bg-zinc-900 hover:text-zinc-100"
						aria-label="Close Copilot"
					>
						<X class="h-4 w-4" aria-hidden="true" />
					</button>
				</div>
			</header>

			{#if !user}
				<div class="flex flex-1 flex-col items-center justify-center p-8 text-center">
					<div class="flex h-12 w-12 items-center justify-center rounded-2xl border border-emerald-500/35 bg-emerald-500/15 text-emerald-300">
						<Sparkles class="h-6 w-6" aria-hidden="true" />
					</div>
					<h3 class="mt-4 text-base font-semibold text-zinc-100">
						Meet your Software Engineering Copilot
					</h3>
					<p class="mt-1.5 max-w-xs text-xs leading-relaxed text-zinc-400">
						Sign in to unlock <span class="font-semibold text-emerald-300">50,000 free AI tokens</span>
						for deep CV critiques, semantic co-founder search, and startup MVP blueprints.
					</p>
					<div class="mt-5 flex gap-2.5">
						<a
							href="/register"
							onclick={() => (open = false)}
							class="rounded-xl bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
						>
							Join Free (50k Tokens)
						</a>
						<a
							href="/login"
							onclick={() => (open = false)}
							class="rounded-xl border border-white/10 px-4 py-2 text-xs text-zinc-200 transition hover:bg-zinc-900"
						>
							Sign in
						</a>
					</div>
				</div>
			{:else}
				<!-- 50k Free-Plan Token Meter -->
				{#if quota}
					<div class="border-b border-white/[0.06] bg-zinc-900/45 px-5 py-2.5">
						<div class="flex items-center justify-between text-[11px]">
							<span class="inline-flex items-center gap-1 font-medium text-zinc-300">
								<Zap class="h-3 w-3 text-emerald-400" aria-hidden="true" />
								<span class="font-mono uppercase">{quota.plan} plan</span>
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
										: 'bg-gradient-to-r from-emerald-500 to-cyan-400'}"
								style={`width: ${Math.max(2, 100 - quotaPct)}%`}
							></div>
						</div>
					</div>
				{/if}

				<!-- Thread Switcher -->
				{#if threads.length > 0}
					<div class="flex items-center gap-2 border-b border-white/[0.06] px-5 py-2">
						<select
							value={activeThreadId ?? ''}
							onchange={(e) => {
								const id = e.currentTarget.value;
								if (id) void selectThread(id);
							}}
							aria-label="Copilot conversation threads"
							class="flex-1 truncate rounded-xl border border-white/[0.08] bg-zinc-900/90 px-3 py-1.5 text-xs text-zinc-200 outline-none focus:border-emerald-500/60"
						>
							{#each threads as t}
								<option value={t.id}>{t.title}</option>
							{/each}
						</select>
						{#if activeThreadId}
							<button
								type="button"
								onclick={() => activeThreadId && removeThread(activeThreadId)}
								class="inline-flex h-8 w-8 items-center justify-center rounded-xl text-zinc-500 transition hover:bg-rose-500/10 hover:text-rose-300"
								aria-label="Delete current thread"
							>
								<Trash2 class="h-3.5 w-3.5" aria-hidden="true" />
							</button>
						{/if}
					</div>
				{/if}

				<!-- Messages Stream -->
				<div bind:this={scrollContainer} aria-live="polite" class="flex-1 space-y-5 overflow-y-auto px-5 py-4">
					{#if loading}
						<div class="flex items-center justify-center py-12 text-xs text-zinc-500">
							<Loader2 class="mr-2 h-4 w-4 animate-spin" aria-hidden="true" />
							Loading Copilot...
						</div>
					{:else if messages.length === 0}
						<div class="space-y-4 py-3">
							<div class="surface-card p-4">
								<p class="text-sm font-semibold text-zinc-100">
									Hey @{user.username} — ready to level up?
								</p>
								<p class="mt-1 text-xs leading-relaxed text-zinc-400">
									I inspect your live DevHub profile, CV bullets, and projects to give concrete rewrites, semantic co-founder matches, and shippable MVP plans.
								</p>
							</div>

							<div class="grid gap-2">
								{#each quickPrompts as item}
									<button
										type="button"
										onclick={() => sendPrompt(item.prompt)}
										class="group flex items-start gap-3 rounded-xl border border-white/[0.08] bg-zinc-900/45 px-3.5 py-3 text-left transition hover:border-emerald-500/40 hover:bg-emerald-500/10"
									>
										<span class="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-zinc-800/90 text-emerald-400 transition group-hover:bg-emerald-500/20">
											<item.icon class="h-3.5 w-3.5" aria-hidden="true" />
										</span>
										<div class="min-w-0">
											<p class="text-xs font-semibold text-zinc-100 group-hover:text-emerald-200">
												{item.label}
											</p>
											<p class="mt-0.5 text-[11px] text-zinc-400">{item.prompt}</p>
										</div>
									</button>
								{/each}
							</div>
						</div>
					{:else}
						{#each messages as msg, msgIdx (msg.id)}
							<div class="flex flex-col {msg.role === 'user' ? 'items-end' : 'items-start'}">
								{#if msg.role === 'assistant' && msg.tool_events.length > 0}
									<div class="mb-2 flex flex-wrap gap-1.5">
										{#each msg.tool_events as ev}
											<span
												class="inline-flex items-center gap-1 rounded-full border border-emerald-500/25 bg-emerald-500/10 px-2.5 py-0.5 font-mono text-[10px] text-emerald-300"
											>
												<Sparkles class="h-2.5 w-2.5" aria-hidden="true" />
												{ev.label}
											</span>
										{/each}
									</div>
								{/if}

								{#if msg.role === 'user'}
									<div class="max-w-[88%] rounded-2xl rounded-br-md bg-emerald-500 px-4 py-2.5 text-[13px] font-medium leading-relaxed text-zinc-950">
										<p class="whitespace-pre-line">{msg.content}</p>
									</div>
								{:else}
									<div class="w-full rounded-2xl rounded-tl-md border border-white/[0.08] bg-zinc-900/70 px-4 py-3.5 shadow-[inset_0_1px_0_rgba(255,255,255,0.04)]">
										{#if msg.content}
											<MarkdownMessage content={msg.content} onNavigate={() => (open = false)} />
										{:else}
											<div class="flex items-center gap-2 text-xs text-zinc-400">
												<Loader2 class="h-3.5 w-3.5 animate-spin text-emerald-400" aria-hidden="true" />
												<span>Drafting response...</span>
											</div>
										{/if}
									</div>
								{/if}

								{#if msg.role === 'assistant' && msg.cards.length > 0}
									<div class="mt-2.5 grid w-full gap-2">
										{#each msg.cards as card}
											<a
												href={card.href}
												onclick={() => (open = false)}
												class="group flex items-center justify-between gap-3 rounded-xl border border-white/[0.08] bg-zinc-950/90 px-3.5 py-2.5 transition hover:border-emerald-500/45 hover:bg-zinc-900"
											>
												<div class="flex min-w-0 items-center gap-2.5">
													<span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl bg-emerald-500/12 text-emerald-400 ring-1 ring-emerald-500/20">
														{#if card.kind === 'builder'}
															<Users class="h-3.5 w-3.5" aria-hidden="true" />
														{:else if card.kind === 'project'}
															<Rocket class="h-3.5 w-3.5" aria-hidden="true" />
														{:else}
															<FileText class="h-3.5 w-3.5" aria-hidden="true" />
														{/if}
													</span>
													<div class="min-w-0">
														<div class="flex items-center gap-2">
															<p class="truncate text-xs font-semibold text-zinc-100 group-hover:text-emerald-300">
																{card.title}
															</p>
															{#if card.badge}
																<span class="shrink-0 rounded-full border border-white/10 bg-zinc-900 px-1.5 py-0.5 font-mono text-[9px] uppercase text-zinc-400">
																	{card.badge}
																</span>
															{/if}
														</div>
														<p class="truncate text-[11px] text-zinc-400">{card.subtitle}</p>
													</div>
												</div>
												<ArrowUpRight class="h-3.5 w-3.5 shrink-0 text-zinc-500 transition group-hover:text-emerald-300" aria-hidden="true" />
											</a>
										{/each}
									</div>
								{/if}

								{#if msg.role === 'assistant' && msg.content}
									<div class="mt-1.5 flex w-full items-center justify-between px-1">
										<span class="font-mono text-[10px] text-zinc-500">
											{#if msg.tokens_used > 0}
												{msg.tokens_used} tokens{#if displayModelLabel(msg.model)} &middot; {displayModelLabel(msg.model)}{/if}
											{/if}
										</span>
										<button
											type="button"
											onclick={() => copyAssistantMessage(msg.id, msg.content)}
											class="inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 font-mono text-[10px] text-zinc-500 transition hover:bg-zinc-900 hover:text-zinc-200"
										>
											{#if copiedMsgId === msg.id}
												<Check class="h-3 w-3 text-emerald-400" aria-hidden="true" />
												<span class="text-emerald-300">Copied</span>
											{:else}
												<Copy class="h-3 w-3" aria-hidden="true" />
												<span>Copy</span>
											{/if}
										</button>
									</div>
								{/if}

								{#if !streaming && msg.role === 'assistant' && msgIdx === messages.length - 1}
									<div class="mt-2.5 flex flex-wrap gap-1.5">
										{#each followUps as f}
											<button
												type="button"
												onclick={() => sendPrompt(f)}
												class="rounded-full border border-white/[0.08] bg-zinc-900/70 px-2.5 py-1 text-[11px] text-zinc-400 transition hover:border-emerald-500/40 hover:text-emerald-300"
											>
												{f}
											</button>
										{/each}
									</div>
								{/if}
							</div>
						{/each}
					{/if}

					{#if statusLabel}
						<div class="flex items-center gap-2 text-xs text-emerald-300">
							<Loader2 class="h-3.5 w-3.5 animate-spin" aria-hidden="true" />
							<span>{statusLabel}</span>
						</div>
					{/if}

					{#if errorMsg}
						<div
							role="alert"
							class="rounded-xl border border-rose-500/35 bg-rose-500/10 px-3.5 py-2.5 text-xs text-rose-200"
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
					class="border-t border-white/[0.08] bg-zinc-950/90 p-3.5"
					style="padding-bottom: calc(env(safe-area-inset-bottom, 0px) + 14px);"
				>
					<div class="flex items-end gap-2">
						<textarea
							rows="1"
							bind:value={input}
							disabled={streaming}
							onkeydown={handleComposerKeydown}
							aria-label="Ask Hub Copilot"
							placeholder="Ask about your CV, co-founders, or startup ideas..."
							class="field-input max-h-28 flex-1 resize-none py-2.5 text-xs"
						></textarea>
						<button
							type="submit"
							disabled={streaming || !input.trim()}
							aria-label="Send message"
							class="inline-flex h-[42px] w-[42px] shrink-0 items-center justify-center rounded-xl bg-emerald-500 text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-45"
						>
							<Send class="h-4 w-4" aria-hidden="true" />
						</button>
					</div>
					<p class="mt-1.5 px-1 font-mono text-[10px] text-zinc-500">
						Enter to send &middot; Shift+Enter for newline
					</p>
				</form>
			{/if}
		</aside>
	</div>
{/if}
