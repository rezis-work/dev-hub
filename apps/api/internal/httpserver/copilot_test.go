package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/devhub/software-engineer-hub/apps/api/internal/ai"
	"github.com/devhub/software-engineer-hub/apps/api/internal/auth"
	"github.com/devhub/software-engineer-hub/apps/api/internal/config"
	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/devhub/software-engineer-hub/apps/api/internal/repository"
)

type memoryCopilotStore struct {
	quotas   map[string]*domain.AIQuota
	threads  map[string]*domain.CopilotThread
	messages map[string][]domain.CopilotMessage
	seq      int
}

func newMemoryCopilotStore() *memoryCopilotStore {
	return &memoryCopilotStore{
		quotas:   make(map[string]*domain.AIQuota),
		threads:  make(map[string]*domain.CopilotThread),
		messages: make(map[string][]domain.CopilotMessage),
	}
}

func (m *memoryCopilotStore) GetOrCreateQuota(_ context.Context, userID string, defaultLimit int64) (*domain.AIQuota, error) {
	q, ok := m.quotas[userID]
	if !ok {
		q = &domain.AIQuota{
			UserID:      userID,
			Plan:        "free",
			TokenLimit:  defaultLimit,
			TokensUsed:  0,
			PeriodStart: time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}
		m.quotas[userID] = q
	}
	cp := *q
	cp.ComputeRemaining()
	return &cp, nil
}

func (m *memoryCopilotStore) RecordTokenUsage(ctx context.Context, in repository.RecordTokenUsageInput) (*domain.AIQuota, error) {
	_, _ = m.GetOrCreateQuota(ctx, in.UserID, in.DefaultLimit)
	q := m.quotas[in.UserID]
	q.TokensUsed += int64(in.TotalTokens)
	q.UpdatedAt = time.Now().UTC()
	cp := *q
	cp.ComputeRemaining()
	return &cp, nil
}

func (m *memoryCopilotStore) ListThreads(_ context.Context, userID string) ([]domain.CopilotThread, error) {
	out := make([]domain.CopilotThread, 0)
	for _, t := range m.threads {
		if t.UserID == userID {
			out = append(out, *t)
		}
	}
	return out, nil
}

func (m *memoryCopilotStore) CreateThread(_ context.Context, userID, title string) (*domain.CopilotThread, error) {
	m.seq++
	id := fmt.Sprintf("thr-%d", m.seq)
	now := time.Now().UTC()
	t := &domain.CopilotThread{ID: id, UserID: userID, Title: title, CreatedAt: now, UpdatedAt: now}
	m.threads[id] = t
	cp := *t
	return &cp, nil
}

func (m *memoryCopilotStore) GetThread(_ context.Context, threadID, userID string) (*domain.CopilotThread, error) {
	t, ok := m.threads[threadID]
	if !ok || t.UserID != userID {
		return nil, repository.ErrNotFound
	}
	cp := *t
	return &cp, nil
}

func (m *memoryCopilotStore) UpdateThreadTitle(_ context.Context, threadID, userID, title string) error {
	if t, ok := m.threads[threadID]; ok && t.UserID == userID {
		t.Title = title
	}
	return nil
}

func (m *memoryCopilotStore) DeleteThread(_ context.Context, threadID, userID string) error {
	if t, ok := m.threads[threadID]; !ok || t.UserID != userID {
		return repository.ErrNotFound
	}
	delete(m.threads, threadID)
	return nil
}

func (m *memoryCopilotStore) ListThreadMessages(_ context.Context, threadID, userID string) ([]domain.CopilotMessage, error) {
	if _, err := m.GetThread(context.Background(), threadID, userID); err != nil {
		return nil, err
	}
	return m.messages[threadID], nil
}

func (m *memoryCopilotStore) AppendMessage(_ context.Context, in repository.AppendCopilotMessageInput) (*domain.CopilotMessage, error) {
	m.seq++
	msg := domain.CopilotMessage{
		ID:         fmt.Sprintf("cmsg-%d", m.seq),
		ThreadID:   in.ThreadID,
		Role:       in.Role,
		Content:    in.Content,
		Cards:      in.Cards,
		ToolEvents: in.ToolEvents,
		TokensUsed: in.TokensUsed,
		Model:      in.Model,
		CreatedAt:  time.Now().UTC(),
	}
	m.messages[in.ThreadID] = append(m.messages[in.ThreadID], msg)
	return &msg, nil
}

func TestCopilotStreamingAnd50kFreePlanQuota(t *testing.T) {
	const internalToken = "test-copilot-token"
	aiStub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Internal-Token") != internalToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "event: status\ndata: {\"step\":\"tool_done\",\"tool\":\"search_hub_builders\",\"label\":\"Searched builders\"}\n\n")
		_, _ = fmt.Fprint(w, "event: token\ndata: {\"text\":\"Found 2 matching Rust co-founders.\"}\n\n")
		_, _ = fmt.Fprint(w, "event: done\ndata: {\"content\":\"Found 2 matching Rust co-founders.\",\"model\":\"gpt-4o-mini\",\"provider\":\"openai\",\"prompt_tokens\":120,\"completion_tokens\":380,\"total_tokens\":500,\"cards\":[],\"tool_events\":[]}\n\n")
	}))
	defer aiStub.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	authStore := newMemoryAuthStore()
	copilotStore := newMemoryCopilotStore()
	aiClient := ai.NewClient(aiStub.URL, internalToken)
	cfg := config.Config{AppOrigin: "http://localhost:5173", AIFreePlanTokenLimit: 50000}

	srv := New(cfg, logger, nil, nil, aiClient, authStore, nil, nil, nil, copilotStore)

	// Register engineer
	regReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(`{"email":"copilot@devhub.io","username":"copilot_dev","display_name":"Copilot User","password":"strong-password-123"}`))
	regRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(regRec, regReq)
	var cookie *http.Cookie
	for _, c := range regRec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			cookie = c
		}
	}

	// 1. Initial quota is 50,000 free-plan tokens
	qReq := httptest.NewRequest(http.MethodGet, "/api/v1/ai/quota", nil)
	qReq.AddCookie(cookie)
	qRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(qRec, qReq)
	if qRec.Code != http.StatusOK {
		t.Fatalf("get quota failed: %d", qRec.Code)
	}
	var qOut struct {
		Quota domain.AIQuota `json:"quota"`
	}
	_ = json.NewDecoder(qRec.Body).Decode(&qOut)
	if qOut.Quota.Plan != "free" || qOut.Quota.TokenLimit != 50000 || qOut.Quota.TokensRemaining != 50000 {
		t.Fatalf("expected 50,000 free quota, got %+v", qOut.Quota)
	}

	// 2. Create Copilot thread
	tReq := httptest.NewRequest(http.MethodPost, "/api/v1/ai/threads", bytes.NewBufferString(`{"title":"Co-founder search"}`))
	tReq.AddCookie(cookie)
	tRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(tRec, tReq)
	if tRec.Code != http.StatusCreated {
		t.Fatalf("create thread failed: %d", tRec.Code)
	}
	var tOut struct {
		Thread domain.CopilotThread `json:"thread"`
	}
	_ = json.NewDecoder(tRec.Body).Decode(&tOut)

	// 3. Stream Copilot message and verify 500 tokens deducted -> 49,500 remaining
	mReq := httptest.NewRequest(http.MethodPost, "/api/v1/ai/threads/"+tOut.Thread.ID+"/messages", bytes.NewBufferString(`{"message":"Find a Rust co-founder"}`))
	mReq.AddCookie(cookie)
	mRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(mRec, mReq)
	if mRec.Code != http.StatusOK {
		t.Fatalf("copilot message stream failed: %d %s", mRec.Code, mRec.Body.String())
	}
	streamBody := mRec.Body.String()
	if !strings.Contains(streamBody, "Found 2 matching Rust co-founders.") || !strings.Contains(streamBody, "event: quota") {
		t.Fatalf("unexpected SSE stream body: %s", streamBody)
	}

	// Verify updated quota is 49,500
	qRec2 := httptest.NewRecorder()
	srv.Handler().ServeHTTP(qRec2, qReq)
	_ = json.NewDecoder(qRec2.Body).Decode(&qOut)
	if qOut.Quota.TokensUsed != 500 || qOut.Quota.TokensRemaining != 49500 {
		t.Fatalf("expected 500 used / 49500 remaining, got %+v", qOut.Quota)
	}

	// 4. Exhaust remaining tokens and verify 402 Payment Required enforcement
	copilotStore.quotas[qOut.Quota.UserID].TokensUsed = 50000
	blockedReq := httptest.NewRequest(http.MethodPost, "/api/v1/ai/threads/"+tOut.Thread.ID+"/messages", bytes.NewBufferString(`{"message":"One more question"}`))
	blockedReq.AddCookie(cookie)
	blockedRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(blockedRec, blockedReq)
	if blockedRec.Code != http.StatusPaymentRequired {
		t.Fatalf("expected 402 when 50k free tokens exhausted, got %d", blockedRec.Code)
	}
}
