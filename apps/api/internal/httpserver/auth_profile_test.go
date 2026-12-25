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

type memoryAuthStore struct {
	usersByID       map[string]*domain.User
	usersByEmail    map[string]*domain.User
	usersByUsername map[string]*domain.User
	profiles        map[string]*domain.Profile
	sessions        map[string]string // tokenHash -> userID
	seq             int
}

func newMemoryAuthStore() *memoryAuthStore {
	return &memoryAuthStore{
		usersByID:       make(map[string]*domain.User),
		usersByEmail:    make(map[string]*domain.User),
		usersByUsername: make(map[string]*domain.User),
		profiles:        make(map[string]*domain.Profile),
		sessions:        make(map[string]string),
	}
}

func (m *memoryAuthStore) CreateUserWithProfile(_ context.Context, email, username, displayName, passwordHash string, roleDomain domain.RoleDomain, initialSkills []string) (*domain.AuthenticatedUser, error) {
	email = strings.ToLower(email)
	username = strings.ToLower(username)
	if _, ok := m.usersByEmail[email]; ok {
		return nil, repository.ErrAlreadyExists
	}
	if _, ok := m.usersByUsername[username]; ok {
		return nil, repository.ErrAlreadyExists
	}

	m.seq++
	id := fmt.Sprintf("user-%d", m.seq)
	now := time.Now().UTC()
	hashCopy := passwordHash

	u := &domain.User{
		ID:           id,
		Email:        email,
		Username:     username,
		PasswordHash: &hashCopy,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	skills := initialSkills
	if skills == nil {
		skills = []string{}
	}
	p := &domain.Profile{
		UserID:       id,
		DisplayName:  displayName,
		RoleDomain:   domain.NormalizeRoleDomain(string(roleDomain)),
		Availability: domain.AvailabilityOpenToSideProjects,
		Skills:       skills,
		UpdatedAt:    now,
	}
	m.usersByID[id] = u
	m.usersByEmail[email] = u
	m.usersByUsername[username] = u
	m.profiles[id] = p

	return &domain.AuthenticatedUser{
		ID:        u.ID,
		Email:     u.Email,
		Username:  u.Username,
		IsAdmin:   u.IsAdmin,
		CreatedAt: u.CreatedAt,
		Profile:   *p,
	}, nil
}

func (m *memoryAuthStore) EnsureAdminUser(ctx context.Context, email, username, displayName, passwordHash string) error {
	email = strings.ToLower(email)
	if u, ok := m.usersByEmail[email]; ok {
		u.IsAdmin = true
		hashCopy := passwordHash
		u.PasswordHash = &hashCopy
		return nil
	}
	created, err := m.CreateUserWithProfile(ctx, email, username, displayName, passwordHash, domain.RoleDomainEngineering, nil)
	if err != nil {
		return err
	}
	m.usersByID[created.ID].IsAdmin = true
	return nil
}

func (m *memoryAuthStore) GetUserCredentialsByEmail(_ context.Context, email string) (*domain.User, error) {
	u, ok := m.usersByEmail[strings.ToLower(email)]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return u, nil
}

func (m *memoryAuthStore) GetAuthenticatedUserByID(_ context.Context, userID string) (*domain.AuthenticatedUser, error) {
	u, ok := m.usersByID[userID]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return &domain.AuthenticatedUser{
		ID:        u.ID,
		Email:     u.Email,
		Username:  u.Username,
		IsAdmin:   u.IsAdmin,
		CreatedAt: u.CreatedAt,
		Profile:   *m.profiles[userID],
	}, nil
}

func (m *memoryAuthStore) CreateSession(_ context.Context, userID, tokenHash, _, _ string, _ time.Time) error {
	m.sessions[tokenHash] = userID
	return nil
}

func (m *memoryAuthStore) GetUserBySessionTokenHash(ctx context.Context, tokenHash string) (*domain.AuthenticatedUser, error) {
	userID, ok := m.sessions[tokenHash]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return m.GetAuthenticatedUserByID(ctx, userID)
}

func (m *memoryAuthStore) DeleteSessionByTokenHash(_ context.Context, tokenHash string) error {
	delete(m.sessions, tokenHash)
	return nil
}

func (m *memoryAuthStore) GetPublicProfileByUsername(_ context.Context, username string) (*domain.PublicProfile, error) {
	u, ok := m.usersByUsername[strings.ToLower(username)]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return &domain.PublicProfile{
		Username:  u.Username,
		CreatedAt: u.CreatedAt,
		Profile:   *m.profiles[u.ID],
	}, nil
}

func (m *memoryAuthStore) UpdateProfile(_ context.Context, userID string, in repository.UpdateProfileInput) (*domain.Profile, error) {
	p, ok := m.profiles[userID]
	if !ok {
		return nil, repository.ErrNotFound
	}
	p.DisplayName = in.DisplayName
	p.Headline = in.Headline
	p.Bio = in.Bio
	p.Location = in.Location
	p.AvatarURL = in.AvatarURL
	p.GitHubURL = in.GitHubURL
	p.LinkedInURL = in.LinkedInURL
	p.WebsiteURL = in.WebsiteURL
	p.Availability = in.Availability
	p.YearsExperience = in.YearsExperience
	p.Skills = in.Skills
	p.UpdatedAt = time.Now().UTC()
	return p, nil
}

func TestAuthAndProfileLifecycle(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	store := newMemoryAuthStore()
	srv := New(config.Config{AppOrigin: "http://localhost:5173"}, logger, nil, nil, nil, store, nil, nil, nil, nil)

	// 1. Register
	regBody := `{"email":"ada@devhub.io","username":"ada_dev","display_name":"Ada Lovelace","password":"strong-password-123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(regBody))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on register, got %d: %s", rec.Code, rec.Body.String())
	}

	var sessionCookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			sessionCookie = c
		}
	}
	if sessionCookie == nil || sessionCookie.Value == "" {
		t.Fatal("expected session cookie to be set on register")
	}

	// 2. GET /api/v1/auth/me with cookie
	meReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meReq.AddCookie(sessionCookie)
	meRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(meRec, meReq)
	if meRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /me, got %d: %s", meRec.Code, meRec.Body.String())
	}

	// 3. PATCH /api/v1/profile
	patchBody := `{
		"display_name": "Ada Lovelace",
		"headline": "Founding Systems Engineer · Go & AI",
		"bio": "Building developer tools and open-source compilers.",
		"location": "London / Remote",
		"github_url": "https://github.com/ada",
		"availability": "looking_for_cofounder",
		"years_experience": 7,
		"skills": ["Go", "SvelteKit", "go", "LangGraph"]
	}`
	patchReq := httptest.NewRequest(http.MethodPatch, "/api/v1/profile", bytes.NewBufferString(patchBody))
	patchReq.AddCookie(sessionCookie)
	patchRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(patchRec, patchReq)
	if patchRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on profile update, got %d: %s", patchRec.Code, patchRec.Body.String())
	}

	// 4. GET /api/v1/users/ada_dev (public profile, deduplicated skills)
	pubReq := httptest.NewRequest(http.MethodGet, "/api/v1/users/ada_dev", nil)
	pubRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(pubRec, pubReq)
	if pubRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on public profile, got %d: %s", pubRec.Code, pubRec.Body.String())
	}

	var pub domain.PublicProfile
	if err := json.NewDecoder(pubRec.Body).Decode(&pub); err != nil {
		t.Fatalf("decode public profile: %v", err)
	}
	if pub.Profile.Availability != domain.AvailabilityLookingForCofounder {
		t.Fatalf("expected looking_for_cofounder, got %q", pub.Profile.Availability)
	}
	if len(pub.Profile.Skills) != 3 {
		t.Fatalf("expected 3 deduplicated skills, got %v", pub.Profile.Skills)
	}

	// 5. Logout invalidates session
	logoutReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	logoutReq.AddCookie(sessionCookie)
	logoutRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on logout, got %d", logoutRec.Code)
	}

	meAfterLogout := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meAfterLogout.AddCookie(sessionCookie)
	meAfterRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(meAfterRec, meAfterLogout)
	if meAfterRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after logout, got %d", meAfterRec.Code)
	}

	// 6. Login succeeds with correct password
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"email":"ada@devhub.io","password":"strong-password-123"}`))
	loginRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d: %s", loginRec.Code, loginRec.Body.String())
	}
}
