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
		ID:             id,
		UserID:         in.UserID,
		ParentCVID:     in.ParentCVID,
		Title:          in.Title,
		ShareSlug:      in.ShareSlug,
		Template:       in.Template,
		IsPublic:       in.IsPublic,
		TargetCompany:  in.TargetCompany,
		TargetRole:     in.TargetRole,
		JobURL:         in.JobURL,
		JobDescription: in.JobDescription,
		MatchScore:     in.MatchScore,
		TailorSummary:  in.TailorSummary,
		Content:        in.Content,
		CreatedAt:      now,
		UpdatedAt:      now,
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
		case "/internal/cv/fetch-job":
			_ = json.NewEncoder(w).Encode(ai.FetchJobResponse{
				OK:          true,
				URL:         "https://boards.greenhouse.io/stripe/jobs/123",
				Company:     "Stripe",
				Role:        "Staff Go Engineer",
				Description: "Build ultra-reliable Go payments infrastructure backed by PostgreSQL and distributed ledgers.",
				Source:      "jsonld",
			})
		case "/internal/cv/assist":
			_ = json.NewEncoder(w).Encode(ai.AssistCVResponse{
				CV: domain.CVContent{
					FullName: "Linus T",
					Title:    "Staff Go Engineer",
					Summary:  "Systems and distributed Go engineer.",
					Skills:   []string{"Go", "PostgreSQL", "Linux"},
				},
				SuggestedTitle: "Staff Go Master CV",
				ChangesSummary: []string{"Generated complete CV from prompt."},
				Provider:       "mock",
			})
		case "/internal/cv/generate-tailored":
			_ = json.NewEncoder(w).Encode(ai.GenerateTailoredCVResponse{
				CV: domain.CVContent{
					FullName: "Linus T",
					Title:    "Staff Go Engineer",
					Summary:  "Tailored for Stripe payments reliability.",
					Skills:   []string{"Go", "PostgreSQL"},
				},
				SuggestedTitle: "Staff Go Engineer @ Stripe",
				TargetCompany:  "Stripe",
				TargetRole:     "Staff Go Engineer",
				MatchScore:     91,
				MatchedSkills:  []string{"Go", "PostgreSQL"},
				MissingSkills:  []string{"Ruby"},
				KeyChanges:     []string{"Tailored summary for Stripe"},
				Advice:         []string{"Quantify throughput"},
				CoverPitch:     "Excited to join Stripe Payments.",
				Provider:       "mock",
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

	// 5. AI Generate Master CV from prompt
	genReq := httptest.NewRequest(http.MethodPost, "/api/v1/cvs/ai/generate", bytes.NewBufferString(`{"instruction":"Create a Staff Go & PostgreSQL backend CV from my background","use_profile":true}`))
	genReq.AddCookie(sessionCookie)
	genRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(genRec, genReq)
	if genRec.Code != http.StatusCreated {
		t.Fatalf("generate AI CV failed: %d %s", genRec.Code, genRec.Body.String())
	}

	// 6. AI Assist existing CV
	assistReq := httptest.NewRequest(http.MethodPost, "/api/v1/cvs/"+createOut.CV.ID+"/ai/assist", bytes.NewBufferString(`{"instruction":"Polish my executive summary for distributed systems roles"}`))
	assistReq.AddCookie(sessionCookie)
	assistRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(assistRec, assistReq)
	if assistRec.Code != http.StatusOK {
		t.Fatalf("assist CV failed: %d %s", assistRec.Code, assistRec.Body.String())
	}

	// 7. Fetch Job Posting URL + Create Personalized Job-Tailored CV
	fetchReq := httptest.NewRequest(http.MethodPost, "/api/v1/cvs/ai/fetch-job", bytes.NewBufferString(`{"url":"https://boards.greenhouse.io/stripe/jobs/123"}`))
	fetchReq.AddCookie(sessionCookie)
	fetchRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(fetchRec, fetchReq)
	if fetchRec.Code != http.StatusOK {
		t.Fatalf("fetch job failed: %d %s", fetchRec.Code, fetchRec.Body.String())
	}

	jobTailorReq := httptest.NewRequest(http.MethodPost, "/api/v1/cvs/"+createOut.CV.ID+"/ai/create-tailored", bytes.NewBufferString(`{"job_url":"https://boards.greenhouse.io/stripe/jobs/123","instructions":"Highlight Go payments reliability"}`))
	jobTailorReq.AddCookie(sessionCookie)
	jobTailorRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(jobTailorRec, jobTailorReq)
	if jobTailorRec.Code != http.StatusCreated {
		t.Fatalf("create tailored CV failed: %d %s", jobTailorRec.Code, jobTailorRec.Body.String())
	}
	var tailoredOut struct {
		CV domain.CV `json:"cv"`
	}
	if err := json.NewDecoder(jobTailorRec.Body).Decode(&tailoredOut); err != nil {
		t.Fatalf("decode tailored CV: %v", err)
	}
	if tailoredOut.CV.ParentCVID == nil || *tailoredOut.CV.ParentCVID != createOut.CV.ID {
		t.Fatalf("expected parent_cv_id=%s, got %+v", createOut.CV.ID, tailoredOut.CV.ParentCVID)
	}
	if tailoredOut.CV.TargetCompany != "Stripe" || tailoredOut.CV.MatchScore == nil || *tailoredOut.CV.MatchScore != 91 {
		t.Fatalf("unexpected tailored CV metadata: %+v", tailoredOut.CV)
	}
}
