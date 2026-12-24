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
	"testing"
	"time"

	"github.com/devhub/software-engineer-hub/apps/api/internal/ai"
	"github.com/devhub/software-engineer-hub/apps/api/internal/auth"
	"github.com/devhub/software-engineer-hub/apps/api/internal/config"
	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/devhub/software-engineer-hub/apps/api/internal/repository"
)

type memoryCVStore struct {
	items map[string]*domain.CV
	seq   int
}

func newMemoryCVStore() *memoryCVStore {
	return &memoryCVStore{items: make(map[string]*domain.CV)}
}

func (m *memoryCVStore) ListByUser(_ context.Context, userID string) ([]domain.CV, error) {
	out := make([]domain.CV, 0)
	for _, cv := range m.items {
		if cv.UserID == userID {
			out = append(out, *cv)
		}
	}
	return out, nil
}

func (m *memoryCVStore) GetByIDForUser(_ context.Context, cvID, userID string) (*domain.CV, error) {
	cv, ok := m.items[cvID]
	if !ok || cv.UserID != userID {
		return nil, repository.ErrNotFound
	}
	copyCV := *cv
	return &copyCV, nil
}

func (m *memoryCVStore) GetPublicBySlug(_ context.Context, slug string) (*domain.CV, error) {
	for _, cv := range m.items {
		if cv.ShareSlug == slug && cv.IsPublic {
			copyCV := *cv
			return &copyCV, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (m *memoryCVStore) ListPublicByUsername(_ context.Context, username string) ([]domain.CV, error) {
	out := make([]domain.CV, 0)
	for _, cv := range m.items {
		if cv.AuthorUsername == username && cv.IsPublic {
			out = append(out, *cv)
		}
	}
	return out, nil
}

func (m *memoryCVStore) Create(_ context.Context, in repository.CreateCVInput) (*domain.CV, error) {
	m.seq++
	id := fmt.Sprintf("cv-%d", m.seq)
	now := time.Now().UTC()
	cv := &domain.CV{
		ID:        id,
		UserID:    in.UserID,
		Title:     in.Title,
		ShareSlug: in.ShareSlug,
		Template:  in.Template,
		IsPublic:  in.IsPublic,
		Content:   in.Content,
		CreatedAt: now,
		UpdatedAt: now,
	}
	m.items[id] = cv
	copyCV := *cv
	return &copyCV, nil
}

func (m *memoryCVStore) Update(_ context.Context, in repository.UpdateCVInput) (*domain.CV, error) {
	cv, ok := m.items[in.ID]
	if !ok || cv.UserID != in.UserID {
		return nil, repository.ErrNotFound
	}
	cv.Title = in.Title
	cv.Template = in.Template
	cv.IsPublic = in.IsPublic
	cv.Content = in.Content
	cv.UpdatedAt = time.Now().UTC()
	copyCV := *cv
	return &copyCV, nil
}

func (m *memoryCVStore) Delete(_ context.Context, cvID, userID string) error {
	cv, ok := m.items[cvID]
	if !ok || cv.UserID != userID {
		return repository.ErrNotFound
	}
	delete(m.items, cvID)
	return nil
}

func TestCVBuilderAndAIWorkflows(t *testing.T) {
	// Stub Python AI service verifying internal token
	const internalToken = "test-internal-token"
	aiStub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Internal-Token") != internalToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/internal/cv/enhance-bullet":
			_ = json.NewEncoder(w).Encode(ai.EnhanceBulletResponse{
				Critique: "Add latency metrics.",
				Variants: []ai.BulletVariant{
					{Style: "Impact & Metrics", Text: "Cut API p99 latency by 45% in Go.", Rationale: "Quantified."},
				},
				Provider: "mock",
			})
		case "/internal/cv/tailor":
			_ = json.NewEncoder(w).Encode(ai.TailorCVResponse{
				MatchScore:      84,
				MatchedSkills:   []string{"Go", "PostgreSQL"},
				MissingSkills:   []string{"Kubernetes"},
				TailoredSummary: "Distributed systems Go engineer.",
				BulletSuggestions: []ai.TailorBulletSuggestion{
					{Company: "Acme", Original: "Built APIs", Suggested: "Built 50k RPS Go APIs", Reason: "Scale"},
				},
				Advice:   []string{"Highlight Go microservices."},
				Provider: "mock",
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer aiStub.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	authStore := newMemoryAuthStore()
	cvStore := newMemoryCVStore()
	aiClient := ai.NewClient(aiStub.URL, internalToken)
	srv := New(config.Config{AppOrigin: "http://localhost:5173"}, logger, nil, nil, aiClient, authStore, cvStore, nil, nil, nil)

	// Register and capture session cookie
	regReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(`{"email":"linus@devhub.io","username":"linus","display_name":"Linus T","password":"strong-password-123"}`))
	regRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(regRec, regReq)
	if regRec.Code != http.StatusCreated {
		t.Fatalf("register failed: %d %s", regRec.Code, regRec.Body.String())
	}
	var sessionCookie *http.Cookie
	for _, c := range regRec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			sessionCookie = c
		}
	}

	// 1. Create CV
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/cvs", bytes.NewBufferString(`{"title":"Systems Engineer CV","template":"modern","is_public":true}`))
	createReq.AddCookie(sessionCookie)
	createRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create CV failed: %d %s", createRec.Code, createRec.Body.String())
	}

	var createOut struct {
		CV domain.CV `json:"cv"`
	}
	if err := json.NewDecoder(createRec.Body).Decode(&createOut); err != nil {
		t.Fatalf("decode create CV: %v", err)
	}
	if createOut.CV.ShareSlug == "" || createOut.CV.Content.FullName != "Linus T" {
		t.Fatalf("unexpected created CV: %+v", createOut.CV)
	}

	// 2. Public CV accessible by slug
	pubReq := httptest.NewRequest(http.MethodGet, "/api/v1/cvs/public/"+createOut.CV.ShareSlug, nil)
	pubRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(pubRec, pubReq)
	if pubRec.Code != http.StatusOK {
		t.Fatalf("public CV lookup failed: %d %s", pubRec.Code, pubRec.Body.String())
	}

	// 3. AI Enhance Bullet proxy
	enhReq := httptest.NewRequest(http.MethodPost, "/api/v1/cvs/"+createOut.CV.ID+"/ai/enhance-bullet", bytes.NewBufferString(`{"bullet":"Worked on kernel scheduler","role":"Principal Engineer","tech_stack":["C","Go"]}`))
	enhReq.AddCookie(sessionCookie)
	enhRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(enhRec, enhReq)
	if enhRec.Code != http.StatusOK {
		t.Fatalf("enhance bullet failed: %d %s", enhRec.Code, enhRec.Body.String())
	}

	// 4. AI Tailor CV proxy
	tailorReq := httptest.NewRequest(http.MethodPost, "/api/v1/cvs/"+createOut.CV.ID+"/ai/tailor", bytes.NewBufferString(`{"target_role":"Staff Backend","job_description":"We are hiring a Staff Go and PostgreSQL engineer who loves distributed systems."}`))
	tailorReq.AddCookie(sessionCookie)
	tailorRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(tailorRec, tailorReq)
	if tailorRec.Code != http.StatusOK {
		t.Fatalf("tailor CV failed: %d %s", tailorRec.Code, tailorRec.Body.String())
	}
}
