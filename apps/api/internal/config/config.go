package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                 string
	Env                  string
	AppOrigin            string
	DatabaseURL          string
	RedisURL             string
	AIServiceURL         string
	InternalAIToken      string
	AIFreePlanTokenLimit int64
	SessionSecret        string
	GitHubClientID       string
	GitHubClientSecret   string
	GitHubCallbackURL    string

	// S3 / Tigris Object Storage
	S3Bucket    string
	S3Endpoint  string
	S3Region    string
	S3AccessKey string
	S3SecretKey string

	// Stream Video (in-app founder calls & interviews)
	StreamAPIKey    string
	StreamAPISecret string

	// Seeded Admin Account (configured via env / Fly secrets)
	AdminEmail    string
	AdminPassword string
}

func (c Config) IsProd() bool {
	return strings.EqualFold(c.Env, "production")
}

func (c Config) GitHubOAuthEnabled() bool {
	return c.GitHubClientID != "" && c.GitHubClientSecret != ""
}

func (c Config) S3Enabled() bool {
	return c.S3Bucket != "" && c.S3AccessKey != "" && c.S3SecretKey != ""
}

func (c Config) StreamEnabled() bool {
	return c.StreamAPIKey != "" && c.StreamAPISecret != ""
}

func Load() Config {
	// Best-effort load from monorepo root or local .env in development.
	_ = godotenv.Load("../../.env", ".env")

	freeLimit, err := strconv.ParseInt(getEnv("AI_FREE_PLAN_TOKEN_LIMIT", "50000"), 10, 64)
	if err != nil || freeLimit <= 0 {
		freeLimit = 50000
	}

	return Config{
		Port:                 getEnv("API_PORT", "8080"),
		Env:                  getEnv("API_ENV", "development"),
		AppOrigin:            strings.TrimRight(getEnv("APP_ORIGIN", "http://localhost:5173"), "/"),
		DatabaseURL:          getEnv("DATABASE_URL", "postgres://devhub:devhub_local_password@localhost:5432/devhub?sslmode=disable"),
		RedisURL:             getEnv("REDIS_URL", "redis://localhost:6379/0"),
		AIServiceURL:         strings.TrimRight(getEnv("AI_SERVICE_URL", "http://localhost:8001"), "/"),
		InternalAIToken:      getEnv("INTERNAL_AI_TOKEN", "dev-internal-ai-secret-token"),
		AIFreePlanTokenLimit: freeLimit,
		SessionSecret:        getEnv("SESSION_SECRET", "dev-only-session-secret-change-in-prod"),
		GitHubClientID:       getEnv("GITHUB_CLIENT_ID", ""),
		GitHubClientSecret:   getEnv("GITHUB_CLIENT_SECRET", ""),
		GitHubCallbackURL:    getEnv("GITHUB_CALLBACK_URL", "http://localhost:8080/api/v1/auth/github/callback"),
		S3Bucket:             firstEnv("BUCKET_NAME", "S3_BUCKET"),
		S3Endpoint:           firstEnv("AWS_ENDPOINT_URL_S3", "S3_ENDPOINT"),
		S3Region:             getEnvWithFallback("AWS_REGION", "S3_REGION", "auto"),
		S3AccessKey:          firstEnv("AWS_ACCESS_KEY_ID", "S3_ACCESS_KEY"),
		S3SecretKey:          firstEnv("AWS_SECRET_ACCESS_KEY", "S3_SECRET_KEY"),
		StreamAPIKey:         firstEnv("STREAM_API_KEY", "GETSTREAM_API_KEY"),
		StreamAPISecret:      firstEnv("STREAM_API_SECRET", "GETSTREAM_API_SECRET"),
		AdminEmail:           strings.ToLower(strings.TrimSpace(getEnv("ADMIN_EMAIL", ""))),
		AdminPassword:        getEnv("ADMIN_PASSWORD", ""),
	}
}

func firstEnv(keys ...string) string {
	for _, k := range keys {
		if val := strings.TrimSpace(os.Getenv(k)); val != "" {
			return val
		}
	}
	return ""
}

func getEnvWithFallback(primary, secondary, fallback string) string {
	if v := firstEnv(primary, secondary); v != "" {
		return v
	}
	return fallback
}

func getEnv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}
