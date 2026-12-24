package httpserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/devhub/software-engineer-hub/apps/api/internal/ai"
	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/devhub/software-engineer-hub/apps/api/internal/repository"
	"github.com/go-chi/chi/v5"
)

var slugNonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

type createCVRequest struct {
	Title    string            `json:"title"`
	Template string            `json:"template"`
	IsPublic bool              `json:"is_public"`
	Content  *domain.CVContent `json:"content,omitempty"`
}

type updateCVRequest struct {
	Title    string           `json:"title"`
	Template string           `json:"template"`
	IsPublic bool             `json:"is_public"`
	Content  domain.CVContent `json:"content"`
	Note     string           `json:"note"`
}

type enhanceBulletPayload struct {
	Bullet    string   `json:"bullet"`
	Role      string   `json:"role"`
	Company   string   `json:"company"`
	TechStack []string `json:"tech_stack"`
}

type tailorCVPayload struct {
	JobDescription string            `json:"job_description"`
	TargetRole     string            `json:"target_role"`
	Content        *domain.CVContent `json:"content,omitempty"`
}

type bootstrapCVPayload struct {
	RawText string `json:"raw_text"`
	Title   string `json:"title"`
}

func (s *Server) handleListMyCVs(w http.ResponseWriter, r *http.Request) {
	if s.cvStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	cvs, err := s.cvStore.ListByUser(r.Context(), user.ID)
	if err != nil {
		s.logger.Error("list_cvs_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load CVs")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cvs": cvs})
}

func (s *Server) handleCreateCV(w http.ResponseWriter, r *http.Request) {
	if s.cvStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())

	var req createCVRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "Software Engineer CV"
	}
	if len(title) > 120 {
		writeError(w, http.StatusBadRequest, "title must be at most 120 characters")
		return
	}

	template := strings.TrimSpace(req.Template)
	if template == "" {
		template = "classic"
	}
	if !domain.IsValidCVTemplate(template) {
		writeError(w, http.StatusBadRequest, "template must be 'classic' or 'modern'")
		return
	}

	var content domain.CVContent
	if req.Content != nil {
		content = *req.Content
	} else {
		content = defaultCVFromUser(user)
	}
	content.Normalize()

	slug := makeShareSlug(user.Username, title)
	created, err := s.cvStore.Create(r.Context(), repository.CreateCVInput{
		UserID:    user.ID,
		Title:     title,
		ShareSlug: slug,
		Template:  template,
		IsPublic:  req.IsPublic,
		Content:   content,
	})
	if err != nil {
		s.logger.Error("create_cv_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to create CV")
		return
	}
	created.AuthorUsername = user.Username
	writeJSON(w, http.StatusCreated, map[string]any{"cv": created})
}

func (s *Server) handleGetMyCV(w http.ResponseWriter, r *http.Request) {
	if s.cvStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	cvID := chi.URLParam(r, "id")

	cv, err := s.cvStore.GetByIDForUser(r.Context(), cvID, user.ID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "CV not found")
			return
		}
		s.logger.Error("get_cv_failed", "cv_id", cvID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load CV")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cv": cv})
}

func (s *Server) handleUpdateCV(w http.ResponseWriter, r *http.Request) {
	if s.cvStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	cvID := chi.URLParam(r, "id")

	var req updateCVRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	title := strings.TrimSpace(req.Title)
	if title == "" || len(title) > 120 {
		writeError(w, http.StatusBadRequest, "title must be between 1 and 120 characters")
		return
	}
	template := req.Template
	if template == "" {
		template = "classic"
	}
	if !domain.IsValidCVTemplate(template) {
		writeError(w, http.StatusBadRequest, "template must be 'classic' or 'modern'")
		return
	}

	req.Content.Normalize()
	updated, err := s.cvStore.Update(r.Context(), repository.UpdateCVInput{
		ID:       cvID,
		UserID:   user.ID,
		Title:    title,
		Template: template,
		IsPublic: req.IsPublic,
		Content:  req.Content,
		Note:     strings.TrimSpace(req.Note),
	})
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "CV not found")
			return
		}
		s.logger.Error("update_cv_failed", "cv_id", cvID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to save CV")
		return
	}
	updated.AuthorUsername = user.Username
	writeJSON(w, http.StatusOK, map[string]any{"cv": updated})
}

func (s *Server) handleDeleteCV(w http.ResponseWriter, r *http.Request) {
	if s.cvStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	cvID := chi.URLParam(r, "id")

	if err := s.cvStore.Delete(r.Context(), cvID, user.ID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "CV not found")
			return
		}
		s.logger.Error("delete_cv_failed", "cv_id", cvID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to delete CV")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleGetPublicCV(w http.ResponseWriter, r *http.Request) {
	if s.cvStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	slug := chi.URLParam(r, "slug")
	cv, err := s.cvStore.GetPublicBySlug(r.Context(), slug)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "public CV not found")
			return
		}
		s.logger.Error("get_public_cv_failed", "slug", slug, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load public CV")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cv": cv})
}

func (s *Server) handleListPublicUserCVs(w http.ResponseWriter, r *http.Request) {
	if s.cvStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	username := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(chi.URLParam(r, "username"))), "@")
	cvs, err := s.cvStore.ListPublicByUsername(r.Context(), username)
	if err != nil {
		s.logger.Error("list_public_user_cvs_failed", "username", username, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load public CVs")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cvs": cvs})
}

func (s *Server) handleEnhanceCVBullet(w http.ResponseWriter, r *http.Request) {
	if s.aiClient == nil {
		writeError(w, http.StatusServiceUnavailable, "AI service not configured")
		return
	}
	user := userFromContext(r.Context())
	if q, ok := s.checkQuotaRemaining(r.Context(), user.ID); !ok {
		writeJSON(w, http.StatusPaymentRequired, map[string]any{
			"error": fmt.Sprintf("Free-plan limit of %d AI tokens reached.", q.TokenLimit),
			"quota": q,
		})
		return
	}
	if !s.allowAIRequest(r.Context(), user.ID, "cv_enhance", 30, time.Minute) {
		writeError(w, http.StatusTooManyRequests, "AI rate limit reached; please wait a moment")
		return
	}

	var req enhanceBulletPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if len(strings.TrimSpace(req.Bullet)) < 3 {
		writeError(w, http.StatusBadRequest, "bullet text is too short")
		return
	}

	res, err := s.aiClient.EnhanceCVBullet(r.Context(), ai.EnhanceBulletRequest{
		Bullet:    strings.TrimSpace(req.Bullet),
		Role:      strings.TrimSpace(req.Role),
		Company:   strings.TrimSpace(req.Company),
		TechStack: req.TechStack,
	})
	if err != nil {
		s.logger.Error("ai_enhance_bullet_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusBadGateway, "AI bullet enhancement failed")
		return
	}
	if s.copilotStore != nil {
		_, _ = s.copilotStore.RecordTokenUsage(r.Context(), repository.RecordTokenUsageInput{
			UserID:           user.ID,
			Feature:          "cv_enhance",
			Model:            res.Provider,
			PromptTokens:     max(1, len(req.Bullet)/4),
			CompletionTokens: 180,
			TotalTokens:      max(1, len(req.Bullet)/4) + 180,
			DefaultLimit:     s.freeTokenLimit(),
		})
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleTailorCV(w http.ResponseWriter, r *http.Request) {
	if s.aiClient == nil || s.cvStore == nil {
		writeError(w, http.StatusServiceUnavailable, "service unavailable")
		return
	}
	user := userFromContext(r.Context())
	if q, ok := s.checkQuotaRemaining(r.Context(), user.ID); !ok {
		writeJSON(w, http.StatusPaymentRequired, map[string]any{
			"error": fmt.Sprintf("Free-plan limit of %d AI tokens reached.", q.TokenLimit),
			"quota": q,
		})
		return
	}
	if !s.allowAIRequest(r.Context(), user.ID, "cv_tailor", 15, time.Minute) {
		writeError(w, http.StatusTooManyRequests, "AI rate limit reached; please wait a moment")
		return
	}

	cvID := chi.URLParam(r, "id")
	var req tailorCVPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if len(strings.TrimSpace(req.JobDescription)) < 20 {
		writeError(w, http.StatusBadRequest, "please paste at least 20 characters of the job description")
		return
	}

	var content domain.CVContent
	if req.Content != nil {
		content = *req.Content
	} else {
		cv, err := s.cvStore.GetByIDForUser(r.Context(), cvID, user.ID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				writeError(w, http.StatusNotFound, "CV not found")
				return
			}
			writeError(w, http.StatusInternalServerError, "failed to load CV")
			return
		}
		content = cv.Content
	}
	content.Normalize()

	res, err := s.aiClient.TailorCV(r.Context(), ai.TailorCVRequest{
		CV:             content,
		JobDescription: strings.TrimSpace(req.JobDescription),
		TargetRole:     strings.TrimSpace(req.TargetRole),
	})
	if err != nil {
		s.logger.Error("ai_tailor_cv_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusBadGateway, "AI CV tailoring failed")
		return
	}
	if s.copilotStore != nil {
		pTok := max(1, len(req.JobDescription)/4)
		_, _ = s.copilotStore.RecordTokenUsage(r.Context(), repository.RecordTokenUsageInput{
			UserID:           user.ID,
			Feature:          "cv_tailor",
			Model:            res.Provider,
			PromptTokens:     pTok,
			CompletionTokens: 320,
			TotalTokens:      pTok + 320,
			DefaultLimit:     s.freeTokenLimit(),
		})
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleBootstrapCV(w http.ResponseWriter, r *http.Request) {
	if s.aiClient == nil || s.cvStore == nil {
		writeError(w, http.StatusServiceUnavailable, "service unavailable")
		return
	}
	user := userFromContext(r.Context())
	if !s.allowAIRequest(r.Context(), user.ID, "cv_bootstrap", 10, time.Minute) {
		writeError(w, http.StatusTooManyRequests, "AI rate limit reached; please wait a moment")
		return
	}

	var req bootstrapCVPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if len(strings.TrimSpace(req.RawText)) < 20 {
		writeError(w, http.StatusBadRequest, "please paste at least 20 characters of resume or bio text")
		return
	}

	aiRes, err := s.aiClient.BootstrapCV(r.Context(), ai.BootstrapCVRequest{
		RawText: strings.TrimSpace(req.RawText),
	})
	if err != nil {
		s.logger.Error("ai_bootstrap_cv_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusBadGateway, "AI CV import failed")
		return
	}

	// Fill any blank contact fields from the engineer's profile
	if aiRes.CV.FullName == "" {
		aiRes.CV.FullName = user.Profile.DisplayName
	}
	if aiRes.CV.Email == "" {
		aiRes.CV.Email = user.Email
	}
	if aiRes.CV.GitHub == "" {
		aiRes.CV.GitHub = user.Profile.GitHubURL
	}
	if aiRes.CV.LinkedIn == "" {
		aiRes.CV.LinkedIn = user.Profile.LinkedInURL
	}
	if aiRes.CV.Website == "" {
		aiRes.CV.Website = user.Profile.WebsiteURL
	}
	if aiRes.CV.Location == "" {
		aiRes.CV.Location = user.Profile.Location
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "Imported Engineering CV"
	}

	created, err := s.cvStore.Create(r.Context(), repository.CreateCVInput{
		UserID:    user.ID,
		Title:     title,
		ShareSlug: makeShareSlug(user.Username, title),
		Template:  "classic",
		IsPublic:  false,
		Content:   aiRes.CV,
	})
	if err != nil {
		s.logger.Error("bootstrap_create_cv_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, "parsed CV but failed to save it")
		return
	}
	created.AuthorUsername = user.Username
	writeJSON(w, http.StatusCreated, map[string]any{
		"cv":       created,
		"notes":    aiRes.Notes,
		"provider": aiRes.Provider,
	})
}

func (s *Server) allowAIRequest(ctx context.Context, userID, bucket string, limit int64, window time.Duration) bool {
	if s.redis == nil {
		return true
	}
	key := fmt.Sprintf("rl:ai:%s:%s", bucket, userID)
	count, err := s.redis.Incr(ctx, key).Result()
	if err != nil {
		// Fail open if Redis is temporarily unavailable in dev
		return true
	}
	if count == 1 {
		_ = s.redis.Expire(ctx, key, window).Err()
	}
	return count <= limit
}

func defaultCVFromUser(u *domain.AuthenticatedUser) domain.CVContent {
	skills := make([]string, len(u.Profile.Skills))
	copy(skills, u.Profile.Skills)

	title := u.Profile.Headline
	if title == "" {
		title = "Software Engineer"
	}

	return domain.CVContent{
		FullName: u.Profile.DisplayName,
		Title:    title,
		Email:    u.Email,
		Location: u.Profile.Location,
		Website:  u.Profile.WebsiteURL,
		GitHub:   u.Profile.GitHubURL,
		LinkedIn: u.Profile.LinkedInURL,
		Summary:  u.Profile.Bio,
		Skills:   skills,
		Experience: []domain.CVExperience{
			{
				ID:        "exp-1",
				Company:   "Current or Recent Company",
				Role:      "Software Engineer",
				Location:  u.Profile.Location,
				StartDate: "2023",
				EndDate:   "Present",
				Highlights: []string{
					"Designed and shipped core backend APIs and frontend workflows.",
				},
			},
		},
		Projects: []domain.CVProject{
			{
				ID:          "proj-1",
				Name:        "Side Project Name",
				URL:         u.Profile.GitHubURL,
				Tech:        skills[:min(len(skills), 4)],
				Description: "Describe the problem solved, architecture, and real-world adoption.",
			},
		},
		Education: []domain.CVEducation{
			{
				ID:     "edu-1",
				School: "University / Bootcamp / Self-Taught",
				Degree: "B.S. Computer Science",
				Period: "",
			},
		},
	}
}

func makeShareSlug(username, title string) string {
	base := slugNonAlnum.ReplaceAllString(strings.ToLower(username+"-"+title), "-")
	base = strings.Trim(base, "-")
	if len(base) > 42 {
		base = strings.TrimRight(base[:42], "-")
	}
	if base == "" {
		base = "cv"
	}
	suffixBytes := make([]byte, 3)
	_, _ = rand.Read(suffixBytes)
	return base + "-" + hex.EncodeToString(suffixBytes)
}
