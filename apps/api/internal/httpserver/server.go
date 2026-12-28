package httpserver

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/devhub/software-engineer-hub/apps/api/internal/ai"
	"github.com/devhub/software-engineer-hub/apps/api/internal/config"
	"github.com/devhub/software-engineer-hub/apps/api/internal/messaging"
	"github.com/devhub/software-engineer-hub/apps/api/internal/repository"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Server struct {
	cfg            config.Config
	logger         *slog.Logger
	db             *pgxpool.Pool
	redis          *redis.Client
	aiClient       *ai.Client
	authStore      repository.AuthStore
	cvStore        repository.CVStore
	projectStore   repository.ProjectStore
	discoveryStore repository.DiscoveryStore
	copilotStore   repository.CopilotStore
	mediaStore     repository.MediaStore
	meetingStore   repository.MeetingStore
	matchStore     repository.MatchStore
	adminStore     repository.AdminStore
	broker         *messaging.Broker
	router         chi.Router
}

func New(
	cfg config.Config,
	logger *slog.Logger,
	db *pgxpool.Pool,
	rdb *redis.Client,
	aiClient *ai.Client,
	authStore repository.AuthStore,
	cvStore repository.CVStore,
	projectStore repository.ProjectStore,
	discoveryStore repository.DiscoveryStore,
	copilotStore repository.CopilotStore,
	extraStores ...any,
) *Server {
	var ms repository.MediaStore
	var mts repository.MeetingStore
	var matchSt repository.MatchStore
	var adminSt repository.AdminStore
	for _, st := range extraStores {
		switch v := st.(type) {
		case repository.MediaStore:
			ms = v
		case repository.MeetingStore:
			mts = v
		case repository.MatchStore:
			matchSt = v
		case repository.AdminStore:
			adminSt = v
		}
	}
	s := &Server{
		cfg:            cfg,
		logger:         logger,
		db:             db,
		redis:          rdb,
		aiClient:       aiClient,
		authStore:      authStore,
		cvStore:        cvStore,
		projectStore:   projectStore,
		discoveryStore: discoveryStore,
		copilotStore:   copilotStore,
		mediaStore:     ms,
		meetingStore:   mts,
		matchStore:     matchSt,
		adminStore:     adminSt,
		broker:         messaging.NewBroker(),
	}
	s.router = s.buildRouter()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.router
}

func (s *Server) buildRouter() chi.Router {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(securityHeadersMiddleware)
	r.Use(corsMiddleware(s.cfg.AppOrigin))
	r.Use(csrfOriginMiddleware(s.cfg.AppOrigin))
	r.Use(requestLogger(s.logger))

	r.Get("/healthz", s.handleHealthz)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/status", s.handleHealthz)
		r.Get("/ai/smoke", s.handleAISmoke)

		// Phase 1: Auth
		regLimit := int64(120)
		if s.cfg.IsProd() {
			regLimit = 25
		}
		r.Route("/auth", func(r chi.Router) {
			r.Get("/providers", s.handleAuthProviders)
			r.With(s.rateLimitByIP("auth_register", regLimit, time.Minute)).Post("/register", s.handleRegister)
			r.With(s.rateLimitByIP("auth_login", 40, time.Minute)).Post("/login", s.handleLogin)
			r.Post("/logout", s.handleLogout)
			r.Get("/github", s.handleGitHubStart)
			r.With(s.requireAuth).Get("/me", s.handleMe)
		})

		// Phase 1: Developer Profiles
		r.Get("/users/{username}", s.handleGetPublicProfile)
		r.Get("/users/{username}/cvs", s.handleListPublicUserCVs)
		r.With(s.optionalAuth).Get("/users/{username}/projects", s.handleListUserProjects)
		r.With(s.requireAuth).Patch("/profile", s.handleUpdateProfile)

		// Phase 2: AI-Powered CV Builder
		r.Get("/cvs/public/{slug}", s.handleGetPublicCV)
		r.Route("/cvs", func(r chi.Router) {
			r.Use(s.requireAuth)
			r.Get("/", s.handleListMyCVs)
			r.Post("/", s.handleCreateCV)
			r.Post("/ai/bootstrap", s.handleBootstrapCV)
			r.Post("/ai/fetch-job", s.handleFetchJobPosting)
			r.Post("/ai/generate", s.handleGenerateCVWithAI)
			r.Get("/{id}", s.handleGetMyCV)
			r.Put("/{id}", s.handleUpdateCV)
			r.Delete("/{id}", s.handleDeleteCV)
			r.Post("/{id}/ai/enhance-bullet", s.handleEnhanceCVBullet)
			r.Post("/{id}/ai/tailor", s.handleTailorCV)
			r.Post("/{id}/ai/assist", s.handleAssistCV)
			r.Post("/{id}/ai/create-tailored", s.handleCreateTailoredCV)
		})

		// Phase 3: Project Publishing & Interactive Feed
		r.With(s.optionalAuth).Get("/feed", s.handleListFeed)
		r.Route("/projects", func(r chi.Router) {
			r.With(s.requireAuth).Post("/", s.handleCreateProject)
			r.With(s.optionalAuth).Get("/{slug}", s.handleGetProject)
			r.With(s.requireAuth).Put("/{slug}", s.handleUpdateProject)
			r.With(s.requireAuth).Delete("/{slug}", s.handleDeleteProject)
			r.With(s.requireAuth).Post("/{slug}/upvote", s.handleToggleUpvote)
			r.With(s.requireAuth).Post("/{slug}/bookmark", s.handleToggleBookmark)
			r.Get("/{slug}/comments", s.handleListComments)
			r.With(s.requireAuth).Post("/{slug}/comments", s.handleCreateComment)
			r.With(s.requireAuth).Delete("/{slug}/comments/{commentID}", s.handleDeleteComment)
		})

		// Phase 4: Co-Founder Discovery, Startup Matching & Messaging
		r.Get("/builders", s.handleListBuilders)
		r.With(s.optionalAuth).Get("/startups", s.handleListStartups)

		r.Route("/connections", func(r chi.Router) {
			r.Use(s.requireAuth)
			r.Get("/", s.handleListConnections)
			r.Post("/", s.handleCreateConnection)
			r.Post("/{id}/respond", s.handleRespondConnection)
		})

		r.Route("/messages", func(r chi.Router) {
			r.Use(s.requireAuth)
			r.Get("/stream", s.handleMessagesStream)
			r.Get("/conversations", s.handleListConversations)
			r.Post("/conversations", s.handleStartConversation)
			r.Get("/conversations/{id}", s.handleListMessages)
			r.Post("/conversations/{id}", s.handleSendMessage)
		})

		// Media Uploads (Profile Avatars & Project/Startup Cover Images)
		r.Get("/media/{id}", s.handleServeMedia)
		r.With(s.requireAuth, s.rateLimitByIP("media_upload", 30, time.Minute)).Post("/uploads/image", s.handleUploadImage)

		// Video Calls & Founder/Interview Scheduling (Stream Video)
		r.Route("/calls", func(r chi.Router) {
			r.Use(s.requireAuth)
			r.Post("/token", s.handleCreateStreamToken)
			r.Get("/meetings", s.handleListMeetings)
			r.Post("/meetings", s.handleCreateMeeting)
			r.Get("/meetings/{callID}", s.handleGetMeeting)
			r.Patch("/meetings/{callID}", s.handleUpdateMeetingStatus)
		})

		// Tinder-Style Swipe Matching (Founders & Engineers <-> Marketing Specialists & Startups)
		r.Route("/match", func(r chi.Router) {
			r.Use(s.requireAuth)
			r.Get("/deck", s.handleGetSwipeDeck)
			r.Post("/swipe", s.handleRecordSwipe)
			r.Get("/incoming", s.handleListIncomingSwipes)
			r.Post("/incoming/{id}/respond", s.handleRespondIncomingSwipe)
			r.Get("/matches", s.handleListMatches)
			r.Delete("/swipes/passes", s.handleResetPassedSwipes)
		})

		// Admin Console (RBAC protected)
		r.Route("/admin", func(r chi.Router) {
			r.Use(s.requireAuth, s.requireAdmin)
			r.Get("/users", s.handleAdminListUsers)
			r.Patch("/users/{id}/role", s.handleAdminSetUserRole)
			r.Delete("/users/{id}", s.handleAdminDeleteUser)
		})

		// Phase 5: Helper AI ("Hub Copilot") & 50k Free-Plan Token Quota
		r.Route("/ai", func(r chi.Router) {
			r.Use(s.requireAuth)
			r.Get("/quota", s.handleGetAIQuota)
			r.Get("/threads", s.handleListCopilotThreads)
			r.Post("/threads", s.handleCreateCopilotThread)
			r.Get("/threads/{id}", s.handleGetCopilotThread)
			r.Delete("/threads/{id}", s.handleDeleteCopilotThread)
			r.Post("/threads/{id}/messages", s.handleSendCopilotMessage)
		})
	})

	return r
}
