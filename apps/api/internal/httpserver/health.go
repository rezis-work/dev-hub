package httpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type DependencyHealth struct {
	Status   string `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
}

type HealthResponse struct {
	Status       string                      `json:"status"`
	Service      string                      `json:"service"`
	Version      string                      `json:"version"`
	Dependencies map[string]DependencyHealth `json:"dependencies"`
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	deps := make(map[string]DependencyHealth)
	overall := "ok"

	// 1. PostgreSQL check
	if s.db != nil {
		if err := s.db.Ping(ctx); err != nil {
			deps["postgres"] = DependencyHealth{Status: "down", Detail: err.Error()}
			overall = "degraded"
		} else {
			deps["postgres"] = DependencyHealth{Status: "ok"}
		}
	} else {
		deps["postgres"] = DependencyHealth{Status: "not_configured"}
		overall = "degraded"
	}

	// 2. Redis check
	if s.redis != nil {
		if err := s.redis.Ping(ctx).Err(); err != nil {
			deps["redis"] = DependencyHealth{Status: "down", Detail: err.Error()}
			overall = "degraded"
		} else {
			deps["redis"] = DependencyHealth{Status: "ok"}
		}
	} else {
		deps["redis"] = DependencyHealth{Status: "not_configured"}
		overall = "degraded"
	}

	// 3. Python AI Service check
	if s.aiClient != nil {
		aiHealth, err := s.aiClient.Health(ctx)
		if err != nil {
			deps["ai_service"] = DependencyHealth{Status: "down", Detail: err.Error()}
			overall = "degraded"
		} else {
			deps["ai_service"] = DependencyHealth{
				Status:   aiHealth.Status,
				Provider: aiHealth.Provider,
				Model:    aiHealth.Model,
			}
		}
	} else {
		deps["ai_service"] = DependencyHealth{Status: "not_configured"}
		overall = "degraded"
	}

	// 4. Media Storage check
	if s.cfg.S3Enabled() {
		provider := "s3"
		if strings.Contains(s.cfg.S3Endpoint, "tigris") {
			provider = "tigris"
		}
		deps["storage"] = DependencyHealth{
			Status:   "ok",
			Provider: provider,
			Model:    s.cfg.S3Bucket,
		}
	} else if s.mediaStore != nil {
		deps["storage"] = DependencyHealth{
			Status:   "ok",
			Provider: "postgres",
		}
	}

	// 5. Stream Video Calls check
	if s.cfg.StreamEnabled() {
		deps["video"] = DependencyHealth{
			Status:   "ok",
			Provider: "stream",
		}
	}

	writeJSON(w, http.StatusOK, HealthResponse{
		Status:       overall,
		Service:      "devhub-api",
		Version:      "0.1.0",
		Dependencies: deps,
	})
}

func (s *Server) handleAISmoke(w http.ResponseWriter, r *http.Request) {
	if s.aiClient == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "ai client not configured"})
		return
	}

	prompt := r.URL.Query().Get("prompt")
	if prompt == "" {
		prompt = "DevHub phase 0 check"
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	res, err := s.aiClient.Smoke(ctx, prompt)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
