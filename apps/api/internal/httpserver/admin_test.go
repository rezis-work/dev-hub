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

type memoryAdminStore struct {
	auth *memoryAuthStore
}

func (m *memoryAdminStore) ListUsers(_ context.Context, filter domain.AdminUsersFilter, defaultLimit int64) (*domain.AdminUsersPage, error) {
	rows := make([]domain.AdminUserRow, 0, len(m.auth.usersByID))
	for id, u := range m.auth.usersByID {
		p := m.auth.profiles[id]
		rows = append(rows, domain.AdminUserRow{
			ID:           u.ID,
			Email:        u.Email,
			Username:     u.Username,
			DisplayName:  p.DisplayName,
			RoleDomain:   p.RoleDomain,
			Availability: p.Availability,
			Skills:       p.Skills,
			IsAdmin:      u.IsAdmin,
			AITokenLimit: defaultLimit,
			CreatedAt:    u.CreatedAt,
		})
	}
	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 {
		limit = 15
	}
	return &domain.AdminUsersPage{
		Users:      rows,
		Stats:      domain.AdminPlatformStats{TotalUsers: len(rows)},
		Page:       page,
		Limit:      limit,
		TotalCount: len(rows),
		TotalPages: 1,
	}, nil
}

func (m *memoryAdminStore) SetUserAdmin(_ context.Context, userID string, isAdmin bool) error {
	u, ok := m.auth.usersByID[userID]
	if !ok {
		return repository.ErrNotFound
	}
	u.IsAdmin = isAdmin
	return nil
}

func (m *memoryAdminStore) DeleteUser(_ context.Context, userID string) error {
	u, ok := m.auth.usersByID[userID]
	if !ok {
		return repository.ErrNotFound
	}
	delete(m.auth.usersByID, userID)
	delete(m.auth.usersByEmail, u.Email)
	delete(m.auth.usersByUsername, u.Username)
	delete(m.auth.profiles, userID)
	return nil
}

func TestAdminUsersRBACAndListing(t *testing.T) {
	authStore := newMemoryAuthStore()
	adminStore := &memoryAdminStore{auth: authStore}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := New(
		config.Config{AppOrigin: "http://localhost:5173", AIFreePlanTokenLimit: 50000},
		logger, nil, nil, nil, authStore, nil, nil, nil, nil, adminStore,
	)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// Seed admin via EnsureAdminUser
	hash, _ := auth.HashPassword("admin-pass-123!")
	if err := authStore.EnsureAdminUser(context.Background(), "admin@devhub.test", "rezi_admin", "Rezi", hash); err != nil {
		t.Fatalf("seed admin failed: %v", err)
	}

	// Register regular user
	regResp, _ := http.Post(ts.URL+"/api/v1/auth/register", "application/json", bytes.NewBufferString(
		`{"email":"member@devhub.test","username":"member_dev","display_name":"Member Dev","password":"strong-password-123"}`,
	))
	defer regResp.Body.Close()
	var memberCookie *http.Cookie
	for _, c := range regResp.Cookies() {
		if c.Name == auth.SessionCookieName {
			memberCookie = c
		}
	}

	// Regular user is forbidden from /api/v1/admin/users
	forbReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/admin/users", nil)
	forbReq.AddCookie(memberCookie)
	forbResp, _ := http.DefaultClient.Do(forbReq)
	defer forbResp.Body.Close()
	if forbResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin, got %d", forbResp.StatusCode)
	}

	// Login as admin
	loginResp, _ := http.Post(ts.URL+"/api/v1/auth/login", "application/json", bytes.NewBufferString(
		`{"email":"admin@devhub.test","password":"admin-pass-123!"}`,
	))
	defer loginResp.Body.Close()
	var adminCookie *http.Cookie
	for _, c := range loginResp.Cookies() {
		if c.Name == auth.SessionCookieName {
			adminCookie = c
		}
	}

	// Admin can list users with emails and stats
	listReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/admin/users?page=1&limit=10", nil)
	listReq.AddCookie(adminCookie)
	listResp, _ := http.DefaultClient.Do(listReq)
	defer listResp.Body.Close()
	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for admin, got %d", listResp.StatusCode)
	}
	var page domain.AdminUsersPage
	if err := json.NewDecoder(listResp.Body).Decode(&page); err != nil {
		t.Fatalf("decode admin page: %v", err)
	}
	if page.TotalCount != 2 || len(page.Users) != 2 {
		t.Fatalf("expected 2 users, got total=%d len=%d", page.TotalCount, len(page.Users))
	}
	_ = time.Now()
}
