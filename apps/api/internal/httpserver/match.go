package httpserver

import (
	"errors"
	"net/http"
	"strings"

	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/devhub/software-engineer-hub/apps/api/internal/messaging"
	"github.com/devhub/software-engineer-hub/apps/api/internal/repository"
	"github.com/go-chi/chi/v5"
)

type swipeRequestPayload struct {
	TargetType string `json:"target_type"` // user | project
	TargetID   string `json:"target_id"`
	Direction  string `json:"direction"` // like | pass | super
	Note       string `json:"note"`
}

type respondIncomingSwipePayload struct {
	Action string `json:"action"` // accept | pass
}

func (s *Server) handleGetSwipeDeck(w http.ResponseWriter, r *http.Request) {
	if s.matchStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	mode := strings.TrimSpace(r.URL.Query().Get("mode"))

	cards, resolvedMode, err := s.matchStore.GetSwipeDeck(r.Context(), user.ID, user.Profile.RoleDomain, mode, 24)
	if err != nil {
		s.logger.Error("get_swipe_deck_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load matching deck")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"cards":         cards,
		"mode":          resolvedMode,
		"viewer_domain": user.Profile.RoleDomain,
	})
}

func (s *Server) handleRecordSwipe(w http.ResponseWriter, r *http.Request) {
	if s.matchStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())

	var req swipeRequestPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	tType := domain.SwipeTargetType(strings.ToLower(strings.TrimSpace(req.TargetType)))
	if tType != domain.SwipeTargetUser && tType != domain.SwipeTargetProject {
		writeError(w, http.StatusBadRequest, "target_type must be 'user' or 'project'")
		return
	}
	targetID := strings.TrimSpace(req.TargetID)
	if targetID == "" {
		writeError(w, http.StatusBadRequest, "target_id is required")
		return
	}

	dir := domain.SwipeDirection(strings.ToLower(strings.TrimSpace(req.Direction)))
	if dir != domain.SwipeLike && dir != domain.SwipePass && dir != domain.SwipeSuper {
		writeError(w, http.StatusBadRequest, "direction must be 'like', 'pass', or 'super'")
		return
	}

	note := strings.TrimSpace(req.Note)
	if len(note) > 400 {
		writeError(w, http.StatusBadRequest, "note must be at most 400 characters")
		return
	}

	result, err := s.matchStore.RecordSwipe(r.Context(), user.ID, tType, targetID, dir, note)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "target not found")
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if result.Matched && result.Match != nil {
		s.broker.Publish([]string{user.ID, result.TargetOwnerID}, messaging.Event{
			Type:    "new_match",
			Payload: result.Match,
		})
	} else if result.Incoming != nil && result.TargetOwnerID != "" {
		s.broker.Publish([]string{result.TargetOwnerID}, messaging.Event{
			Type:    "incoming_swipe",
			Payload: result.Incoming,
		})
	}

	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleListIncomingSwipes(w http.ResponseWriter, r *http.Request) {
	if s.matchStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())

	items, err := s.matchStore.ListIncomingSwipes(r.Context(), user.ID)
	if err != nil {
		s.logger.Error("list_incoming_swipes_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load incoming requests")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"incoming": items})
}

func (s *Server) handleRespondIncomingSwipe(w http.ResponseWriter, r *http.Request) {
	if s.matchStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	swipeID := strings.TrimSpace(chi.URLParam(r, "id"))

	var req respondIncomingSwipePayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action != "accept" && action != "pass" {
		writeError(w, http.StatusBadRequest, "action must be 'accept' or 'pass'")
		return
	}

	result, err := s.matchStore.RespondIncomingSwipe(r.Context(), swipeID, user.ID, action == "accept")
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "incoming swipe request not found")
			return
		}
		s.logger.Error("respond_incoming_swipe_failed", "swipe_id", swipeID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to respond to swipe")
		return
	}

	if result.Matched && result.Match != nil {
		s.broker.Publish([]string{user.ID, result.TargetOwnerID}, messaging.Event{
			Type:    "new_match",
			Payload: result.Match,
		})
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleListMatches(w http.ResponseWriter, r *http.Request) {
	if s.matchStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())

	matches, err := s.matchStore.ListMatches(r.Context(), user.ID)
	if err != nil {
		s.logger.Error("list_matches_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load matches")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"matches": matches})
}

func (s *Server) handleResetPassedSwipes(w http.ResponseWriter, r *http.Request) {
	if s.matchStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	user := userFromContext(r.Context())
	if err := s.matchStore.ResetPassedSwipes(r.Context(), user.ID); err != nil {
		s.logger.Error("reset_passes_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to reset passed cards")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
