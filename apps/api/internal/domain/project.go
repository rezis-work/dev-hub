package domain

import "time"

type ProjectStage string

const (
	StageIdea     ProjectStage = "idea"
	StageBuilding ProjectStage = "building"
	StageLaunched ProjectStage = "launched"
	StageGrowing  ProjectStage = "growing"
)

func IsValidProjectStage(s string) bool {
	switch ProjectStage(s) {
	case StageIdea, StageBuilding, StageLaunched, StageGrowing:
		return true
	default:
		return false
	}
}

type ProjectAuthor struct {
	UserID       string             `json:"user_id"`
	Username     string             `json:"username"`
	DisplayName  string             `json:"display_name"`
	Headline     string             `json:"headline"`
	AvatarURL    string             `json:"avatar_url"`
	Availability AvailabilityStatus `json:"availability"`
}

type Project struct {
	ID                  string        `json:"id"`
	Slug                string        `json:"slug"`
	Title               string        `json:"title"`
	Tagline             string        `json:"tagline"`
	Description         string        `json:"description"`
	Stage               ProjectStage  `json:"stage"`
	LookingForCofounder bool          `json:"looking_for_cofounder"`
	TechStack           []string      `json:"tech_stack"`
	OpenRoles           []string      `json:"open_roles"`
	RepoURL             string        `json:"repo_url"`
	DemoURL             string        `json:"demo_url"`
	CoverImageURL       string        `json:"cover_image_url"`
	UpvotesCount        int           `json:"upvotes_count"`
	CommentsCount       int           `json:"comments_count"`
	HasUpvoted          bool          `json:"has_upvoted"`
	HasBookmarked       bool          `json:"has_bookmarked"`
	Author              ProjectAuthor `json:"author"`
	CreatedAt           time.Time     `json:"created_at"`
	UpdatedAt           time.Time     `json:"updated_at"`
}

func (p *Project) Normalize() {
	if p.TechStack == nil {
		p.TechStack = []string{}
	}
	if p.OpenRoles == nil {
		p.OpenRoles = []string{}
	}
}

type ProjectComment struct {
	ID        string        `json:"id"`
	ProjectID string        `json:"project_id"`
	ParentID  *string       `json:"parent_id,omitempty"`
	Body      string        `json:"body"`
	Author    ProjectAuthor `json:"author"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

type FeedFilter struct {
	Sort           string // trending | latest | cofounders
	Tag            string
	Query          string
	Username       string
	BookmarkedOnly bool
	Limit          int
	Offset         int
}
