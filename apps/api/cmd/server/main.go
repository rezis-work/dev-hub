package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/devhub/software-engineer-hub/apps/api/internal/ai"
	"github.com/devhub/software-engineer-hub/apps/api/internal/auth"
	"github.com/devhub/software-engineer-hub/apps/api/internal/config"
	"github.com/devhub/software-engineer-hub/apps/api/internal/database"
	"github.com/devhub/software-engineer-hub/apps/api/internal/httpserver"
	"github.com/devhub/software-engineer-hub/apps/api/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// PostgreSQL pool + automatic embedded migrations on startup
	var dbPool *pgxpool.Pool
	var authStore repository.AuthStore
	var cvStore repository.CVStore
	var projectStore repository.ProjectStore
	var discoveryStore repository.DiscoveryStore
	var copilotStore repository.CopilotStore
	var mediaStore repository.MediaStore
	var meetingStore repository.MeetingStore
	var matchStore repository.MatchStore
	var adminStore repository.AdminStore
	if cfg.DatabaseURL != "" {
		pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
		if err != nil {
			logger.Warn("postgres_pool_init_failed", "error", err)
		} else {
			dbPool = pool
			defer dbPool.Close()
			authStore = repository.NewPostgresAuthStore(dbPool)
			cvStore = repository.NewPostgresCVStore(dbPool)
			projectStore = repository.NewPostgresProjectStore(dbPool)
			discoveryStore = repository.NewPostgresDiscoveryStore(dbPool)
			copilotStore = repository.NewPostgresCopilotStore(dbPool)
			meetingStore = repository.NewPostgresMeetingStore(dbPool)
			matchStore = repository.NewPostgresMatchStore(dbPool)
			adminStore = repository.NewPostgresAdminStore(dbPool)
			pgMediaStore := repository.NewPostgresMediaStore(dbPool)
			mediaStore = pgMediaStore

			if cfg.S3Enabled() {
				s3Store, err := repository.NewS3MediaStore(ctx, repository.S3MediaConfig{
					Bucket:    cfg.S3Bucket,
					Endpoint:  cfg.S3Endpoint,
					Region:    cfg.S3Region,
					AccessKey: cfg.S3AccessKey,
					SecretKey: cfg.S3SecretKey,
				}, pgMediaStore)
				if err != nil {
					logger.Warn("s3_tigris_media_init_failed_using_postgres", "error", err)
				} else {
					mediaStore = s3Store
					logger.Info("media_storage_enabled", "provider", "tigris/s3", "bucket", cfg.S3Bucket)
				}
			}

			migrateCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			if err := database.Migrate(migrateCtx, dbPool, logger); err != nil {
				logger.Warn("postgres_migration_deferred", "error", err)
			} else if cfg.AdminEmail != "" && cfg.AdminPassword != "" {
				if hash, hashErr := auth.HashPassword(cfg.AdminPassword); hashErr != nil {
					logger.Warn("admin_password_hash_failed", "error", hashErr)
				} else if err := authStore.EnsureAdminUser(migrateCtx, cfg.AdminEmail, "rezi", "Rezi", hash); err != nil {
					logger.Warn("admin_seed_failed", "error", err)
				} else {
					logger.Info("admin_user_ensured", "email", cfg.AdminEmail)
				}
			}
			cancel()
		}
	}

	// Redis client
	var rdb *redis.Client
	if cfg.RedisURL != "" {
		opts, err := redis.ParseURL(cfg.RedisURL)
		if err != nil {
			logger.Warn("redis_url_parse_failed", "error", err)
		} else {
			rdb = redis.NewClient(opts)
			defer rdb.Close()
		}
	}

	aiClient := ai.NewClient(cfg.AIServiceURL, cfg.InternalAIToken)
	srv := httpserver.New(cfg, logger, dbPool, rdb, aiClient, authStore, cvStore, projectStore, discoveryStore, copilotStore, mediaStore, meetingStore, matchStore, adminStore)

	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info("devhub_api_starting", "port", cfg.Port, "env", cfg.Env)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http_server_failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("devhub_api_shutting_down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful_shutdown_failed", "error", err)
	}
}
