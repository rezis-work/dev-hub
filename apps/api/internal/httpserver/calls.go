package httpserver

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/devhub/software-engineer-hub/apps/api/internal/messaging"
	"github.com/devhub/software-engineer-hub/apps/api/internal/repository"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type createMeetingPayload struct {
	ConversationID  string `json:"conversation_id"`
	Title           string `json:"title"`
	MeetingType     string `json:"meeting_type"` // instant | cofounder_sync | interview | architecture | pitch
	Agenda          string `json:"agenda"`
	ScheduledFor    string `json:"scheduled_for"` // RFC3339 optional; omit for instant live call
	DurationMinutes int    `json:"duration_minutes"`
}

type updateMeetingStatusPayload struct {
	Status string `json:"status"` // live | scheduled | ended | cancelled
}

// signStreamUserToken generates a standard HS256 JWT accepted by Stream Video API.
func signStreamUserToken(secret, userID string, ttl time.Duration) (string, error) {
	if secret == "" || userID == "" {
		return "", errors.New("stream secret and userID are required")
	}
	now := time.Now().UTC()
	headerJSON, err := json.Marshal(map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	})
	if err != nil {
		return "", err
	}
	payloadJSON, err := json.Marshal(map[string]any{
		"user_id": userID,
		"iat":     now.Add(-30 * time.Second).Unix(),
		"exp":     now.Add(ttl).Unix(),
	})
	if err != nil {
		return "", err
	}

	enc := base64.RawURLEncoding
	signingInput := enc.EncodeToString(headerJSON) + "." + enc.EncodeToString(payloadJSON)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(signingInput))
	sig := enc.EncodeToString(mac.Sum(nil))
	return signingInput + "." + sig, nil
}

func normalizeMeetingType(raw string) domain.MeetingType {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "instant":
		return domain.MeetingInstant
	case "interview":
		return domain.MeetingInterview
	case "architecture":
		return domain.MeetingArchitecture
	case "pitch":
		return domain.MeetingPitch
	default:
		return domain.MeetingCofounderSync
	}
}

func meetingTypeLabel(mt domain.MeetingType) string {
	switch mt {
	case domain.MeetingInstant:
		return "Instant Call"
	case domain.MeetingInterview:
		return "Technical Interview"
	case domain.MeetingArchitecture:
		return "Architecture Review"
	case domain.MeetingPitch:
		return "Startup Pitch"
	default:
		return "Co-Founder Sync"
	}
}

func (s *Server) buildStreamCredentials(user *domain.AuthenticatedUser) (map[string]any, error) {
	if !s.cfg.StreamEnabled() {
		return nil, errors.New("stream video is not configured")
	}
	token, err := signStreamUserToken(s.cfg.StreamAPISecret, user.ID, 6*time.Hour)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(user.Profile.DisplayName)
	if name == "" {
		name = user.Username
	}
	return map[string]any{
		"api_key": s.cfg.StreamAPIKey,
		"token":   token,
		"user": map[string]string{
			"id":       user.ID,
			"name":     name,
			"username": user.Username,
			"image":    user.Profile.AvatarURL,
		},
	}, nil
}

func (s *Server) handleCreateStreamToken(w http.ResponseWriter, r *http.Request) {
	user := userFromContext(r.Context())
	creds, err := s.buildStreamCredentials(user)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, creds)
}

func (s *Server) handleListMeetings(w http.ResponseWriter, r *http.Request) {
	if s.meetingStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	convID := strings.TrimSpace(r.URL.Query().Get("conversation_id"))

	meetings, err := s.meetingStore.ListMyMeetings(r.Context(), user.ID, convID)
	if err != nil {
		s.logger.Error("list_meetings_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load meetings")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"meetings":       meetings,
		"stream_enabled": s.cfg.StreamEnabled(),
	})
}

func (s *Server) handleCreateMeeting(w http.ResponseWriter, r *http.Request) {
	if s.meetingStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	if !s.cfg.StreamEnabled() {
		writeError(w, http.StatusServiceUnavailable, "Stream Video is not configured on the server")
		return
	}

	user := userFromContext(r.Context())

	var req createMeetingPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	mType := normalizeMeetingType(req.MeetingType)
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = meetingTypeLabel(mType)
	}
	if len(title) > 120 {
		writeError(w, http.StatusBadRequest, "meeting title must be at most 120 characters")
		return
	}
	agenda := strings.TrimSpace(req.Agenda)
	if len(agenda) > 1000 {
		writeError(w, http.StatusBadRequest, "agenda must be at most 1000 characters")
		return
	}

	duration := req.DurationMinutes
	if duration <= 0 {
		duration = 30
	}
	if duration > 240 {
		duration = 240
	}

	var scheduledFor *time.Time
	status := domain.MeetingLive
	if rawSched := strings.TrimSpace(req.ScheduledFor); rawSched != "" {
		parsed, err := time.Parse(time.RFC3339, rawSched)
		if err != nil {
			writeError(w, http.StatusBadRequest, "scheduled_for must be a valid RFC3339 timestamp")
			return
		}
		utc := parsed.UTC()
		scheduledFor = &utc
		status = domain.MeetingScheduled
	}

	convID := strings.TrimSpace(req.ConversationID)
	guestUserID := ""
	if convID != "" {
		peerID, err := s.meetingStore.ResolveConversationPeer(r.Context(), convID, user.ID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				writeError(w, http.StatusNotFound, "conversation not found")
				return
			}
			s.logger.Error("resolve_peer_for_meeting_failed", "conversation_id", convID, "error", err)
			writeError(w, http.StatusInternalServerError, "failed to verify conversation")
			return
		}
		guestUserID = peerID
	}

	shortID := strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
	callID := "devhub-" + shortID

	meeting, err := s.meetingStore.CreateMeeting(r.Context(), repository.CreateMeetingInput{
		CallID:          callID,
		ConversationID:  convID,
		HostUserID:      user.ID,
		GuestUserID:     guestUserID,
		Title:           title,
		MeetingType:     mType,
		Agenda:          agenda,
		ScheduledFor:    scheduledFor,
		DurationMinutes: duration,
		Status:          status,
	})
	if err != nil {
		s.logger.Error("create_meeting_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to create meeting")
		return
	}

	// If tied to a 1:1 founder chat, drop a structured interactive invite card into the conversation
	var inviteMsg *domain.Message
	if convID != "" && s.discoveryStore != nil {
		inviteMeta := map[string]any{
			"call_id":          meeting.CallID,
			"title":            meeting.Title,
			"meeting_type":     meeting.MeetingType,
			"duration_minutes": meeting.DurationMinutes,
			"status":           meeting.Status,
		}
		if meeting.ScheduledFor != nil {
			inviteMeta["scheduled_for"] = meeting.ScheduledFor.Format(time.RFC3339)
		}
		if meeting.Agenda != "" {
			inviteMeta["agenda"] = meeting.Agenda
		}
		if encoded, mErr := json.Marshal(inviteMeta); mErr == nil {
			body := "::devhub_call::" + string(encoded)
			if msg, peerID, sendErr := s.discoveryStore.SendMessage(r.Context(), convID, user.ID, body); sendErr == nil {
				inviteMsg = msg
				s.broker.Publish([]string{user.ID, peerID}, messaging.Event{
					Type:    "message",
					Payload: msg,
				})
			}
		}
	}

	recipients := []string{user.ID}
	if guestUserID != "" {
		recipients = append(recipients, guestUserID)
	}
	s.broker.Publish(recipients, messaging.Event{
		Type:    "meeting_updated",
		Payload: meeting,
	})

	writeJSON(w, http.StatusCreated, map[string]any{
		"meeting": meeting,
		"message": inviteMsg,
	})
}

func (s *Server) handleGetMeeting(w http.ResponseWriter, r *http.Request) {
	if s.meetingStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	callID := strings.TrimSpace(chi.URLParam(r, "callID"))
	if callID == "" {
		writeError(w, http.StatusBadRequest, "missing call id")
		return
	}

	meeting, err := s.meetingStore.GetMeetingByCallID(r.Context(), callID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "meeting room not found")
			return
		}
		s.logger.Error("get_meeting_failed", "call_id", callID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load meeting")
		return
	}

	creds, err := s.buildStreamCredentials(user)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"meeting": meeting,
		"stream":  creds,
	})
}

func (s *Server) handleUpdateMeetingStatus(w http.ResponseWriter, r *http.Request) {
	if s.meetingStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	callID := strings.TrimSpace(chi.URLParam(r, "callID"))

	var req updateMeetingStatusPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	var nextStatus domain.MeetingStatus
	switch strings.ToLower(strings.TrimSpace(req.Status)) {
	case "live":
		nextStatus = domain.MeetingLive
	case "scheduled":
		nextStatus = domain.MeetingScheduled
	case "ended":
		nextStatus = domain.MeetingEnded
	case "cancelled":
		nextStatus = domain.MeetingCancelled
	default:
		writeError(w, http.StatusBadRequest, "status must be live, scheduled, ended, or cancelled")
		return
	}

	updated, err := s.meetingStore.UpdateMeetingStatus(r.Context(), callID, user.ID, nextStatus)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "meeting not found or forbidden")
			return
		}
		s.logger.Error("update_meeting_status_failed", "call_id", callID, "error", err)
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("failed to update meeting: %v", err))
		return
	}

	recipients := []string{updated.Host.UserID}
	if updated.Guest != nil && updated.Guest.UserID != "" {
		recipients = append(recipients, updated.Guest.UserID)
	}
	s.broker.Publish(recipients, messaging.Event{
		Type:    "meeting_updated",
		Payload: updated,
	})

	writeJSON(w, http.StatusOK, map[string]any{"meeting": updated})
}
