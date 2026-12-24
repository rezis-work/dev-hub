package domain

import "time"

type AIQuota struct {
	UserID          string    `json:"user_id"`
	Plan            string    `json:"plan"`
	TokenLimit      int64     `json:"token_limit"`
	TokensUsed      int64     `json:"tokens_used"`
	TokensRemaining int64     `json:"tokens_remaining"`
	PeriodStart     time.Time `json:"period_start"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (q *AIQuota) ComputeRemaining() {
	rem := q.TokenLimit - q.TokensUsed
	if rem < 0 {
		rem = 0
	}
	q.TokensRemaining = rem
}

type CopilotCard struct {
	Kind     string `json:"kind"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Href     string `json:"href"`
	Badge    string `json:"badge,omitempty"`
}

type CopilotToolEvent struct {
	Tool  string `json:"tool"`
	Label string `json:"label"`
}

type CopilotThread struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CopilotMessage struct {
	ID         string             `json:"id"`
	ThreadID   string             `json:"thread_id"`
	Role       string             `json:"role"`
	Content    string             `json:"content"`
	Cards      []CopilotCard      `json:"cards"`
	ToolEvents []CopilotToolEvent `json:"tool_events"`
	TokensUsed int                `json:"tokens_used"`
	Model      string             `json:"model,omitempty"`
	CreatedAt  time.Time          `json:"created_at"`
}
