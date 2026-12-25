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

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := userFromContext(r.Context())
		if user == nil {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		if !user.IsAdmin {
			writeError(w, http.StatusForbidden, "admin access required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleAdminListUsers(w http.ResponseWriter, r *http.Request) {
	if s.adminStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}

	q := r.URL.Query()
	page, _ := strconv.Atoi(strings.TrimSpace(q.Get("page")))
	limit, _ := strconv.Atoi(strings.TrimSpace(q.Get("limit")))

	result, err := s.adminStore.ListUsers(r.Context(), domain.AdminUsersFilter{
		Query:        strings.TrimSpace(q.Get("q")),
		RoleDomain:   strings.TrimSpace(q.Get("domain")),
		Availability: strings.TrimSpace(q.Get("availability")),
		AdminRole:    strings.TrimSpace(q.Get("role")),
		Sort:         strings.TrimSpace(q.Get("sort")),
		Page:         page,
		Limit:        limit,
	}, s.cfg.AIFreePlanTokenLimit)
	if err != nil {
		s.logger.Error("admin_list_users_failed", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to load users")
		return
	}

	writeJSON(w, http.StatusOK, result)
}

type setAdminRolePayload struct {
	IsAdmin bool `json:"is_admin"`
}

func (s *Server) handleAdminSetUserRole(w http.ResponseWriter, r *http.Request) {
	if s.adminStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	actor := userFromContext(r.Context())
	targetID := strings.TrimSpace(chi.URLParam(r, "id"))
	if targetID == "" {
		writeError(w, http.StatusBadRequest, "missing user id")
		return
	}
	if targetID == actor.ID {
		writeError(w, http.StatusBadRequest, "you cannot modify your own admin status")
		return
	}

	var req setAdminRolePayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	if err := s.adminStore.SetUserAdmin(r.Context(), targetID, req.IsAdmin); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		s.logger.Error("admin_set_role_failed", "target_id", targetID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to update user role")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "is_admin": req.IsAdmin})
}

func (s *Server) handleAdminDeleteUser(w http.ResponseWriter, r *http.Request) {
	if s.adminStore == nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	actor := userFromContext(r.Context())
	targetID := strings.TrimSpace(chi.URLParam(r, "id"))
	if targetID == "" {
		writeError(w, http.StatusBadRequest, "missing user id")
		return
	}
	if targetID == actor.ID {
		writeError(w, http.StatusBadRequest, "you cannot delete your own admin account")
		return
	}

	if err := s.adminStore.DeleteUser(r.Context(), targetID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		s.logger.Error("admin_delete_user_failed", "target_id", targetID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to delete user")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
