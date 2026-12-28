import type { RoleDomain } from '$lib/types';

export interface CharacterAvatarPreset {
	id: string;
	label: string;
	role: string;
	domain: RoleDomain;
	src: string;
	ringClass: string;
}

export const CHARACTER_AVATARS: readonly CharacterAvatarPreset[] = [
	{
		id: 'cyber-architect',
		label: 'Architect',
		role: 'Systems & Backend',
		domain: 'engineering',
		src: '/avatars/cyber-architect.webp',
		ringClass: 'ring-emerald-400/40'
	},
	{
		id: 'indie-hacker',
		label: 'Founder',
		role: 'Indie Hacker',
		domain: 'engineering',
		src: '/avatars/indie-hacker.webp',
		ringClass: 'ring-cyan-400/40'
	},
	{
		id: 'ai-researcher',
		label: 'AI Builder',
		role: 'ML & Agents',
		domain: 'engineering',
		src: '/avatars/ai-researcher.webp',
		ringClass: 'ring-violet-400/40'
	},
	{
		id: 'systems-dev',
		label: 'Night Owl',
		role: 'Full-Stack Dev',
		domain: 'engineering',
		src: '/avatars/systems-dev.webp',
		ringClass: 'ring-amber-400/40'
	},
	{
		id: 'growth-lead',
		label: 'Growth Lead',
		role: 'Marketing & GTM',
		domain: 'marketing',
		src: '/avatars/growth-lead.webp',
		ringClass: 'ring-fuchsia-400/40'
	},
	{
		id: 'gtm-founder',
		label: 'DevRel',
		role: 'Launch & Community',
		domain: 'marketing',
		src: '/avatars/gtm-founder.webp',
		ringClass: 'ring-pink-400/40'
	}
] as const;

const ENGINEERING_AVATARS = CHARACTER_AVATARS.filter((a) => a.domain === 'engineering');
const MARKETING_AVATARS = CHARACTER_AVATARS.filter((a) => a.domain === 'marketing');

function hashSeed(seed: string): number {
	let h = 2166136261;
	const normalized = (seed || 'devhub').trim().toLowerCase();
	for (let i = 0; i < normalized.length; i++) {
		h ^= normalized.charCodeAt(i);
		h = Math.imul(h, 16777619);
	}
	return h >>> 0;
}

export function getDefaultCharacterAvatar(
	seed: string,
	roleDomain?: RoleDomain | string
): CharacterAvatarPreset {
	const pool =
		roleDomain === 'marketing'
			? MARKETING_AVATARS
			: roleDomain === 'engineering'
				? ENGINEERING_AVATARS
				: CHARACTER_AVATARS;
	const idx = hashSeed(seed) % pool.length;
	return pool[idx] ?? CHARACTER_AVATARS[0];
}

export function resolveAvatarSrc(
	avatarUrl: string | null | undefined,
	seed: string,
	roleDomain?: RoleDomain | string
): string {
	const trimmed = (avatarUrl ?? '').trim();
	if (trimmed) return trimmed;
	return getDefaultCharacterAvatar(seed, roleDomain).src;
}

export function userInitials(name?: string | null, username?: string | null): string {
	const source = (name || username || 'DH').trim();
	const parts = source.split(/\s+/).filter(Boolean);
	if (parts.length >= 2) {
		return `${parts[0][0]}${parts[1][0]}`.toUpperCase();
	}
	return source.slice(0, 2).toUpperCase();
}
