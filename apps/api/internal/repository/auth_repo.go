package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
)

type UpdateProfileInput struct {
	DisplayName     string
	Headline        string
	Bio             string
	Location        string
	AvatarURL       string
	GitHubURL       string
	LinkedInURL     string
	WebsiteURL      string
	RoleDomain      domain.RoleDomain
	Availability    domain.AvailabilityStatus
	YearsExperience int
	Skills          []string
}

type AuthStore interface {
	CreateUserWithProfile(ctx context.Context, email, username, displayName, passwordHash string, roleDomain domain.RoleDomain, initialSkills []string) (*domain.AuthenticatedUser, error)
	EnsureAdminUser(ctx context.Context, email, username, displayName, passwordHash string) error
	GetUserCredentialsByEmail(ctx context.Context, email string) (*domain.User, error)
	GetAuthenticatedUserByID(ctx context.Context, userID string) (*domain.AuthenticatedUser, error)
	CreateSession(ctx context.Context, userID, tokenHash, userAgent, ipAddress string, expiresAt time.Time) error
	GetUserBySessionTokenHash(ctx context.Context, tokenHash string) (*domain.AuthenticatedUser, error)
	DeleteSessionByTokenHash(ctx context.Context, tokenHash string) error
	GetPublicProfileByUsername(ctx context.Context, username string) (*domain.PublicProfile, error)
	UpdateProfile(ctx context.Context, userID string, in UpdateProfileInput) (*domain.Profile, error)
}

type PostgresAuthStore struct {
	pool *pgxpool.Pool
}

func NewPostgresAuthStore(pool *pgxpool.Pool) *PostgresAuthStore {
	return &PostgresAuthStore{pool: pool}
}

func (s *PostgresAuthStore) CreateUserWithProfile(ctx context.Context, email, username, displayName, passwordHash string, roleDomain domain.RoleDomain, initialSkills []string) (*domain.AuthenticatedUser, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var u domain.AuthenticatedUser
	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, username, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id::text, email, username, is_admin, created_at
	`, strings.ToLower(email), strings.ToLower(username), passwordHash).Scan(
		&u.ID, &u.Email, &u.Username, &u.IsAdmin, &u.CreatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrAlreadyExists
		}
		return nil, fmt.Errorf("insert user: %w", err)
	}

	rDomain := domain.NormalizeRoleDomain(string(roleDomain))
	skills := initialSkills
	if skills == nil {
		skills = []string{}
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO profiles (user_id, display_name, role_domain, skills)
		VALUES ($1::uuid, $2, $3, $4)
		RETURNING user_id::text, display_name, headline, bio, location, avatar_url,
		          github_url, linkedin_url, website_url, role_domain, availability, years_experience, skills, updated_at
	`, u.ID, displayName, string(rDomain), skills).Scan(
		&u.Profile.UserID,
		&u.Profile.DisplayName,
		&u.Profile.Headline,
		&u.Profile.Bio,
		&u.Profile.Location,
		&u.Profile.AvatarURL,
		&u.Profile.GitHubURL,
		&u.Profile.LinkedInURL,
		&u.Profile.WebsiteURL,
		&u.Profile.RoleDomain,
		&u.Profile.Availability,
		&u.Profile.YearsExperience,
		&u.Profile.Skills,
		&u.Profile.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert profile: %w", err)
	}
	if u.Profile.Skills == nil {
		u.Profile.Skills = []string{}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}
	return &u, nil
}

func (s *PostgresAuthStore) EnsureAdminUser(ctx context.Context, email, username, displayName, passwordHash string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	username = strings.ToLower(strings.TrimSpace(username))
	if email == "" || passwordHash == "" {
		return nil
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin ensure admin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// If email already exists, promote to admin and sync password hash from env
	var existingID string
	err = tx.QueryRow(ctx, `
		UPDATE users
		SET is_admin = TRUE, password_hash = $2, updated_at = NOW()
		WHERE email = $1
		RETURNING id::text
	`, email, passwordHash).Scan(&existingID)
	if err == nil {
		return tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("promote existing admin: %w", err)
	}

	// Ensure username doesn't collide
	candidate := username
	var taken bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)`, candidate).Scan(&taken); err == nil && taken {
		candidate = username + "_admin"
	}

	var newID string
	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, username, password_hash, is_admin)
		VALUES ($1, $2, $3, TRUE)
		RETURNING id::text
	`, email, candidate, passwordHash).Scan(&newID)
	if err != nil {
		return fmt.Errorf("insert admin user: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO profiles (user_id, display_name, headline, role_domain, availability)
		VALUES ($1::uuid, $2, 'DevHub Admin & Founder', 'engineering', 'hiring')
	`, newID, displayName)
	if err != nil {
		return fmt.Errorf("insert admin profile: %w", err)
	}
	return tx.Commit(ctx)
}

func (s *PostgresAuthStore) GetUserCredentialsByEmail(ctx context.Context, email string) (*domain.User, error) {
	var u domain.User
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, email, username, password_hash, is_admin, created_at, updated_at
		FROM users
		WHERE email = $1
	`, strings.ToLower(email)).Scan(
		&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.IsAdmin, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query user by email: %w", err)
	}
	return &u, nil
}

func (s *PostgresAuthStore) GetAuthenticatedUserByID(ctx context.Context, userID string) (*domain.AuthenticatedUser, error) {
	var u domain.AuthenticatedUser
	err := s.pool.QueryRow(ctx, `
		SELECT u.id::text, u.email, u.username, u.is_admin, u.created_at,
		       p.user_id::text, p.display_name, p.headline, p.bio, p.location, p.avatar_url,
		       p.github_url, p.linkedin_url, p.website_url, p.role_domain, p.availability, p.years_experience, p.skills, p.updated_at
		FROM users u
		JOIN profiles p ON p.user_id = u.id
		WHERE u.id = $1::uuid
	`, userID).Scan(
		&u.ID, &u.Email, &u.Username, &u.IsAdmin, &u.CreatedAt,
		&u.Profile.UserID, &u.Profile.DisplayName, &u.Profile.Headline, &u.Profile.Bio,
		&u.Profile.Location, &u.Profile.AvatarURL, &u.Profile.GitHubURL, &u.Profile.LinkedInURL,
		&u.Profile.WebsiteURL, &u.Profile.RoleDomain, &u.Profile.Availability, &u.Profile.YearsExperience,
		&u.Profile.Skills, &u.Profile.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query authenticated user: %w", err)
	}
	if u.Profile.Skills == nil {
		u.Profile.Skills = []string{}
	}
	return &u, nil
}

func (s *PostgresAuthStore) CreateSession(ctx context.Context, userID, tokenHash, userAgent, ipAddress string, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO sessions (user_id, token_hash, user_agent, ip_address, expires_at)
		VALUES ($1::uuid, $2, $3, $4, $5)
	`, userID, tokenHash, userAgent, ipAddress, expiresAt)
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

func (s *PostgresAuthStore) GetUserBySessionTokenHash(ctx context.Context, tokenHash string) (*domain.AuthenticatedUser, error) {
	var u domain.AuthenticatedUser
	err := s.pool.QueryRow(ctx, `
		SELECT u.id::text, u.email, u.username, u.is_admin, u.created_at,
		       p.user_id::text, p.display_name, p.headline, p.bio, p.location, p.avatar_url,
		       p.github_url, p.linkedin_url, p.website_url, p.role_domain, p.availability, p.years_experience, p.skills, p.updated_at
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		JOIN profiles p ON p.user_id = u.id
		WHERE s.token_hash = $1 AND s.expires_at > now()
	`, tokenHash).Scan(
		&u.ID, &u.Email, &u.Username, &u.IsAdmin, &u.CreatedAt,
		&u.Profile.UserID, &u.Profile.DisplayName, &u.Profile.Headline, &u.Profile.Bio,
		&u.Profile.Location, &u.Profile.AvatarURL, &u.Profile.GitHubURL, &u.Profile.LinkedInURL,
		&u.Profile.WebsiteURL, &u.Profile.RoleDomain, &u.Profile.Availability, &u.Profile.YearsExperience,
		&u.Profile.Skills, &u.Profile.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query session user: %w", err)
	}
	if u.Profile.Skills == nil {
		u.Profile.Skills = []string{}
	}
	return &u, nil
}

func (s *PostgresAuthStore) DeleteSessionByTokenHash(ctx context.Context, tokenHash string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (s *PostgresAuthStore) GetPublicProfileByUsername(ctx context.Context, username string) (*domain.PublicProfile, error) {
	var out domain.PublicProfile
	err := s.pool.QueryRow(ctx, `
		SELECT u.username, u.created_at,
		       p.user_id::text, p.display_name, p.headline, p.bio, p.location, p.avatar_url,
		       p.github_url, p.linkedin_url, p.website_url, p.role_domain, p.availability, p.years_experience, p.skills, p.updated_at
		FROM users u
		JOIN profiles p ON p.user_id = u.id
		WHERE u.username = $1
	`, strings.ToLower(username)).Scan(
		&out.Username, &out.CreatedAt,
		&out.Profile.UserID, &out.Profile.DisplayName, &out.Profile.Headline, &out.Profile.Bio,
		&out.Profile.Location, &out.Profile.AvatarURL, &out.Profile.GitHubURL, &out.Profile.LinkedInURL,
		&out.Profile.WebsiteURL, &out.Profile.RoleDomain, &out.Profile.Availability, &out.Profile.YearsExperience,
		&out.Profile.Skills, &out.Profile.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query public profile: %w", err)
	}
	if out.Profile.Skills == nil {
		out.Profile.Skills = []string{}
	}
	return &out, nil
}

func (s *PostgresAuthStore) UpdateProfile(ctx context.Context, userID string, in UpdateProfileInput) (*domain.Profile, error) {
	skills := in.Skills
	if skills == nil {
		skills = []string{}
	}

	rDomain := domain.NormalizeRoleDomain(string(in.RoleDomain))
	var p domain.Profile
	err := s.pool.QueryRow(ctx, `
		UPDATE profiles
		SET display_name = $2,
		    headline = $3,
		    bio = $4,
		    location = $5,
		    avatar_url = $6,
		    github_url = $7,
		    linkedin_url = $8,
		    website_url = $9,
		    role_domain = $10,
		    availability = $11,
		    years_experience = $12,
		    skills = $13,
		    updated_at = now()
		WHERE user_id = $1::uuid
		RETURNING user_id::text, display_name, headline, bio, location, avatar_url,
		          github_url, linkedin_url, website_url, role_domain, availability, years_experience, skills, updated_at
	`,
		userID,
		in.DisplayName,
		in.Headline,
		in.Bio,
		in.Location,
		in.AvatarURL,
		in.GitHubURL,
		in.LinkedInURL,
		in.WebsiteURL,
		string(rDomain),
		string(in.Availability),
		in.YearsExperience,
		skills,
	).Scan(
		&p.UserID, &p.DisplayName, &p.Headline, &p.Bio, &p.Location, &p.AvatarURL,
		&p.GitHubURL, &p.LinkedInURL, &p.WebsiteURL, &p.RoleDomain, &p.Availability, &p.YearsExperience,
		&p.Skills, &p.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update profile: %w", err)
	}
	if p.Skills == nil {
		p.Skills = []string{}
	}
	return &p, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
