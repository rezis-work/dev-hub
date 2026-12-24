package httpserver

import (
	"bufio"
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

type memoryDiscoveryStore struct {
	auth     *memoryAuthStore
	projects *memoryProjectStore
	conns    map[string]*domain.ConnectionRequest
	convs    map[string]*domain.ConversationSummary
	convPair map[string]string // "a|b" -> convID
	convMemb map[string][2]string
	msgs     map[string][]domain.Message
	seq      int
}

func newMemoryDiscoveryStore(a *memoryAuthStore, p *memoryProjectStore) *memoryDiscoveryStore {
	return &memoryDiscoveryStore{
		auth:     a,
		projects: p,
		conns:    make(map[string]*domain.ConnectionRequest),
		convs:    make(map[string]*domain.ConversationSummary),
		convPair: make(map[string]string),
		convMemb: make(map[string][2]string),
		msgs:     make(map[string][]domain.Message),
	}
}

func (m *memoryDiscoveryStore) SaveProfileEmbedding(_ context.Context, _, _ string) error { return nil }
func (m *memoryDiscoveryStore) SaveProjectEmbedding(_ context.Context, _, _ string) error { return nil }

func (m *memoryDiscoveryStore) ListBuilders(_ context.Context, filter domain.BuilderFilter, queryVectorLiteral string) ([]domain.BuilderCard, error) {
	out := make([]domain.BuilderCard, 0)
	for id, u := range m.auth.usersByID {
		p := m.auth.profiles[id]
		if filter.Availability != "" && string(p.Availability) != filter.Availability {
			continue
		}
		score := 0
		if queryVectorLiteral != "" {
			score = 88
		}
		out = append(out, domain.BuilderCard{
			UserID:          u.ID,
			Username:        u.Username,
			DisplayName:     p.DisplayName,
			Headline:        p.Headline,
			Availability:    p.Availability,
			Skills:          p.Skills,
			MatchScore:      score,
			CreatedAt:       u.CreatedAt,
		})
	}
	return out, nil
}

func (m *memoryDiscoveryStore) ListStartups(_ context.Context, _ domain.StartupFilter, _, queryVectorLiteral string) ([]domain.StartupCard, error) {
	out := make([]domain.StartupCard, 0)
	for _, p := range m.projects.projects {
		if !p.LookingForCofounder && len(p.OpenRoles) == 0 {
			continue
		}
		score := 0
		if queryVectorLiteral != "" {
			score = 91
		}
		out = append(out, domain.StartupCard{Project: *p, MatchScore: score})
	}
	return out, nil
}

func (m *memoryDiscoveryStore) CreateConnectionRequest(_ context.Context, in repository.CreateConnectionInput) (*domain.ConnectionRequest, error) {
	rec, ok := m.auth.usersByUsername[strings.ToLower(in.RecipientUsername)]
	if !ok {
		return nil, repository.ErrNotFound
	}
	snd := m.auth.usersByID[in.SenderID]
	m.seq++
	id := fmt.Sprintf("conn-%d", m.seq)
	now := time.Now().UTC()
	cr := &domain.ConnectionRequest{
		ID: id,
		Sender: domain.Participant{
			UserID:      snd.ID,
			Username:    snd.Username,
			DisplayName: m.auth.profiles[snd.ID].DisplayName,
		},
		Recipient: domain.Participant{
			UserID:      rec.ID,
			Username:    rec.Username,
			DisplayName: m.auth.profiles[rec.ID].DisplayName,
		},
		RoleTitle: in.RoleTitle,
		Pitch:     in.Pitch,
		Status:    domain.ConnectionPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	m.conns[id] = cr
	return cr, nil
}

func (m *memoryDiscoveryStore) ListConnectionRequests(_ context.Context, userID string) ([]domain.ConnectionRequest, []domain.ConnectionRequest, error) {
	inc := make([]domain.ConnectionRequest, 0)
	out := make([]domain.ConnectionRequest, 0)
	for _, c := range m.conns {
		if c.Recipient.UserID == userID {
			inc = append(inc, *c)
		}
		if c.Sender.UserID == userID {
			out = append(out, *c)
		}
	}
	return inc, out, nil
}

func (m *memoryDiscoveryStore) RespondConnectionRequest(ctx context.Context, requestID, recipientID string, accept bool) (*domain.ConnectionRequest, *domain.ConversationSummary, error) {
	cr, ok := m.conns[requestID]
	if !ok || cr.Recipient.UserID != recipientID || cr.Status != domain.ConnectionPending {
		return nil, nil, repository.ErrNotFound
	}
	if !accept {
		cr.Status = domain.ConnectionDeclined
		return cr, nil, nil
	}
	cr.Status = domain.ConnectionAccepted
	conv, err := m.GetOrCreateConversationByUsername(ctx, recipientID, cr.Sender.Username, cr.ProjectSlug)
	if err != nil {
		return nil, nil, err
	}
	_, _, _ = m.SendMessage(ctx, conv.ID, cr.Sender.UserID, cr.Pitch)
	return cr, conv, nil
}

func (m *memoryDiscoveryStore) GetOrCreateConversationByUsername(_ context.Context, userID, peerUsername, _ string) (*domain.ConversationSummary, error) {
	peer, ok := m.auth.usersByUsername[strings.ToLower(peerUsername)]
	if !ok {
		return nil, repository.ErrNotFound
	}
	a, b := userID, peer.ID
	if a > b {
		a, b = b, a
	}
	key := a + "|" + b
	if cid, exists := m.convPair[key]; exists {
		c := *m.convs[cid]
		return &c, nil
	}
	m.seq++
	cid := fmt.Sprintf("conv-%d", m.seq)
	m.convPair[key] = cid
	m.convMemb[cid] = [2]string{a, b}
	c := &domain.ConversationSummary{
		ID: cid,
		Peer: domain.Participant{
			UserID:      peer.ID,
			Username:    peer.Username,
			DisplayName: m.auth.profiles[peer.ID].DisplayName,
		},
		UpdatedAt: time.Now().UTC(),
	}
	m.convs[cid] = c
	return c, nil
}

func (m *memoryDiscoveryStore) ListConversations(_ context.Context, userID string) ([]domain.ConversationSummary, error) {
	out := make([]domain.ConversationSummary, 0)
	for cid, pair := range m.convMemb {
		if pair[0] != userID && pair[1] != userID {
			continue
		}
		peerID := pair[0]
		if pair[0] == userID {
			peerID = pair[1]
		}
		peer := m.auth.usersByID[peerID]
		item := domain.ConversationSummary{
			ID: cid,
			Peer: domain.Participant{
				UserID:      peer.ID,
				Username:    peer.Username,
				DisplayName: m.auth.profiles[peer.ID].DisplayName,
			},
			UpdatedAt: time.Now().UTC(),
		}
		if list := m.msgs[cid]; len(list) > 0 {
			item.LastMessage = list[len(list)-1].Body
		}
		out = append(out, item)
	}
	return out, nil
}

func (m *memoryDiscoveryStore) ListMessages(_ context.Context, conversationID, userID string) ([]domain.Message, error) {
	pair, ok := m.convMemb[conversationID]
	if !ok || (pair[0] != userID && pair[1] != userID) {
		return nil, repository.ErrNotFound
	}
	return m.msgs[conversationID], nil
}

func (m *memoryDiscoveryStore) SendMessage(_ context.Context, conversationID, senderID, body string) (*domain.Message, string, error) {
	pair, ok := m.convMemb[conversationID]
	if !ok || (pair[0] != senderID && pair[1] != senderID) {
		return nil, "", repository.ErrNotFound
	}
	peerID := pair[0]
	if pair[0] == senderID {
		peerID = pair[1]
	}
	m.seq++
	snd := m.auth.usersByID[senderID]
	msg := domain.Message{
		ID:             fmt.Sprintf("msg-%d", m.seq),
		ConversationID: conversationID,
		Sender: domain.Participant{
			UserID:      snd.ID,
			Username:    snd.Username,
			DisplayName: m.auth.profiles[snd.ID].DisplayName,
		},
		Body:      body,
		CreatedAt: time.Now().UTC(),
	}
	m.msgs[conversationID] = append(m.msgs[conversationID], msg)
	return &msg, peerID, nil
}

func TestDiscoveryConnectionsAndLiveSSEMessaging(t *testing.T) {
	const token = "test-ai-token"
	aiStub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(ai.EmbedResponse{
			Embeddings: [][]float32{{0.1, 0.2, 0.3}},
			Dimensions: 3,
			Provider:   "mock",
		})
	}))
	defer aiStub.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	authStore := newMemoryAuthStore()
	projStore := newMemoryProjectStore(authStore)
	discStore := newMemoryDiscoveryStore(authStore, projStore)
	aiClient := ai.NewClient(aiStub.URL, token)

	srv := New(config.Config{AppOrigin: "http://localhost:5173"}, logger, nil, nil, aiClient, authStore, nil, projStore, discStore, nil)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	register := func(email, username, name string) *http.Cookie {
		resp, err := http.Post(ts.URL+"/api/v1/auth/register", "application/json",
			bytes.NewBufferString(fmt.Sprintf(`{"email":%q,"username":%q,"display_name":%q,"password":"strong-password-123"}`, email, username, name)))
		if err != nil || resp.StatusCode != http.StatusCreated {
			t.Fatalf("register %s failed: err=%v status=%d", username, err, resp.StatusCode)
		}
		defer resp.Body.Close()
		for _, c := range resp.Cookies() {
			if c.Name == auth.SessionCookieName {
				return c
			}
		}
		t.Fatal("missing session cookie")
		return nil
	}

	aliceCookie := register("alice@devhub.io", "alice", "Alice Founder")
	bobCookie := register("bob@devhub.io", "bob", "Bob Systems")

	// 1. Semantic builders search
	resp, err := http.Get(ts.URL + "/api/v1/builders?q=Go+systems+cofounder")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("builders search failed: %v", err)
	}
	var bOut struct {
		Builders     []domain.BuilderCard `json:"builders"`
		SemanticUsed bool                 `json:"semantic_used"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&bOut)
	resp.Body.Close()
	if !bOut.SemanticUsed || len(bOut.Builders) != 2 {
		t.Fatalf("expected semantic builders search with 2 users, got %+v", bOut)
	}

	// 2. Alice sends co-founder intro request to Bob
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/connections",
		bytes.NewBufferString(`{"recipient_username":"bob","role_title":"Technical Co-Founder","pitch":"Let us build an AI devtool startup together!"}`))
	req.AddCookie(aliceCookie)
	req.Header.Set("Content-Type", "application/json")
	cResp, err := http.DefaultClient.Do(req)
	if err != nil || cResp.StatusCode != http.StatusCreated {
		t.Fatalf("create connection failed: err=%v", err)
	}
	var cOut struct {
		Connection domain.ConnectionRequest `json:"connection"`
	}
	_ = json.NewDecoder(cResp.Body).Decode(&cOut)
	cResp.Body.Close()

	// 3. Bob accepts -> auto-creates conversation
	accReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/connections/"+cOut.Connection.ID+"/respond",
		bytes.NewBufferString(`{"action":"accept"}`))
	accReq.AddCookie(bobCookie)
	accReq.Header.Set("Content-Type", "application/json")
	accResp, err := http.DefaultClient.Do(accReq)
	if err != nil || accResp.StatusCode != http.StatusOK {
		t.Fatalf("accept connection failed: err=%v status=%d", err, accResp.StatusCode)
	}
	var accOut struct {
		Conversation *domain.ConversationSummary `json:"conversation"`
	}
	_ = json.NewDecoder(accResp.Body).Decode(&accOut)
	accResp.Body.Close()
	if accOut.Conversation == nil || accOut.Conversation.ID == "" {
		t.Fatal("expected conversation to be created on accept")
	}

	// 4. Bob opens live SSE stream, Alice sends a message, Bob receives SSE event!
	sseCtx, cancelSSE := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelSSE()
	sseReq, _ := http.NewRequestWithContext(sseCtx, http.MethodGet, ts.URL+"/api/v1/messages/stream", nil)
	sseReq.AddCookie(bobCookie)
	sseResp, err := http.DefaultClient.Do(sseReq)
	if err != nil || sseResp.StatusCode != http.StatusOK {
		t.Fatalf("SSE stream connect failed: err=%v", err)
	}
	defer sseResp.Body.Close()

	reader := bufio.NewReader(sseResp.Body)
	// Read initial "event: ready" + "data: ..." + blank line
	for i := 0; i < 3; i++ {
		if _, err := reader.ReadString('\n'); err != nil {
			t.Fatalf("read SSE ready failed: %v", err)
		}
	}

	// Alice sends a live DM
	msgReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/messages/conversations/"+accOut.Conversation.ID,
		bytes.NewBufferString(`{"body":"Hey Bob! Ready to ship our MVP?"}`))
	msgReq.AddCookie(aliceCookie)
	msgReq.Header.Set("Content-Type", "application/json")
	msgResp, err := http.DefaultClient.Do(msgReq)
	if err != nil || msgResp.StatusCode != http.StatusCreated {
		t.Fatalf("send message failed: err=%v status=%d", err, msgResp.StatusCode)
	}
	msgResp.Body.Close()

	// Bob receives the live SSE message line
	line, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read live SSE event failed: %v", err)
	}
	if !strings.Contains(line, "Ready to ship our MVP?") {
		t.Fatalf("expected live SSE message payload, got %q", line)
	}
}
