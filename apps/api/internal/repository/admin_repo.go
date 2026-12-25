package repository

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AdminStore interface {
	ListUsers(ctx context.Context, filter domain.AdminUsersFilter, defaultTokenLimit int64) (*domain.AdminUsersPage, error)
	SetUserAdmin(ctx context.Context, userID string, isAdmin bool) error
	DeleteUser(ctx context.Context, userID string) error
}

type PostgresAdminStore struct {
	db *pgxpool.Pool
}

func NewPostgresAdminStore(db *pgxpool.Pool) *PostgresAdminStore {
	return &PostgresAdminStore{db: db}
}

func (s *PostgresAdminStore) ListUsers(
	ctx context.Context,
	filter domain.AdminUsersFilter,
	defaultTokenLimit int64,
) (*domain.AdminUsersPage, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 {
		limit = 15
	}
	if limit > 100 {
		limit = 100
	}
	if defaultTokenLimit <= 0 {
		defaultTokenLimit = 50000
	}

	args := []any{}
	argPos := 1
	nextArg := func(v any) string {
		args = append(args, v)
		p := fmt.Sprintf("$%d", argPos)
		argPos++
		return p
	}

	where := []string{"1=1"}
	if q := strings.TrimSpace(filter.Query); q != "" {
		qLike := nextArg("%" + strings.ToLower(q) + "%")
		where = append(where, fmt.Sprintf(`(
			lower(u.email) LIKE %s
			OR lower(u.username) LIKE %s
			OR lower(p.display_name) LIKE %s
			OR lower(p.headline) LIKE %s
			OR lower(p.location) LIKE %s
			OR lower(array_to_string(p.skills, ' ')) LIKE %s
		)`, qLike, qLike, qLike, qLike, qLike, qLike))
	}

	if rd := strings.ToLower(strings.TrimSpace(filter.RoleDomain)); rd != "" && domain.IsValidRoleDomain(rd) {
		where = append(where, fmt.Sprintf("p.role_domain = %s", nextArg(rd)))
	}
	if av := strings.TrimSpace(filter.Availability); av != "" && domain.IsValidAvailability(av) {
		where = append(where, fmt.Sprintf("p.availability = %s", nextArg(av)))
	}
	switch strings.ToLower(strings.TrimSpace(filter.AdminRole)) {
	case "admin":
		where = append(where, "u.is_admin = TRUE")
	case "member":
		where = append(where, "u.is_admin = FALSE")
	}

	whereSQL := strings.Join(where, " AND ")

	// 1. Filtered total count
	var totalCount int
	countSQL := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM users u
		JOIN profiles p ON p.user_id = u.id
		WHERE %s
	`, whereSQL)
	if err := s.db.QueryRow(ctx, countSQL, args...).Scan(&totalCount); err != nil {
		return nil, fmt.Errorf("count admin users: %w", err)
	}

	totalPages := int(math.Ceil(float64(totalCount) / float64(limit)))
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}
	offset := (page - 1) * limit

	// 2. Determine ORDER BY safely via allowlist
	orderBy := "u.created_at DESC"
	switch strings.ToLower(strings.TrimSpace(filter.Sort)) {
	case "oldest":
		orderBy = "u.created_at ASC"
	case "name":
		orderBy = "lower(p.display_name) ASC, u.created_at DESC"
	case "projects":
		orderBy = "projects_count DESC, u.created_at DESC"
	case "tokens":
		orderBy = "ai_tokens_used DESC, u.created_at DESC"
	}

	tokenLimitArg := nextArg(defaultTokenLimit)
	limitArg := nextArg(limit)
	offsetArg := nextArg(offset)

	querySQL := fmt.Sprintf(`
		SELECT
			u.id::text,
			u.email,
			u.username,
			p.display_name,
			p.avatar_url,
			p.headline,
			p.location,
			p.role_domain,
			p.availability,
			p.years_experience,
			p.skills,
			u.is_admin,
			(SELECT COUNT(*) FROM projects pr WHERE pr.user_id = u.id) AS projects_count,
			(SELECT COUNT(*) FROM cvs c WHERE c.user_id = u.id) AS cvs_count,
			(SELECT COUNT(*) FROM matches m WHERE m.user_one_id = u.id OR m.user_two_id = u.id) AS matches_count,
			COALESCE(q.tokens_used, 0) AS ai_tokens_used,
			COALESCE(q.token_limit, %s) AS ai_token_limit,
			u.created_at
		FROM users u
		JOIN profiles p ON p.user_id = u.id
		LEFT JOIN user_ai_quotas q ON q.user_id = u.id
		WHERE %s
		ORDER BY %s
		LIMIT %s OFFSET %s
	`, tokenLimitArg, whereSQL, orderBy, limitArg, offsetArg)

	rows, err := s.db.Query(ctx, querySQL, args...)
	if err != nil {
		return nil, fmt.Errorf("list admin users: %w", err)
	}
	defer rows.Close()

	users := make([]domain.AdminUserRow, 0, limit)
	for rows.Next() {
		var row domain.AdminUserRow
		var rDomain, avail string
		if err := rows.Scan(
			&row.ID,
			&row.Email,
			&row.Username,
			&row.DisplayName,
			&row.AvatarURL,
			&row.Headline,
			&row.Location,
			&rDomain,
			&avail,
			&row.YearsExperience,
			&row.Skills,
			&row.IsAdmin,
			&row.ProjectsCount,
			&row.CVsCount,
			&row.MatchesCount,
			&row.AITokensUsed,
			&row.AITokenLimit,
			&row.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan admin user row: %w", err)
		}
		row.RoleDomain = domain.NormalizeRoleDomain(rDomain)
		row.Availability = domain.AvailabilityStatus(avail)
		if row.Skills == nil {
			row.Skills = []string{}
		}
		users = append(users, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// 3. Platform-wide live KPIs
	var stats domain.AdminPlatformStats
	err = s.db.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM users),
			(SELECT COUNT(*) FROM users WHERE created_at >= NOW() - INTERVAL '7 days'),
			(SELECT COUNT(*) FROM profiles WHERE role_domain = 'engineering'),
			(SELECT COUNT(*) FROM profiles WHERE role_domain = 'marketing'),
			(SELECT COUNT(*) FROM users WHERE is_admin = TRUE),
			(SELECT COUNT(*) FROM projects),
			(SELECT COUNT(*) FROM cvs),
			(SELECT COUNT(*) FROM matches),
			(SELECT COUNT(*) FROM meetings),
			COALESCE((SELECT SUM(tokens_used) FROM user_ai_quotas), 0)
	`).Scan(
		&stats.TotalUsers,
		&stats.NewLast7Days,
		&stats.EngineersCount,
		&stats.MarketersCount,
		&stats.AdminsCount,
		&stats.TotalProjects,
		&stats.TotalCVs,
		&stats.TotalMatches,
		&stats.TotalMeetings,
		&stats.TotalAITokensUsed,
	)
	if err != nil {
		return nil, fmt.Errorf("query admin platform stats: %w", err)
	}

	return &domain.AdminUsersPage{
		Users:      users,
		Stats:      stats,
		Page:       page,
		Limit:      limit,
		TotalCount: totalCount,
		TotalPages: totalPages,
	}, nil
}

func (s *PostgresAdminStore) SetUserAdmin(ctx context.Context, userID string, isAdmin bool) error {
	tag, err := s.db.Exec(ctx, `
		UPDATE users SET is_admin = $2, updated_at = NOW()
		WHERE id = $1::uuid
	`, userID, isAdmin)
	if err != nil {
		return fmt.Errorf("set user admin: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresAdminStore) DeleteUser(ctx context.Context, userID string) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM users WHERE id = $1::uuid`, userID)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
