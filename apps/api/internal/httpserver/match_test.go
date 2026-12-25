package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/devhub/software-engineer-hub/apps/api/internal/auth"
	"github.com/devhub/software-engineer-hub/apps/api/internal/config"
	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/devhub/software-engineer-hub/apps/api/internal/repository"
)

type memoryMatchStore struct {
	swipes  map[string]domain.SwipeDirection // swiper:target -> direction
	matches []domain.MatchRecord
}

func newMemoryMatchStore() *memoryMatchStore {
	return &memoryMatchStore{
		swipes: make(map[string]domain.SwipeDirection),
	}
}

func (m *memoryMatchStore) GetSwipeDeck(_ context.Context, _ string, viewerDomain domain.RoleDomain, mode string, _ int) ([]domain.SwipeDeckCard, string, error) {
	if mode == "" || mode == "auto" {
		if viewerDomain == domain.RoleDomainMarketing {
			mode = "startups"
		} else {
			mode = "marketing"
		}
	}
	return []domain.SwipeDeckCard{
		{
			TargetType: domain.SwipeTargetUser,
			TargetID:   "user-2",
			Title:      "Maya Growth",
			Username:   "maya_gtm",
			RoleDomain: domain.RoleDomainMarketing,
			Skills:     []string{"GTM", "Product Marketing", "SEO"},
		},
	}, mode, nil
}

func (m *memoryMatchStore) RecordSwipe(_ context.Context, swiperID string, _ domain.SwipeTargetType, targetID string, direction domain.SwipeDirection, _ string) (*domain.SwipeResult, error) {
	m.swipes[swiperID+":"+targetID] = direction
	if direction == domain.SwipePass {
		return &domain.SwipeResult{Matched: false, TargetOwnerID: targetID}, nil
	}
	if rev, ok := m.swipes[targetID+":"+swiperID]; ok && (rev == domain.SwipeLike || rev == domain.SwipeSuper) {
		rec := domain.MatchRecord{
			ID:             "match-1",
			Peer:           domain.Participant{UserID: targetID, Username: "maya_gtm", DisplayName: "Maya Growth"},
			PeerDomain:     domain.RoleDomainMarketing,
			PeerSkills:     []string{"GTM"},
			ConversationID: "conv-1",
			CreatedAt:      time.Now().UTC(),
		}
		m.matches = append(m.matches, rec)
		return &domain.SwipeResult{Matched: true, TargetOwnerID: targetID, Match: &rec}, nil
	}
	return &domain.SwipeResult{Matched: false, TargetOwnerID: targetID}, nil
}

func (m *memoryMatchStore) ListIncomingSwipes(_ context.Context, _ string) ([]domain.IncomingSwipe, error) {
	return []domain.IncomingSwipe{}, nil
}

func (m *memoryMatchStore) RespondIncomingSwipe(_ context.Context, _, _ string, _ bool) (*domain.SwipeResult, error) {
	return &domain.SwipeResult{Matched: false}, nil
}

func (m *memoryMatchStore) ListMatches(_ context.Context, _ string) ([]domain.MatchRecord, error) {
	return m.matches, nil
}

func (m *memoryMatchStore) ResetPassedSwipes(_ context.Context, _ string) error {
	return nil
}

var _ repository.MatchStore = (*memoryMatchStore)(nil)

func TestMarketingRegistrationAndTinderMutualMatch(t *testing.T) {
	authStore := newMemoryAuthStore()
	matchStore := newMemoryMatchStore()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := New(config.Config{AppOrigin: "http://localhost:5173"}, logger, nil, nil, nil, authStore, nil, nil, nil, nil, matchStore)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. Register founder (engineering) and marketer (marketing domain)
	register := func(payload string) (*http.Cookie, string) {
		resp, err := http.Post(ts.URL+"/api/v1/auth/register", "application/json", bytes.NewBufferString(payload))
		if err != nil {
			t.Fatalf("register failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201, got %d", resp.StatusCode)
		}
		var body struct {
			User domain.AuthenticatedUser `json:"user"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&body)
		for _, c := range resp.Cookies() {
			if c.Name == auth.SessionCookieName {
				return c, body.User.ID
			}
		}
		t.Fatal("missing cookie")
		return nil, ""
	}

	founderCookie, founderID := register(`{"email":"founder@devhub.test","username":"founder_dev","display_name":"Founder Dev","password":"strong-password-123","role_domain":"engineering"}`)
	marketerCookie, marketerID := register(`{"email":"maya@devhub.test","username":"maya_gtm","display_name":"Maya Growth","password":"strong-password-123","role_domain":"marketing","skills":["GTM","SEO","DevRel"]}`)

	// Verify marketer profile saved role_domain = marketing
	meReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/auth/me", nil)
	meReq.AddCookie(marketerCookie)
	meResp, _ := http.DefaultClient.Do(meReq)
	defer meResp.Body.Close()
	var meBody struct {
		User domain.AuthenticatedUser `json:"user"`
	}
	_ = json.NewDecoder(meResp.Body).Decode(&meBody)
	if meBody.User.Profile.RoleDomain != domain.RoleDomainMarketing {
		t.Fatalf("expected marketing role_domain, got %q", meBody.User.Profile.RoleDomain)
	}

	// 2. Founder swipes right (super pitch) on Marketer -> not mutual yet
	swipe1Payload, _ := json.Marshal(map[string]any{
		"target_type": "user",
		"target_id":   marketerID,
		"direction":   "super",
		"note":        "Love your DevRel launches — want to co-launch our Go profiler?",
	})
	req1, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/match/swipe", bytes.NewReader(swipe1Payload))
	req1.Header.Set("Content-Type", "application/json")
	req1.AddCookie(founderCookie)
	resp1, _ := http.DefaultClient.Do(req1)
	defer resp1.Body.Close()
	if resp1.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp1.StatusCode)
	}
	var res1 domain.SwipeResult
	_ = json.NewDecoder(resp1.Body).Decode(&res1)
	if res1.Matched {
		t.Fatalf("expected not matched on first one-way swipe")
	}

	// 3. Marketer swipes right on Founder -> MUTUAL MATCH!
	swipe2Payload, _ := json.Marshal(map[string]any{
		"target_type": "user",
		"target_id":   founderID,
		"direction":   "like",
	})
	req2, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/match/swipe", bytes.NewReader(swipe2Payload))
	req2.Header.Set("Content-Type", "application/json")
	req2.AddCookie(marketerCookie)
	resp2, _ := http.DefaultClient.Do(req2)
	defer resp2.Body.Close()
	var res2 domain.SwipeResult
	_ = json.NewDecoder(resp2.Body).Decode(&res2)
	if !res2.Matched || res2.Match == nil || res2.Match.ConversationID == "" {
		t.Fatalf("expected mutual match with conversation, got %+v", res2)
	}
}
