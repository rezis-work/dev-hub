package httpserver

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/devhub/software-engineer-hub/apps/api/internal/config"
)

func TestSecurityHeadersCORSAndCSRF(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := New(
		config.Config{AppOrigin: "https://devhub.vercel.app,http://localhost:5173"},
		logger, nil, nil, nil, nil, nil, nil, nil, nil,
	)

	// 1. Security headers + allowed CORS origin
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("Origin", "https://devhub.vercel.app")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing nosniff header")
	}
	if rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatalf("missing X-Frame-Options DENY")
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "https://devhub.vercel.app" {
		t.Fatalf("expected allowed CORS origin, got %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}

	// 2. Cross-origin POST from untrusted origin is blocked by CSRF middleware (403)
	evilReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", bytes.NewBufferString(`{}`))
	evilReq.Header.Set("Origin", "https://evil-site.example")
	evilRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(evilRec, evilReq)
	if evilRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 CSRF block for untrusted origin, got %d", evilRec.Code)
	}

	// 3. Trusted origin POST passes CSRF middleware
	okReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", bytes.NewBufferString(`{}`))
	okReq.Header.Set("Origin", "https://devhub.vercel.app")
	okRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for trusted origin POST, got %d", okRec.Code)
	}
}
