package domain

import "time"

type BuilderCard struct {
	UserID          string             `json:"user_id"`
	Username        string             `json:"username"`
	DisplayName     string             `json:"display_name"`
	Headline        string             `json:"headline"`
	Bio             string             `json:"bio"`
	Location        string             `json:"location"`
	AvatarURL       string             `json:"avatar_url"`
	GitHubURL       string             `json:"github_url"`
	RoleDomain      RoleDomain         `json:"role_domain"`
	Availability    AvailabilityStatus `json:"availability"`
	YearsExperience int                `json:"years_experience"`
	Skills          []string           `json:"skills"`
	ProjectsCount   int                `json:"projects_count"`
	PublicCVSlug    string             `json:"public_cv_slug,omitempty"`
	MatchScore      int                `json:"match_score,omitempty"`
	CreatedAt       time.Time          `json:"created_at"`
}

type BuilderFilter struct {
	Query        string
	RoleDomain   string
	Availability string
	Skill        string
	Limit        int
}

type StartupCard struct {
	Project
	MatchScore int `json:"match_score,omitempty"`
}

type StartupFilter struct {
	Query string
	Stage string
	Role  string
	Tag   string
	Limit int
}

type ConnectionStatus string

const (
	ConnectionPending  ConnectionStatus = "pending"
	ConnectionAccepted ConnectionStatus = "accepted"
	ConnectionDeclined ConnectionStatus = "declined"
)

type Participant struct {
	UserID      string `json:"user_id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Headline    string `json:"headline"`
	AvatarURL   string `json:"avatar_url"`
}

type ConnectionRequest struct {
	ID           string           `json:"id"`
	Sender       Participant      `json:"sender"`
	Recipient    Participant      `json:"recipient"`
	ProjectID    *string          `json:"project_id,omitempty"`
	ProjectSlug  string           `json:"project_slug,omitempty"`
	ProjectTitle string           `json:"project_title,omitempty"`
	RoleTitle    string           `json:"role_title"`
	Pitch        string           `json:"pitch"`
	Status       ConnectionStatus `json:"status"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
}

type ConversationSummary struct {
	ID             string      `json:"id"`
	Peer           Participant `json:"peer"`
	ProjectSlug    string      `json:"project_slug,omitempty"`
	ProjectTitle   string      `json:"project_title,omitempty"`
	LastMessage    string      `json:"last_message"`
	LastMessageAt  *time.Time  `json:"last_message_at,omitempty"`
	UpdatedAt      time.Time   `json:"updated_at"`
}

type Message struct {
	ID             string      `json:"id"`
	ConversationID string      `json:"conversation_id"`
	Sender         Participant `json:"sender"`
	Body           string      `json:"body"`
	CreatedAt      time.Time   `json:"created_at"`
}
