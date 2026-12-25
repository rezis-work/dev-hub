<script lang="ts">
	import { browser } from '$app/environment';
	import { goto } from '$app/navigation';
	import type { PageData } from './$types';
	import SwipeDeck from '$lib/components/SwipeDeck.svelte';
	import {
		ROLE_DOMAIN_META,
		type IncomingSwipe,
		type MatchRecord,
		type RoleDomain,
		type SwipeDeckCard,
		type SwipeDirection,
		type SwipeResult
	} from '$lib/types';
	import {
		ArrowUpRight,
		Check,
		Code2,
		Flame,
		HeartHandshake,
		Inbox,
		Megaphone,
		MessageSquare,
		Rocket,
		Sparkles,
		Star,
		Video,
		X
	} from '@lucide/svelte';

	let { data }: { data: PageData } = $props();

	let activeTab = $state<'swipe' | 'incoming' | 'matches'>('swipe');
	let mode = $state('marketing');
	let cards = $state<SwipeDeckCard[]>([]);
	let incoming = $state<IncomingSwipe[]>([]);
	let matches = $state<MatchRecord[]>([]);
	let busy = $state(false);
	let loadingDeck = $state(false);
	let celebrationMatch = $state<MatchRecord | null>(null);
	let statusToast = $state<string | null>(null);

	$effect(() => {
		mode = data.mode;
		cards = [...data.cards];
		incoming = [...data.incoming];
		matches = [...data.matches];
	});

	// Real-time SSE alerts for incoming swipes & instant mutual matches
	$effect(() => {
		if (!browser) return;
		const es = new EventSource('/api/messages/stream');
		es.onmessage = (ev) => {
			try {
				const parsed = JSON.parse(ev.data) as { type: string; payload: unknown };
				if (parsed.type === 'incoming_swipe') {
					const inc = parsed.payload as IncomingSwipe;
					if (!incoming.some((i) => i.swipe_id === inc.swipe_id)) {
						incoming = [inc, ...incoming];
					}
				} else if (parsed.type === 'new_match') {
					const m = parsed.payload as MatchRecord;
					if (!matches.some((x) => x.id === m.id)) {
						matches = [m, ...matches];
					}
					celebrationMatch = m;
				}
			} catch {
				// Ignore keepalive frames
			}
		};
		return () => es.close();
	});

	const deckModes = [
		{ value: 'marketing', label: 'Marketing & Growth', icon: Megaphone },
		{ value: 'startups', label: 'Startups to Apply', icon: Rocket },
		{ value: 'engineering', label: 'Engineers & Founders', icon: Code2 }
	];

	async function switchMode(nextMode: string) {
		if (nextMode === mode && cards.length > 0) return;
		mode = nextMode;
		loadingDeck = true;
		try {
			const res = await fetch(`/api/match/deck?mode=${encodeURIComponent(nextMode)}`);
			if (res.ok) {
				const body = (await res.json()) as { cards: SwipeDeckCard[]; mode: string };
				cards = body.cards ?? [];
				mode = body.mode || nextMode;
			}
		} finally {
			loadingDeck = false;
		}
	}

	async function handleSwipe(card: SwipeDeckCard, direction: SwipeDirection, note = '') {
		busy = true;
		cards = cards.filter((c) => !(c.target_type === card.target_type && c.target_id === card.target_id));
		try {
			const res = await fetch('/api/match/swipe', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					target_type: card.target_type,
					target_id: card.target_id,
					direction,
					note
				})
			});
			if (!res.ok) return;
			const body = (await res.json()) as SwipeResult;
			if (body.matched && body.match) {
				if (!matches.some((m) => m.id === body.match!.id)) {
					matches = [body.match, ...matches];
				}
				incoming = incoming.filter((i) => i.swiper.user_id !== card.owner_user_id);
				celebrationMatch = body.match;
			} else if (direction === 'like' || direction === 'super') {
				showToast(
					card.target_type === 'project'
						? `Applied to ${card.title}!`
						: `Sent match request to ${card.title}!`
				);
			}
		} finally {
			busy = false;
		}
	}

	async function respondToIncoming(item: IncomingSwipe, action: 'accept' | 'pass') {
		incoming = incoming.filter((i) => i.swipe_id !== item.swipe_id);
		const res = await fetch(`/api/match/incoming/${encodeURIComponent(item.swipe_id)}/respond`, {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ action })
		});
		if (res.ok) {
			const body = (await res.json()) as SwipeResult;
			if (action === 'accept' && body.matched && body.match) {
				if (!matches.some((m) => m.id === body.match!.id)) {
					matches = [body.match, ...matches];
				}
				celebrationMatch = body.match;
			}
		}
	}

	async function handleResetPasses() {
		loadingDeck = true;
		try {
			await fetch('/api/match/passes', { method: 'DELETE' });
			const res = await fetch(`/api/match/deck?mode=${encodeURIComponent(mode)}`);
			if (res.ok) {
				const body = (await res.json()) as { cards: SwipeDeckCard[] };
				cards = body.cards ?? [];
			}
		} finally {
			loadingDeck = false;
		}
	}

	async function startMatchCall(match: MatchRecord) {
		const res = await fetch('/api/calls/meetings', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({
				conversation_id: match.conversation_id || undefined,
				meeting_type: 'cofounder_sync',
				title: `Match Call with ${match.peer.display_name}`,
				duration_minutes: 30
			})
		});
		if (res.ok) {
			const body = (await res.json()) as { meeting?: { call_id: string } };
			if (body.meeting) {
				await goto(`/calls/${body.meeting.call_id}`);
			}
		}
	}

	function showToast(msg: string) {
		statusToast = msg;
		window.setTimeout(() => {
			if (statusToast === msg) statusToast = null;
		}, 2400);
	}

	function domainMeta(rd: RoleDomain) {
		return rd === 'marketing' ? ROLE_DOMAIN_META.marketing : ROLE_DOMAIN_META.engineering;
	}
</script>

<svelte:head>
	<title>Match — Founders, Engineers &amp; Marketing Specialists · DevHub</title>
</svelte:head>

<div class="relative">
	<div
		aria-hidden="true"
		class="page-glow pointer-events-none absolute inset-x-0 top-0 h-72 [mask-image:linear-gradient(to_bottom,black,transparent)]"
	></div>

	<div class="relative mx-auto max-w-5xl px-4 pb-16 pt-7 sm:px-6">
		<!-- Header -->
		<header class="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
			<div>
				<div class="flex items-center gap-2 font-mono text-[11px] uppercase tracking-[0.14em] text-zinc-500">
					<span class="h-1.5 w-1.5 rounded-full bg-fuchsia-400"></span>
					<span>Tinder-Style Matching</span>
					<span class="text-zinc-700">/</span>
					<span>Founders &harr; Growth &amp; Marketing</span>
				</div>
				<h1 class="mt-2 text-2xl font-bold tracking-[-0.03em] text-zinc-50 sm:text-[32px] sm:leading-tight">
					Swipe to recruit, apply &amp; launch together.
				</h1>
				<p class="mt-1 text-sm text-zinc-400">
					Founders request marketing specialists, marketers swipe to apply to startups — mutual swipes unlock instant chat &amp; video calls.
				</p>
			</div>

			<!-- Primary Tabs -->
			<div class="inline-flex rounded-2xl border border-white/[0.08] bg-zinc-900/75 p-1">
				<button
					type="button"
					onclick={() => (activeTab = 'swipe')}
					class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl px-3.5 py-1.5 text-xs font-semibold transition {activeTab ===
					'swipe'
						? 'bg-zinc-800 text-zinc-50 shadow-sm'
						: 'text-zinc-400 hover:text-zinc-200'}"
				>
					<Flame class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
					Discover
				</button>

				<button
					type="button"
					onclick={() => (activeTab = 'incoming')}
					class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl px-3.5 py-1.5 text-xs font-semibold transition {activeTab ===
					'incoming'
						? 'bg-zinc-800 text-zinc-50 shadow-sm'
						: 'text-zinc-400 hover:text-zinc-200'}"
				>
					<Inbox class="h-3.5 w-3.5 text-fuchsia-400" aria-hidden="true" />
					Requests
					{#if incoming.length > 0}
						<span class="rounded-full bg-fuchsia-500 px-1.5 py-0.5 font-mono text-[10px] font-bold text-zinc-950">
							{incoming.length}
						</span>
					{/if}
				</button>

				<button
					type="button"
					onclick={() => (activeTab = 'matches')}
					class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl px-3.5 py-1.5 text-xs font-semibold transition {activeTab ===
					'matches'
						? 'bg-zinc-800 text-zinc-50 shadow-sm'
						: 'text-zinc-400 hover:text-zinc-200'}"
				>
					<HeartHandshake class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
					Matches
					{#if matches.length > 0}
						<span class="rounded-full bg-emerald-500/20 px-1.5 py-0.5 font-mono text-[10px] text-emerald-300">
							{matches.length}
						</span>
					{/if}
				</button>
			</div>
		</header>

		{#if statusToast}
			<div
				role="status"
				aria-live="polite"
				class="mb-4 flex justify-center"
			>
				<span class="inline-flex items-center gap-1.5 rounded-full border border-emerald-500/40 bg-emerald-500/15 px-3.5 py-1 text-xs font-medium text-emerald-200">
					<Sparkles class="h-3.5 w-3.5" aria-hidden="true" />
					{statusToast}
				</span>
			</div>
		{/if}

		{#if activeTab === 'swipe'}
			<!-- Deck Mode Switcher -->
			<div class="mb-6 flex flex-wrap items-center justify-center gap-2">
				{#each deckModes as dm}
					<button
						type="button"
						onclick={() => switchMode(dm.value)}
						class="inline-flex min-h-[36px] items-center gap-1.5 rounded-full border px-3.5 py-1.5 text-xs font-semibold transition {mode ===
						dm.value
							? dm.value === 'marketing'
								? 'border-fuchsia-400/55 bg-fuchsia-500/15 text-fuchsia-200'
								: 'border-emerald-400/55 bg-emerald-500/15 text-emerald-200'
							: 'border-white/[0.08] bg-zinc-900/60 text-zinc-400 hover:border-white/20 hover:text-zinc-200'}"
					>
						<dm.icon class="h-3.5 w-3.5" aria-hidden="true" />
						{dm.label}
					</button>
				{/each}
			</div>

			{#if loadingDeck}
				<div class="surface-card mx-auto flex h-[500px] max-w-md items-center justify-center text-xs text-zinc-400">
					Loading deck...
				</div>
			{:else}
				<SwipeDeck {cards} {busy} onSwipe={handleSwipe} onResetPasses={handleResetPasses} />
			{/if}
		{:else if activeTab === 'incoming'}
			{#if incoming.length === 0}
				<div class="surface-card p-12 text-center">
					<Inbox class="mx-auto h-8 w-8 text-zinc-600" aria-hidden="true" />
					<h2 class="mt-3 text-base font-semibold text-zinc-100">No incoming swipe requests yet</h2>
					<p class="mx-auto mt-1 max-w-sm text-xs text-zinc-400">
						Keep swiping in Discover — when founders request your marketing skills or marketers apply to your startup, they appear here.
					</p>
				</div>
			{:else}
				<div class="grid gap-4 md:grid-cols-2">
					{#each incoming as item (item.swipe_id)}
						<article class="surface-card flex flex-col justify-between p-5">
							<div>
								<div class="flex items-start justify-between gap-3">
									<div class="flex items-center gap-3 min-w-0">
										{#if item.swiper.avatar_url}
											<img
												src={item.swiper.avatar_url}
												alt={item.swiper.display_name}
												class="h-12 w-12 shrink-0 rounded-2xl object-cover ring-1 ring-white/10"
											/>
										{:else}
											<span class="flex h-12 w-12 shrink-0 items-center justify-center rounded-2xl bg-zinc-800 font-mono text-sm font-bold text-emerald-300">
												{item.swiper.display_name.slice(0, 2).toUpperCase()}
											</span>
										{/if}
										<div class="min-w-0">
											<a
												href={`/@${item.swiper.username}`}
												class="block truncate text-sm font-bold text-zinc-50 hover:text-emerald-300"
											>
												{item.swiper.display_name}
											</a>
											<p class="truncate font-mono text-[11px] text-zinc-500">@{item.swiper.username}</p>
										</div>
									</div>

									<div class="flex flex-col items-end gap-1">
										<span class="rounded-full border px-2 py-0.5 text-[10px] font-semibold {domainMeta(item.swiper_domain).badgeClass}">
											{domainMeta(item.swiper_domain).shortLabel}
										</span>
										{#if item.direction === 'super'}
											<span class="inline-flex items-center gap-1 rounded-full border border-amber-400/45 bg-amber-500/15 px-2 py-0.5 font-mono text-[10px] text-amber-300">
												<Star class="h-2.5 w-2.5" aria-hidden="true" />
												Super Pitch
											</span>
										{/if}
									</div>
								</div>

								{#if item.project_title}
									<p class="mt-3 font-mono text-[11px] text-emerald-400">
										Applied to your startup: <a href={`/projects/${item.project_slug}`} class="underline">{item.project_title}</a>
									</p>
								{/if}

								{#if item.swiper.headline}
									<p class="mt-2 text-xs text-zinc-300">{item.swiper.headline}</p>
								{/if}

								{#if item.note}
									<blockquote class="mt-3 rounded-xl border border-amber-500/25 bg-amber-500/10 px-3 py-2 text-xs text-amber-100">
										"{item.note}"
									</blockquote>
								{/if}

								{#if item.swiper_skills.length > 0}
									<div class="mt-3 flex flex-wrap gap-1.5">
										{#each item.swiper_skills.slice(0, 6) as sk}
											<span class="rounded-md border border-white/[0.08] bg-zinc-950 px-2 py-0.5 font-mono text-[10px] text-zinc-300">
												{sk}
											</span>
										{/each}
									</div>
								{/if}
							</div>

							<div class="mt-4 flex items-center gap-2 border-t border-white/[0.06] pt-4">
								<button
									type="button"
									onclick={() => respondToIncoming(item, 'accept')}
									class="inline-flex min-h-[38px] flex-1 items-center justify-center gap-1.5 rounded-xl bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
								>
									<Check class="h-4 w-4" aria-hidden="true" />
									Accept &amp; Match
								</button>
								<button
									type="button"
									onclick={() => respondToIncoming(item, 'pass')}
									aria-label="Pass request"
									class="inline-flex h-10 w-10 items-center justify-center rounded-xl border border-white/10 text-zinc-400 transition hover:border-rose-500/40 hover:bg-rose-500/10 hover:text-rose-300"
								>
									<X class="h-4 w-4" aria-hidden="true" />
								</button>
							</div>
						</article>
					{/each}
				</div>
			{/if}
		{:else}
			{#if matches.length === 0}
				<div class="surface-card p-12 text-center">
					<HeartHandshake class="mx-auto h-8 w-8 text-zinc-600" aria-hidden="true" />
					<h2 class="mt-3 text-base font-semibold text-zinc-100">No mutual matches yet</h2>
					<p class="mx-auto mt-1 max-w-sm text-xs text-zinc-400">
						Swipe right on marketing specialists, founders, or startups in Discover to unlock instant chat and video calls.
					</p>
				</div>
			{:else}
				<div class="grid gap-4 sm:grid-cols-2">
					{#each matches as m (m.id)}
						<article class="surface-card-interactive flex flex-col justify-between p-5">
							<div>
								<div class="flex items-start justify-between gap-3">
									<div class="flex items-center gap-3 min-w-0">
										{#if m.peer.avatar_url}
											<img
												src={m.peer.avatar_url}
												alt={m.peer.display_name}
												class="h-12 w-12 shrink-0 rounded-2xl object-cover ring-1 ring-emerald-500/30"
											/>
										{:else}
											<span class="flex h-12 w-12 shrink-0 items-center justify-center rounded-2xl bg-emerald-500/15 font-mono text-sm font-bold text-emerald-300">
												{m.peer.display_name.slice(0, 2).toUpperCase()}
											</span>
										{/if}
										<div class="min-w-0">
											<a
												href={`/@${m.peer.username}`}
												class="block truncate text-sm font-bold text-zinc-50 hover:text-emerald-300"
											>
												{m.peer.display_name}
											</a>
											<p class="truncate font-mono text-[11px] text-zinc-500">@{m.peer.username}</p>
										</div>
									</div>

									<span class="shrink-0 rounded-full border px-2 py-0.5 text-[10px] font-semibold {domainMeta(m.peer_domain).badgeClass}">
										{domainMeta(m.peer_domain).shortLabel}
									</span>
								</div>

								{#if m.project_title}
									<p class="mt-2.5 font-mono text-[11px] text-emerald-400">
										Matched via: {m.project_title}
									</p>
								{/if}

								{#if m.peer.headline}
									<p class="mt-2 line-clamp-2 text-xs text-zinc-300">{m.peer.headline}</p>
								{/if}

								{#if m.peer_skills.length > 0}
									<div class="mt-3 flex flex-wrap gap-1.5">
										{#each m.peer_skills.slice(0, 5) as sk}
											<span class="rounded-md border border-white/[0.08] bg-zinc-950 px-2 py-0.5 font-mono text-[10px] text-zinc-300">
												{sk}
											</span>
										{/each}
									</div>
								{/if}
							</div>

							<div class="mt-4 flex flex-wrap items-center gap-2 border-t border-white/[0.06] pt-4">
								<a
									href={m.conversation_id ? `/messages?c=${m.conversation_id}` : '/messages'}
									class="inline-flex min-h-[36px] flex-1 items-center justify-center gap-1.5 rounded-xl bg-emerald-500 px-3 py-1.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
								>
									<MessageSquare class="h-3.5 w-3.5" aria-hidden="true" />
									Message
								</a>
								<button
									type="button"
									onclick={() => startMatchCall(m)}
									class="inline-flex min-h-[36px] items-center gap-1.5 rounded-xl border border-emerald-500/35 bg-emerald-500/12 px-3 py-1.5 text-xs font-semibold text-emerald-300 transition hover:bg-emerald-500/20"
								>
									<Video class="h-3.5 w-3.5" aria-hidden="true" />
									Call
								</button>
								<a
									href={`/@${m.peer.username}`}
									aria-label={`View ${m.peer.display_name}'s profile`}
									class="inline-flex h-9 w-9 items-center justify-center rounded-xl border border-white/10 bg-zinc-950 text-zinc-300 transition hover:border-white/20"
								>
									<ArrowUpRight class="h-4 w-4" aria-hidden="true" />
								</a>
							</div>
						</article>
					{/each}
				</div>
			{/if}
		{/if}
	</div>
</div>

<!-- "It's a Match!" Celebration Modal -->
{#if celebrationMatch}
	<div
		role="dialog"
		aria-modal="true"
		aria-label="It is a mutual match"
		class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4 backdrop-blur-md"
	>
		<div class="surface-card relative w-full max-w-sm overflow-hidden p-7 text-center">
			<div
				aria-hidden="true"
				class="pointer-events-none absolute inset-x-0 top-0 h-32 bg-gradient-to-b from-fuchsia-500/25 via-emerald-500/15 to-transparent"
			></div>

			<div class="relative">
				<span class="inline-flex items-center gap-1.5 rounded-full border border-emerald-400/45 bg-emerald-500/15 px-3 py-1 font-mono text-[11px] font-semibold text-emerald-300">
					<Sparkles class="h-3.5 w-3.5" aria-hidden="true" />
					Mutual Match Unlocked
				</span>

				<h2 class="mt-3 text-2xl font-bold tracking-[-0.03em] text-zinc-50">It's a Match!</h2>
				<p class="mt-1 text-xs text-zinc-300">
					You and <strong class="text-zinc-50">{celebrationMatch.peer.display_name}</strong> both swiped right — a live chat &amp; video call room is ready.
				</p>

				<div class="mt-6 flex items-center justify-center gap-4">
					<div class="flex h-16 w-16 items-center justify-center overflow-hidden rounded-2xl border-2 border-emerald-400/60 bg-zinc-900 font-mono text-lg font-bold text-emerald-300 shadow-lg">
						{#if data.user.profile.avatar_url}
							<img src={data.user.profile.avatar_url} alt={data.user.profile.display_name} class="h-full w-full object-cover" />
						{:else}
							{data.user.profile.display_name.slice(0, 2).toUpperCase()}
						{/if}
					</div>

					<span class="flex h-9 w-9 items-center justify-center rounded-full bg-gradient-to-r from-fuchsia-500 to-emerald-500 text-zinc-950 shadow-lg">
						<HeartHandshake class="h-4 w-4" aria-hidden="true" />
					</span>

					<div class="flex h-16 w-16 items-center justify-center overflow-hidden rounded-2xl border-2 border-fuchsia-400/60 bg-zinc-900 font-mono text-lg font-bold text-fuchsia-300 shadow-lg">
						{#if celebrationMatch.peer.avatar_url}
							<img src={celebrationMatch.peer.avatar_url} alt={celebrationMatch.peer.display_name} class="h-full w-full object-cover" />
						{:else}
							{celebrationMatch.peer.display_name.slice(0, 2).toUpperCase()}
						{/if}
					</div>
				</div>

				<div class="mt-6 flex flex-col gap-2">
					<a
						href={celebrationMatch.conversation_id
							? `/messages?c=${celebrationMatch.conversation_id}`
							: '/messages'}
						onclick={() => (celebrationMatch = null)}
						class="inline-flex min-h-[42px] w-full items-center justify-center gap-2 rounded-xl bg-emerald-500 px-4 py-2.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
					>
						<MessageSquare class="h-4 w-4" aria-hidden="true" />
						Send First Message
					</a>
					<button
						type="button"
						onclick={() => (celebrationMatch = null)}
						class="inline-flex min-h-[38px] w-full items-center justify-center rounded-xl border border-white/10 bg-zinc-900/80 px-4 py-2 text-xs font-medium text-zinc-300 transition hover:bg-zinc-800"
					>
						Keep Swiping
					</button>
				</div>
			</div>
		</div>
	</div>
{/if}
