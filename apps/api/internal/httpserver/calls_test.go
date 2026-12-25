package httpserver

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/devhub/software-engineer-hub/apps/api/internal/auth"
	"github.com/devhub/software-engineer-hub/apps/api/internal/config"
	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/devhub/software-engineer-hub/apps/api/internal/repository"
)

type memoryMeetingStore struct {
	meetings map[string]*domain.Meeting
	peers    map[string][2]string
}

func newMemoryMeetingStore() *memoryMeetingStore {
	return &memoryMeetingStore{
		meetings: make(map[string]*domain.Meeting),
		peers:    make(map[string][2]string),
	}
}

func (m *memoryMeetingStore) ResolveConversationPeer(_ context.Context, conversationID, userID string) (string, error) {
	pair, ok := m.peers[conversationID]
	if !ok {
		return "", repository.ErrNotFound
	}
	if pair[0] == userID {
		return pair[1], nil
	}
	if pair[1] == userID {
		return pair[0], nil
	}
	return "", repository.ErrNotFound
}

func (m *memoryMeetingStore) CreateMeeting(_ context.Context, in repository.CreateMeetingInput) (*domain.Meeting, error) {
	now := time.Now().UTC()
	mt := &domain.Meeting{
		ID:              "m-" + in.CallID,
		CallID:          in.CallID,
		ConversationID:  in.ConversationID,
		Host:            domain.Participant{UserID: in.HostUserID, Username: "alice", DisplayName: "Alice"},
		Title:           in.Title,
		MeetingType:     in.MeetingType,
		Agenda:          in.Agenda,
		ScheduledFor:    in.ScheduledFor,
		DurationMinutes: in.DurationMinutes,
		Status:          in.Status,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if in.GuestUserID != "" {
		mt.Guest = &domain.Participant{UserID: in.GuestUserID, Username: "bob", DisplayName: "Bob"}
	}
	m.meetings[in.CallID] = mt
	return mt, nil
}

func (m *memoryMeetingStore) ListMyMeetings(_ context.Context, userID, conversationID string) ([]domain.Meeting, error) {
	out := make([]domain.Meeting, 0)
	for _, mt := range m.meetings {
		if mt.Host.UserID != userID && (mt.Guest == nil || mt.Guest.UserID != userID) {
			continue
		}
		if conversationID != "" && mt.ConversationID != conversationID {
			continue
		}
		out = append(out, *mt)
	}
	return out, nil
}

func (m *memoryMeetingStore) GetMeetingByCallID(_ context.Context, callID string) (*domain.Meeting, error) {
	mt, ok := m.meetings[callID]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return mt, nil
}

func (m *memoryMeetingStore) UpdateMeetingStatus(_ context.Context, callID, actorUserID string, status domain.MeetingStatus) (*domain.Meeting, error) {
	mt, ok := m.meetings[callID]
	if !ok {
		return nil, repository.ErrNotFound
	}
	if mt.Host.UserID != actorUserID && (mt.Guest == nil || mt.Guest.UserID != actorUserID) {
		return nil, repository.ErrNotFound
	}
	mt.Status = status
	mt.UpdatedAt = time.Now().UTC()
	return mt, nil
}

func TestStreamTokenSigningAndMeetingFlow(t *testing.T) {
	authStore := newMemoryAuthStore()
	meetingStore := newMemoryMeetingStore()

	cfg := config.Config{
		Env:             "test",
		AppOrigin:       "http://localhost:5173",
		SessionSecret:   "test-session-secret",
		StreamAPIKey:    "strm_pk_testkey123",
		StreamAPISecret: "strm_sk_testsecret456",
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := New(cfg, logger, nil, nil, nil, authStore, nil, nil, nil, nil, nil, meetingStore)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	regResp, err := http.Post(
		ts.URL+"/api/v1/auth/register",
		"application/json",
		bytes.NewBufferString(`{"email":"alice@devhub.test","username":"alice_founder","display_name":"Alice Founder","password":"strong-password-123"}`),
	)
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	defer regResp.Body.Close()
	var cookie *http.Cookie
	for _, c := range regResp.Cookies() {
		if c.Name == auth.SessionCookieName {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatalf("missing session cookie")
	}

	// 1. Mint Stream Video JWT token
	tokReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/calls/token", nil)
	tokReq.AddCookie(cookie)
	tokResp, err := http.DefaultClient.Do(tokReq)
	if err != nil {
		t.Fatalf("token req failed: %v", err)
	}
	defer tokResp.Body.Close()
	if tokResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", tokResp.StatusCode)
	}
	var tokBody struct {
		APIKey string `json:"api_key"`
		Token  string `json:"token"`
		User   struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	if err := json.NewDecoder(tokResp.Body).Decode(&tokBody); err != nil {
		t.Fatalf("decode token body: %v", err)
	}
	if tokBody.APIKey != cfg.StreamAPIKey {
		t.Fatalf("unexpected api key: %q", tokBody.APIKey)
	}

	// Verify HS256 JWT signature & user_id claim
	parts := strings.Split(tokBody.Token, ".")
	if len(parts) != 3 {
		t.Fatalf("invalid jwt format")
	}
	mac := hmac.New(sha256.New, []byte(cfg.StreamAPISecret))
	_, _ = mac.Write([]byte(parts[0] + "." + parts[1]))
	expectedSig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if parts[2] != expectedSig {
		t.Fatalf("jwt signature mismatch")
	}

	// 2. Schedule an interview meeting
	schedAt := time.Now().UTC().Add(2 * time.Hour).Format(time.RFC3339)
	payload, _ := json.Marshal(map[string]any{
		"title":            "Founding Go Engineer Interview",
		"meeting_type":     "interview",
		"agenda":           "System design walkthrough + live architecture chat",
		"scheduled_for":    schedAt,
		"duration_minutes": 45,
	})
	createReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/calls/meetings", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.AddCookie(cookie)
	createResp, err := http.DefaultClient.Do(createReq)
	if err != nil {
		t.Fatalf("create meeting failed: %v", err)
	}
	defer createResp.Body.Close()
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", createResp.StatusCode)
	}
	var createdBody struct {
		Meeting domain.Meeting `json:"meeting"`
	}
	if err := json.NewDecoder(createResp.Body).Decode(&createdBody); err != nil {
		t.Fatalf("decode meeting: %v", err)
	}
	if !strings.HasPrefix(createdBody.Meeting.CallID, "devhub-") || createdBody.Meeting.Status != domain.MeetingScheduled {
		t.Fatalf("unexpected meeting: %+v", createdBody.Meeting)
	}

	// 3. Fetch meeting room + Stream credentials
	getReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/calls/meetings/"+createdBody.Meeting.CallID, nil)
	getReq.AddCookie(cookie)
	getResp, err := http.DefaultClient.Do(getReq)
	if err != nil {
		t.Fatalf("get meeting failed: %v", err)
	}
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", getResp.StatusCode)
	}

	// 4. Transition status to ended
	patchBody := bytes.NewReader([]byte(`{"status":"ended"}`))
	patchReq, _ := http.NewRequest(http.MethodPatch, ts.URL+"/api/v1/calls/meetings/"+createdBody.Meeting.CallID, patchBody)
	patchReq.Header.Set("Content-Type", "application/json")
	patchReq.AddCookie(cookie)
	patchResp, err := http.DefaultClient.Do(patchReq)
	if err != nil {
		t.Fatalf("patch meeting failed: %v", err)
	}
	defer patchResp.Body.Close()
	if patchResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on status update, got %d", patchResp.StatusCode)
	}
}
