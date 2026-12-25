package domain

import "time"

type RoleDomain string

const (
	RoleDomainEngineering RoleDomain = "engineering"
	RoleDomainMarketing   RoleDomain = "marketing"
)

func IsValidRoleDomain(v string) bool {
	switch RoleDomain(v) {
	case RoleDomainEngineering, RoleDomainMarketing:
		return true
	default:
		return false
	}
}

func NormalizeRoleDomain(v string) RoleDomain {
	if RoleDomain(v) == RoleDomainMarketing {
		return RoleDomainMarketing
	}
	return RoleDomainEngineering
}

type AvailabilityStatus string

const (
	AvailabilityLookingForCofounder AvailabilityStatus = "looking_for_cofounder"
	AvailabilityOpenToSideProjects  AvailabilityStatus = "open_to_side_projects"
	AvailabilityOpenToWork          AvailabilityStatus = "open_to_work"
	AvailabilityHiring              AvailabilityStatus = "hiring"
	AvailabilityNotLooking          AvailabilityStatus = "not_looking"
)

func IsValidAvailability(v string) bool {
	switch AvailabilityStatus(v) {
	case AvailabilityLookingForCofounder,
		AvailabilityOpenToSideProjects,
		AvailabilityOpenToWork,
		AvailabilityHiring,
		AvailabilityNotLooking:
		return true
	default:
		return false
	}
}

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	Username     string    `json:"username"`
	PasswordHash *string   `json:"-"`
	IsAdmin      bool      `json:"is_admin"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Profile struct {
	UserID          string             `json:"user_id"`
	DisplayName     string             `json:"display_name"`
	Headline        string             `json:"headline"`
	Bio             string             `json:"bio"`
	Location        string             `json:"location"`
	AvatarURL       string             `json:"avatar_url"`
	GitHubURL       string             `json:"github_url"`
	LinkedInURL     string             `json:"linkedin_url"`
	WebsiteURL      string             `json:"website_url"`
	RoleDomain      RoleDomain         `json:"role_domain"`
	Availability    AvailabilityStatus `json:"availability"`
	YearsExperience int                `json:"years_experience"`
	Skills          []string           `json:"skills"`
	UpdatedAt       time.Time          `json:"updated_at"`
}

type AuthenticatedUser struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	IsAdmin   bool      `json:"is_admin"`
	CreatedAt time.Time `json:"created_at"`
	Profile   Profile   `json:"profile"`
}

type PublicProfile struct {
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	Profile   Profile   `json:"profile"`
}
