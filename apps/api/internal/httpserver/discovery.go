package httpserver

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/devhub/software-engineer-hub/apps/api/internal/ai"
	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
)

func (s *Server) handleListBuilders(w http.ResponseWriter, r *http.Request) {
	if s.discoveryStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}

	q := r.URL.Query()
	queryText := strings.TrimSpace(q.Get("q"))
	vecLiteral := ""
	semanticUsed := false

	if queryText != "" && s.aiClient != nil {
		embedCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		if res, err := s.aiClient.EmbedTexts(embedCtx, []string{queryText}); err == nil && len(res.Embeddings) > 0 {
			vecLiteral = ai.FormatPgVector(res.Embeddings[0])
			semanticUsed = true
		}
		cancel()
	}

	builders, err := s.discoveryStore.ListBuilders(r.Context(), domain.BuilderFilter{
		Query:        queryText,
		RoleDomain:   strings.TrimSpace(q.Get("domain")),
		Availability: strings.TrimSpace(q.Get("availability")),
		Skill:        strings.TrimSpace(q.Get("skill")),
		Limit:        30,
	}, vecLiteral)
	if err != nil {
		s.logger.Error("list_builders_failed", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load builders directory")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"builders":      builders,
		"semantic_used": semanticUsed,
	})
}

func (s *Server) handleListStartups(w http.ResponseWriter, r *http.Request) {
	if s.discoveryStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}

	q := r.URL.Query()
	queryText := strings.TrimSpace(q.Get("q"))
	vecLiteral := ""
	semanticUsed := false

	if queryText != "" && s.aiClient != nil {
		embedCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		if res, err := s.aiClient.EmbedTexts(embedCtx, []string{queryText}); err == nil && len(res.Embeddings) > 0 {
			vecLiteral = ai.FormatPgVector(res.Embeddings[0])
			semanticUsed = true
		}
		cancel()
	}

	viewerID := ""
	if user := userFromContext(r.Context()); user != nil {
		viewerID = user.ID
	}

	startups, err := s.discoveryStore.ListStartups(r.Context(), domain.StartupFilter{
		Query: queryText,
		Stage: strings.TrimSpace(q.Get("stage")),
		Role:  strings.TrimSpace(q.Get("role")),
		Tag:   strings.TrimSpace(q.Get("tag")),
		Limit: 30,
	}, viewerID, vecLiteral)
	if err != nil {
		s.logger.Error("list_startups_failed", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load startups board")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"startups":      startups,
		"semantic_used": semanticUsed,
	})
}

// indexProfileEmbeddingAsync computes and saves the pgvector embedding for a developer profile.
func (s *Server) indexProfileEmbeddingAsync(userID, username string, p domain.Profile) {
	if s.aiClient == nil || s.discoveryStore == nil || userID == "" {
		return
	}
	text := strings.Join([]string{
		p.DisplayName,
		username,
		p.Headline,
		p.Bio,
		string(p.Availability),
		p.Location,
		strings.Join(p.Skills, " "),
	}, " ")

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		res, err := s.aiClient.EmbedTexts(ctx, []string{text})
		if err != nil || len(res.Embeddings) == 0 {
			return
		}
		_ = s.discoveryStore.SaveProfileEmbedding(ctx, userID, ai.FormatPgVector(res.Embeddings[0]))
	}()
}

// indexProjectEmbeddingAsync computes and saves the pgvector embedding for a published project.
func (s *Server) indexProjectEmbeddingAsync(p *domain.Project) {
	if s.aiClient == nil || s.discoveryStore == nil || p == nil || p.ID == "" {
		return
	}
	cofounderText := ""
	if p.LookingForCofounder {
		cofounderText = "looking for co-founder startup"
	}
	text := strings.Join([]string{
		p.Title,
		p.Tagline,
		p.Description,
		string(p.Stage),
		cofounderText,
		strings.Join(p.TechStack, " "),
		strings.Join(p.OpenRoles, " "),
	}, " ")

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		res, err := s.aiClient.EmbedTexts(ctx, []string{text})
		if err != nil || len(res.Embeddings) == 0 {
			return
		}
		_ = s.discoveryStore.SaveProjectEmbedding(ctx, p.ID, ai.FormatPgVector(res.Embeddings[0]))
	}()
}
