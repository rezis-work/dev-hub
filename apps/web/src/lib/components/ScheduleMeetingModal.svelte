<script lang="ts">
	import {
		MEETING_TYPE_META,
		type Meeting,
		type MeetingType,
		type Message
	} from '$lib/types';
	import { Calendar, Clock, Video, X } from '@lucide/svelte';

	let {
		open = $bindable(false),
		conversationId = '',
		peerName = '',
		onScheduled
	}: {
		open: boolean;
		conversationId?: string;
		peerName?: string;
		onScheduled?: (meeting: Meeting, inviteMessage?: Message | null) => void;
	} = $props();

	let meetingType = $state<MeetingType>('cofounder_sync');
	let title = $state('');
	let scheduledLocal = $state('');
	let durationMinutes = $state(30);
	let agenda = $state('');
	let submitting = $state(false);
	let errorMsg = $state<string | null>(null);

	const typeOptions: { value: MeetingType; label: string }[] = [
		{ value: 'cofounder_sync', label: 'Co-Founder Sync' },
		{ value: 'interview', label: 'Technical Interview' },
		{ value: 'architecture', label: 'Architecture Review' },
		{ value: 'pitch', label: 'Startup Pitch' }
	];

	const durations = [15, 30, 45, 60];

	function defaultDateTimeLocal(): string {
		const d = new Date(Date.now() + 60 * 60 * 1000);
		d.setMinutes(Math.ceil(d.getMinutes() / 30) * 30, 0, 0);
		const pad = (n: number) => String(n).padStart(2, '0');
		return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
	}

	$effect(() => {
		if (open) {
			errorMsg = null;
			if (!scheduledLocal) {
				scheduledLocal = defaultDateTimeLocal();
			}
			if (!title) {
				const base = MEETING_TYPE_META[meetingType]?.label ?? 'Founder Call';
				title = peerName ? `${base} with ${peerName}` : base;
			}
		}
	});

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (submitting) return;
		errorMsg = null;

		const parsedDate = scheduledLocal ? new Date(scheduledLocal) : null;
		if (!parsedDate || Number.isNaN(parsedDate.getTime())) {
			errorMsg = 'Please choose a valid date and time.';
			return;
		}

		submitting = true;
		try {
			const res = await fetch('/api/calls/meetings', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					conversation_id: conversationId || undefined,
					title: title.trim() || undefined,
					meeting_type: meetingType,
					agenda: agenda.trim(),
					scheduled_for: parsedDate.toISOString(),
					duration_minutes: durationMinutes
				})
			});
			const body = (await res.json()) as {
				meeting?: Meeting;
				message?: Message | null;
				error?: string;
			};
			if (!res.ok || !body.meeting) {
				errorMsg = body.error ?? 'Could not schedule meeting';
				return;
			}
			onScheduled?.(body.meeting, body.message);
			title = '';
			agenda = '';
			scheduledLocal = '';
			open = false;
		} catch (err) {
			errorMsg = err instanceof Error ? err.message : 'Network error';
		} finally {
			submitting = false;
		}
	}
</script>

{#if open}
	<div
		role="dialog"
		aria-modal="true"
		aria-label="Schedule a Video Meeting"
		class="fixed inset-0 z-50 flex items-end justify-center bg-black/70 p-3 backdrop-blur-sm sm:items-center"
	>
		<button
			type="button"
			aria-label="Close scheduler"
			onclick={() => (open = false)}
			class="absolute inset-0 cursor-default"
		></button>

		<div class="surface-card relative w-full max-w-md p-6">
			<div class="flex items-start justify-between gap-3">
				<div>
					<p class="font-mono text-[10px] font-semibold uppercase tracking-[0.14em] text-emerald-400">
						Stream Video // Schedule
					</p>
					<h2 class="mt-0.5 text-lg font-bold tracking-[-0.02em] text-zinc-50">
						{peerName ? `Schedule with ${peerName}` : 'Schedule Video Call'}
					</h2>
				</div>
				<button
					type="button"
					onclick={() => (open = false)}
					aria-label="Close"
					class="rounded-xl p-1.5 text-zinc-400 transition hover:bg-zinc-800 hover:text-zinc-100"
				>
					<X class="h-4 w-4" aria-hidden="true" />
				</button>
			</div>

			{#if errorMsg}
				<div role="alert" class="mt-4 rounded-xl border border-rose-500/35 bg-rose-500/10 px-3.5 py-2.5 text-xs text-rose-200">
					{errorMsg}
				</div>
			{/if}

			<form onsubmit={handleSubmit} class="mt-5 space-y-4">
				<div>
					<span class="block text-xs font-medium text-zinc-200">Session type</span>
					<div class="mt-1.5 grid grid-cols-2 gap-2">
						{#each typeOptions as opt}
							<button
								type="button"
								onclick={() => {
									meetingType = opt.value;
									title = peerName ? `${opt.label} with ${peerName}` : opt.label;
								}}
								class="rounded-xl border px-3 py-2 text-left text-xs font-medium transition {meetingType ===
								opt.value
									? 'border-emerald-500/55 bg-emerald-500/15 text-emerald-200'
									: 'border-white/[0.08] bg-zinc-950 text-zinc-400 hover:border-white/15 hover:text-zinc-200'}"
							>
								{opt.label}
							</button>
						{/each}
					</div>
				</div>

				<div>
					<label for="sched-title" class="block text-xs font-medium text-zinc-200">Title</label>
					<input
						id="sched-title"
						type="text"
						required
						maxlength="120"
						bind:value={title}
						placeholder="Co-Founder Sync or Technical Interview"
						class="field-input mt-1.5"
					/>
				</div>

				<div class="grid gap-3 sm:grid-cols-2">
					<div>
						<label for="sched-time" class="flex items-center gap-1 text-xs font-medium text-zinc-200">
							<Calendar class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
							Date &amp; time
						</label>
						<input
							id="sched-time"
							type="datetime-local"
							required
							bind:value={scheduledLocal}
							class="field-input mt-1.5 text-xs"
						/>
					</div>

					<div>
						<span class="flex items-center gap-1 text-xs font-medium text-zinc-200">
							<Clock class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
							Duration
						</span>
						<div class="mt-1.5 grid grid-cols-4 gap-1">
							{#each durations as d}
								<button
									type="button"
									onclick={() => (durationMinutes = d)}
									class="rounded-xl border py-2 font-mono text-xs transition {durationMinutes === d
										? 'border-emerald-500/55 bg-emerald-500/15 font-semibold text-emerald-200'
										: 'border-white/[0.08] bg-zinc-950 text-zinc-400 hover:border-white/15'}"
								>
									{d}m
								</button>
							{/each}
						</div>
					</div>
				</div>

				<div>
					<label for="sched-agenda" class="block text-xs font-medium text-zinc-200">
						Agenda / interview topics (optional)
					</label>
					<textarea
						id="sched-agenda"
						rows="3"
						maxlength="1000"
						bind:value={agenda}
						placeholder="e.g. Architecture walkthrough, equity split, or live coding prompt..."
						class="field-input mt-1.5 text-xs"
					></textarea>
				</div>

				<div class="flex justify-end gap-2 pt-2">
					<button
						type="button"
						onclick={() => (open = false)}
						class="rounded-xl border border-white/10 px-4 py-2 text-xs font-medium text-zinc-300 transition hover:bg-zinc-800"
					>
						Cancel
					</button>
					<button
						type="submit"
						disabled={submitting}
						class="inline-flex min-h-[40px] items-center gap-1.5 rounded-xl bg-emerald-500 px-4 py-2 text-xs font-semibold text-zinc-950 transition hover:bg-emerald-400 disabled:opacity-60"
					>
						<Video class="h-3.5 w-3.5" aria-hidden="true" />
						<span>{submitting ? 'Scheduling...' : 'Schedule & Send Invite'}</span>
					</button>
				</div>
			</form>
		</div>
	</div>
{/if}
