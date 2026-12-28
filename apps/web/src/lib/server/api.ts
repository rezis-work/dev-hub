import type { Cookies } from '@sveltejs/kit';
import { env } from '$env/dynamic/private';
import type {
	AdminUsersPage,
	AIQuota,
	AssistCVResponse,
	AuthenticatedUser,
	BuilderCard,
	ConnectionRequest,
	ConversationSummary,
	CopilotMessage,
	CopilotThread,
	CV,
	CVContent,
	CVTemplate,
	EnhanceBulletResponse,
	FetchJobResponse,
	IncomingSwipe,
	MatchRecord,
	Meeting,
	MeetingStatus,
	MeetingType,
	Message,
	Profile,
	Project,
	ProjectComment,
	ProjectStage,
	PublicProfile,
	RoleDomain,
	StartupCard,
	StreamCredentials,
	SwipeDeckCard,
	SwipeDirection,
	SwipeResult,
	SwipeTargetType,
	TailorCVResponse
} from '$lib/types';

export const SESSION_COOKIE_NAME = 'devhub_session';

export interface DependencyHealth {
	status: 'ok' | 'down' | 'not_configured' | string;
	detail?: string;
	provider?: string;
	model?: string;
}

export interface ApiHealthResponse {
	status: 'ok' | 'degraded' | 'unreachable';
	service: string;
	version: string;
	dependencies: Record<string, DependencyHealth>;
	error?: string;
}

export interface ApiResult<T> {
	ok: boolean;
	status: number;
	data?: T;
	error?: string;
	setCookieHeaders?: string[];
}

export function apiBase(): string {
	return (env.PRIVATE_API_URL || 'http://localhost:8080').replace(/\/$/, '');
}

async function apiRequest<T>(
	fetchFn: typeof fetch,
	path: string,
	options: {
		method?: string;
		body?: unknown;
		sessionToken?: string;
		timeoutMs?: number;
	} = {}
): Promise<ApiResult<T>> {
	const controller = new AbortController();
	const timeout = setTimeout(() => controller.abort(), options.timeoutMs ?? 5000);

	const headers: Record<string, string> = {
		Accept: 'application/json'
	};
	if (options.body !== undefined) {
		headers['Content-Type'] = 'application/json';
	}
	if (options.sessionToken) {
		headers['Cookie'] = `${SESSION_COOKIE_NAME}=${options.sessionToken}`;
	}

	try {
		const res = await fetchFn(`${apiBase()}${path}`, {
			method: options.method ?? 'GET',
			headers,
			body: options.body !== undefined ? JSON.stringify(options.body) : undefined,
			signal: controller.signal
		});

		const setCookieHeaders =
			typeof res.headers.getSetCookie === 'function'
				? res.headers.getSetCookie()
				: res.headers.get('set-cookie')
					? [res.headers.get('set-cookie') as string]
					: [];

		const text = await res.text();
		let parsed: Record<string, unknown> | undefined;
		if (text) {
			try {
				parsed = JSON.parse(text) as Record<string, unknown>;
			} catch {
				// Non-JSON response body
			}
		}

		if (!res.ok) {
			return {
				ok: false,
				status: res.status,
				error:
					(parsed && typeof parsed.error === 'string' ? parsed.error : null) ??
					`Request failed (HTTP ${res.status})`,
				setCookieHeaders
			};
		}

		return {
			ok: true,
			status: res.status,
			data: parsed as T,
			setCookieHeaders
		};
	} catch (err) {
		return {
			ok: false,
			status: 503,
			error: err instanceof Error ? err.message : 'Unable to reach Go API'
		};
	} finally {
		clearTimeout(timeout);
	}
}

export function applySessionCookies(cookies: Cookies, setCookieHeaders?: string[]): void {
	if (!setCookieHeaders?.length) return;

	for (const header of setCookieHeaders) {
		const parts = header.split(';').map((p) => p.trim());
		const [nameValue, ...attrs] = parts;
		const eqIdx = nameValue.indexOf('=');
		if (eqIdx === -1) continue;

		const name = nameValue.slice(0, eqIdx).trim();
		const value = nameValue.slice(eqIdx + 1).trim();
		if (name !== SESSION_COOKIE_NAME) continue;

		let maxAge: number | undefined;
		let httpOnly = true;
		let secure = false;
		let sameSite: 'lax' | 'strict' | 'none' = 'lax';

		for (const attr of attrs) {
			const [k, v] = attr.split('=');
			const key = k.trim().toLowerCase();
			if (key === 'max-age' && v) {
				const parsed = Number.parseInt(v, 10);
				if (!Number.isNaN(parsed)) maxAge = parsed;
			} else if (key === 'secure') {
				secure = true;
			} else if (key === 'httponly') {
				httpOnly = true;
			} else if (key === 'samesite' && v) {
				const lower = v.toLowerCase();
				if (lower === 'strict' || lower === 'none' || lower === 'lax') {
					sameSite = lower;
				}
			}
		}

		if (maxAge !== undefined && maxAge <= 0) {
			cookies.delete(SESSION_COOKIE_NAME, { path: '/' });
		} else {
			cookies.set(SESSION_COOKIE_NAME, value, {
				path: '/',
				httpOnly,
				secure,
				sameSite,
				maxAge
			});
		}
	}
}

export async function fetchSystemHealth(fetchFn: typeof fetch): Promise<ApiHealthResponse> {
	const res = await apiRequest<ApiHealthResponse>(fetchFn, '/healthz', { timeoutMs: 2000 });
	if (!res.ok || !res.data) {
		return {
			status: 'unreachable',
			service: 'devhub-api',
			version: 'unknown',
			dependencies: {},
			error: res.error ?? 'Unable to reach Go API'
		};
	}
	return res.data;
}

export async function fetchCurrentUser(
	fetchFn: typeof fetch,
	sessionToken: string
): Promise<AuthenticatedUser | null> {
	const res = await apiRequest<{ user: AuthenticatedUser }>(fetchFn, '/api/v1/auth/me', {
		sessionToken,
		timeoutMs: 2000
	});
	return res.ok && res.data?.user ? res.data.user : null;
}

export function registerAccount(
	fetchFn: typeof fetch,
	payload: {
		email: string;
		username: string;
		display_name: string;
		password: string;
		role_domain?: RoleDomain;
		skills?: string[];
	}
) {
	return apiRequest<{ user: AuthenticatedUser }>(fetchFn, '/api/v1/auth/register', {
		method: 'POST',
		body: payload
	});
}

export function loginAccount(
	fetchFn: typeof fetch,
	payload: { email: string; password: string }
) {
	return apiRequest<{ user: AuthenticatedUser }>(fetchFn, '/api/v1/auth/login', {
		method: 'POST',
		body: payload
	});
}

export function logoutAccount(fetchFn: typeof fetch, sessionToken?: string) {
	return apiRequest<{ ok: boolean }>(fetchFn, '/api/v1/auth/logout', {
		method: 'POST',
		sessionToken
	});
}

export function fetchPublicProfile(fetchFn: typeof fetch, username: string) {
	return apiRequest<PublicProfile>(
		fetchFn,
		`/api/v1/users/${encodeURIComponent(username.replace(/^@/, ''))}`
	);
}

export function updateProfile(
	fetchFn: typeof fetch,
	sessionToken: string,
	payload: {
		display_name: string;
		headline: string;
		bio: string;
		location: string;
		avatar_url: string;
		github_url: string;
		linkedin_url: string;
		website_url: string;
		role_domain?: RoleDomain;
		availability: string;
		years_experience: number;
		skills: string[];
	}
) {
	return apiRequest<{ profile: Profile }>(fetchFn, '/api/v1/profile', {
		method: 'PATCH',
		sessionToken,
		body: payload
	});
}

// --- Phase 2: CV Builder API Helpers ---

export function listMyCVs(fetchFn: typeof fetch, sessionToken: string) {
	return apiRequest<{ cvs: CV[] }>(fetchFn, '/api/v1/cvs', { sessionToken });
}

export function createCV(
	fetchFn: typeof fetch,
	sessionToken: string,
	payload: { title: string; template?: CVTemplate; is_public?: boolean; content?: CVContent }
) {
	return apiRequest<{ cv: CV }>(fetchFn, '/api/v1/cvs', {
		method: 'POST',
		sessionToken,
		body: payload
	});
}

export function getMyCV(fetchFn: typeof fetch, sessionToken: string, id: string) {
	return apiRequest<{ cv: CV }>(fetchFn, `/api/v1/cvs/${encodeURIComponent(id)}`, { sessionToken });
}

export function updateCV(
	fetchFn: typeof fetch,
	sessionToken: string,
	id: string,
	payload: {
		title: string;
		template: CVTemplate;
		is_public: boolean;
		content: CVContent;
		note?: string;
	}
) {
	return apiRequest<{ cv: CV }>(fetchFn, `/api/v1/cvs/${encodeURIComponent(id)}`, {
		method: 'PUT',
		sessionToken,
		body: payload
	});
}

export function deleteCV(fetchFn: typeof fetch, sessionToken: string, id: string) {
	return apiRequest<{ ok: boolean }>(fetchFn, `/api/v1/cvs/${encodeURIComponent(id)}`, {
		method: 'DELETE',
		sessionToken
	});
}

export function fetchPublicCV(fetchFn: typeof fetch, slug: string) {
	return apiRequest<{ cv: CV }>(fetchFn, `/api/v1/cvs/public/${encodeURIComponent(slug)}`);
}

export function listPublicUserCVs(fetchFn: typeof fetch, username: string) {
	return apiRequest<{ cvs: CV[] }>(
		fetchFn,
		`/api/v1/users/${encodeURIComponent(username.replace(/^@/, ''))}/cvs`
	);
}

export function enhanceCVBullet(
	fetchFn: typeof fetch,
	sessionToken: string,
	cvId: string,
	payload: { bullet: string; role: string; company: string; tech_stack: string[] }
) {
	return apiRequest<EnhanceBulletResponse>(
		fetchFn,
		`/api/v1/cvs/${encodeURIComponent(cvId)}/ai/enhance-bullet`,
		{
			method: 'POST',
			sessionToken,
			body: payload,
			timeoutMs: 45000
		}
	);
}

export function tailorCV(
	fetchFn: typeof fetch,
	sessionToken: string,
	cvId: string,
	payload: { job_description: string; target_role: string; content: CVContent }
) {
	return apiRequest<TailorCVResponse>(
		fetchFn,
		`/api/v1/cvs/${encodeURIComponent(cvId)}/ai/tailor`,
		{
			method: 'POST',
			sessionToken,
			body: payload,
			timeoutMs: 45000
		}
	);
}

export function bootstrapCV(
	fetchFn: typeof fetch,
	sessionToken: string,
	payload: { raw_text: string; title?: string }
) {
	return apiRequest<{ cv: CV; notes: string; provider: string }>(
		fetchFn,
		'/api/v1/cvs/ai/bootstrap',
		{
			method: 'POST',
			sessionToken,
			body: payload,
			timeoutMs: 60000
		}
	);
}

export function fetchJobPosting(
	fetchFn: typeof fetch,
	sessionToken: string,
	url: string
) {
	return apiRequest<FetchJobResponse>(fetchFn, '/api/v1/cvs/ai/fetch-job', {
		method: 'POST',
		sessionToken,
		body: { url },
		timeoutMs: 20000
	});
}

export function generateCVWithAI(
	fetchFn: typeof fetch,
	sessionToken: string,
	payload: { instruction: string; title?: string; template?: CVTemplate; use_profile?: boolean }
) {
	return apiRequest<{ cv: CV; changes_summary: string[]; provider: string }>(
		fetchFn,
		'/api/v1/cvs/ai/generate',
		{
			method: 'POST',
			sessionToken,
			body: payload,
			timeoutMs: 65000
		}
	);
}

export function assistCV(
	fetchFn: typeof fetch,
	sessionToken: string,
	cvId: string,
	payload: { instruction: string; content?: CVContent; section?: string }
) {
	return apiRequest<AssistCVResponse>(
		fetchFn,
		`/api/v1/cvs/${encodeURIComponent(cvId)}/ai/assist`,
		{
			method: 'POST',
			sessionToken,
			body: payload,
			timeoutMs: 65000
		}
	);
}

export function createTailoredCVForJob(
	fetchFn: typeof fetch,
	sessionToken: string,
	masterCvId: string,
	payload: {
		job_url?: string;
		job_description?: string;
		target_company?: string;
		target_role?: string;
		instructions?: string;
		template?: CVTemplate;
	}
) {
	return apiRequest<{ cv: CV; provider: string; fallback_needed?: boolean }>(
		fetchFn,
		`/api/v1/cvs/${encodeURIComponent(masterCvId)}/ai/create-tailored`,
		{
			method: 'POST',
			sessionToken,
			body: payload,
			timeoutMs: 65000
		}
	);
}

// --- Phase 3: Projects & Feed API Helpers ---

export function fetchFeed(
	fetchFn: typeof fetch,
	params: { sort?: string; tag?: string; q?: string; bookmarked?: boolean } = {},
	sessionToken?: string
) {
	const qs = new URLSearchParams();
	if (params.sort) qs.set('sort', params.sort);
	if (params.tag) qs.set('tag', params.tag);
	if (params.q) qs.set('q', params.q);
	if (params.bookmarked) qs.set('bookmarked', 'true');
	const suffix = qs.toString() ? `?${qs.toString()}` : '';
	return apiRequest<{ projects: Project[] }>(fetchFn, `/api/v1/feed${suffix}`, { sessionToken });
}

export function listUserProjects(
	fetchFn: typeof fetch,
	username: string,
	sessionToken?: string
) {
	return apiRequest<{ projects: Project[] }>(
		fetchFn,
		`/api/v1/users/${encodeURIComponent(username.replace(/^@/, ''))}/projects`,
		{ sessionToken }
	);
}

export function fetchProjectDetail(
	fetchFn: typeof fetch,
	slug: string,
	sessionToken?: string
) {
	return apiRequest<{ project: Project; comments: ProjectComment[] }>(
		fetchFn,
		`/api/v1/projects/${encodeURIComponent(slug)}`,
		{ sessionToken }
	);
}

export function createProject(
	fetchFn: typeof fetch,
	sessionToken: string,
	payload: {
		title: string;
		tagline: string;
		description: string;
		stage: ProjectStage;
		looking_for_cofounder: boolean;
		tech_stack: string[];
		open_roles: string[];
		repo_url: string;
		demo_url: string;
		cover_image_url: string;
	}
) {
	return apiRequest<{ project: Project }>(fetchFn, '/api/v1/projects', {
		method: 'POST',
		sessionToken,
		body: payload
	});
}

export function updateProject(
	fetchFn: typeof fetch,
	sessionToken: string,
	slug: string,
	payload: {
		title: string;
		tagline: string;
		description: string;
		stage: ProjectStage;
		looking_for_cofounder: boolean;
		tech_stack: string[];
		open_roles: string[];
		repo_url: string;
		demo_url: string;
		cover_image_url: string;
	}
) {
	return apiRequest<{ project: Project }>(
		fetchFn,
		`/api/v1/projects/${encodeURIComponent(slug)}`,
		{
			method: 'PUT',
			sessionToken,
			body: payload
		}
	);
}

export function deleteProject(fetchFn: typeof fetch, sessionToken: string, slug: string) {
	return apiRequest<{ ok: boolean }>(fetchFn, `/api/v1/projects/${encodeURIComponent(slug)}`, {
		method: 'DELETE',
		sessionToken
	});
}

export function toggleProjectUpvote(fetchFn: typeof fetch, sessionToken: string, slug: string) {
	return apiRequest<{ active: boolean; count: number }>(
		fetchFn,
		`/api/v1/projects/${encodeURIComponent(slug)}/upvote`,
		{ method: 'POST', sessionToken }
	);
}

export function toggleProjectBookmark(fetchFn: typeof fetch, sessionToken: string, slug: string) {
	return apiRequest<{ active: boolean }>(
		fetchFn,
		`/api/v1/projects/${encodeURIComponent(slug)}/bookmark`,
		{ method: 'POST', sessionToken }
	);
}

export function createProjectComment(
	fetchFn: typeof fetch,
	sessionToken: string,
	slug: string,
	payload: { parent_id?: string; body: string }
) {
	return apiRequest<{ comment: ProjectComment }>(
		fetchFn,
		`/api/v1/projects/${encodeURIComponent(slug)}/comments`,
		{ method: 'POST', sessionToken, body: payload }
	);
}

export function deleteProjectComment(
	fetchFn: typeof fetch,
	sessionToken: string,
	slug: string,
	commentId: string
) {
	return apiRequest<{ ok: boolean }>(
		fetchFn,
		`/api/v1/projects/${encodeURIComponent(slug)}/comments/${encodeURIComponent(commentId)}`,
		{ method: 'DELETE', sessionToken }
	);
}

// --- Phase 4: Discovery, Startup Matching & Messaging Helpers ---

export function fetchBuilders(
	fetchFn: typeof fetch,
	params: { q?: string; domain?: string; availability?: string; skill?: string } = {}
) {
	const qs = new URLSearchParams();
	if (params.q) qs.set('q', params.q);
	if (params.domain) qs.set('domain', params.domain);
	if (params.availability) qs.set('availability', params.availability);
	if (params.skill) qs.set('skill', params.skill);
	const suffix = qs.toString() ? `?${qs.toString()}` : '';
	return apiRequest<{ builders: BuilderCard[]; semantic_used: boolean }>(
		fetchFn,
		`/api/v1/builders${suffix}`
	);
}

export function fetchStartups(
	fetchFn: typeof fetch,
	params: { q?: string; stage?: string; role?: string; tag?: string } = {},
	sessionToken?: string
) {
	const qs = new URLSearchParams();
	if (params.q) qs.set('q', params.q);
	if (params.stage) qs.set('stage', params.stage);
	if (params.role) qs.set('role', params.role);
	if (params.tag) qs.set('tag', params.tag);
	const suffix = qs.toString() ? `?${qs.toString()}` : '';
	return apiRequest<{ startups: StartupCard[]; semantic_used: boolean }>(
		fetchFn,
		`/api/v1/startups${suffix}`,
		{ sessionToken }
	);
}

export function listConnections(fetchFn: typeof fetch, sessionToken: string) {
	return apiRequest<{ incoming: ConnectionRequest[]; outgoing: ConnectionRequest[] }>(
		fetchFn,
		'/api/v1/connections',
		{ sessionToken }
	);
}

export function createConnection(
	fetchFn: typeof fetch,
	sessionToken: string,
	payload: {
		recipient_username: string;
		project_slug?: string;
		role_title?: string;
		pitch: string;
	}
) {
	return apiRequest<{ connection: ConnectionRequest }>(fetchFn, '/api/v1/connections', {
		method: 'POST',
		sessionToken,
		body: payload
	});
}

export function respondConnection(
	fetchFn: typeof fetch,
	sessionToken: string,
	requestId: string,
	action: 'accept' | 'decline'
) {
	return apiRequest<{
		connection: ConnectionRequest;
		conversation?: ConversationSummary | null;
	}>(fetchFn, `/api/v1/connections/${encodeURIComponent(requestId)}/respond`, {
		method: 'POST',
		sessionToken,
		body: { action }
	});
}

export function listConversations(fetchFn: typeof fetch, sessionToken: string) {
	return apiRequest<{ conversations: ConversationSummary[] }>(
		fetchFn,
		'/api/v1/messages/conversations',
		{ sessionToken }
	);
}

export function startConversation(
	fetchFn: typeof fetch,
	sessionToken: string,
	payload: { peer_username: string; project_slug?: string }
) {
	return apiRequest<{ conversation: ConversationSummary }>(
		fetchFn,
		'/api/v1/messages/conversations',
		{
			method: 'POST',
			sessionToken,
			body: payload
		}
	);
}

export function listMessages(
	fetchFn: typeof fetch,
	sessionToken: string,
	conversationId: string
) {
	return apiRequest<{ messages: Message[] }>(
		fetchFn,
		`/api/v1/messages/conversations/${encodeURIComponent(conversationId)}`,
		{ sessionToken }
	);
}

export function sendMessage(
	fetchFn: typeof fetch,
	sessionToken: string,
	conversationId: string,
	body: string
) {
	return apiRequest<{ message: Message }>(
		fetchFn,
		`/api/v1/messages/conversations/${encodeURIComponent(conversationId)}`,
		{
			method: 'POST',
			sessionToken,
			body: { body }
		}
	);
}

// --- Phase 5: Helper AI Copilot & Quota Helpers ---

export function fetchAIQuota(fetchFn: typeof fetch, sessionToken: string) {
	return apiRequest<{ quota: AIQuota }>(fetchFn, '/api/v1/ai/quota', { sessionToken });
}

export function listCopilotThreads(fetchFn: typeof fetch, sessionToken: string) {
	return apiRequest<{ threads: CopilotThread[]; quota: AIQuota | null }>(
		fetchFn,
		'/api/v1/ai/threads',
		{ sessionToken }
	);
}

export function createCopilotThread(
	fetchFn: typeof fetch,
	sessionToken: string,
	title?: string
) {
	return apiRequest<{ thread: CopilotThread }>(fetchFn, '/api/v1/ai/threads', {
		method: 'POST',
		sessionToken,
		body: { title: title || 'New Copilot Chat' }
	});
}

export function getCopilotThread(
	fetchFn: typeof fetch,
	sessionToken: string,
	threadId: string
) {
	return apiRequest<{ thread: CopilotThread; messages: CopilotMessage[] }>(
		fetchFn,
		`/api/v1/ai/threads/${encodeURIComponent(threadId)}`,
		{ sessionToken }
	);
}

export function deleteCopilotThread(
	fetchFn: typeof fetch,
	sessionToken: string,
	threadId: string
) {
	return apiRequest<{ ok: boolean }>(
		fetchFn,
		`/api/v1/ai/threads/${encodeURIComponent(threadId)}`,
		{ method: 'DELETE', sessionToken }
	);
}

// --- Video Calls & Founder/Interview Meetings (Stream Video) ---

export function createStreamToken(fetchFn: typeof fetch, sessionToken: string) {
	return apiRequest<StreamCredentials>(fetchFn, '/api/v1/calls/token', {
		method: 'POST',
		sessionToken
	});
}

export function listMeetings(
	fetchFn: typeof fetch,
	sessionToken: string,
	conversationId?: string
) {
	const suffix = conversationId
		? `?conversation_id=${encodeURIComponent(conversationId)}`
		: '';
	return apiRequest<{ meetings: Meeting[]; stream_enabled: boolean }>(
		fetchFn,
		`/api/v1/calls/meetings${suffix}`,
		{ sessionToken }
	);
}

export function createMeeting(
	fetchFn: typeof fetch,
	sessionToken: string,
	payload: {
		conversation_id?: string;
		title?: string;
		meeting_type?: MeetingType;
		agenda?: string;
		scheduled_for?: string;
		duration_minutes?: number;
	}
) {
	return apiRequest<{ meeting: Meeting; message?: Message | null }>(
		fetchFn,
		'/api/v1/calls/meetings',
		{
			method: 'POST',
			sessionToken,
			body: payload
		}
	);
}

export function getMeetingRoom(
	fetchFn: typeof fetch,
	sessionToken: string,
	callId: string
) {
	return apiRequest<{ meeting: Meeting; stream: StreamCredentials }>(
		fetchFn,
		`/api/v1/calls/meetings/${encodeURIComponent(callId)}`,
		{ sessionToken }
	);
}

export function updateMeetingStatus(
	fetchFn: typeof fetch,
	sessionToken: string,
	callId: string,
	status: MeetingStatus
) {
	return apiRequest<{ meeting: Meeting }>(
		fetchFn,
		`/api/v1/calls/meetings/${encodeURIComponent(callId)}`,
		{
			method: 'PATCH',
			sessionToken,
			body: { status }
		}
	);
}

// --- Tinder-Style Swipe Matching API Helpers ---

export function fetchSwipeDeck(
	fetchFn: typeof fetch,
	sessionToken: string,
	mode = 'auto'
) {
	const suffix = mode ? `?mode=${encodeURIComponent(mode)}` : '';
	return apiRequest<{ cards: SwipeDeckCard[]; mode: string; viewer_domain: RoleDomain }>(
		fetchFn,
		`/api/v1/match/deck${suffix}`,
		{ sessionToken }
	);
}

export function recordSwipe(
	fetchFn: typeof fetch,
	sessionToken: string,
	payload: {
		target_type: SwipeTargetType;
		target_id: string;
		direction: SwipeDirection;
		note?: string;
	}
) {
	return apiRequest<SwipeResult>(fetchFn, '/api/v1/match/swipe', {
		method: 'POST',
		sessionToken,
		body: payload
	});
}

export function listIncomingSwipes(fetchFn: typeof fetch, sessionToken: string) {
	return apiRequest<{ incoming: IncomingSwipe[] }>(fetchFn, '/api/v1/match/incoming', {
		sessionToken
	});
}

export function respondIncomingSwipe(
	fetchFn: typeof fetch,
	sessionToken: string,
	swipeId: string,
	action: 'accept' | 'pass'
) {
	return apiRequest<SwipeResult>(
		fetchFn,
		`/api/v1/match/incoming/${encodeURIComponent(swipeId)}/respond`,
		{
			method: 'POST',
			sessionToken,
			body: { action }
		}
	);
}

export function listMatches(fetchFn: typeof fetch, sessionToken: string) {
	return apiRequest<{ matches: MatchRecord[] }>(fetchFn, '/api/v1/match/matches', {
		sessionToken
	});
}

export function resetPassedSwipes(fetchFn: typeof fetch, sessionToken: string) {
	return apiRequest<{ ok: boolean }>(fetchFn, '/api/v1/match/swipes/passes', {
		method: 'DELETE',
		sessionToken
	});
}

// --- Admin Console API Helpers ---

export interface AdminUsersQueryParams {
	q?: string;
	domain?: string;
	availability?: string;
	role?: string;
	sort?: string;
	page?: number;
	limit?: number;
}

export function fetchAdminUsers(
	fetchFn: typeof fetch,
	sessionToken: string,
	params: AdminUsersQueryParams = {}
) {
	const qs = new URLSearchParams();
	if (params.q) qs.set('q', params.q);
	if (params.domain) qs.set('domain', params.domain);
	if (params.availability) qs.set('availability', params.availability);
	if (params.role) qs.set('role', params.role);
	if (params.sort) qs.set('sort', params.sort);
	if (params.page && params.page > 0) qs.set('page', String(params.page));
	if (params.limit && params.limit > 0) qs.set('limit', String(params.limit));
	const suffix = qs.toString() ? `?${qs.toString()}` : '';
	return apiRequest<AdminUsersPage>(fetchFn, `/api/v1/admin/users${suffix}`, {
		sessionToken,
		timeoutMs: 8000
	});
}

export function setAdminUserRole(
	fetchFn: typeof fetch,
	sessionToken: string,
	userId: string,
	isAdmin: boolean
) {
	return apiRequest<{ ok: boolean; is_admin: boolean }>(
		fetchFn,
		`/api/v1/admin/users/${encodeURIComponent(userId)}/role`,
		{
			method: 'PATCH',
			sessionToken,
			body: { is_admin: isAdmin }
		}
	);
}

export function deleteAdminUser(fetchFn: typeof fetch, sessionToken: string, userId: string) {
	return apiRequest<{ ok: boolean }>(
		fetchFn,
		`/api/v1/admin/users/${encodeURIComponent(userId)}`,
		{
			method: 'DELETE',
			sessionToken
		}
	);
}
