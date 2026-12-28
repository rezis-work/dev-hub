package httpserver

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/devhub/software-engineer-hub/apps/api/internal/repository"
	"github.com/go-chi/chi/v5"
)

const maxImageUploadBytes = 5 << 20 // 5 MiB

var allowedImageMIME = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
	"image/gif":  true,
}

var safeMediaPathPattern = regexp.MustCompile(`^/api/media/[a-zA-Z0-9-]+$`)
var safeAvatarPathPattern = regexp.MustCompile(`^/avatars/[a-z0-9-]+\.webp$`)

func isValidImageURL(raw string) bool {
	if safeMediaPathPattern.MatchString(raw) || safeAvatarPathPattern.MatchString(raw) {
		return true
	}
	return isValidHTTPURL(raw)
}

func (s *Server) handleUploadImage(w http.ResponseWriter, r *http.Request) {
	if s.mediaStore == nil {
		writeError(w, http.StatusServiceUnavailable, "media storage unavailable")
		return
	}
	user := userFromContext(r.Context())

	// Allow tiny overhead for multipart boundaries on top of 5 MiB file limit
	r.Body = http.MaxBytesReader(w, r.Body, maxImageUploadBytes+256*1024)
	if err := r.ParseMultipartForm(maxImageUploadBytes + 64*1024); err != nil {
		writeError(w, http.StatusBadRequest, "file too large (max 5 MB) or invalid multipart upload")
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing 'file' field in upload")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxImageUploadBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to read uploaded file")
		return
	}
	if len(data) == 0 {
		writeError(w, http.StatusBadRequest, "uploaded file is empty")
		return
	}
	if len(data) > maxImageUploadBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "image exceeds 5 MB limit")
		return
	}

	// Sniff actual magic bytes (never trust client Content-Type; blocks SVG/HTML XSS)
	detected := http.DetectContentType(data)
	if !allowedImageMIME[detected] {
		writeError(w, http.StatusBadRequest, "unsupported image format; upload PNG, JPG, WebP, or GIF")
		return
	}

	kind := strings.ToLower(strings.TrimSpace(r.FormValue("kind")))
	if kind != "avatar" && kind != "project_cover" {
		kind = "general"
	}

	asset, err := s.mediaStore.SaveImage(r.Context(), user.ID, kind, detected, data)
	if err != nil {
		s.logger.Error("save_media_upload_failed", "user_id", user.ID, "error", err)
		writeError(w, http.StatusInternalServerError, "failed to store image")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":           asset.ID,
		"url":          "/api/media/" + asset.ID,
		"content_type": asset.ContentType,
		"size_bytes":   asset.SizeBytes,
	})
}

func (s *Server) handleServeMedia(w http.ResponseWriter, r *http.Request) {
	if s.mediaStore == nil {
		writeError(w, http.StatusServiceUnavailable, "media storage unavailable")
		return
	}
	id := strings.TrimSpace(chi.URLParam(r, "id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing media id")
		return
	}

	etag := fmt.Sprintf(`"%s"`, id)
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	asset, err := s.mediaStore.GetImage(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "image not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load image")
		return
	}

	w.Header().Set("Content-Type", asset.ContentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("ETag", etag)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(asset.Data)
}
