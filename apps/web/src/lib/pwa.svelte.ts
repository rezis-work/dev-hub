import { browser } from '$app/environment';

export interface BeforeInstallPromptEvent extends Event {
	readonly platforms: string[];
	readonly userChoice: Promise<{ outcome: 'accepted' | 'dismissed'; platform: string }>;
	prompt(): Promise<void>;
}

const DISMISS_KEY = 'devhub_pwa_install_dismissed_until';
const DISMISS_DAYS = 14;

class PWAState {
	deferredPrompt = $state<BeforeInstallPromptEvent | null>(null);
	isStandalone = $state(false);
	isIOS = $state(false);
	isOnline = $state(true);
	updateAvailable = $state(false);
	bannerDismissed = $state(false);
	showIOSGuide = $state(false);

	private waitingWorker: ServiceWorker | null = null;
	private initialized = false;

	get canPromptInstall(): boolean {
		return !this.isStandalone && this.deferredPrompt !== null;
	}

	get canShowIOSInstall(): boolean {
		return !this.isStandalone && this.isIOS && this.deferredPrompt === null;
	}

	get shouldShowInstallBanner(): boolean {
		if (this.isStandalone || this.bannerDismissed) return false;
		return this.canPromptInstall || this.canShowIOSInstall;
	}

	init() {
		if (!browser || this.initialized) return;
		this.initialized = true;

		this.isOnline = navigator.onLine;
		this.isStandalone =
			window.matchMedia('(display-mode: standalone)').matches ||
			(window.navigator as Navigator & { standalone?: boolean }).standalone === true;

		const ua = navigator.userAgent;
		const isTouchMac = navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1;
		this.isIOS = (/iPad|iPhone|iPod/.test(ua) || isTouchMac) && !('MSStream' in window);

		try {
			const dismissedUntil = Number(localStorage.getItem(DISMISS_KEY) || '0');
			if (dismissedUntil > Date.now()) {
				this.bannerDismissed = true;
			}
		} catch {
			// Ignore storage errors in private browsing
		}

		window.addEventListener('online', () => {
			this.isOnline = true;
		});
		window.addEventListener('offline', () => {
			this.isOnline = false;
		});

		window.addEventListener('beforeinstallprompt', (event) => {
			event.preventDefault();
			this.deferredPrompt = event as BeforeInstallPromptEvent;
		});

		window.addEventListener('appinstalled', () => {
			this.deferredPrompt = null;
			this.isStandalone = true;
			this.showIOSGuide = false;
		});

		const standaloneMedia = window.matchMedia('(display-mode: standalone)');
		standaloneMedia.addEventListener?.('change', (e) => {
			this.isStandalone = e.matches;
		});

		// Monitor SvelteKit's registered service worker for new deployments
		if ('serviceWorker' in navigator) {
			void navigator.serviceWorker.getRegistration().then((reg) => {
				if (!reg) return;
				if (reg.waiting) {
					this.waitingWorker = reg.waiting;
					this.updateAvailable = true;
				}
				reg.addEventListener('updatefound', () => {
					const installing = reg.installing;
					if (!installing) return;
					installing.addEventListener('statechange', () => {
						if (installing.state === 'installed' && navigator.serviceWorker.controller) {
							this.waitingWorker = installing;
							this.updateAvailable = true;
						}
					});
				});
			});

			let refreshing = false;
			navigator.serviceWorker.addEventListener('controllerchange', () => {
				if (refreshing) return;
				refreshing = true;
				window.location.reload();
			});
		}
	}

	async promptInstall(): Promise<boolean> {
		if (this.deferredPrompt) {
			await this.deferredPrompt.prompt();
			const choice = await this.deferredPrompt.userChoice;
			this.deferredPrompt = null;
			if (choice.outcome === 'accepted') {
				this.isStandalone = true;
				return true;
			}
			return false;
		}
		if (this.isIOS) {
			this.showIOSGuide = true;
			return true;
		}
		return false;
	}

	dismissBanner() {
		this.bannerDismissed = true;
		try {
			const until = Date.now() + DISMISS_DAYS * 24 * 60 * 60 * 1000;
			localStorage.setItem(DISMISS_KEY, String(until));
		} catch {
			// Ignore storage errors
		}
	}

	applyUpdate() {
		if (this.waitingWorker) {
			this.waitingWorker.postMessage({ type: 'SKIP_WAITING' });
		} else if (browser) {
			window.location.reload();
		}
	}
}

export const pwa = new PWAState();
