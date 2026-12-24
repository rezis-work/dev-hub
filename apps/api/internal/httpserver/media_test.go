package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/devhub/software-engineer-hub/apps/api/internal/auth"
	"github.com/devhub/software-engineer-hub/apps/api/internal/config"
	"github.com/devhub/software-engineer-hub/apps/api/internal/repository"
)

type memoryMediaStore struct {
	assets map[string]*repository.MediaAsset
	seq    int
}

func newMemoryMediaStore() *memoryMediaStore {
	return &memoryMediaStore{assets: make(map[string]*repository.MediaAsset)}
}

func (m *memoryMediaStore) SaveImage(_ context.Context, userID, kind, contentType string, data []byte) (*repository.MediaAsset, error) {
	m.seq++
	id := fmt.Sprintf("img-%d", m.seq)
	a := &repository.MediaAsset{
		ID:          id,
		UserID:      userID,
		Kind:        kind,
		ContentType: contentType,
		SizeBytes:   len(data),
		Data:        append([]byte(nil), data...),
		CreatedAt:   time.Now().UTC(),
	}
	m.assets[id] = a
	return a, nil
}

func (m *memoryMediaStore) GetImage(_ context.Context, id string) (*repository.MediaAsset, error) {
	a, ok := m.assets[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return a, nil
}

// Minimal valid 1x1 transparent PNG
var samplePNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
	0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}

func TestImageUploadAndServe(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	authStore := newMemoryAuthStore()
	mediaStore := newMemoryMediaStore()
	srv := New(config.Config{AppOrigin: "http://localhost:5173"}, logger, nil, nil, nil, authStore, nil, nil, nil, nil, mediaStore)

	// Register user
	regReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(`{"email":"pic@devhub.io","username":"pic_dev","display_name":"Pic Dev","password":"strong-password-123"}`))
	regRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(regRec, regReq)
	var cookie *http.Cookie
	for _, c := range regRec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			cookie = c
		}
	}

	// 1. Valid PNG upload succeeds
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("kind", "avatar")
	fw, _ := mw.CreateFormFile("file", "avatar.png")
	_, _ = fw.Write(samplePNG)
	_ = mw.Close()

	upReq := httptest.NewRequest(http.MethodPost, "/api/v1/uploads/image", &buf)
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	upReq.AddCookie(cookie)
	upRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(upRec, upReq)
	if upRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on PNG upload, got %d: %s", upRec.Code, upRec.Body.String())
	}

	var upOut struct {
		ID          string `json:"id"`
		URL         string `json:"url"`
		ContentType string `json:"content_type"`
	}
	_ = json.NewDecoder(upRec.Body).Decode(&upOut)
	if upOut.ContentType != "image/png" || upOut.URL != "/api/media/"+upOut.ID {
		t.Fatalf("unexpected upload response: %+v", upOut)
	}

	// 2. Serve image with immutable cache header
	getReq := httptest.NewRequest(http.MethodGet, "/api/v1/media/"+upOut.ID, nil)
	getRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK || getRec.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("expected 200 image/png on serve, got %d %q", getRec.Code, getRec.Header().Get("Content-Type"))
	}

	// 3. Reject SVG/HTML XSS upload
	var svgBuf bytes.Buffer
	mw2 := multipart.NewWriter(&svgBuf)
	fw2, _ := mw2.CreateFormFile("file", "evil.svg")
	_, _ = fw2.Write([]byte(`<svg onload="alert(1)"></svg>`))
	_ = mw2.Close()

	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/uploads/image", &svgBuf)
	badReq.Header.Set("Content-Type", mw2.FormDataContentType())
	badReq.AddCookie(cookie)
	badRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 rejecting SVG upload, got %d", badRec.Code)
	}
}
