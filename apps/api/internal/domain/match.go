package domain

import "time"

type SwipeTargetType string

const (
	SwipeTargetUser    SwipeTargetType = "user"
	SwipeTargetProject SwipeTargetType = "project"
)

type SwipeDirection string

const (
	SwipeLike  SwipeDirection = "like"
	SwipePass  SwipeDirection = "pass"
	SwipeSuper SwipeDirection = "super"
)

type SwipeDeckCard struct {
	TargetType          SwipeTargetType    `json:"target_type"` // user | project
	TargetID            string             `json:"target_id"`
	OwnerUserID         string             `json:"owner_user_id"`
	Title               string             `json:"title"`
	Subtitle            string             `json:"subtitle"`
	Username            string             `json:"username"`
	Slug                string             `json:"slug,omitempty"`
	AvatarURL           string             `json:"avatar_url"`
	CoverImageURL       string             `json:"cover_image_url,omitempty"`
	RoleDomain          RoleDomain         `json:"role_domain"`
	Availability        AvailabilityStatus `json:"availability,omitempty"`
	Stage               ProjectStage       `json:"stage,omitempty"`
	Location            string             `json:"location,omitempty"`
	YearsExperience     int                `json:"years_experience,omitempty"`
	Bio                 string             `json:"bio"`
	Skills              []string           `json:"skills"`
	OpenRoles           []string           `json:"open_roles,omitempty"`
	LookingForCofounder bool               `json:"looking_for_cofounder,omitempty"`
	ProjectsCount       int                `json:"projects_count,omitempty"`
	UpvotesCount        int                `json:"upvotes_count,omitempty"`
	HasSwipedYou        bool               `json:"has_swiped_you"`
	IncomingNote        string             `json:"incoming_note,omitempty"`
}

type IncomingSwipe struct {
	SwipeID      string          `json:"swipe_id"`
	Swiper       Participant     `json:"swiper"`
	SwiperDomain RoleDomain      `json:"swiper_domain"`
	SwiperSkills []string        `json:"swiper_skills"`
	TargetType   SwipeTargetType `json:"target_type"`
	TargetID     string          `json:"target_id"`
	ProjectSlug  string          `json:"project_slug,omitempty"`
	ProjectTitle string          `json:"project_title,omitempty"`
	Direction    SwipeDirection  `json:"direction"`
	Note         string          `json:"note"`
	CreatedAt    time.Time       `json:"created_at"`
}

type MatchRecord struct {
	ID             string      `json:"id"`
	Peer           Participant `json:"peer"`
	PeerDomain     RoleDomain  `json:"peer_domain"`
	PeerSkills     []string    `json:"peer_skills"`
	ProjectSlug    string      `json:"project_slug,omitempty"`
	ProjectTitle   string      `json:"project_title,omitempty"`
	ConversationID string      `json:"conversation_id,omitempty"`
	CreatedAt      time.Time   `json:"created_at"`
}

type SwipeResult struct {
	Matched       bool           `json:"matched"`
	TargetOwnerID string         `json:"-"`
	Match         *MatchRecord   `json:"match,omitempty"`
	Incoming      *IncomingSwipe `json:"-"`
}
