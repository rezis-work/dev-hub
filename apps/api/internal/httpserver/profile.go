package httpserver

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/devhub/software-engineer-hub/apps/api/internal/repository"
	"github.com/go-chi/chi/v5"
)

type updateProfileRequest struct {
	DisplayName     string   `json:"display_name"`
	Headline        string   `json:"headline"`
	Bio             string   `json:"bio"`
	Location        string   `json:"location"`
	AvatarURL       string   `json:"avatar_url"`
	GitHubURL       string   `json:"github_url"`
	LinkedInURL     string   `json:"linkedin_url"`
	WebsiteURL      string   `json:"website_url"`
	RoleDomain      string   `json:"role_domain"`
	Availability    string   `json:"availability"`
	YearsExperience int      `json:"years_experience"`
	Skills          []string `json:"skills"`
}

func (s *Server) handleGetPublicProfile(w http.ResponseWriter, r *http.Request) {
	if s.authStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}

	username := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(chi.URLParam(r, "username"))), "@")
	if username == "" {
		writeError(w, http.StatusBadRequest, "username is required")
		return
	}

	profile, err := s.authStore.GetPublicProfileByUsername(r.Context(), username)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "developer profile not found")
			return
		}
		s.logger.Error("get_public_profile_failed", "username", username, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load profile")
		return
	}

	writeJSON(w, http.StatusOK, profile)
}

func (s *Server) handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	if s.authStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}

	user := userFromContext(r.Context())
	if user == nil {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	var req updateProfileRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	displayName := strings.TrimSpace(req.DisplayName)
	if len(displayName) < 2 || len(displayName) > 80 {
		writeError(w, http.StatusBadRequest, "display name must be between 2 and 80 characters")
		return
	}
	if len(req.Headline) > 140 {
		writeError(w, http.StatusBadRequest, "headline must be at most 140 characters")
		return
	}
	if len(req.Bio) > 2000 {
		writeError(w, http.StatusBadRequest, "bio must be at most 2000 characters")
		return
	}
	if req.YearsExperience < 0 || req.YearsExperience > 70 {
		writeError(w, http.StatusBadRequest, "years of experience must be between 0 and 70")
		return
	}

	availability := req.Availability
	if availability == "" {
		availability = string(domain.AvailabilityOpenToSideProjects)
	}
	if !domain.IsValidAvailability(availability) {
		writeError(w, http.StatusBadRequest, "invalid availability status")
		return
	}

	for field, rawURL := range map[string]string{
		"github_url":   req.GitHubURL,
		"linkedin_url": req.LinkedInURL,
		"website_url":  req.WebsiteURL,
	} {
		if trimmed := strings.TrimSpace(rawURL); trimmed != "" {
			if !isValidHTTPURL(trimmed) {
				writeError(w, http.StatusBadRequest, field+" must be a valid http(s) URL")
				return
			}
		}
	}
	if trimmed := strings.TrimSpace(req.AvatarURL); trimmed != "" && !isValidImageURL(trimmed) {
		writeError(w, http.StatusBadRequest, "avatar_url must be a valid image upload or http(s) URL")
		return
	}

	cleanedSkills := sanitizeSkills(req.Skills)

	roleDomain := user.Profile.RoleDomain
	if trimmedRole := strings.ToLower(strings.TrimSpace(req.RoleDomain)); trimmedRole != "" {
		if !domain.IsValidRoleDomain(trimmedRole) {
			writeError(w, http.StatusBadRequest, "role_domain must be 'engineering' or 'marketing'")
			return
		}
		roleDomain = domain.RoleDomain(trimmedRole)
	}

	updated, err := s.authStore.UpdateProfile(r.Context(), user.ID, repository.UpdateProfileInput{
		DisplayName:     displayName,
		Headline:        strings.TrimSpace(req.Headline),
		Bio:             strings.TrimSpace(req.Bio),
		Location:        strings.TrimSpace(req.Location),
		AvatarURL:       strings.TrimSpace(req.AvatarURL),
		GitHubURL:       strings.TrimSpace(req.GitHubURL),
		LinkedInURL:     strings.TrimSpace(req.LinkedInURL),
		WebsiteURL:      strings.TrimSpace(req.WebsiteURL),
		RoleDomain:      roleDomain,
		Availability:    domain.AvailabilityStatus(availability),
		YearsExperience: req.YearsExperience,
		Skills:          cleanedSkills,
	})
	if err != nil {
		s.logger.Error("update_profile_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to update profile")
		return
	}

	s.indexProfileEmbeddingAsync(user.ID, user.Username, *updated)
	writeJSON(w, http.StatusOK, map[string]any{"profile": updated})
}

func isValidHTTPURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func sanitizeSkills(raw []string) []string {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, s := range raw {
		trimmed := strings.TrimSpace(s)
		if trimmed == "" || len(trimmed) > 40 {
			continue
		}
		key := strings.ToLower(trimmed)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, trimmed)
		if len(out) >= 25 {
			break
		}
	}
	return out
}
