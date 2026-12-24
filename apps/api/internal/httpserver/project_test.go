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

	"github.com/devhub/software-engineer-hub/apps/api/internal/auth"
	"github.com/devhub/software-engineer-hub/apps/api/internal/config"
	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/devhub/software-engineer-hub/apps/api/internal/repository"
)

type memoryProjectStore struct {
	auth      *memoryAuthStore
	projects  map[string]*domain.Project
	upvotes   map[string]map[string]bool
	bookmarks map[string]map[string]bool
	comments  map[string][]domain.ProjectComment
	seq       int
}

func newMemoryProjectStore(authStore *memoryAuthStore) *memoryProjectStore {
	return &memoryProjectStore{
		auth:      authStore,
		projects:  make(map[string]*domain.Project),
		upvotes:   make(map[string]map[string]bool),
		bookmarks: make(map[string]map[string]bool),
		comments:  make(map[string][]domain.ProjectComment),
	}
}

func (m *memoryProjectStore) ListFeed(_ context.Context, filter domain.FeedFilter, viewerUserID string) ([]domain.Project, error) {
	out := make([]domain.Project, 0)
	for _, p := range m.projects {
		if filter.Sort == "cofounders" && !p.LookingForCofounder && len(p.OpenRoles) == 0 {
			continue
		}
		if filter.Tag != "" {
			matched := false
			for _, t := range p.TechStack {
				if strings.EqualFold(t, filter.Tag) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		if filter.BookmarkedOnly && !m.bookmarks[p.Slug][viewerUserID] {
			continue
		}
		cp := *p
		cp.HasUpvoted = m.upvotes[p.Slug][viewerUserID]
		cp.HasBookmarked = m.bookmarks[p.Slug][viewerUserID]
		out = append(out, cp)
	}
	return out, nil
}

func (m *memoryProjectStore) GetBySlug(_ context.Context, slug, viewerUserID string) (*domain.Project, error) {
	p, ok := m.projects[slug]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *p
	cp.HasUpvoted = m.upvotes[slug][viewerUserID]
	cp.HasBookmarked = m.bookmarks[slug][viewerUserID]
	return &cp, nil
}

func (m *memoryProjectStore) Create(_ context.Context, in repository.CreateProjectInput) (*domain.Project, error) {
	m.seq++
	u := m.auth.usersByID[in.UserID]
	prof := m.auth.profiles[in.UserID]
	now := time.Now().UTC()
	p := &domain.Project{
		ID:                  fmt.Sprintf("proj-%d", m.seq),
		Slug:                in.Slug,
		Title:               in.Title,
		Tagline:             in.Tagline,
		Description:         in.Description,
		Stage:               in.Stage,
		LookingForCofounder: in.LookingForCofounder,
		TechStack:           in.TechStack,
		OpenRoles:           in.OpenRoles,
		RepoURL:             in.RepoURL,
		DemoURL:             in.DemoURL,
		CoverImageURL:       in.CoverImageURL,
		Author: domain.ProjectAuthor{
			UserID:      u.ID,
			Username:    u.Username,
			DisplayName: prof.DisplayName,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	m.projects[in.Slug] = p
	m.upvotes[in.Slug] = make(map[string]bool)
	m.bookmarks[in.Slug] = make(map[string]bool)
	cp := *p
	return &cp, nil
}

func (m *memoryProjectStore) Update(_ context.Context, in repository.UpdateProjectInput) (*domain.Project, error) {
	p, ok := m.projects[in.Slug]
	if !ok || p.Author.UserID != in.UserID {
		return nil, repository.ErrNotFound
	}
	p.Title = in.Title
	p.Tagline = in.Tagline
	p.Description = in.Description
	p.Stage = in.Stage
	p.LookingForCofounder = in.LookingForCofounder
	p.TechStack = in.TechStack
	p.OpenRoles = in.OpenRoles
	cp := *p
	return &cp, nil
}

func (m *memoryProjectStore) Delete(_ context.Context, slug, userID string) error {
	p, ok := m.projects[slug]
	if !ok || p.Author.UserID != userID {
		return repository.ErrNotFound
	}
	delete(m.projects, slug)
	return nil
}

func (m *memoryProjectStore) ToggleUpvote(_ context.Context, slug, userID string) (*repository.ToggleResult, error) {
	p, ok := m.projects[slug]
	if !ok {
		return nil, repository.ErrNotFound
	}
	if m.upvotes[slug][userID] {
		delete(m.upvotes[slug], userID)
		p.UpvotesCount--
		return &repository.ToggleResult{Active: false, Count: p.UpvotesCount}, nil
	}
	m.upvotes[slug][userID] = true
	p.UpvotesCount++
	return &repository.ToggleResult{Active: true, Count: p.UpvotesCount}, nil
}

func (m *memoryProjectStore) ToggleBookmark(_ context.Context, slug, userID string) (*repository.ToggleResult, error) {
	if _, ok := m.projects[slug]; !ok {
		return nil, repository.ErrNotFound
	}
	if m.bookmarks[slug][userID] {
		delete(m.bookmarks[slug], userID)
		return &repository.ToggleResult{Active: false}, nil
	}
	m.bookmarks[slug][userID] = true
	return &repository.ToggleResult{Active: true}, nil
}

func (m *memoryProjectStore) ListComments(_ context.Context, slug string) ([]domain.ProjectComment, error) {
	return m.comments[slug], nil
}

func (m *memoryProjectStore) CreateComment(_ context.Context, slug, userID string, parentID *string, body string) (*domain.ProjectComment, error) {
	p, ok := m.projects[slug]
	if !ok {
		return nil, repository.ErrNotFound
	}
	m.seq++
	u := m.auth.usersByID[userID]
	prof := m.auth.profiles[userID]
	c := domain.ProjectComment{
		ID:        fmt.Sprintf("cmt-%d", m.seq),
		ProjectID: p.ID,
		ParentID:  parentID,
		Body:      body,
		Author: domain.ProjectAuthor{
			UserID:      u.ID,
			Username:    u.Username,
			DisplayName: prof.DisplayName,
		},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	m.comments[slug] = append(m.comments[slug], c)
	p.CommentsCount++
	return &c, nil
}

func (m *memoryProjectStore) DeleteComment(_ context.Context, slug, commentID, userID string) error {
	p, ok := m.projects[slug]
	if !ok {
		return repository.ErrNotFound
	}
	list := m.comments[slug]
	for i, c := range list {
		if c.ID == commentID && c.Author.UserID == userID {
			m.comments[slug] = append(list[:i], list[i+1:]...)
			p.CommentsCount = len(m.comments[slug])
			return nil
		}
	}
	return repository.ErrNotFound
}

func TestProjectFeedUpvotesBookmarksAndComments(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	authStore := newMemoryAuthStore()
	projectStore := newMemoryProjectStore(authStore)
	srv := New(config.Config{AppOrigin: "http://localhost:5173"}, logger, nil, nil, nil, authStore, nil, projectStore, nil, nil)

	// Register maker
	regReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(`{"email":"maker@devhub.io","username":"maker","display_name":"Alex Maker","password":"strong-password-123"}`))
	regRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(regRec, regReq)
	var cookie *http.Cookie
	for _, c := range regRec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			cookie = c
		}
	}

	// 1. Publish project looking for co-founder
	createBody := `{
		"title": "VectorTrace",
		"tagline": "Open-source distributed profiler for Go & Rust AI agents",
		"description": "Built to trace LangGraph latency alongside Go RPC spans.",
		"stage": "building",
		"looking_for_cofounder": true,
		"tech_stack": ["Go", "SvelteKit", "LangGraph"],
		"open_roles": ["Co-Founder", "Frontend Lead"],
		"repo_url": "https://github.com/maker/vectortrace"
	}`
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewBufferString(createBody))
	createReq.AddCookie(cookie)
	createRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create project failed: %d %s", createRec.Code, createRec.Body.String())
	}

	var createOut struct {
		Project domain.Project `json:"project"`
	}
	if err := json.NewDecoder(createRec.Body).Decode(&createOut); err != nil {
		t.Fatalf("decode project: %v", err)
	}
	slug := createOut.Project.Slug

	// 2. Toggle upvote & bookmark
	upReq := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+slug+"/upvote", nil)
	upReq.AddCookie(cookie)
	upRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(upRec, upReq)
	if upRec.Code != http.StatusOK {
		t.Fatalf("upvote failed: %d", upRec.Code)
	}

	bmReq := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+slug+"/bookmark", nil)
	bmReq.AddCookie(cookie)
	bmRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(bmRec, bmReq)
	if bmRec.Code != http.StatusOK {
		t.Fatalf("bookmark failed: %d", bmRec.Code)
	}

	// 3. Feed filtering (cofounders + tag=Go + bookmarked=true)
	feedReq := httptest.NewRequest(http.MethodGet, "/api/v1/feed?sort=cofounders&tag=go&bookmarked=true", nil)
	feedReq.AddCookie(cookie)
	feedRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(feedRec, feedReq)
	if feedRec.Code != http.StatusOK {
		t.Fatalf("feed failed: %d %s", feedRec.Code, feedRec.Body.String())
	}
	var feedOut struct {
		Projects []domain.Project `json:"projects"`
	}
	_ = json.NewDecoder(feedRec.Body).Decode(&feedOut)
	if len(feedOut.Projects) != 1 || !feedOut.Projects[0].HasUpvoted || !feedOut.Projects[0].HasBookmarked {
		t.Fatalf("unexpected feed result: %+v", feedOut.Projects)
	}

	// 4. Threaded comment (top-level + reply)
	c1Req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+slug+"/comments", bytes.NewBufferString(`{"body":"Love the Go + LangGraph tracing idea!"}`))
	c1Req.AddCookie(cookie)
	c1Rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(c1Rec, c1Req)
	if c1Rec.Code != http.StatusCreated {
		t.Fatalf("create comment failed: %d %s", c1Rec.Code, c1Rec.Body.String())
	}
	var c1Out struct {
		Comment domain.ProjectComment `json:"comment"`
	}
	_ = json.NewDecoder(c1Rec.Body).Decode(&c1Out)

	replyBody := fmt.Sprintf(`{"parent_id":%q,"body":"Thanks! Would love a Frontend co-founder to help."}`, c1Out.Comment.ID)
	c2Req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+slug+"/comments", bytes.NewBufferString(replyBody))
	c2Req.AddCookie(cookie)
	c2Rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(c2Rec, c2Req)
	if c2Rec.Code != http.StatusCreated {
		t.Fatalf("create reply failed: %d %s", c2Rec.Code, c2Rec.Body.String())
	}

	// 5. Project detail returns project + 2 comments
	getReq := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+slug, nil)
	getRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get project failed: %d", getRec.Code)
	}
	var detail struct {
		Project  domain.Project          `json:"project"`
		Comments []domain.ProjectComment `json:"comments"`
	}
	_ = json.NewDecoder(getRec.Body).Decode(&detail)
	if detail.Project.CommentsCount != 2 || len(detail.Comments) != 2 || detail.Comments[1].ParentID == nil {
		t.Fatalf("unexpected project detail: %+v", detail)
	}
}
