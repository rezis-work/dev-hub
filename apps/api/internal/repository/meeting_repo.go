package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CreateMeetingInput struct {
	CallID          string
	ConversationID  string
	HostUserID      string
	GuestUserID     string
	Title           string
	MeetingType     domain.MeetingType
	Agenda          string
	ScheduledFor    *time.Time
	DurationMinutes int
	Status          domain.MeetingStatus
}

type MeetingStore interface {
	CreateMeeting(ctx context.Context, in CreateMeetingInput) (*domain.Meeting, error)
	ListMyMeetings(ctx context.Context, userID, conversationID string) ([]domain.Meeting, error)
	GetMeetingByCallID(ctx context.Context, callID string) (*domain.Meeting, error)
	UpdateMeetingStatus(ctx context.Context, callID, actorUserID string, status domain.MeetingStatus) (*domain.Meeting, error)
	ResolveConversationPeer(ctx context.Context, conversationID, userID string) (string, error)
}

type PostgresMeetingStore struct {
	db *pgxpool.Pool
}

func NewPostgresMeetingStore(db *pgxpool.Pool) *PostgresMeetingStore {
	return &PostgresMeetingStore{db: db}
}

const selectMeetingColumns = `
SELECT
	m.id::text,
	m.call_id,
	COALESCE(m.conversation_id::text, ''),
	m.title,
	m.meeting_type,
	m.agenda,
	m.scheduled_for,
	m.duration_minutes,
	m.status,
	m.created_at,
	m.updated_at,
	hu.id::text, hu.username, hp.display_name, hp.headline, hp.avatar_url,
	COALESCE(gu.id::text, ''), COALESCE(gu.username, ''), COALESCE(gp.display_name, ''), COALESCE(gp.headline, ''), COALESCE(gp.avatar_url, '')
FROM meetings m
JOIN users hu ON hu.id = m.host_user_id
JOIN profiles hp ON hp.user_id = hu.id
LEFT JOIN users gu ON gu.id = m.guest_user_id
LEFT JOIN profiles gp ON gp.user_id = gu.id
`

func scanMeetingRow(row pgx.Row) (*domain.Meeting, error) {
	var m domain.Meeting
	var mt, ms string
	var gID, gUser, gName, gHeadline, gAvatar string

	err := row.Scan(
		&m.ID,
		&m.CallID,
		&m.ConversationID,
		&m.Title,
		&mt,
		&m.Agenda,
		&m.ScheduledFor,
		&m.DurationMinutes,
		&ms,
		&m.CreatedAt,
		&m.UpdatedAt,
		&m.Host.UserID,
		&m.Host.Username,
		&m.Host.DisplayName,
		&m.Host.Headline,
		&m.Host.AvatarURL,
		&gID,
		&gUser,
		&gName,
		&gHeadline,
		&gAvatar,
	)
	if err != nil {
		return nil, err
	}
	m.MeetingType = domain.MeetingType(mt)
	m.Status = domain.MeetingStatus(ms)
	if gID != "" {
		m.Guest = &domain.Participant{
			UserID:      gID,
			Username:    gUser,
			DisplayName: gName,
			Headline:    gHeadline,
			AvatarURL:   gAvatar,
		}
	}
	return &m, nil
}

func (s *PostgresMeetingStore) ResolveConversationPeer(ctx context.Context, conversationID, userID string) (string, error) {
	var u1, u2 string
	err := s.db.QueryRow(ctx, `
		SELECT user_one_id::text, user_two_id::text
		FROM conversations
		WHERE id = $1::uuid
	`, conversationID).Scan(&u1, &u2)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("resolve conversation peer: %w", err)
	}
	if u1 == userID {
		return u2, nil
	}
	if u2 == userID {
		return u1, nil
	}
	return "", ErrNotFound
}

func (s *PostgresMeetingStore) CreateMeeting(ctx context.Context, in CreateMeetingInput) (*domain.Meeting, error) {
	var convArg any
	if strings.TrimSpace(in.ConversationID) != "" {
		convArg = in.ConversationID
	}
	var guestArg any
	if strings.TrimSpace(in.GuestUserID) != "" {
		guestArg = in.GuestUserID
	}

	var createdID string
	err := s.db.QueryRow(ctx, `
		INSERT INTO meetings (
			call_id, conversation_id, host_user_id, guest_user_id,
			title, meeting_type, agenda, scheduled_for, duration_minutes, status
		)
		VALUES ($1, $2::uuid, $3::uuid, $4::uuid, $5, $6, $7, $8, $9, $10)
		RETURNING id::text
	`,
		in.CallID,
		convArg,
		in.HostUserID,
		guestArg,
		in.Title,
		string(in.MeetingType),
		in.Agenda,
		in.ScheduledFor,
		in.DurationMinutes,
		string(in.Status),
	).Scan(&createdID)
	if err != nil {
		return nil, fmt.Errorf("insert meeting: %w", err)
	}

	return s.GetMeetingByCallID(ctx, in.CallID)
}

func (s *PostgresMeetingStore) GetMeetingByCallID(ctx context.Context, callID string) (*domain.Meeting, error) {
	row := s.db.QueryRow(ctx, selectMeetingColumns+` WHERE m.call_id = $1`, callID)
	m, err := scanMeetingRow(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get meeting by call id: %w", err)
	}
	return m, nil
}

func (s *PostgresMeetingStore) ListMyMeetings(ctx context.Context, userID, conversationID string) ([]domain.Meeting, error) {
	var (
		rows pgx.Rows
		err  error
	)
	if strings.TrimSpace(conversationID) != "" {
		rows, err = s.db.Query(ctx, selectMeetingColumns+`
			WHERE m.conversation_id = $1::uuid
			  AND (m.host_user_id = $2::uuid OR m.guest_user_id = $2::uuid)
			ORDER BY
				CASE m.status WHEN 'live' THEN 0 WHEN 'scheduled' THEN 1 ELSE 2 END,
				COALESCE(m.scheduled_for, m.created_at) DESC
			LIMIT 25
		`, conversationID, userID)
	} else {
		rows, err = s.db.Query(ctx, selectMeetingColumns+`
			WHERE m.host_user_id = $1::uuid OR m.guest_user_id = $1::uuid
			ORDER BY
				CASE m.status WHEN 'live' THEN 0 WHEN 'scheduled' THEN 1 ELSE 2 END,
				COALESCE(m.scheduled_for, m.created_at) DESC
			LIMIT 30
		`, userID)
	}
	if err != nil {
		return nil, fmt.Errorf("list meetings: %w", err)
	}
	defer rows.Close()

	out := make([]domain.Meeting, 0)
	for rows.Next() {
		m, scanErr := scanMeetingRow(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan meeting: %w", scanErr)
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

func (s *PostgresMeetingStore) UpdateMeetingStatus(ctx context.Context, callID, actorUserID string, status domain.MeetingStatus) (*domain.Meeting, error) {
	tag, err := s.db.Exec(ctx, `
		UPDATE meetings
		SET status = $1, updated_at = NOW()
		WHERE call_id = $2
		  AND (host_user_id = $3::uuid OR guest_user_id = $3::uuid)
	`, string(status), callID, actorUserID)
	if err != nil {
		return nil, fmt.Errorf("update meeting status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return s.GetMeetingByCallID(ctx, callID)
}
