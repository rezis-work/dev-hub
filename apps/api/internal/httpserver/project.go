package httpserver

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/devhub/software-engineer-hub/apps/api/internal/repository"
	"github.com/go-chi/chi/v5"
)

type upsertProjectRequest struct {
	Title               string   `json:"title"`
	Tagline             string   `json:"tagline"`
	Description         string   `json:"description"`
	Stage               string   `json:"stage"`
	LookingForCofounder bool     `json:"looking_for_cofounder"`
	TechStack           []string `json:"tech_stack"`
	OpenRoles           []string `json:"open_roles"`
	RepoURL             string   `json:"repo_url"`
	DemoURL             string   `json:"demo_url"`
	CoverImageURL       string   `json:"cover_image_url"`
}

type createCommentRequest struct {
	ParentID *string `json:"parent_id,omitempty"`
	Body     string  `json:"body"`
}

func (s *Server) handleListFeed(w http.ResponseWriter, r *http.Request) {
	if s.projectStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}

	q := r.URL.Query()
	sort := strings.ToLower(strings.TrimSpace(q.Get("sort")))
	if sort == "" {
		sort = "trending"
	}
	if sort != "trending" && sort != "latest" && sort != "cofounders" {
		sort = "trending"
	}

	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	if offset < 0 {
		offset = 0
	}

	viewerID := ""
	if user := userFromContext(r.Context()); user != nil {
		viewerID = user.ID
	}

	bookmarkedOnly := q.Get("bookmarked") == "true" || q.Get("bookmarked") == "1"
	if bookmarkedOnly && viewerID == "" {
		writeError(w, http.StatusUnauthorized, "sign in to view bookmarked projects")
		return
	}

	projects, err := s.projectStore.ListFeed(r.Context(), domain.FeedFilter{
		Sort:           sort,
		Tag:            strings.TrimSpace(q.Get("tag")),
		Query:          strings.TrimSpace(q.Get("q")),
		BookmarkedOnly: bookmarkedOnly,
		Limit:          limit,
		Offset:         offset,
	}, viewerID)
	if err != nil {
		s.logger.Error("list_feed_failed", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load feed")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"projects": projects})
}

func (s *Server) handleListUserProjects(w http.ResponseWriter, r *http.Request) {
	if s.projectStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}

	username := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(chi.URLParam(r, "username"))), "@")
	viewerID := ""
	if user := userFromContext(r.Context()); user != nil {
		viewerID = user.ID
	}

	projects, err := s.projectStore.ListFeed(r.Context(), domain.FeedFilter{
		Sort:     "latest",
		Username: username,
		Limit:    30,
	}, viewerID)
	if err != nil {
		s.logger.Error("list_user_projects_failed", "username", username, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load projects")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"projects": projects})
}

func (s *Server) handleGetProject(w http.ResponseWriter, r *http.Request) {
	if s.projectStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	slug := chi.URLParam(r, "slug")
	viewerID := ""
	if user := userFromContext(r.Context()); user != nil {
		viewerID = user.ID
	}

	project, err := s.projectStore.GetBySlug(r.Context(), slug, viewerID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "project not found")
			return
		}
		s.logger.Error("get_project_failed", "slug", slug, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load project")
		return
	}

	comments, err := s.projectStore.ListComments(r.Context(), slug)
	if err != nil {
		s.logger.Error("list_project_comments_failed", "slug", slug, "error", err)
		comments = []domain.ProjectComment{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"project":  project,
		"comments": comments,
	})
}

func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	if s.projectStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())

	var req upsertProjectRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	validated, errMsg := validateProjectRequest(req)
	if errMsg != "" {
		writeError(w, http.StatusBadRequest, errMsg)
		return
	}

	slug := makeShareSlug(user.Username, validated.Title)
	created, err := s.projectStore.Create(r.Context(), repository.CreateProjectInput{
		UserID:              user.ID,
		Slug:                slug,
		Title:               validated.Title,
		Tagline:             validated.Tagline,
		Description:         validated.Description,
		Stage:               domain.ProjectStage(validated.Stage),
		LookingForCofounder: validated.LookingForCofounder,
		TechStack:           validated.TechStack,
		OpenRoles:           validated.OpenRoles,
		RepoURL:             validated.RepoURL,
		DemoURL:             validated.DemoURL,
		CoverImageURL:       validated.CoverImageURL,
	})
	if err != nil {
		s.logger.Error("create_project_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to publish project")
		return
	}

	s.indexProjectEmbeddingAsync(created)
	writeJSON(w, http.StatusCreated, map[string]any{"project": created})
}

func (s *Server) handleUpdateProject(w http.ResponseWriter, r *http.Request) {
	if s.projectStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	slug := chi.URLParam(r, "slug")

	var req upsertProjectRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	validated, errMsg := validateProjectRequest(req)
	if errMsg != "" {
		writeError(w, http.StatusBadRequest, errMsg)
		return
	}

	updated, err := s.projectStore.Update(r.Context(), repository.UpdateProjectInput{
		Slug:                slug,
		UserID:              user.ID,
		Title:               validated.Title,
		Tagline:             validated.Tagline,
		Description:         validated.Description,
		Stage:               domain.ProjectStage(validated.Stage),
		LookingForCofounder: validated.LookingForCofounder,
		TechStack:           validated.TechStack,
		OpenRoles:           validated.OpenRoles,
		RepoURL:             validated.RepoURL,
		DemoURL:             validated.DemoURL,
		CoverImageURL:       validated.CoverImageURL,
	})
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "project not found or not owned by you")
			return
		}
		s.logger.Error("update_project_failed", "slug", slug, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to update project")
		return
	}

	s.indexProjectEmbeddingAsync(updated)
	writeJSON(w, http.StatusOK, map[string]any{"project": updated})
}

func (s *Server) handleDeleteProject(w http.ResponseWriter, r *http.Request) {
	if s.projectStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	slug := chi.URLParam(r, "slug")

	if err := s.projectStore.Delete(r.Context(), slug, user.ID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "project not found")
			return
		}
		s.logger.Error("delete_project_failed", "slug", slug, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to delete project")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleToggleUpvote(w http.ResponseWriter, r *http.Request) {
	if s.projectStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	slug := chi.URLParam(r, "slug")

	res, err := s.projectStore.ToggleUpvote(r.Context(), slug, user.ID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "project not found")
			return
		}
		s.logger.Error("toggle_upvote_failed", "slug", slug, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to toggle upvote")
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleToggleBookmark(w http.ResponseWriter, r *http.Request) {
	if s.projectStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	slug := chi.URLParam(r, "slug")

	res, err := s.projectStore.ToggleBookmark(r.Context(), slug, user.ID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "project not found")
			return
		}
		s.logger.Error("toggle_bookmark_failed", "slug", slug, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to toggle bookmark")
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleListComments(w http.ResponseWriter, r *http.Request) {
	if s.projectStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	slug := chi.URLParam(r, "slug")
	comments, err := s.projectStore.ListComments(r.Context(), slug)
	if err != nil {
		s.logger.Error("list_comments_failed", "slug", slug, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load comments")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"comments": comments})
}

func (s *Server) handleCreateComment(w http.ResponseWriter, r *http.Request) {
	if s.projectStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	slug := chi.URLParam(r, "slug")

	var req createCommentRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	body := strings.TrimSpace(req.Body)
	if len(body) < 2 || len(body) > 3000 {
		writeError(w, http.StatusBadRequest, "comment must be between 2 and 3000 characters")
		return
	}

	var parentID *string
	if req.ParentID != nil && strings.TrimSpace(*req.ParentID) != "" {
		trimmed := strings.TrimSpace(*req.ParentID)
		parentID = &trimmed
	}

	comment, err := s.projectStore.CreateComment(r.Context(), slug, user.ID, parentID, body)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "project not found")
			return
		}
		s.logger.Error("create_comment_failed", "slug", slug, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to post comment")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"comment": comment})
}

func (s *Server) handleDeleteComment(w http.ResponseWriter, r *http.Request) {
	if s.projectStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	slug := chi.URLParam(r, "slug")
	commentID := chi.URLParam(r, "commentID")

	if err := s.projectStore.DeleteComment(r.Context(), slug, commentID, user.ID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "comment not found")
			return
		}
		s.logger.Error("delete_comment_failed", "comment_id", commentID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to delete comment")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func validateProjectRequest(req upsertProjectRequest) (upsertProjectRequest, string) {
	req.Title = strings.TrimSpace(req.Title)
	req.Tagline = strings.TrimSpace(req.Tagline)
	req.Description = strings.TrimSpace(req.Description)
	req.RepoURL = strings.TrimSpace(req.RepoURL)
	req.DemoURL = strings.TrimSpace(req.DemoURL)
	req.CoverImageURL = strings.TrimSpace(req.CoverImageURL)

	if len(req.Title) < 2 || len(req.Title) > 100 {
		return req, "project title must be between 2 and 100 characters"
	}
	if len(req.Tagline) < 5 || len(req.Tagline) > 160 {
		return req, "tagline must be between 5 and 160 characters"
	}
	if len(req.Description) > 12000 {
		return req, "description must be at most 12,000 characters"
	}

	if req.Stage == "" {
		req.Stage = string(domain.StageBuilding)
	}
	if !domain.IsValidProjectStage(req.Stage) {
		return req, "stage must be one of: idea, building, launched, growing"
	}

	for field, rawURL := range map[string]string{
		"repo_url": req.RepoURL,
		"demo_url": req.DemoURL,
	} {
		if rawURL != "" && !isValidHTTPURL(rawURL) {
			return req, field + " must be a valid http(s) URL"
		}
	}
	if req.CoverImageURL != "" && !isValidImageURL(req.CoverImageURL) {
		return req, "cover_image_url must be a valid image upload or http(s) URL"
	}

	req.TechStack = sanitizeSkills(req.TechStack)
	req.OpenRoles = sanitizeSkills(req.OpenRoles)
	return req, ""
}
