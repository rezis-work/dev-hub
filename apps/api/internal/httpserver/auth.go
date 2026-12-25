package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/devhub/software-engineer-hub/apps/api/internal/auth"
	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/devhub/software-engineer-hub/apps/api/internal/repository"
)

type ctxKey string

const ctxUserKey ctxKey = "devhub_auth_user"

var usernamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{2,29}$`)

func userFromContext(ctx context.Context) *domain.AuthenticatedUser {
	u, _ := ctx.Value(ctxUserKey).(*domain.AuthenticatedUser)
	return u
}

func (s *Server) optionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.authStore != nil {
			if cookie, err := r.Cookie(auth.SessionCookieName); err == nil && strings.TrimSpace(cookie.Value) != "" {
				if user, err := s.authStore.GetUserBySessionTokenHash(r.Context(), auth.HashSessionToken(cookie.Value)); err == nil && user != nil {
					r = r.WithContext(context.WithValue(r.Context(), ctxUserKey, user))
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.authStore == nil {
			writeError(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}

		cookie, err := r.Cookie(auth.SessionCookieName)
		if err != nil || strings.TrimSpace(cookie.Value) == "" {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}

		tokenHash := auth.HashSessionToken(cookie.Value)
		user, err := s.authStore.GetUserBySessionTokenHash(r.Context(), tokenHash)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				auth.ClearSessionCookie(w, s.cfg.IsProd())
				writeError(w, http.StatusUnauthorized, "invalid or expired session")
				return
			}
			s.logger.Error("session_lookup_failed", "error", err)
			writeError(w, http.StatusInternalServerError, "failed to verify session")
			return
		}

		ctx := context.WithValue(r.Context(), ctxUserKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type registerRequest struct {
	Email       string   `json:"email"`
	Username    string   `json:"username"`
	DisplayName string   `json:"display_name"`
	Password    string   `json:"password"`
	RoleDomain  string   `json:"role_domain"`
	Skills      []string `json:"skills"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if s.authStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}

	var req registerRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	username := strings.ToLower(strings.TrimSpace(req.Username))
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		displayName = username
	}

	if _, err := mail.ParseAddress(email); err != nil {
		writeError(w, http.StatusBadRequest, "please provide a valid email address")
		return
	}
	if !usernamePattern.MatchString(username) {
		writeError(w, http.StatusBadRequest, "username must be 3-30 characters using lowercase letters, numbers, hyphens, or underscores")
		return
	}
	if len(req.Password) < 8 || len(req.Password) > 128 {
		writeError(w, http.StatusBadRequest, "password must be between 8 and 128 characters")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	roleDomain := domain.NormalizeRoleDomain(strings.ToLower(strings.TrimSpace(req.RoleDomain)))
	initialSkills := sanitizeSkills(req.Skills)

	user, err := s.authStore.CreateUserWithProfile(r.Context(), email, username, displayName, hash, roleDomain, initialSkills)
	if err != nil {
		if errors.Is(err, repository.ErrAlreadyExists) {
			writeError(w, http.StatusConflict, "an account with that email or username already exists")
			return
		}
		s.logger.Error("register_failed", "error", err)
		writeError(w, http.StatusInternalServerError, "could not create account")
		return
	}

	if err := s.issueSession(w, r, user.ID); err != nil {
		s.logger.Error("session_create_failed", "error", err)
		writeError(w, http.StatusInternalServerError, "account created, but failed to start session")
		return
	}

	s.indexProfileEmbeddingAsync(user.ID, user.Username, user.Profile)
	writeJSON(w, http.StatusCreated, map[string]any{"user": user})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if s.authStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}

	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "email and password are required")
		return
	}

	creds, err := s.authStore.GetUserCredentialsByEmail(r.Context(), email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		s.logger.Error("login_lookup_failed", "error", err)
		writeError(w, http.StatusInternalServerError, "login failed")
		return
	}

	if creds.PasswordHash == nil {
		writeError(w, http.StatusUnauthorized, "this account uses OAuth sign-in")
		return
	}

	ok, err := auth.VerifyPassword(req.Password, *creds.PasswordHash)
	if err != nil || !ok {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	user, err := s.authStore.GetAuthenticatedUserByID(r.Context(), creds.ID)
	if err != nil {
		s.logger.Error("login_profile_load_failed", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load profile")
		return
	}

	if err := s.issueSession(w, r, user.ID); err != nil {
		s.logger.Error("login_session_create_failed", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to start session")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if s.authStore != nil {
		if cookie, err := r.Cookie(auth.SessionCookieName); err == nil && cookie.Value != "" {
			_ = s.authStore.DeleteSessionByTokenHash(r.Context(), auth.HashSessionToken(cookie.Value))
		}
	}
	auth.ClearSessionCookie(w, s.cfg.IsProd())
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	user := userFromContext(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"user":           user,
		"github_enabled": s.cfg.GitHubOAuthEnabled(),
	})
}

func (s *Server) handleAuthProviders(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{
		"password": true,
		"github":   s.cfg.GitHubOAuthEnabled(),
	})
}

func (s *Server) handleGitHubStart(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.GitHubOAuthEnabled() {
		writeError(w, http.StatusNotImplemented, "GitHub OAuth is not configured; set GITHUB_CLIENT_ID and GITHUB_CLIENT_SECRET in .env")
		return
	}
	redirectURL := "https://github.com/login/oauth/authorize?client_id=" + s.cfg.GitHubClientID +
		"&redirect_uri=" + s.cfg.GitHubCallbackURL +
		"&scope=read:user%20user:email"
	http.Redirect(w, r, redirectURL, http.StatusFound)
}

func (s *Server) issueSession(w http.ResponseWriter, r *http.Request, userID string) error {
	rawToken, tokenHash, err := auth.GenerateSessionToken()
	if err != nil {
		return err
	}
	expiresAt := time.Now().UTC().Add(auth.SessionTTL)
	if err := s.authStore.CreateSession(r.Context(), userID, tokenHash, r.UserAgent(), r.RemoteAddr, expiresAt); err != nil {
		return err
	}
	auth.SetSessionCookie(w, rawToken, expiresAt, s.cfg.IsProd())
	return nil
}

func decodeJSON(r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20) // 1 MiB limit
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
