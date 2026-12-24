import type { AuthenticatedUser } from '$lib/types';

declare global {
	namespace App {
		interface Locals {
			user: AuthenticatedUser | null;
		}
	}
}

export {};
