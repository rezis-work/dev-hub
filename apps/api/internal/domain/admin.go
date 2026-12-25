package domain

import "time"

type AdminUserRow struct {
	ID              string             `json:"id"`
	Email           string             `json:"email"`
	Username        string             `json:"username"`
	DisplayName     string             `json:"display_name"`
	AvatarURL       string             `json:"avatar_url"`
	Headline        string             `json:"headline"`
	Location        string             `json:"location"`
	RoleDomain      RoleDomain         `json:"role_domain"`
	Availability    AvailabilityStatus `json:"availability"`
	YearsExperience int                `json:"years_experience"`
	Skills          []string           `json:"skills"`
	IsAdmin         bool               `json:"is_admin"`
	ProjectsCount   int                `json:"projects_count"`
	CVsCount        int                `json:"cvs_count"`
	MatchesCount    int                `json:"matches_count"`
	AITokensUsed    int64              `json:"ai_tokens_used"`
	AITokenLimit    int64              `json:"ai_token_limit"`
	CreatedAt       time.Time          `json:"created_at"`
}

type AdminPlatformStats struct {
	TotalUsers        int   `json:"total_users"`
	NewLast7Days      int   `json:"new_last_7d"`
	EngineersCount    int   `json:"engineers_count"`
	MarketersCount    int   `json:"marketers_count"`
	AdminsCount       int   `json:"admins_count"`
	TotalProjects     int   `json:"total_projects"`
	TotalCVs          int   `json:"total_cvs"`
	TotalMatches      int   `json:"total_matches"`
	TotalMeetings     int   `json:"total_meetings"`
	TotalAITokensUsed int64 `json:"total_ai_tokens_used"`
}

type AdminUsersFilter struct {
	Query        string
	RoleDomain   string
	Availability string
	AdminRole    string // "" | "admin" | "member"
	Sort         string // newest | oldest | name | projects | tokens
	Page         int
	Limit        int
}

type AdminUsersPage struct {
	Users      []AdminUserRow     `json:"users"`
	Stats      AdminPlatformStats `json:"stats"`
	Page       int                `json:"page"`
	Limit      int                `json:"limit"`
	TotalCount int                `json:"total_count"`
	TotalPages int                `json:"total_pages"`
}
