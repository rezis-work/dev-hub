<script lang="ts">
	import { browser } from '$app/environment';
	import { onDestroy } from 'svelte';
	import { Mic, Square } from '@lucide/svelte';

	interface SpeechRecognitionAlternativeLike {
		transcript: string;
	}
	interface SpeechRecognitionResultLike {
		isFinal: boolean;
		0: SpeechRecognitionAlternativeLike;
	}
	interface SpeechRecognitionEventLike {
		resultIndex: number;
		results: ArrayLike<SpeechRecognitionResultLike>;
	}
	interface SpeechRecognitionErrorEventLike {
		error: string;
	}
	interface SpeechRecognitionLike {
		continuous: boolean;
		interimResults: boolean;
		lang: string;
		onresult: ((e: SpeechRecognitionEventLike) => void) | null;
		onerror: ((e: SpeechRecognitionErrorEventLike) => void) | null;
		onend: (() => void) | null;
		start: () => void;
		stop: () => void;
	}
	type SpeechRecognitionCtor = new () => SpeechRecognitionLike;

	let {
		value = $bindable(''),
		label = 'Talk',
		compact = false,
		disabled = false,
		onVoiceError
	}: {
		value: string;
		label?: string;
		compact?: boolean;
		disabled?: boolean;
		onVoiceError?: (message: string) => void;
	} = $props();

	let listening = $state(false);
	let localError = $state<string | null>(null);
	let recognition: SpeechRecognitionLike | null = null;
	let baseText = '';
	let finalBuffer = '';

	function getRecognitionCtor(): SpeechRecognitionCtor | null {
		if (!browser) return null;
		const w = window as unknown as {
			SpeechRecognition?: SpeechRecognitionCtor;
			webkitSpeechRecognition?: SpeechRecognitionCtor;
		};
		return w.SpeechRecognition ?? w.webkitSpeechRecognition ?? null;
	}

	function reportError(msg: string) {
		localError = msg;
		onVoiceError?.(msg);
		setTimeout(() => {
			if (localError === msg) localError = null;
		}, 4000);
	}

	function stopListening() {
		listening = false;
		if (recognition) {
			try {
				recognition.stop();
			} catch {
				// Ignore stop errors
			}
			recognition = null;
		}
	}

	function toggleListening() {
		if (disabled) return;
		if (listening) {
			stopListening();
			return;
		}

		const Ctor = getRecognitionCtor();
		if (!Ctor) {
			reportError('Voice dictation requires Chrome, Safari, or Edge.');
			return;
		}

		localError = null;
		baseText = value.trim();
		finalBuffer = '';

		try {
			const rec = new Ctor();
			rec.continuous = true;
			rec.interimResults = true;
			rec.lang = 'en-US';

			rec.onresult = (event: SpeechRecognitionEventLike) => {
				let interim = '';
				for (let i = event.resultIndex; i < event.results.length; i++) {
					const result = event.results[i];
					const transcript = result[0]?.transcript ?? '';
					if (result.isFinal) {
						finalBuffer = `${finalBuffer} ${transcript}`.trim();
					} else {
						interim = `${interim} ${transcript}`.trim();
					}
				}
				const spoken = `${finalBuffer} ${interim}`.trim();
				value = baseText && spoken ? `${baseText} ${spoken}` : spoken || baseText;
			};

			rec.onerror = (event: SpeechRecognitionErrorEventLike) => {
				if (event.error === 'not-allowed' || event.error === 'service-not-allowed') {
					reportError('Microphone permission blocked. Allow mic access in your browser to talk to AI.');
				} else if (event.error === 'no-speech') {
					reportError('No speech detected — try speaking closer to your mic.');
				} else if (event.error !== 'aborted') {
					reportError(`Voice input error (${event.error}).`);
				}
				stopListening();
			};

			rec.onend = () => {
				listening = false;
				recognition = null;
			};

			recognition = rec;
			listening = true;
			rec.start();
		} catch {
			listening = false;
			recognition = null;
			reportError('Could not start microphone dictation.');
		}
	}

	onDestroy(() => {
		stopListening();
	});
</script>

<div class="inline-flex flex-col items-end">
	<button
		type="button"
		{disabled}
		onclick={toggleListening}
		aria-pressed={listening}
		aria-label={listening ? 'Stop voice dictation' : `Speak to dictate (${label})`}
		title={listening ? 'Tap to stop recording' : 'Talk to AI using your microphone'}
		class="inline-flex items-center justify-center gap-1.5 rounded-xl border font-medium transition-all duration-150 disabled:opacity-50 {compact
			? 'h-9 px-2.5 text-xs'
			: 'min-h-[38px] px-3 py-1.5 text-xs'} {listening
			? 'border-rose-400/70 bg-rose-500/20 text-rose-200 shadow-[0_0_20px_-4px_rgba(244,63,94,0.65)]'
			: 'border-white/[0.11] bg-zinc-900/90 text-zinc-200 hover:border-emerald-500/45 hover:bg-emerald-500/10 hover:text-emerald-200'}"
	>
		{#if listening}
			<span class="relative flex h-2 w-2 shrink-0" aria-hidden="true">
				<span class="absolute inline-flex h-full w-full animate-ping rounded-full bg-rose-400 opacity-75"></span>
				<span class="relative inline-flex h-2 w-2 rounded-full bg-rose-400"></span>
			</span>
			<Square class="h-3 w-3 fill-current" aria-hidden="true" />
			<span>Listening…</span>
		{:else}
			<Mic class="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
			{#if !compact || label}
				<span>{label}</span>
			{/if}
		{/if}
	</button>

	{#if localError && !onVoiceError}
		<span role="alert" class="mt-1 text-[10px] text-amber-300">{localError}</span>
	{/if}
</div>
