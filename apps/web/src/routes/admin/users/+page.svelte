<script lang="ts">
	import { browser } from '$app/environment';
	import { goto, invalidateAll } from '$app/navigation';
	import {
		AVAILABILITY_META,
		ROLE_DOMAIN_META,
		type AdminUserRow,
		type AdminUsersPage,
		type AvailabilityStatus
	} from '$lib/types';
	import {
		AlertTriangle,
		ArrowUpDown,
		Check,
		ChevronLeft,
		ChevronRight,
		Copy,
		Download,
		ExternalLink,
		FileText,
		HeartHandshake,
		Mail,
		RefreshCw,
		Rocket,
		RotateCcw,
		Search,
		Shield,
		ShieldCheck,
		ShieldOff,
		Sparkles,
		Trash2,
		Users,
		Video,
		X
	} from '@lucide/svelte';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	let roleOverrides = $state<Record<string, boolean>>({});
	let queryDraft = $state<string | null>(null);
	let queryInput = $derived(queryDraft ?? data.filters.q);

	let isFetching = $state(false);
	let isExporting = $state(false);
	let busyUserId = $state<string | null>(null);
	let copiedEmailId = $state<string | null>(null);
	let deleteTarget = $state<AdminUserRow | null>(null);
	let deleteError = $state('');
	let toast = $state<{ kind: 'success' | 'error'; text: string } | null>(null);
	let searchInputEl = $state<HTMLInputElement | null>(null);

	let debounceTimer: ReturnType<typeof setTimeout> | null = null;
	let toastTimer: ReturnType<typeof setTimeout> | null = null;

	$effect(() => {
		void data.directory;
		roleOverrides = {};
		queryDraft = null;
	});

	const directory = $derived(data.directory);
	const domainFilter = $derived(data.filters.domain);
	const availabilityFilter = $derived(data.filters.availability);
	const roleFilter = $derived(data.filters.role);
	const sortBy = $derived(data.filters.sort);
	const currentPage = $derived(data.filters.page);
	const pageLimit = $derived(data.filters.limit);

	const adminDelta = $derived.by(() => {
		let delta = 0;
		for (const u of directory.users ?? []) {
			if (u.id in roleOverrides && roleOverrides[u.id] !== u.is_admin) {
				delta += roleOverrides[u.id] ? 1 : -1;
			}
		}
		return delta;
	});

	const stats = $derived({
		...directory.stats,
		admins_count: Math.max(0, directory.stats.admins_count + adminDelta)
	});

	const users = $derived(
		(directory.users ?? []).map((u) => {
			const isAdmin = u.id in roleOverrides ? roleOverrides[u.id] : u.is_admin;
			const row: AdminUserRow = isAdmin === u.is_admin ? u : { ...u, is_admin: isAdmin };
			return {
				user: row,
				isSelf: row.id === data.currentUserId,
				domainMeta: ROLE_DOMAIN_META[row.role_domain] ?? ROLE_DOMAIN_META.engineering,
				availMeta: AVAILABILITY_META[row.availability] ?? AVAILABILITY_META.not_looking,
				pct: tokenPercent(row.ai_tokens_used, row.ai_token_limit)
			};
		})
	);
	const totalCount = $derived(directory.total_count);
	const totalPages = $derived(Math.max(1, directory.total_pages));

	const rangeStart = $derived(totalCount === 0 ? 0 : (currentPage - 1) * pageLimit + 1);
	const rangeEnd = $derived(Math.min(totalCount, currentPage * pageLimit));

	const hasActiveFilters = $derived(
		Boolean(queryInput.trim() || domainFilter || availabilityFilter || roleFilter || sortBy !== 'newest')
	);

	const engineerPercent = $derived.by(() => {
		const total = stats.engineers_count + stats.marketers_count;
		if (total === 0) return 50;
		return Math.round((stats.engineers_count / total) * 100);
	});

	const marketerPercent = $derived(100 - engineerPercent);

	const pageButtons = $derived.by((): Array<number | 'ellipsis'> => {
		if (totalPages <= 7) {
			return Array.from({ length: totalPages }, (_, i) => i + 1);
		}
		const items: Array<number | 'ellipsis'> = [1];
		const start = Math.max(2, currentPage - 1);
		const end = Math.min(totalPages - 1, currentPage + 1);
		if (start > 2) items.push('ellipsis');
		for (let p = start; p <= end; p++) {
			items.push(p);
		}
		if (end < totalPages - 1) items.push('ellipsis');
		items.push(totalPages);
		return items;
	});

	const availabilityOptions: Array<{ value: '' | AvailabilityStatus; label: string }> = [
		{ value: '', label: 'All availability' },
		{ value: 'looking_for_cofounder', label: 'Looking for Co-Founder' },
		{ value: 'open_to_side_projects', label: 'Open to Side Projects' },
		{ value: 'open_to_work', label: 'Open to Work' },
		{ value: 'hiring', label: 'Hiring Engineers' },
		{ value: 'not_looking', label: 'Just Sharing Builds' }
	];

	function showToast(kind: 'success' | 'error', text: string) {
		toast = { kind, text };
		if (toastTimer) clearTimeout(toastTimer);
		toastTimer = setTimeout(() => {
			toast = null;
		}, 3200);
	}

	function buildQueryString(overrides?: {
		q?: string;
		domain?: string;
		availability?: string;
		role?: string;
		sort?: string;
		page?: number;
		limit?: number;
	}): string {
		const q = (overrides?.q ?? queryInput).trim();
		const domain = overrides?.domain ?? domainFilter;
		const availability = overrides?.availability ?? availabilityFilter;
		const role = overrides?.role ?? roleFilter;
		const sort = overrides?.sort ?? sortBy;
		const page = overrides?.page ?? currentPage;
		const limit = overrides?.limit ?? pageLimit;

		const qs = new URLSearchParams();
		if (q) qs.set('q', q);
		if (domain) qs.set('domain', domain);
		if (availability) qs.set('availability', availability);
		if (role) qs.set('role', role);
		if (sort && sort !== 'newest') qs.set('sort', sort);
		if (page > 1) qs.set('page', String(page));
		if (limit !== 20) qs.set('limit', String(limit));
		const str = qs.toString();
		return str ? `?${str}` : '';
	}

	async function navigateWithFilters(overrides?: {
		q?: string;
		domain?: string;
		availability?: string;
		role?: string;
		sort?: string;
		page?: number;
		limit?: number;
	}) {
		const target = `/admin/users${buildQueryString(overrides)}`;
		isFetching = true;
		try {
			await goto(target, { replaceState: true, keepFocus: true, noScroll: true });
		} finally {
			isFetching = false;
		}
	}

	function handleSearchInput(value: string) {
		queryDraft = value;
		if (debounceTimer) clearTimeout(debounceTimer);
		debounceTimer = setTimeout(() => {
			void navigateWithFilters({ q: value, page: 1 });
		}, 280);
	}

	function handleSearchSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (debounceTimer) clearTimeout(debounceTimer);
		void navigateWithFilters({ q: queryInput, page: 1 });
	}

	function clearSearch() {
		queryDraft = '';
		if (debounceTimer) clearTimeout(debounceTimer);
		void navigateWithFilters({ q: '', page: 1 });
		searchInputEl?.focus();
	}

	function resetAllFilters() {
		queryDraft = '';
		if (debounceTimer) clearTimeout(debounceTimer);
		void navigateWithFilters({
			q: '',
			domain: '',
			availability: '',
			role: '',
			sort: 'newest',
			page: 1
		});
	}

	async function refreshDirectory() {
		isFetching = true;
		try {
			await invalidateAll();
			showToast('success', 'User directory refreshed');
		} finally {
			isFetching = false;
		}
	}

	function toggleSort(column: 'newest' | 'oldest' | 'name' | 'projects' | 'tokens') {
		let nextSort: string = column;
		if (column === 'newest' && sortBy === 'newest') {
			nextSort = 'oldest';
		} else if (column === 'oldest' && sortBy === 'oldest') {
			nextSort = 'newest';
		}
		void navigateWithFilters({ sort: nextSort, page: 1 });
	}

	async function copyEmail(user: AdminUserRow) {
		if (!browser) return;
		try {
			await navigator.clipboard.writeText(user.email);
			copiedEmailId = user.id;
			showToast('success', `Copied ${user.email}`);
			setTimeout(() => {
				if (copiedEmailId === user.id) copiedEmailId = null;
			}, 1800);
		} catch {
			showToast('error', 'Could not copy email to clipboard');
		}
	}

	async function toggleAdminRole(user: AdminUserRow) {
		if (user.id === data.currentUserId || busyUserId) return;
		busyUserId = user.id;
		const nextAdmin = !user.is_admin;
		try {
			const res = await fetch(`/api/admin/users/${encodeURIComponent(user.id)}`, {
				method: 'PATCH',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ is_admin: nextAdmin })
			});
			const payload = (await res.json()) as { ok?: boolean; error?: string };
			if (!res.ok) {
				showToast('error', payload.error ?? 'Failed to update admin role');
				return;
			}
			roleOverrides = { ...roleOverrides, [user.id]: nextAdmin };
			showToast(
				'success',
				nextAdmin
					? `Promoted @${user.username} to Admin`
					: `Removed Admin role from @${user.username}`
			);
		} catch {
			showToast('error', 'Network error while updating user role');
		} finally {
			busyUserId = null;
		}
	}

	function openDeleteModal(user: AdminUserRow) {
		if (user.id === data.currentUserId) return;
		deleteError = '';
		deleteTarget = user;
	}

	async function confirmDeleteUser() {
		if (!deleteTarget || busyUserId) return;
		const target = deleteTarget;
		busyUserId = target.id;
		deleteError = '';
		try {
			const res = await fetch(`/api/admin/users/${encodeURIComponent(target.id)}`, {
				method: 'DELETE'
			});
			const payload = (await res.json()) as { ok?: boolean; error?: string };
			if (!res.ok) {
				deleteError = payload.error ?? 'Failed to delete user';
				return;
			}
			deleteTarget = null;
			showToast('success', `Deleted @${target.username} (${target.email})`);
			await invalidateAll();
		} catch {
			deleteError = 'Network error while deleting user';
		} finally {
			busyUserId = null;
		}
	}

	function csvEscape(value: string | number | boolean): string {
		const str = String(value ?? '');
		if (/[",\n\r]/.test(str)) {
			return `"${str.replaceAll('"', '""')}"`;
		}
		return str;
	}

	async function exportCSV() {
		if (!browser || isExporting) return;
		isExporting = true;
		try {
			const qs = new URLSearchParams();
			if (queryInput.trim()) qs.set('q', queryInput.trim());
			if (domainFilter) qs.set('domain', domainFilter);
			if (availabilityFilter) qs.set('availability', availabilityFilter);
			if (roleFilter) qs.set('role', roleFilter);
			if (sortBy) qs.set('sort', sortBy);
			qs.set('page', '1');
			qs.set('limit', '100');

			const res = await fetch(`/api/admin/users?${qs.toString()}`);
			const payload = (await res.json()) as AdminUsersPage & { error?: string };
			if (!res.ok || !payload.users) {
				showToast('error', payload.error ?? 'Failed to export CSV');
				return;
			}

			const headers = [
				'ID',
				'Email',
				'Username',
				'Display Name',
				'Role',
				'Domain',
				'Availability',
				'Location',
				'Headline',
				'Skills',
				'Projects',
				'CVs',
				'Matches',
				'AI Tokens Used',
				'Joined At'
			];

			const rows = payload.users.map((u) =>
				[
					u.id,
					u.email,
					u.username,
					u.display_name,
					u.is_admin ? 'Admin' : 'Member',
					u.role_domain,
					u.availability,
					u.location,
					u.headline,
					(u.skills ?? []).join('; '),
					u.projects_count,
					u.cvs_count,
					u.matches_count,
					u.ai_tokens_used,
					u.created_at
				]
					.map(csvEscape)
					.join(',')
			);

			const csv = [headers.map(csvEscape).join(','), ...rows].join('\n');
			const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' });
			const url = URL.createObjectURL(blob);
			const link = document.createElement('a');
			const stamp = new Date().toISOString().slice(0, 10);
			link.href = url;
			link.download = `devhub-users-${stamp}.csv`;
			document.body.appendChild(link);
			link.click();
			link.remove();
			URL.revokeObjectURL(url);

			showToast('success', `Exported ${payload.users.length} users to CSV`);
		} catch {
			showToast('error', 'Could not export CSV');
		} finally {
			isExporting = false;
		}
	}

	function handleWindowKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && deleteTarget && !busyUserId) {
			deleteTarget = null;
			return;
		}
		const target = e.target as HTMLElement | null;
		const isTyping =
			target?.tagName === 'INPUT' ||
			target?.tagName === 'TEXTAREA' ||
			target?.tagName === 'SELECT' ||
			target?.isContentEditable;
		if (e.key === '/' && !isTyping && !e.metaKey && !e.ctrlKey && !e.altKey) {
			e.preventDefault();
			searchInputEl?.focus();
			searchInputEl?.select();
		}
	}

	function formatCompact(n: number): string {
		if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`;
		if (n >= 1_000) return `${(n / 1_000).toFixed(1)}k`;
		return String(n);
	}

	function formatJoinedDate(iso: string): string {
		const date = new Date(iso);
		if (Number.isNaN(date.getTime())) return '—';
		return new Intl.DateTimeFormat('en-US', {
			month: 'short',
			day: 'numeric',
			year: 'numeric'
		}).format(date);
	}

	function formatRelativeTime(iso: string): string {
		const date = new Date(iso);
		if (Number.isNaN(date.getTime())) return '';
		const diffMs = Date.now() - date.getTime();
		const diffHours = Math.floor(diffMs / 3_600_000);
		if (diffHours < 1) return 'Just now';
		if (diffHours < 24) return `${diffHours}h ago`;
		const diffDays = Math.floor(diffHours / 24);
		if (diffDays < 30) return `${diffDays}d ago`;
		const diffMonths = Math.floor(diffDays / 30);
		if (diffMonths < 12) return `${diffMonths}mo ago`;
		return `${Math.floor(diffMonths / 12)}y ago`;
	}

	function tokenPercent(used: number, limit: number): number {
		if (limit <= 0) return 0;
		return Math.min(100, Math.round((used / limit) * 100));
	}

	function initials(name: string, username: string): string {
		const source = (name || username || '?').trim();
		const parts = source.split(/\s+/).filter(Boolean);
		if (parts.length >= 2) {
			return `${parts[0][0]}${parts[1][0]}`.toUpperCase();
		}
		return source.slice(0, 2).toUpperCase();
	}
</script>

<svelte:head>
	<title>Admin Users Directory · DevHub Console</title>
</svelte:head>

<svelte:window onkeydown={handleWindowKeydown} />

<div class="page-glow min-h-[calc(100vh-3.5rem)] pb-14">
	<div class="mx-auto max-w-6xl px-4 pt-6 sm:px-6 sm:pt-8">
		<!-- Editorial Masthead -->
		<header class="mb-6 flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
			<div>
				<div class="mb-2 inline-flex items-center gap-2 rounded-full border border-amber-500/30 bg-amber-500/10 px-3 py-1 font-mono text-[11px] font-medium uppercase tracking-wider text-amber-300">
					<Shield class="h-3.5 w-3.5" aria-hidden="true" />
					<span>Admin Console · Restricted</span>
				</div>
				<div class="flex flex-wrap items-center gap-3">
					<h1 class="font-mono text-2xl font-bold tracking-tight text-zinc-50 sm:text-3xl">
						User Directory
					</h1>
					<span class="rounded-lg border border-white/10 bg-zinc-900/90 px-2.5 py-1 font-mono text-xs font-medium text-zinc-300 tabular-nums">
						{totalCount} {totalCount === 1 ? 'account' : 'accounts'}
					</span>
				</div>
				<p class="mt-1.5 text-sm text-zinc-400">
					Inspect registered accounts, copy verified emails, monitor AI token consumption, and manage admin roles.
				</p>
			</div>

			<div class="flex flex-wrap items-center gap-2">
				<button
					type="button"
					onclick={refreshDirectory}
					disabled={isFetching}
					class="inline-flex items-center gap-1.5 rounded-xl border border-white/10 bg-zinc-900/90 px-3.5 py-2 text-xs font-medium text-zinc-200 transition hover:border-white/20 hover:bg-zinc-800/90 disabled:opacity-60"
				>
					<RefreshCw class="h-3.5 w-3.5 {isFetching ? 'animate-spin text-emerald-400' : ''}" aria-hidden="true" />
					<span>Refresh</span>
				</button>
				<button
					type="button"
					onclick={exportCSV}
					disabled={isExporting || totalCount === 0}
					class="inline-flex items-center gap-1.5 rounded-xl bg-emerald-500 px-3.5 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-50"
				>
					<Download class="h-3.5 w-3.5" aria-hidden="true" />
					<span>{isExporting ? 'Exporting…' : 'Export CSV'}</span>
				</button>
			</div>
		</header>

		<!-- Live Platform KPI Strip -->
		<section aria-label="Platform statistics" class="mb-6 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
			<!-- Total Users -->
			<div class="surface-card p-4">
				<div class="flex items-center justify-between">
					<span class="font-mono text-[11px] font-medium uppercase tracking-wider text-zinc-400">
						Total Users
					</span>
					<span class="flex h-8 w-8 items-center justify-center rounded-lg border border-emerald-500/25 bg-emerald-500/10 text-emerald-300">
						<Users class="h-4 w-4" aria-hidden="true" />
					</span>
				</div>
				<div class="mt-3 flex items-baseline gap-2.5">
					<p class="font-mono text-2xl font-bold text-zinc-50 tabular-nums">
						{stats.total_users.toLocaleString()}
					</p>
					<span class="rounded-full border border-emerald-500/30 bg-emerald-500/12 px-2 py-0.5 font-mono text-[11px] font-medium text-emerald-300 tabular-nums">
						+{stats.new_last_7d} in 7d
					</span>
				</div>
				<p class="mt-2 font-mono text-xs text-zinc-400 tabular-nums">
					{stats.admins_count} {stats.admins_count === 1 ? 'admin' : 'admins'} · {Math.max(0, stats.total_users - stats.admins_count)} members
				</p>
			</div>

			<!-- Domain Mix -->
			<div class="surface-card p-4">
				<div class="flex items-center justify-between">
					<span class="font-mono text-[11px] font-medium uppercase tracking-wider text-zinc-400">
						Domain Split
					</span>
					<span class="font-mono text-[11px] text-zinc-400 tabular-nums">
						{engineerPercent}% / {marketerPercent}%
					</span>
				</div>
				<div class="mt-3 flex items-baseline justify-between gap-2">
					<div>
						<span class="font-mono text-xl font-bold text-emerald-300 tabular-nums">
							{stats.engineers_count}
						</span>
						<span class="ml-1 text-xs text-zinc-400">Eng</span>
					</div>
					<div>
						<span class="font-mono text-xl font-bold text-fuchsia-300 tabular-nums">
							{stats.marketers_count}
						</span>
						<span class="ml-1 text-xs text-zinc-400">Mktg</span>
					</div>
				</div>
				<div class="mt-3 flex h-2 w-full overflow-hidden rounded-full bg-zinc-800">
					<div
						class="h-full bg-emerald-400 transition-all duration-300"
						style="width: {engineerPercent}%"
					></div>
					<div
						class="h-full bg-fuchsia-400 transition-all duration-300"
						style="width: {marketerPercent}%"
					></div>
				</div>
			</div>

			<!-- Shipped Output -->
			<div class="surface-card p-4">
				<div class="flex items-center justify-between">
					<span class="font-mono text-[11px] font-medium uppercase tracking-wider text-zinc-400">
						Shipped Content
					</span>
					<span class="flex h-8 w-8 items-center justify-center rounded-lg border border-sky-500/25 bg-sky-500/10 text-sky-300">
						<Rocket class="h-4 w-4" aria-hidden="true" />
					</span>
				</div>
				<div class="mt-3 grid grid-cols-2 gap-3">
					<div>
						<p class="font-mono text-2xl font-bold text-zinc-50 tabular-nums">
							{stats.total_projects.toLocaleString()}
						</p>
						<p class="text-xs text-zinc-400">Projects</p>
					</div>
					<div>
						<p class="font-mono text-2xl font-bold text-zinc-50 tabular-nums">
							{stats.total_cvs.toLocaleString()}
						</p>
						<p class="text-xs text-zinc-400">AI CVs</p>
					</div>
				</div>
			</div>

			<!-- Matching, Calls & AI -->
			<div class="surface-card p-4">
				<div class="flex items-center justify-between">
					<span class="font-mono text-[11px] font-medium uppercase tracking-wider text-zinc-400">
						Matching &amp; AI
					</span>
					<span class="flex h-8 w-8 items-center justify-center rounded-lg border border-violet-500/25 bg-violet-500/10 text-violet-300">
						<Sparkles class="h-4 w-4" aria-hidden="true" />
					</span>
				</div>
				<div class="mt-3 flex items-baseline gap-2">
					<p class="font-mono text-2xl font-bold text-zinc-50 tabular-nums">
						{formatCompact(stats.total_ai_tokens_used)}
					</p>
					<span class="text-xs text-zinc-400">AI tokens</span>
				</div>
				<div class="mt-2 flex items-center gap-3 font-mono text-xs text-zinc-400 tabular-nums">
					<span class="inline-flex items-center gap-1">
						<HeartHandshake class="h-3.5 w-3.5 text-fuchsia-400" aria-hidden="true" />
						{stats.total_matches} matches
					</span>
					<span class="inline-flex items-center gap-1">
						<Video class="h-3.5 w-3.5 text-sky-400" aria-hidden="true" />
						{stats.total_meetings} calls
					</span>
				</div>
			</div>
		</section>

		<!-- Command Toolbar (Search + Filters + Sort) -->
		<section aria-label="Search and filter users" class="surface-card mb-5 p-4">
			<form onsubmit={handleSearchSubmit} class="flex flex-col gap-3">
				<div class="flex flex-col gap-3 lg:flex-row lg:items-center">
					<!-- Search input -->
					<div class="relative flex-1">
						<Search
							class="pointer-events-none absolute top-1/2 left-3.5 h-4 w-4 -translate-y-1/2 text-zinc-500"
							aria-hidden="true"
						/>
						<input
							bind:this={searchInputEl}
							type="search"
							value={queryInput}
							oninput={(e) => handleSearchInput(e.currentTarget.value)}
							placeholder="Search by email, @username, name, location, or skill…"
							aria-label="Search users"
							class="field-input pr-16 pl-10"
						/>
						{#if queryInput}
							<button
								type="button"
								onclick={clearSearch}
								aria-label="Clear search"
								class="absolute top-1/2 right-2.5 -translate-y-1/2 rounded-md p-1 text-zinc-400 transition hover:bg-zinc-800 hover:text-zinc-100"
							>
								<X class="h-3.5 w-3.5" aria-hidden="true" />
							</button>
						{:else}
							<kbd
								class="pointer-events-none absolute top-1/2 right-3 hidden -translate-y-1/2 rounded border border-white/10 bg-zinc-900 px-1.5 py-0.5 font-mono text-[10px] text-zinc-500 sm:inline-block"
							>
								/
							</kbd>
						{/if}
					</div>

					<!-- Availability + Sort dropdowns -->
					<div class="grid grid-cols-1 gap-2 sm:grid-cols-2 lg:flex lg:items-center">
						<select
							aria-label="Filter by availability"
							value={availabilityFilter}
							onchange={(e) => {
								void navigateWithFilters({ availability: e.currentTarget.value, page: 1 });
							}}
							class="field-input lg:w-48"
						>
							{#each availabilityOptions as opt (opt.value)}
								<option value={opt.value}>{opt.label}</option>
							{/each}
						</select>

						<select
							aria-label="Sort users"
							value={sortBy}
							onchange={(e) => {
								void navigateWithFilters({ sort: e.currentTarget.value, page: 1 });
							}}
							class="field-input lg:w-44"
						>
							<option value="newest">Sort: Newest joined</option>
							<option value="oldest">Sort: Oldest joined</option>
							<option value="name">Sort: Name (A–Z)</option>
							<option value="projects">Sort: Most projects</option>
							<option value="tokens">Sort: Top AI usage</option>
						</select>
					</div>
				</div>

				<!-- Filter Chips Row -->
				<div class="flex flex-wrap items-center justify-between gap-2 border-t border-white/[0.06] pt-3">
					<div class="flex flex-wrap items-center gap-2">
						<!-- Domain Filter Pills -->
						<div class="inline-flex flex-wrap items-center gap-1 rounded-xl border border-white/[0.08] bg-zinc-950/80 p-1">
							{#each [
								{ id: '', label: 'All domains' },
								{ id: 'engineering', label: 'Engineering' },
								{ id: 'marketing', label: 'Marketing' }
							] as tab (tab.id)}
								<button
									type="button"
									onclick={() => {
										void navigateWithFilters({ domain: tab.id, page: 1 });
									}}
									class="rounded-lg px-2.5 py-1 text-xs font-medium transition {domainFilter === tab.id
										? 'bg-emerald-500/20 text-emerald-200 ring-1 ring-emerald-500/40'
										: 'text-zinc-400 hover:bg-zinc-900 hover:text-zinc-200'}"
								>
									{tab.label}
								</button>
							{/each}
						</div>

						<!-- Role Filter Pills -->
						<div class="inline-flex flex-wrap items-center gap-1 rounded-xl border border-white/[0.08] bg-zinc-950/80 p-1">
							{#each [
								{ id: '', label: 'All roles' },
								{ id: 'admin', label: 'Admins' },
								{ id: 'member', label: 'Members' }
							] as tab (tab.id)}
								<button
									type="button"
									onclick={() => {
										void navigateWithFilters({ role: tab.id, page: 1 });
									}}
									class="rounded-lg px-2.5 py-1 text-xs font-medium transition {roleFilter === tab.id
										? 'bg-amber-500/20 text-amber-200 ring-1 ring-amber-500/40'
										: 'text-zinc-400 hover:bg-zinc-900 hover:text-zinc-200'}"
								>
									{tab.label}
								</button>
							{/each}
						</div>
					</div>

					<div class="flex items-center gap-2">
						{#if isFetching}
							<span class="font-mono text-xs text-emerald-400">Updating…</span>
						{/if}
						{#if hasActiveFilters}
							<button
								type="button"
								onclick={resetAllFilters}
								class="inline-flex items-center gap-1.5 rounded-lg border border-white/10 bg-zinc-900 px-2.5 py-1 text-xs font-medium text-zinc-300 transition hover:border-white/20 hover:text-zinc-100"
							>
								<RotateCcw class="h-3 w-3" aria-hidden="true" />
								<span>Reset filters</span>
							</button>
						{/if}
					</div>
				</div>
			</form>
		</section>

		<!-- Users Table (Desktop) + Stacked Cards (Mobile) -->
		<section aria-label="Registered users list" class="surface-card overflow-hidden">
			{#if users.length === 0}
				<div class="flex flex-col items-center justify-center px-6 py-16 text-center">
					<div class="mb-3 flex h-12 w-12 items-center justify-center rounded-2xl border border-white/10 bg-zinc-900 text-zinc-400">
						<Users class="h-5 w-5" aria-hidden="true" />
					</div>
					<h2 class="font-mono text-base font-semibold text-zinc-100">No matching users found</h2>
					<p class="mt-1 max-w-md text-sm text-zinc-400">
						Try broadening your search term or resetting the active domain, role, and availability filters.
					</p>
					{#if hasActiveFilters}
						<button
							type="button"
							onclick={resetAllFilters}
							class="mt-4 inline-flex items-center gap-1.5 rounded-xl bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400"
						>
							<RotateCcw class="h-3.5 w-3.5" aria-hidden="true" />
							<span>Clear all filters</span>
						</button>
					{/if}
				</div>
			{:else}
				<!-- Desktop Data Table -->
				<div class="hidden overflow-x-auto md:block">
					<table class="w-full min-w-[880px] border-collapse text-left">
						<thead>
							<tr class="border-b border-white/[0.08] bg-zinc-950/75 font-mono text-[11px] font-medium uppercase tracking-wider text-zinc-400">
								<th class="px-4 py-3.5">
									<button
										type="button"
										onclick={() => toggleSort('name')}
										class="inline-flex items-center gap-1 transition hover:text-zinc-100 {sortBy === 'name'
											? 'text-emerald-300'
											: ''}"
									>
										<span>User</span>
										<ArrowUpDown class="h-3 w-3" aria-hidden="true" />
									</button>
								</th>
								<th class="px-4 py-3.5">Email</th>
								<th class="px-4 py-3.5">Domain &amp; Status</th>
								<th class="px-4 py-3.5">
									<button
										type="button"
										onclick={() => toggleSort('projects')}
										class="inline-flex items-center gap-1 transition hover:text-zinc-100 {sortBy === 'projects'
											? 'text-emerald-300'
											: ''}"
									>
										<span>Activity</span>
										<ArrowUpDown class="h-3 w-3" aria-hidden="true" />
									</button>
								</th>
								<th class="px-4 py-3.5">
									<button
										type="button"
										onclick={() => toggleSort('tokens')}
										class="inline-flex items-center gap-1 transition hover:text-zinc-100 {sortBy === 'tokens'
											? 'text-emerald-300'
											: ''}"
									>
										<span>AI Quota</span>
										<ArrowUpDown class="h-3 w-3" aria-hidden="true" />
									</button>
								</th>
								<th class="px-4 py-3.5">
									<button
										type="button"
										onclick={() => toggleSort('newest')}
										class="inline-flex items-center gap-1 transition hover:text-zinc-100 {sortBy === 'newest' || sortBy === 'oldest'
											? 'text-emerald-300'
											: ''}"
									>
										<span>Joined</span>
										<ArrowUpDown class="h-3 w-3" aria-hidden="true" />
									</button>
								</th>
								<th class="px-4 py-3.5 text-right">Actions</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-white/[0.06]">
							{#each users as { user, isSelf, domainMeta, availMeta, pct } (user.id)}
								<tr class="group transition-colors hover:bg-white/[0.025]">
									<!-- User identity -->
									<td class="px-4 py-3.5 align-middle">
										<div class="flex items-center gap-3">
											{#if user.avatar_url}
												<img
													src={user.avatar_url}
													alt={user.display_name || user.username}
													class="h-10 w-10 shrink-0 rounded-xl object-cover ring-1 ring-white/12"
												/>
											{:else}
												<div
													class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border font-mono text-xs font-semibold {user.role_domain ===
													'marketing'
														? 'border-fuchsia-500/35 bg-fuchsia-500/15 text-fuchsia-200'
														: 'border-emerald-500/30 bg-emerald-500/12 text-emerald-200'}"
												>
													{initials(user.display_name, user.username)}
												</div>
											{/if}
											<div class="min-w-0">
												<div class="flex items-center gap-1.5">
													<a
														href={`/@${user.username}`}
														class="truncate text-sm font-semibold text-zinc-100 transition hover:text-emerald-300"
													>
														{user.display_name || user.username}
													</a>
													{#if user.is_admin}
														<span
															class="inline-flex shrink-0 items-center gap-0.5 rounded-md border border-amber-500/40 bg-amber-500/15 px-1.5 py-0.5 font-mono text-[10px] font-semibold uppercase text-amber-300"
														>
															<ShieldCheck class="h-3 w-3" aria-hidden="true" />
															Admin
														</span>
													{/if}
													{#if isSelf}
														<span class="shrink-0 rounded-md border border-white/15 bg-zinc-800 px-1.5 py-0.5 font-mono text-[10px] text-zinc-300">
															You
														</span>
													{/if}
												</div>
												<p class="truncate font-mono text-xs text-zinc-400">
													@{user.username}{#if user.location} · {user.location}{/if}
												</p>
											</div>
										</div>
									</td>

									<!-- Email with 1-click Copy -->
									<td class="px-4 py-3.5 align-middle">
										<div class="flex items-center gap-1.5">
											<Mail class="h-3.5 w-3.5 shrink-0 text-zinc-500" aria-hidden="true" />
											<span class="max-w-[220px] truncate font-mono text-xs text-zinc-100 select-all" title={user.email}>
												{user.email}
											</span>
											<button
												type="button"
												onclick={() => copyEmail(user)}
												aria-label={`Copy email ${user.email}`}
												title="Copy email"
												class="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-lg border transition {copiedEmailId ===
												user.id
													? 'border-emerald-500/50 bg-emerald-500/20 text-emerald-300'
													: 'border-white/10 bg-zinc-900/80 text-zinc-400 opacity-80 hover:border-white/25 hover:text-zinc-100 group-hover:opacity-100'}"
											>
												{#if copiedEmailId === user.id}
													<Check class="h-3.5 w-3.5" aria-hidden="true" />
												{:else}
													<Copy class="h-3.5 w-3.5" aria-hidden="true" />
												{/if}
											</button>
										</div>
									</td>

									<!-- Domain & Availability -->
									<td class="px-4 py-3.5 align-middle">
										<div class="flex flex-col gap-1.5">
											<div class="flex flex-wrap items-center gap-1.5">
												<span class="rounded-md border px-2 py-0.5 font-mono text-[11px] font-medium {domainMeta.badgeClass}">
													{domainMeta.shortLabel}
												</span>
												<span class="rounded-md border px-2 py-0.5 text-[11px] font-medium {availMeta.badgeClass}">
													{availMeta.label}
												</span>
											</div>
											{#if user.skills && user.skills.length > 0}
												<p class="max-w-[230px] truncate font-mono text-[11px] text-zinc-500">
													{user.skills.slice(0, 3).join(' · ')}{user.skills.length > 3 ? ` +${user.skills.length - 3}` : ''}
												</p>
											{/if}
										</div>
									</td>

									<!-- Activity counts -->
									<td class="px-4 py-3.5 align-middle">
										<div class="flex items-center gap-3 font-mono text-xs tabular-nums">
											<span class="inline-flex items-center gap-1 text-zinc-200" title="Published projects">
												<Rocket class="h-3.5 w-3.5 text-sky-400" aria-hidden="true" />
												{user.projects_count}
											</span>
											<span class="inline-flex items-center gap-1 text-zinc-200" title="CVs created">
												<FileText class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
												{user.cvs_count}
											</span>
											<span class="inline-flex items-center gap-1 text-zinc-200" title="Mutual matches">
												<HeartHandshake class="h-3.5 w-3.5 text-fuchsia-400" aria-hidden="true" />
												{user.matches_count}
											</span>
										</div>
									</td>

									<!-- AI Quota bar -->
									<td class="px-4 py-3.5 align-middle">
										<div class="w-28">
											<div class="flex items-center justify-between font-mono text-[11px] tabular-nums">
												<span class="text-zinc-200">{formatCompact(user.ai_tokens_used)}</span>
												<span class="text-zinc-500">/ {formatCompact(user.ai_token_limit)}</span>
											</div>
											<div class="mt-1.5 h-1.5 w-full overflow-hidden rounded-full bg-zinc-800">
												<div
													class="h-full rounded-full transition-all duration-300 {pct >= 90
														? 'bg-rose-400'
														: pct >= 70
															? 'bg-amber-400'
															: 'bg-emerald-400'}"
													style="width: {pct}%"
												></div>
											</div>
										</div>
									</td>

									<!-- Joined date -->
									<td class="px-4 py-3.5 align-middle">
										<p class="font-mono text-xs text-zinc-200 tabular-nums">
											{formatJoinedDate(user.created_at)}
										</p>
										<p class="font-mono text-[11px] text-zinc-500">
											{formatRelativeTime(user.created_at)}
										</p>
									</td>

									<!-- Actions -->
									<td class="px-4 py-3.5 text-right align-middle">
										<div class="inline-flex items-center justify-end gap-1.5">
											<a
												href={`/@${user.username}`}
												title="View public profile"
												aria-label={`View profile for @${user.username}`}
												class="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-white/10 bg-zinc-900 text-zinc-300 transition hover:border-white/25 hover:text-zinc-100"
											>
												<ExternalLink class="h-3.5 w-3.5" aria-hidden="true" />
											</a>
											<button
												type="button"
												disabled={isSelf || busyUserId === user.id}
												onclick={() => toggleAdminRole(user)}
												title={isSelf
													? 'You cannot change your own admin status'
													: user.is_admin
														? 'Revoke admin role'
														: 'Promote to admin'}
												aria-label={user.is_admin
													? `Revoke admin role for @${user.username}`
													: `Promote @${user.username} to admin`}
												class="inline-flex h-8 w-8 items-center justify-center rounded-lg border transition disabled:opacity-35 {user.is_admin
													? 'border-amber-500/35 bg-amber-500/12 text-amber-300 hover:border-amber-400/60 hover:bg-amber-500/20'
													: 'border-white/10 bg-zinc-900 text-zinc-300 hover:border-amber-500/40 hover:text-amber-300'}"
											>
												{#if user.is_admin}
													<ShieldOff class="h-3.5 w-3.5" aria-hidden="true" />
												{:else}
													<ShieldCheck class="h-3.5 w-3.5" aria-hidden="true" />
												{/if}
											</button>
											<button
												type="button"
												disabled={isSelf || busyUserId === user.id}
												onclick={() => openDeleteModal(user)}
												title={isSelf ? 'You cannot delete your own account' : 'Delete user'}
												aria-label={`Delete user @${user.username}`}
												class="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-white/10 bg-zinc-900 text-zinc-400 transition hover:border-rose-500/45 hover:bg-rose-500/12 hover:text-rose-300 disabled:opacity-35"
											>
												<Trash2 class="h-3.5 w-3.5" aria-hidden="true" />
											</button>
										</div>
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>

				<!-- Mobile Stacked Cards -->
				<div class="divide-y divide-white/[0.08] md:hidden">
					{#each users as { user, isSelf, domainMeta, availMeta, pct } (user.id)}
						<article class="p-4">
							<div class="flex items-start justify-between gap-3">
								<div class="flex min-w-0 items-center gap-3">
									{#if user.avatar_url}
										<img
											src={user.avatar_url}
											alt={user.display_name || user.username}
											class="h-11 w-11 shrink-0 rounded-xl object-cover ring-1 ring-white/12"
										/>
									{:else}
										<div
											class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl border font-mono text-xs font-semibold {user.role_domain ===
											'marketing'
												? 'border-fuchsia-500/35 bg-fuchsia-500/15 text-fuchsia-200'
												: 'border-emerald-500/30 bg-emerald-500/12 text-emerald-200'}"
										>
											{initials(user.display_name, user.username)}
										</div>
									{/if}
									<div class="min-w-0">
										<div class="flex flex-wrap items-center gap-1.5">
											<a
												href={`/@${user.username}`}
												class="truncate text-sm font-semibold text-zinc-100"
											>
												{user.display_name || user.username}
											</a>
											{#if user.is_admin}
												<span class="inline-flex items-center gap-0.5 rounded-md border border-amber-500/40 bg-amber-500/15 px-1.5 py-0.5 font-mono text-[10px] font-semibold uppercase text-amber-300">
													<ShieldCheck class="h-3 w-3" aria-hidden="true" />
													Admin
												</span>
											{/if}
											{#if isSelf}
												<span class="rounded-md border border-white/15 bg-zinc-800 px-1.5 py-0.5 font-mono text-[10px] text-zinc-300">
													You
												</span>
											{/if}
										</div>
										<p class="truncate font-mono text-xs text-zinc-400">
											@{user.username} · {formatJoinedDate(user.created_at)}
										</p>
									</div>
								</div>
							</div>

							<!-- Copyable Email Bar -->
							<div class="mt-3 flex items-center justify-between gap-2 rounded-xl border border-white/[0.08] bg-zinc-950/85 px-3 py-2">
								<div class="flex min-w-0 items-center gap-2">
									<Mail class="h-3.5 w-3.5 shrink-0 text-emerald-400" aria-hidden="true" />
									<span class="truncate font-mono text-xs text-zinc-100">{user.email}</span>
								</div>
								<button
									type="button"
									onclick={() => copyEmail(user)}
									class="inline-flex shrink-0 items-center gap-1 rounded-lg border px-2 py-1 font-mono text-[11px] font-medium transition {copiedEmailId ===
									user.id
										? 'border-emerald-500/50 bg-emerald-500/20 text-emerald-300'
										: 'border-white/10 bg-zinc-900 text-zinc-300'}"
								>
									{#if copiedEmailId === user.id}
										<Check class="h-3 w-3" aria-hidden="true" />
										<span>Copied</span>
									{:else}
										<Copy class="h-3 w-3" aria-hidden="true" />
										<span>Copy</span>
									{/if}
								</button>
							</div>

							<!-- Badges -->
							<div class="mt-3 flex flex-wrap gap-1.5">
								<span class="rounded-md border px-2 py-0.5 font-mono text-[11px] font-medium {domainMeta.badgeClass}">
									{domainMeta.shortLabel}
								</span>
								<span class="rounded-md border px-2 py-0.5 text-[11px] font-medium {availMeta.badgeClass}">
									{availMeta.label}
								</span>
							</div>

							<!-- Activity & AI usage -->
							<div class="mt-3 grid grid-cols-3 gap-2 rounded-xl border border-white/[0.06] bg-zinc-900/50 p-2.5 text-center font-mono text-xs tabular-nums">
								<div>
									<p class="font-semibold text-zinc-100">{user.projects_count}</p>
									<p class="text-[10px] text-zinc-500">Projects</p>
								</div>
								<div>
									<p class="font-semibold text-zinc-100">{user.cvs_count}</p>
									<p class="text-[10px] text-zinc-500">CVs</p>
								</div>
								<div>
									<p class="font-semibold text-zinc-100">{formatCompact(user.ai_tokens_used)}</p>
									<p class="text-[10px] text-zinc-500">AI ({pct}%)</p>
								</div>
							</div>

							<!-- Mobile actions -->
							<div class="mt-3 grid grid-cols-3 gap-2">
								<a
									href={`/@${user.username}`}
									class="inline-flex items-center justify-center gap-1 rounded-xl border border-white/10 bg-zinc-900 py-2 text-xs font-medium text-zinc-200"
								>
									<ExternalLink class="h-3.5 w-3.5" aria-hidden="true" />
									<span>Profile</span>
								</a>
								<button
									type="button"
									disabled={isSelf || busyUserId === user.id}
									onclick={() => toggleAdminRole(user)}
									class="inline-flex items-center justify-center gap-1 rounded-xl border py-2 text-xs font-medium disabled:opacity-35 {user.is_admin
										? 'border-amber-500/35 bg-amber-500/12 text-amber-300'
										: 'border-white/10 bg-zinc-900 text-zinc-200'}"
								>
									{#if user.is_admin}
										<ShieldOff class="h-3.5 w-3.5" aria-hidden="true" />
										<span>Demote</span>
									{:else}
										<ShieldCheck class="h-3.5 w-3.5" aria-hidden="true" />
										<span>Admin</span>
									{/if}
								</button>
								<button
									type="button"
									disabled={isSelf || busyUserId === user.id}
									onclick={() => openDeleteModal(user)}
									class="inline-flex items-center justify-center gap-1 rounded-xl border border-rose-500/25 bg-rose-500/10 py-2 text-xs font-medium text-rose-300 disabled:opacity-35"
								>
									<Trash2 class="h-3.5 w-3.5" aria-hidden="true" />
									<span>Delete</span>
								</button>
							</div>
						</article>
					{/each}
				</div>
			{/if}

			<!-- Pagination Footer -->
			<footer class="flex flex-col gap-3 border-t border-white/[0.08] bg-zinc-950/70 px-4 py-3.5 sm:flex-row sm:items-center sm:justify-between">
				<div class="flex flex-wrap items-center gap-3 text-xs text-zinc-400">
					<span class="font-mono tabular-nums">
						Showing <strong class="text-zinc-100">{rangeStart}–{rangeEnd}</strong> of
						<strong class="text-zinc-100">{totalCount}</strong>
					</span>
					<label class="inline-flex items-center gap-1.5">
						<span class="text-zinc-500">Rows:</span>
						<select
							aria-label="Rows per page"
							value={String(pageLimit)}
							onchange={(e) => {
								const nextLimit = Number.parseInt(e.currentTarget.value, 10) || 20;
								void navigateWithFilters({ limit: nextLimit, page: 1 });
							}}
							class="rounded-lg border border-white/10 bg-zinc-900 px-2 py-1 font-mono text-xs text-zinc-200 focus:border-emerald-500/60 focus:outline-none"
						>
							<option value="10">10</option>
							<option value="20">20</option>
							<option value="50">50</option>
						</select>
					</label>
				</div>

				<nav aria-label="Pagination" class="flex flex-wrap items-center gap-1">
					<button
						type="button"
						disabled={currentPage <= 1 || isFetching}
						onclick={() => void navigateWithFilters({ page: Math.max(1, currentPage - 1) })}
						class="inline-flex items-center gap-1 rounded-lg border border-white/10 bg-zinc-900 px-2.5 py-1.5 text-xs font-medium text-zinc-300 transition hover:border-white/20 hover:text-zinc-100 disabled:opacity-40"
					>
						<ChevronLeft class="h-3.5 w-3.5" aria-hidden="true" />
						<span>Prev</span>
					</button>

					{#each pageButtons as item, idx (`${item}-${idx}`)}
						{#if item === 'ellipsis'}
							<span class="px-2 font-mono text-xs text-zinc-500" aria-hidden="true">…</span>
						{:else}
							<button
								type="button"
								aria-current={item === currentPage ? 'page' : undefined}
								disabled={isFetching}
								onclick={() => void navigateWithFilters({ page: item })}
								class="min-w-[32px] rounded-lg border px-2 py-1.5 font-mono text-xs font-medium tabular-nums transition {item ===
								currentPage
									? 'border-emerald-500/50 bg-emerald-500/20 text-emerald-200'
									: 'border-white/10 bg-zinc-900 text-zinc-400 hover:border-white/20 hover:text-zinc-100'}"
							>
								{item}
							</button>
						{/if}
					{/each}

					<button
						type="button"
						disabled={currentPage >= totalPages || isFetching}
						onclick={() => void navigateWithFilters({ page: Math.min(totalPages, currentPage + 1) })}
						class="inline-flex items-center gap-1 rounded-lg border border-white/10 bg-zinc-900 px-2.5 py-1.5 text-xs font-medium text-zinc-300 transition hover:border-white/20 hover:text-zinc-100 disabled:opacity-40"
					>
						<span>Next</span>
						<ChevronRight class="h-3.5 w-3.5" aria-hidden="true" />
					</button>
				</nav>
			</footer>
		</section>
	</div>
</div>

<!-- Delete User Confirmation Modal -->
{#if deleteTarget}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
		<button
			type="button"
			aria-label="Close delete confirmation"
			onclick={() => {
				if (!busyUserId) deleteTarget = null;
			}}
			class="absolute inset-0 bg-black/75 backdrop-blur-sm"
		></button>
		<div
			role="dialog"
			aria-modal="true"
			aria-labelledby="delete-user-heading"
			class="relative w-full max-w-md rounded-2xl border border-rose-500/30 bg-zinc-950 p-6 shadow-2xl"
		>
			<div class="mb-4 flex items-start gap-3">
				<span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-rose-500/35 bg-rose-500/15 text-rose-300">
					<AlertTriangle class="h-5 w-5" aria-hidden="true" />
				</span>
				<div class="min-w-0">
					<h2 id="delete-user-heading" class="font-mono text-base font-semibold text-zinc-100">
						Delete user account?
					</h2>
					<p class="mt-1 text-sm text-zinc-400">
						This permanently removes the account along with their CVs, projects, messages, and sessions.
					</p>
				</div>
			</div>

			<div class="rounded-xl border border-white/10 bg-zinc-900/80 p-3">
				<p class="text-sm font-semibold text-zinc-100">
					{deleteTarget.display_name || deleteTarget.username}
					<span class="ml-1 font-mono text-xs font-normal text-zinc-400">@{deleteTarget.username}</span>
				</p>
				<p class="mt-0.5 font-mono text-xs text-zinc-300">{deleteTarget.email}</p>
			</div>

			{#if deleteError}
				<p class="mt-3 rounded-lg border border-rose-500/35 bg-rose-500/10 px-3 py-2 text-xs text-rose-300">
					{deleteError}
				</p>
			{/if}

			<div class="mt-5 flex items-center justify-end gap-2">
				<button
					type="button"
					disabled={Boolean(busyUserId)}
					onclick={() => (deleteTarget = null)}
					class="rounded-xl border border-white/10 bg-zinc-900 px-4 py-2 text-xs font-medium text-zinc-300 transition hover:bg-zinc-800 disabled:opacity-50"
				>
					Cancel
				</button>
				<button
					type="button"
					disabled={Boolean(busyUserId)}
					onclick={confirmDeleteUser}
					class="inline-flex items-center gap-1.5 rounded-xl bg-rose-500 px-4 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-rose-400 disabled:opacity-50"
				>
					<Trash2 class="h-3.5 w-3.5" aria-hidden="true" />
					<span>{busyUserId ? 'Deleting…' : 'Delete permanently'}</span>
				</button>
			</div>
		</div>
	</div>
{/if}

<!-- Live Toast Notification -->
{#if toast}
	<div
		role="status"
		aria-live="polite"
		class="fixed right-4 bottom-24 z-50 flex items-center gap-2 rounded-xl border px-3.5 py-2.5 text-xs font-medium shadow-2xl backdrop-blur-xl md:bottom-6 {toast.kind ===
		'success'
			? 'border-emerald-500/40 bg-zinc-950/95 text-emerald-200'
			: 'border-rose-500/40 bg-zinc-950/95 text-rose-200'}"
	>
		{#if toast.kind === 'success'}
			<Check class="h-4 w-4 text-emerald-400" aria-hidden="true" />
		{:else}
			<AlertTriangle class="h-4 w-4 text-rose-400" aria-hidden="true" />
		{/if}
		<span>{toast.text}</span>
	</div>
{/if}
