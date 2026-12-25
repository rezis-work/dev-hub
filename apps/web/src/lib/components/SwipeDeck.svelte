<script lang="ts">
	import { browser } from '$app/environment';
	import {
		AVAILABILITY_META,
		PROJECT_STAGE_META,
		ROLE_DOMAIN_META,
		type SwipeDeckCard,
		type SwipeDirection
	} from '$lib/types';
	import {
		ArrowUpRight,
		Briefcase,
		Code2,
		Heart,
		MapPin,
		Megaphone,
		RefreshCw,
		Rocket,
		Sparkles,
		Star,
		Users,
		X
	} from '@lucide/svelte';

	let {
		cards,
		busy = false,
		onSwipe,
		onResetPasses
	}: {
		cards: SwipeDeckCard[];
		busy?: boolean;
		onSwipe: (card: SwipeDeckCard, direction: SwipeDirection, note?: string) => Promise<void> | void;
		onResetPasses: () => Promise<void> | void;
	} = $props();

	let dragging = $state(false);
	let startX = 0;
	let startY = 0;
	let dx = $state(0);
	let dy = $state(0);
	let flyingDir = $state<SwipeDirection | null>(null);

	let superModalOpen = $state(false);
	let superNote = $state('');

	const topCard = $derived(cards[0] ?? null);
	const nextCard = $derived(cards[1] ?? null);
	const thirdCard = $derived(cards[2] ?? null);

	const likeOpacity = $derived(
		flyingDir === 'like' ? 1 : Math.min(1, Math.max(0, (dx - 24) / 85))
	);
	const passOpacity = $derived(
		flyingDir === 'pass' ? 1 : Math.min(1, Math.max(0, (-dx - 24) / 85))
	);
	const superOpacity = $derived(
		flyingDir === 'super' ? 1 : Math.min(1, Math.max(0, (-dy - 36) / 80))
	);

	const topTransform = $derived.by(() => {
		if (flyingDir === 'like') return 'translate3d(520px, -24px, 0) rotate(22deg)';
		if (flyingDir === 'pass') return 'translate3d(-520px, -24px, 0) rotate(-22deg)';
		if (flyingDir === 'super') return 'translate3d(0, -480px, 0) scale(1.04)';
		const rot = Math.max(-18, Math.min(18, dx * 0.055));
		return `translate3d(${dx}px, ${dy * 0.35}px, 0) rotate(${rot}deg)`;
	});

	const dragProgress = $derived(Math.min(1, Math.hypot(dx, dy) / 140));

	function vibrate(ms = 10) {
		if (browser && 'vibrate' in navigator) {
			try {
				navigator.vibrate(ms);
			} catch {
				// Ignore unsupported browsers
			}
		}
	}

	function triggerSwipe(dir: SwipeDirection, note = '') {
		if (!topCard || busy || flyingDir) return;
		const current = topCard;
		vibrate(dir === 'super' ? 16 : 9);
		flyingDir = dir;
		superModalOpen = false;
		superNote = '';

		window.setTimeout(() => {
			dx = 0;
			dy = 0;
			flyingDir = null;
			void onSwipe(current, dir, note);
		}, 240);
	}

	function handlePointerDown(e: PointerEvent) {
		if (!topCard || busy || flyingDir) return;
		// Do not intercept clicks on links/buttons inside the card
		const target = e.target as HTMLElement | null;
		if (target?.closest('a, button, input, textarea')) return;

		dragging = true;
		startX = e.clientX;
		startY = e.clientY;
		dx = 0;
		dy = 0;
		(e.currentTarget as HTMLElement).setPointerCapture?.(e.pointerId);
	}

	function handlePointerMove(e: PointerEvent) {
		if (!dragging) return;
		dx = e.clientX - startX;
		dy = e.clientY - startY;
	}

	function handlePointerUp() {
		if (!dragging) return;
		dragging = false;
		if (dx > 105) {
			triggerSwipe('like');
		} else if (dx < -105) {
			triggerSwipe('pass');
		} else if (dy < -105 && Math.abs(dx) < 85) {
			dx = 0;
			dy = 0;
			superModalOpen = true;
		} else {
			dx = 0;
			dy = 0;
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (superModalOpen || !topCard || busy || flyingDir) return;
		const tag = document.activeElement?.tagName;
		if (tag === 'INPUT' || tag === 'TEXTAREA') return;
		if (e.key === 'ArrowLeft') {
			e.preventDefault();
			triggerSwipe('pass');
		} else if (e.key === 'ArrowRight') {
			e.preventDefault();
			triggerSwipe('like');
		} else if (e.key === 'ArrowUp') {
			e.preventDefault();
			superModalOpen = true;
		}
	}

	function cardDetailHref(c: SwipeDeckCard): string {
		return c.target_type === 'project' && c.slug ? `/projects/${c.slug}` : `/@${c.username}`;
	}

	function domainMeta(c: SwipeDeckCard) {
		return c.role_domain === 'marketing' ? ROLE_DOMAIN_META.marketing : ROLE_DOMAIN_META.engineering;
	}
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="mx-auto flex w-full max-w-md flex-col items-center">
	{#if !topCard}
		<div class="surface-card flex w-full flex-col items-center justify-center px-6 py-16 text-center">
			<div class="flex h-14 w-14 items-center justify-center rounded-2xl border border-emerald-500/30 bg-emerald-500/10 text-emerald-300">
				<Sparkles class="h-7 w-7" aria-hidden="true" />
			</div>
			<h2 class="mt-4 text-lg font-bold text-zinc-100">You've seen everyone in this deck</h2>
			<p class="mt-1.5 max-w-xs text-xs leading-relaxed text-zinc-400">
				Switch deck filters above to discover startups or builders, or reset your passed cards to swipe again.
			</p>
			<button
				type="button"
				onclick={() => onResetPasses()}
				class="mt-6 inline-flex min-h-[42px] items-center gap-2 rounded-xl bg-emerald-500 px-5 py-2.5 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
			>
				<RefreshCw class="h-3.5 w-3.5" aria-hidden="true" />
				Refresh Passed Cards
			</button>
		</div>
	{:else}
		<!-- Stacked Swipe Deck -->
		<div class="relative h-[530px] w-full select-none sm:h-[550px]">
			<!-- Third Card (depth cue) -->
			{#if thirdCard}
				<div
					aria-hidden="true"
					class="pointer-events-none absolute inset-0 rounded-[28px] border border-white/[0.06] bg-zinc-950/70 transition-transform duration-200"
					style={`transform: translate3d(0, 18px, 0) scale(${(0.9 + dragProgress * 0.04).toFixed(3)}); opacity: 0.45;`}
				></div>
			{/if}

			<!-- Second Card (peeks & scales up smoothly as top card moves) -->
			{#if nextCard}
				<div
					aria-hidden="true"
					class="pointer-events-none absolute inset-0 overflow-hidden rounded-[28px] border border-white/[0.08] bg-zinc-900/90 transition-transform duration-200"
					style={`transform: translate3d(0, ${(10 - dragProgress * 10).toFixed(1)}px, 0) scale(${(0.95 + dragProgress * 0.05).toFixed(3)}); opacity: ${(0.72 + dragProgress * 0.28).toFixed(2)};`}
				>
					<div class="p-6">
						<p class="truncate text-lg font-bold text-zinc-200">{nextCard.title}</p>
						<p class="mt-1 truncate text-xs text-zinc-400">{nextCard.subtitle}</p>
					</div>
				</div>
			{/if}

			<!-- Active Top Swipeable Card -->
			<div
				role="region"
				aria-label={`Swipe card for ${topCard.title}`}
				onpointerdown={handlePointerDown}
				onpointermove={handlePointerMove}
				onpointerup={handlePointerUp}
				onpointercancel={handlePointerUp}
				class="absolute inset-0 flex cursor-grab flex-col overflow-hidden rounded-[28px] border border-white/[0.13] bg-gradient-to-b from-zinc-900 via-zinc-950 to-[#09090b] shadow-[0_28px_64px_-16px_rgba(0,0,0,0.95),inset_0_1px_0_rgba(255,255,255,0.12)] active:cursor-grabbing {dragging
					? ''
					: 'transition-[transform,opacity] duration-250 ease-[cubic-bezier(0.22,1,0.36,1)]'}"
				style={`transform: ${topTransform}; opacity: ${flyingDir ? 0 : 1}; touch-action: none;`}
			>
				<!-- Dynamic Swipe Stamps -->
				{#if likeOpacity > 0.04}
					<div
						aria-hidden="true"
						style={`opacity: ${likeOpacity};`}
						class="pointer-events-none absolute left-5 top-6 z-20 -rotate-12 rounded-xl border-2 border-emerald-400 bg-zinc-950/85 px-3.5 py-1 font-mono text-base font-extrabold tracking-widest text-emerald-300 shadow-[0_0_24px_rgba(16,185,129,0.5)] backdrop-blur-md"
					>
						{topCard.target_type === 'project' ? 'APPLY' : 'REQUEST'}
					</div>
				{/if}

				{#if passOpacity > 0.04}
					<div
						aria-hidden="true"
						style={`opacity: ${passOpacity};`}
						class="pointer-events-none absolute right-5 top-6 z-20 rotate-12 rounded-xl border-2 border-rose-400 bg-zinc-950/85 px-3.5 py-1 font-mono text-base font-extrabold tracking-widest text-rose-300 shadow-[0_0_24px_rgba(244,63,94,0.45)] backdrop-blur-md"
					>
						PASS
					</div>
				{/if}

				{#if superOpacity > 0.04}
					<div
						aria-hidden="true"
						style={`opacity: ${superOpacity};`}
						class="pointer-events-none absolute bottom-24 left-1/2 z-20 -translate-x-1/2 rounded-xl border-2 border-amber-400 bg-zinc-950/90 px-4 py-1 font-mono text-sm font-extrabold tracking-widest text-amber-300 shadow-[0_0_28px_rgba(251,191,36,0.55)] backdrop-blur-md"
					>
						SUPER PITCH
					</div>
				{/if}

				<!-- Card Hero Visual -->
				<div class="relative h-44 shrink-0 overflow-hidden border-b border-white/[0.07]">
					{#if topCard.cover_image_url}
						<img
							src={topCard.cover_image_url}
							alt={topCard.title}
							draggable="false"
							class="h-full w-full object-cover"
						/>
						<div class="absolute inset-0 bg-gradient-to-t from-zinc-950 via-zinc-950/35 to-transparent"></div>
					{:else if topCard.role_domain === 'marketing'}
						<div class="h-full w-full bg-gradient-to-br from-fuchsia-600/35 via-violet-900/35 to-zinc-950 bg-grid-subtle"></div>
					{:else}
						<div class="h-full w-full bg-gradient-to-br from-emerald-600/30 via-cyan-900/30 to-zinc-950 bg-grid-subtle"></div>
					{/if}

					<!-- Top badges -->
					<div class="absolute left-4 top-3.5 flex flex-wrap items-center gap-1.5">
						{#if topCard.target_type === 'project'}
							<span class="inline-flex items-center gap-1 rounded-full border border-emerald-400/45 bg-zinc-950/85 px-2.5 py-0.5 text-[11px] font-semibold text-emerald-300 backdrop-blur-md">
								<Rocket class="h-3 w-3" aria-hidden="true" />
								Startup Pitch
							</span>
							{#if topCard.stage && PROJECT_STAGE_META[topCard.stage]}
								<span class="rounded-full border px-2.5 py-0.5 text-[10px] font-medium backdrop-blur-md {PROJECT_STAGE_META[topCard.stage].badgeClass}">
									{PROJECT_STAGE_META[topCard.stage].label}
								</span>
							{/if}
						{:else}
							<span class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 text-[11px] font-semibold backdrop-blur-md {domainMeta(topCard).badgeClass}">
								{#if topCard.role_domain === 'marketing'}
									<Megaphone class="h-3 w-3" aria-hidden="true" />
								{:else}
									<Code2 class="h-3 w-3" aria-hidden="true" />
								{/if}
								{domainMeta(topCard).shortLabel}
							</span>
						{/if}
					</div>

					<!-- Incoming match indicator if they ALREADY swiped right on you! -->
					{#if topCard.has_swiped_you}
						<div class="absolute right-3.5 top-3.5 inline-flex items-center gap-1 rounded-full border border-amber-400/50 bg-amber-500/20 px-2.5 py-0.5 font-mono text-[10px] font-semibold text-amber-200 backdrop-blur-md">
							<Sparkles class="h-3 w-3" aria-hidden="true" />
							Interested in you!
						</div>
					{/if}

					<!-- Avatar anchored bottom-left of hero -->
					<div class="absolute bottom-3 left-5 flex items-end gap-3">
						{#if topCard.avatar_url}
							<img
								src={topCard.avatar_url}
								alt={topCard.title}
								draggable="false"
								class="h-16 w-16 rounded-2xl border-2 border-zinc-950 object-cover shadow-xl ring-1 ring-white/20"
							/>
						{:else}
							<div class="flex h-16 w-16 items-center justify-center rounded-2xl border-2 border-zinc-950 bg-zinc-900 font-mono text-lg font-bold shadow-xl ring-1 ring-white/20 {topCard.role_domain === 'marketing' ? 'text-fuchsia-300' : 'text-emerald-300'}">
								{topCard.title.slice(0, 2).toUpperCase()}
							</div>
						{/if}
					</div>
				</div>

				<!-- Card Body -->
				<div class="flex flex-1 flex-col justify-between overflow-y-auto p-5">
					<div>
						<div class="flex items-start justify-between gap-2">
							<div class="min-w-0">
								<h2 class="truncate text-xl font-bold tracking-[-0.02em] text-zinc-50">
									{topCard.title}
								</h2>
								<p class="font-mono text-xs text-zinc-400">
									{topCard.target_type === 'project' ? `founded by @${topCard.username}` : `@${topCard.username}`}
								</p>
							</div>
							<a
								href={cardDetailHref(topCard)}
								class="inline-flex shrink-0 items-center gap-1 rounded-xl border border-white/10 bg-zinc-900 px-2.5 py-1.5 text-[11px] font-medium text-zinc-200 transition hover:border-emerald-500/40 hover:text-emerald-300"
							>
								View
								<ArrowUpRight class="h-3 w-3" aria-hidden="true" />
							</a>
						</div>

						{#if topCard.subtitle}
							<p class="mt-2 text-sm font-medium text-zinc-200">{topCard.subtitle}</p>
						{/if}

						<div class="mt-2.5 flex flex-wrap items-center gap-2 text-[11px] text-zinc-400">
							{#if topCard.availability && AVAILABILITY_META[topCard.availability]}
								<span class="rounded-full border px-2 py-0.5 font-medium {AVAILABILITY_META[topCard.availability].badgeClass}">
									{AVAILABILITY_META[topCard.availability].label}
								</span>
							{/if}
							{#if topCard.location}
								<span class="inline-flex items-center gap-1">
									<MapPin class="h-3 w-3 text-zinc-500" aria-hidden="true" />
									{topCard.location}
								</span>
							{/if}
							{#if topCard.years_experience && topCard.years_experience > 0}
								<span class="inline-flex items-center gap-1">
									<Briefcase class="h-3 w-3 text-zinc-500" aria-hidden="true" />
									{topCard.years_experience}y exp
								</span>
							{/if}
							{#if topCard.looking_for_cofounder}
								<span class="inline-flex items-center gap-1 text-emerald-300">
									<Users class="h-3 w-3" aria-hidden="true" />
									Hiring / Co-Founder
								</span>
							{/if}
						</div>

						{#if topCard.incoming_note}
							<div class="mt-3 rounded-xl border border-amber-500/30 bg-amber-500/10 px-3 py-2 text-xs text-amber-100">
								<span class="font-mono text-[10px] uppercase text-amber-300">Their pitch:</span>
								"{topCard.incoming_note}"
							</div>
						{/if}

						{#if topCard.bio}
							<p class="mt-3 line-clamp-3 text-xs leading-relaxed text-zinc-400">
								{topCard.bio}
							</p>
						{/if}

						{#if topCard.open_roles && topCard.open_roles.length > 0}
							<div class="mt-3">
								<p class="font-mono text-[10px] uppercase tracking-wider text-zinc-500">Open Roles</p>
								<div class="mt-1.5 flex flex-wrap gap-1.5">
									{#each topCard.open_roles.slice(0, 4) as role}
										<span class="rounded-full border border-emerald-500/35 bg-emerald-500/10 px-2.5 py-0.5 text-[11px] font-medium text-emerald-200">
											{role}
										</span>
									{/each}
								</div>
							</div>
						{/if}

						{#if topCard.skills.length > 0}
							<div class="mt-3 flex flex-wrap gap-1.5">
								{#each topCard.skills.slice(0, 7) as sk}
									<span class="rounded-md border border-white/[0.08] bg-zinc-950 px-2 py-0.5 font-mono text-[11px] text-zinc-300">
										{sk}
									</span>
								{/each}
							</div>
						{/if}
					</div>
				</div>
			</div>
		</div>

		<!-- Tactile Tinder Action Controls (Accessible + Keyboard Shortcuts) -->
		<div class="mt-6 flex items-center justify-center gap-4">
			<button
				type="button"
				disabled={busy || Boolean(flyingDir)}
				onclick={() => triggerSwipe('pass')}
				aria-label="Pass (Left arrow)"
				class="flex h-14 w-14 items-center justify-center rounded-full border border-rose-500/35 bg-rose-500/10 text-rose-400 shadow-lg transition hover:scale-105 hover:bg-rose-500/20 active:scale-95 disabled:opacity-50"
			>
				<X class="h-6 w-6" aria-hidden="true" />
			</button>

			<button
				type="button"
				disabled={busy || Boolean(flyingDir)}
				onclick={() => (superModalOpen = true)}
				aria-label="Super Pitch with a note (Up arrow)"
				class="flex h-12 w-12 items-center justify-center rounded-full border border-amber-400/40 bg-amber-500/15 text-amber-300 shadow-lg transition hover:scale-105 hover:bg-amber-500/25 active:scale-95 disabled:opacity-50"
			>
				<Star class="h-5 w-5" aria-hidden="true" />
			</button>

			<button
				type="button"
				disabled={busy || Boolean(flyingDir)}
				onclick={() => triggerSwipe('like')}
				aria-label={topCard.target_type === 'project' ? 'Apply to Startup (Right arrow)' : 'Request Match (Right arrow)'}
				class="flex h-16 w-16 items-center justify-center rounded-full bg-gradient-to-br from-emerald-400 to-cyan-400 text-zinc-950 shadow-[0_12px_30px_-6px_rgba(16,185,129,0.65)] transition hover:scale-105 active:scale-95 disabled:opacity-50"
			>
				<Heart class="h-7 w-7 fill-current" aria-hidden="true" />
			</button>
		</div>

		<p class="mt-3 font-mono text-[10px] text-zinc-500">
			Drag card or use <kbd class="rounded bg-zinc-900 px-1">←</kbd> Pass · <kbd class="rounded bg-zinc-900 px-1">↑</kbd> Super Pitch · <kbd class="rounded bg-zinc-900 px-1">→</kbd> {topCard.target_type === 'project' ? 'Apply' : 'Request'}
		</p>
	{/if}
</div>

<!-- Super Pitch Note Modal -->
{#if superModalOpen && topCard}
	<div
		role="dialog"
		aria-modal="true"
		aria-label="Send a Super Pitch note"
		class="fixed inset-0 z-50 flex items-end justify-center bg-black/70 p-3 backdrop-blur-sm sm:items-center"
	>
		<button
			type="button"
			aria-label="Cancel Super Pitch"
			onclick={() => (superModalOpen = false)}
			class="absolute inset-0 cursor-default"
		></button>
		<div class="surface-card relative w-full max-w-md p-6">
			<div class="flex items-center justify-between gap-2">
				<h3 class="flex items-center gap-2 text-base font-bold text-amber-200">
					<Star class="h-4 w-4 text-amber-400" aria-hidden="true" />
					Super Pitch to {topCard.title}
				</h3>
				<button
					type="button"
					onclick={() => (superModalOpen = false)}
					aria-label="Close"
					class="rounded-lg p-1 text-zinc-400 hover:bg-zinc-800 hover:text-zinc-100"
				>
					<X class="h-4 w-4" aria-hidden="true" />
				</button>
			</div>
			<p class="mt-1 text-xs text-zinc-400">
				Stand out at the top of their Incoming Requests with a crisp 1-line pitch.
			</p>
			<form
				onsubmit={(e) => {
					e.preventDefault();
					triggerSwipe('super', superNote.trim());
				}}
				class="mt-4 space-y-3"
			>
				<textarea
					rows="3"
					maxlength="400"
					bind:value={superNote}
					placeholder={topCard.target_type === 'project'
						? "Love your product! I led GTM for 2 devtool launches (10k+ signups) and would love to help grow this..."
						: "We're shipping an AI devtool and looking for a growth/marketing partner to lead our launch..."}
					class="field-input text-xs"
				></textarea>
				<div class="flex justify-end gap-2">
					<button
						type="button"
						onclick={() => (superModalOpen = false)}
						class="rounded-xl border border-white/10 px-4 py-2 text-xs text-zinc-300 hover:bg-zinc-800"
					>
						Cancel
					</button>
					<button
						type="submit"
						class="inline-flex min-h-[38px] items-center gap-1.5 rounded-xl bg-amber-400 px-4 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-amber-300"
					>
						<Star class="h-3.5 w-3.5" aria-hidden="true" />
						Send Super Pitch
					</button>
				</div>
			</form>
		</div>
	</div>
{/if}
