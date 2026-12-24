package domain

import "time"

type CVExperience struct {
	ID         string   `json:"id"`
	Company    string   `json:"company"`
	Role       string   `json:"role"`
	Location   string   `json:"location"`
	StartDate  string   `json:"start_date"`
	EndDate    string   `json:"end_date"`
	Highlights []string `json:"highlights"`
}

type CVProject struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	URL         string   `json:"url"`
	Tech        []string `json:"tech"`
	Description string   `json:"description"`
}

type CVEducation struct {
	ID     string `json:"id"`
	School string `json:"school"`
	Degree string `json:"degree"`
	Period string `json:"period"`
}

type CVContent struct {
	FullName   string         `json:"full_name"`
	Title      string         `json:"title"`
	Email      string         `json:"email"`
	Location   string         `json:"location"`
	Website    string         `json:"website"`
	GitHub     string         `json:"github"`
	LinkedIn   string         `json:"linkedin"`
	Summary    string         `json:"summary"`
	Skills     []string       `json:"skills"`
	Experience []CVExperience `json:"experience"`
	Projects   []CVProject    `json:"projects"`
	Education  []CVEducation  `json:"education"`
}

func (c *CVContent) Normalize() {
	if c.Skills == nil {
		c.Skills = []string{}
	}
	if c.Experience == nil {
		c.Experience = []CVExperience{}
	}
	for i := range c.Experience {
		if c.Experience[i].Highlights == nil {
			c.Experience[i].Highlights = []string{}
		}
	}
	if c.Projects == nil {
		c.Projects = []CVProject{}
	}
	for i := range c.Projects {
		if c.Projects[i].Tech == nil {
			c.Projects[i].Tech = []string{}
		}
	}
	if c.Education == nil {
		c.Education = []CVEducation{}
	}
}

type CV struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	AuthorUsername string    `json:"author_username,omitempty"`
	Title          string    `json:"title"`
	ShareSlug      string    `json:"share_slug"`
	Template       string    `json:"template"`
	IsPublic       bool      `json:"is_public"`
	Content        CVContent `json:"content"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func IsValidCVTemplate(t string) bool {
	return t == "classic" || t == "modern"
}
