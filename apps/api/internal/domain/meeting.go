package domain

import "time"

type MeetingType string

const (
	MeetingInstant       MeetingType = "instant"
	MeetingCofounderSync MeetingType = "cofounder_sync"
	MeetingInterview     MeetingType = "interview"
	MeetingArchitecture  MeetingType = "architecture"
	MeetingPitch         MeetingType = "pitch"
)

type MeetingStatus string

const (
	MeetingLive      MeetingStatus = "live"
	MeetingScheduled MeetingStatus = "scheduled"
	MeetingEnded     MeetingStatus = "ended"
	MeetingCancelled MeetingStatus = "cancelled"
)

type Meeting struct {
	ID              string        `json:"id"`
	CallID          string        `json:"call_id"`
	ConversationID  string        `json:"conversation_id,omitempty"`
	Host            Participant   `json:"host"`
	Guest           *Participant  `json:"guest,omitempty"`
	Title           string        `json:"title"`
	MeetingType     MeetingType   `json:"meeting_type"`
	Agenda          string        `json:"agenda"`
	ScheduledFor    *time.Time    `json:"scheduled_for,omitempty"`
	DurationMinutes int           `json:"duration_minutes"`
	Status          MeetingStatus `json:"status"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}
