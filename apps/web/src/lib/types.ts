export type RoleDomain = 'engineering' | 'marketing';

export const ROLE_DOMAIN_META: Record<
	RoleDomain,
	{ label: string; shortLabel: string; badgeClass: string; description: string }
> = {
	engineering: {
		label: 'Software Engineer / Founder',
		shortLabel: 'Engineering',
		badgeClass: 'border-emerald-500/35 bg-emerald-500/12 text-emerald-300',
		description: 'Build products, publish startups, craft AI CVs, and request marketing partners'
	},
	marketing: {
		label: 'Marketing & Growth Specialist',
		shortLabel: 'Marketing & Growth',
		badgeClass: 'border-fuchsia-500/40 bg-fuchsia-500/15 text-fuchsia-300',
		description: 'GTM, DevRel, SEO, Paid Growth & launches — swipe to apply to startups or match with founders'
	}
};

export type AvailabilityStatus =
	| 'looking_for_cofounder'
	| 'open_to_side_projects'
	| 'open_to_work'
	| 'hiring'
	| 'not_looking';

export interface Profile {
	user_id: string;
	display_name: string;
	headline: string;
	bio: string;
	location: string;
	avatar_url: string;
	github_url: string;
	linkedin_url: string;
	website_url: string;
	role_domain?: RoleDomain;
	availability: AvailabilityStatus;
	years_experience: number;
	skills: string[];
	updated_at: string;
}

export interface AuthenticatedUser {
	id: string;
	email: string;
	username: string;
	is_admin?: boolean;
	created_at: string;
	profile: Profile;
}

export interface PublicProfile {
	username: string;
	created_at: string;
	profile: Profile;
}

export const AVAILABILITY_META: Record<
	AvailabilityStatus,
	{ label: string; badgeClass: string; description: string }
> = {
	looking_for_cofounder: {
		label: 'Looking for Co-Founder',
		badgeClass: 'border-emerald-500/40 bg-emerald-500/15 text-emerald-300',
		description: 'Actively looking to team up and launch a startup'
	},
	open_to_side_projects: {
		label: 'Open to Side Projects',
		badgeClass: 'border-sky-500/40 bg-sky-500/15 text-sky-300',
		description: 'Down to hack on weekend builds and open source'
	},
	open_to_work: {
		label: 'Open to Work',
		badgeClass: 'border-violet-500/40 bg-violet-500/15 text-violet-300',
		description: 'Exploring full-time or founding engineer roles'
	},
	hiring: {
		label: 'Hiring Engineers',
		badgeClass: 'border-amber-500/40 bg-amber-500/15 text-amber-300',
		description: 'Recruiting engineers or early team members'
	},
	not_looking: {
		label: 'Just Sharing Builds',
		badgeClass: 'border-zinc-700 bg-zinc-800/70 text-zinc-300',
		description: 'Sharing projects and connecting with builders'
	}
};

// --- Phase 2: AI-Powered CV Builder Types ---

export type CVTemplate = 'classic' | 'modern';

export interface CVExperience {
	id: string;
	company: string;
	role: string;
	location: string;
	start_date: string;
	end_date: string;
	highlights: string[];
}

export interface CVProject {
	id: string;
	name: string;
	url: string;
	tech: string[];
	description: string;
}

export interface CVEducation {
	id: string;
	school: string;
	degree: string;
	period: string;
}

export interface CVContent {
	full_name: string;
	title: string;
	email: string;
	location: string;
	website: string;
	github: string;
	linkedin: string;
	summary: string;
	skills: string[];
	experience: CVExperience[];
	projects: CVProject[];
	education: CVEducation[];
}

export interface CVTailorSummary {
	matched_skills?: string[];
	missing_skills?: string[];
	key_changes?: string[];
	advice?: string[];
	cover_pitch?: string;
}

export interface CV {
	id: string;
	user_id: string;
	author_username?: string;
	parent_cv_id?: string | null;
	title: string;
	share_slug: string;
	template: CVTemplate;
	is_public: boolean;
	target_company?: string;
	target_role?: string;
	job_url?: string;
	job_description?: string;
	match_score?: number | null;
	tailor_summary?: CVTailorSummary | null;
	content: CVContent;
	created_at: string;
	updated_at: string;
}

export interface FetchJobResponse {
	ok: boolean;
	url: string;
	company: string;
	role: string;
	description: string;
	source: string;
	fallback_needed: boolean;
	reason: string;
}

export interface AssistCVResponse {
	content: CVContent;
	suggested_title: string;
	changes_summary: string[];
	provider: string;
}

export interface BulletVariant {
	style: string;
	text: string;
	rationale: string;
}

export interface EnhanceBulletResponse {
	critique: string;
	variants: BulletVariant[];
	provider: string;
}

export interface TailorBulletSuggestion {
	company: string;
	original: string;
	suggested: string;
	reason: string;
}

export interface TailorCVResponse {
	match_score: number;
	matched_skills: string[];
	missing_skills: string[];
	tailored_summary: string;
	bullet_suggestions: TailorBulletSuggestion[];
	advice: string[];
	provider: string;
}

// --- Phase 3: Project Publishing & Interactive Feed Types ---

export type ProjectStage = 'idea' | 'building' | 'launched' | 'growing';

export interface ProjectAuthor {
	user_id: string;
	username: string;
	display_name: string;
	headline: string;
	avatar_url: string;
	availability: AvailabilityStatus;
}

export interface Project {
	id: string;
	slug: string;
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
	upvotes_count: number;
	comments_count: number;
	has_upvoted: boolean;
	has_bookmarked: boolean;
	author: ProjectAuthor;
	created_at: string;
	updated_at: string;
}

export interface ProjectComment {
	id: string;
	project_id: string;
	parent_id?: string | null;
	body: string;
	author: ProjectAuthor;
	created_at: string;
	updated_at: string;
}

export const PROJECT_STAGE_META: Record<ProjectStage, { label: string; badgeClass: string }> = {
	idea: {
		label: 'Idea',
		badgeClass: 'border-violet-500/35 bg-violet-500/10 text-violet-300'
	},
	building: {
		label: 'Building',
		badgeClass: 'border-sky-500/35 bg-sky-500/10 text-sky-300'
	},
	launched: {
		label: 'Launched',
		badgeClass: 'border-emerald-500/35 bg-emerald-500/10 text-emerald-300'
	},
	growing: {
		label: 'Growing',
		badgeClass: 'border-amber-500/35 bg-amber-500/10 text-amber-300'
	}
};

// --- Phase 4: Discovery, Startup Matching & Messaging Types ---

export interface BuilderCard {
	user_id: string;
	username: string;
	display_name: string;
	headline: string;
	bio: string;
	location: string;
	avatar_url: string;
	github_url: string;
	role_domain?: RoleDomain;
	availability: AvailabilityStatus;
	years_experience: number;
	skills: string[];
	projects_count: number;
	public_cv_slug?: string;
	match_score?: number;
	created_at: string;
}

export interface StartupCard extends Project {
	match_score?: number;
}

export interface Participant {
	user_id: string;
	username: string;
	display_name: string;
	headline: string;
	avatar_url: string;
}

export type ConnectionStatus = 'pending' | 'accepted' | 'declined';

export interface ConnectionRequest {
	id: string;
	sender: Participant;
	recipient: Participant;
	project_id?: string | null;
	project_slug?: string;
	project_title?: string;
	role_title: string;
	pitch: string;
	status: ConnectionStatus;
	created_at: string;
	updated_at: string;
}

export interface ConversationSummary {
	id: string;
	peer: Participant;
	project_slug?: string;
	project_title?: string;
	last_message: string;
	last_message_at?: string | null;
	updated_at: string;
}

export interface Message {
	id: string;
	conversation_id: string;
	sender: Participant;
	body: string;
	created_at: string;
}

// --- Phase 5: Helper AI ("Hub Copilot") & 50k Free-Plan Quota Types ---

export interface AIQuota {
	user_id: string;
	plan: 'free' | 'pro' | string;
	token_limit: number;
	tokens_used: number;
	tokens_remaining: number;
	period_start: string;
	updated_at: string;
}

export interface CopilotCard {
	kind: 'builder' | 'project' | 'cv' | string;
	title: string;
	subtitle: string;
	href: string;
	badge?: string;
}

export interface CopilotToolEvent {
	tool: string;
	label: string;
}

export interface CopilotThread {
	id: string;
	user_id: string;
	title: string;
	created_at: string;
	updated_at: string;
}

export interface CopilotMessage {
	id: string;
	thread_id: string;
	role: 'user' | 'assistant';
	content: string;
	cards: CopilotCard[];
	tool_events: CopilotToolEvent[];
	tokens_used: number;
	model?: string;
	created_at: string;
}

// --- Video Calls & Founder/Interview Meetings (Stream Video) ---

export type MeetingType = 'instant' | 'cofounder_sync' | 'interview' | 'architecture' | 'pitch';
export type MeetingStatus = 'live' | 'scheduled' | 'ended' | 'cancelled';

export interface Meeting {
	id: string;
	call_id: string;
	conversation_id?: string;
	host: Participant;
	guest?: Participant | null;
	title: string;
	meeting_type: MeetingType;
	agenda: string;
	scheduled_for?: string | null;
	duration_minutes: number;
	status: MeetingStatus;
	created_at: string;
	updated_at: string;
}

export interface StreamCredentials {
	api_key: string;
	token: string;
	user: {
		id: string;
		name: string;
		username: string;
		image: string;
	};
}

export interface CallInviteCardPayload {
	call_id: string;
	title: string;
	meeting_type: MeetingType;
	duration_minutes: number;
	status: MeetingStatus;
	scheduled_for?: string;
	agenda?: string;
}

export const MEETING_TYPE_META: Record<MeetingType, { label: string; badgeClass: string }> = {
	instant: {
		label: 'Instant Call',
		badgeClass: 'border-emerald-500/40 bg-emerald-500/15 text-emerald-300'
	},
	cofounder_sync: {
		label: 'Co-Founder Sync',
		badgeClass: 'border-emerald-500/40 bg-emerald-500/15 text-emerald-300'
	},
	interview: {
		label: 'Technical Interview',
		badgeClass: 'border-violet-500/40 bg-violet-500/15 text-violet-300'
	},
	architecture: {
		label: 'Architecture Review',
		badgeClass: 'border-sky-500/40 bg-sky-500/15 text-sky-300'
	},
	pitch: {
		label: 'Startup Pitch',
		badgeClass: 'border-amber-500/40 bg-amber-500/15 text-amber-300'
	}
};

export function parseCallInviteMessage(body: string): CallInviteCardPayload | null {
	const prefix = '::devhub_call::';
	if (!body.startsWith(prefix)) return null;
	try {
		const parsed = JSON.parse(body.slice(prefix.length)) as CallInviteCardPayload;
		if (parsed && typeof parsed.call_id === 'string' && parsed.call_id) {
			return parsed;
		}
	} catch {
		return null;
	}
	return null;
}

// --- Tinder-Style Swipe Matching (Founders <-> Marketing Specialists & Startups) ---

export type SwipeTargetType = 'user' | 'project';
export type SwipeDirection = 'like' | 'pass' | 'super';

export interface SwipeDeckCard {
	target_type: SwipeTargetType;
	target_id: string;
	owner_user_id: string;
	title: string;
	subtitle: string;
	username: string;
	slug?: string;
	avatar_url: string;
	cover_image_url?: string;
	role_domain: RoleDomain;
	availability?: AvailabilityStatus;
	stage?: ProjectStage;
	location?: string;
	years_experience?: number;
	bio: string;
	skills: string[];
	open_roles?: string[];
	looking_for_cofounder?: boolean;
	projects_count?: number;
	upvotes_count?: number;
	has_swiped_you: boolean;
	incoming_note?: string;
}

export interface IncomingSwipe {
	swipe_id: string;
	swiper: Participant;
	swiper_domain: RoleDomain;
	swiper_skills: string[];
	target_type: SwipeTargetType;
	target_id: string;
	project_slug?: string;
	project_title?: string;
	direction: SwipeDirection;
	note: string;
	created_at: string;
}

export interface MatchRecord {
	id: string;
	peer: Participant;
	peer_domain: RoleDomain;
	peer_skills: string[];
	project_slug?: string;
	project_title?: string;
	conversation_id?: string;
	created_at: string;
}

export interface SwipeResult {
	matched: boolean;
	match?: MatchRecord | null;
}

// --- Admin Console Types ---

export interface AdminUserRow {
	id: string;
	email: string;
	username: string;
	display_name: string;
	avatar_url: string;
	headline: string;
	location: string;
	role_domain: RoleDomain;
	availability: AvailabilityStatus;
	years_experience: number;
	skills: string[];
	is_admin: boolean;
	projects_count: number;
	cvs_count: number;
	matches_count: number;
	ai_tokens_used: number;
	ai_token_limit: number;
	created_at: string;
}

export interface AdminPlatformStats {
	total_users: number;
	new_last_7d: number;
	engineers_count: number;
	marketers_count: number;
	admins_count: number;
	total_projects: number;
	total_cvs: number;
	total_matches: number;
	total_meetings: number;
	total_ai_tokens_used: number;
}

export interface AdminUsersPage {
	users: AdminUserRow[];
	stats: AdminPlatformStats;
	page: number;
	limit: number;
	total_count: number;
	total_pages: number;
}
