package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CreateProjectInput struct {
	UserID              string
	Slug                string
	Title               string
	Tagline             string
	Description         string
	Stage               domain.ProjectStage
	LookingForCofounder bool
	TechStack           []string
	OpenRoles           []string
	RepoURL             string
	DemoURL             string
	CoverImageURL       string
}

type UpdateProjectInput struct {
	Slug                string
	UserID              string
	Title               string
	Tagline             string
	Description         string
	Stage               domain.ProjectStage
	LookingForCofounder bool
	TechStack           []string
	OpenRoles           []string
	RepoURL             string
	DemoURL             string
	CoverImageURL       string
}

type ToggleResult struct {
	Active bool `json:"active"`
	Count  int  `json:"count,omitempty"`
}

type ProjectStore interface {
	ListFeed(ctx context.Context, filter domain.FeedFilter, viewerUserID string) ([]domain.Project, error)
	GetBySlug(ctx context.Context, slug, viewerUserID string) (*domain.Project, error)
	Create(ctx context.Context, in CreateProjectInput) (*domain.Project, error)
	Update(ctx context.Context, in UpdateProjectInput) (*domain.Project, error)
	Delete(ctx context.Context, slug, userID string) error
	ToggleUpvote(ctx context.Context, slug, userID string) (*ToggleResult, error)
	ToggleBookmark(ctx context.Context, slug, userID string) (*ToggleResult, error)
	ListComments(ctx context.Context, slug string) ([]domain.ProjectComment, error)
	CreateComment(ctx context.Context, slug, userID string, parentID *string, body string) (*domain.ProjectComment, error)
	DeleteComment(ctx context.Context, slug, commentID, userID string) error
}

type PostgresProjectStore struct {
	pool *pgxpool.Pool
}

func NewPostgresProjectStore(pool *pgxpool.Pool) *PostgresProjectStore {
	return &PostgresProjectStore{pool: pool}
}

func (s *PostgresProjectStore) ListFeed(ctx context.Context, filter domain.FeedFilter, viewerUserID string) ([]domain.Project, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	args := []any{}
	argPos := 1
	nextArg := func(v any) string {
		args = append(args, v)
		p := fmt.Sprintf("$%d", argPos)
		argPos++
		return p
	}

	viewerExprUpvoted := "false"
	viewerExprBookmarked := "false"
	if viewerUserID != "" {
		vArg := nextArg(viewerUserID)
		viewerExprUpvoted = fmt.Sprintf("EXISTS(SELECT 1 FROM project_upvotes pu WHERE pu.project_id = pr.id AND pu.user_id = %s::uuid)", vArg)
		viewerExprBookmarked = fmt.Sprintf("EXISTS(SELECT 1 FROM project_bookmarks pb WHERE pb.project_id = pr.id AND pb.user_id = %s::uuid)", vArg)
	}

	where := []string{"1=1"}
	if filter.Sort == "cofounders" {
		where = append(where, "(pr.looking_for_cofounder = true OR cardinality(pr.open_roles) > 0)")
	}
	if tag := strings.TrimSpace(filter.Tag); tag != "" {
		tArg := nextArg(strings.ToLower(tag))
		where = append(where, fmt.Sprintf("EXISTS(SELECT 1 FROM unnest(pr.tech_stack) t WHERE lower(t) = %s)", tArg))
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		qArg := nextArg("%" + strings.ToLower(q) + "%")
		where = append(where, fmt.Sprintf("(lower(pr.title) LIKE %s OR lower(pr.tagline) LIKE %s OR lower(pr.description) LIKE %s)", qArg, qArg, qArg))
	}
	if username := strings.TrimSpace(filter.Username); username != "" {
		uArg := nextArg(strings.ToLower(strings.TrimPrefix(username, "@")))
		where = append(where, fmt.Sprintf("u.username = %s", uArg))
	}
	if filter.BookmarkedOnly && viewerUserID != "" {
		bArg := nextArg(viewerUserID)
		where = append(where, fmt.Sprintf("EXISTS(SELECT 1 FROM project_bookmarks pb2 WHERE pb2.project_id = pr.id AND pb2.user_id = %s::uuid)", bArg))
	}

	orderBy := "pr.created_at DESC"
	if filter.Sort == "trending" || filter.Sort == "" {
		// HackerNews/ProductHunt-inspired gravity score: rewards upvotes + discussion while keeping fresh launches high.
		orderBy = "((pr.upvotes_count + pr.comments_count * 0.5 + 1.0) / POWER(GREATEST(EXTRACT(EPOCH FROM (now() - pr.created_at)) / 3600.0, 0.0) + 2.0, 1.3)) DESC, pr.created_at DESC"
	}

	limitArg := nextArg(limit)
	offsetArg := nextArg(offset)

	query := fmt.Sprintf(`
		SELECT pr.id::text, pr.slug, pr.title, pr.tagline, pr.description, pr.stage,
		       pr.looking_for_cofounder, pr.tech_stack, pr.open_roles,
		       pr.repo_url, pr.demo_url, pr.cover_image_url,
		       pr.upvotes_count, pr.comments_count,
		       %s AS has_upvoted,
		       %s AS has_bookmarked,
		       u.id::text, u.username, p.display_name, p.headline, p.avatar_url, p.availability,
		       pr.created_at, pr.updated_at
		FROM projects pr
		JOIN users u ON u.id = pr.user_id
		JOIN profiles p ON p.user_id = u.id
		WHERE %s
		ORDER BY %s
		LIMIT %s OFFSET %s
	`, viewerExprUpvoted, viewerExprBookmarked, strings.Join(where, " AND "), orderBy, limitArg, offsetArg)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list feed: %w", err)
	}
	defer rows.Close()

	out := make([]domain.Project, 0)
	for rows.Next() {
		var pr domain.Project
		if err := rows.Scan(
			&pr.ID, &pr.Slug, &pr.Title, &pr.Tagline, &pr.Description, &pr.Stage,
			&pr.LookingForCofounder, &pr.TechStack, &pr.OpenRoles,
			&pr.RepoURL, &pr.DemoURL, &pr.CoverImageURL,
			&pr.UpvotesCount, &pr.CommentsCount,
			&pr.HasUpvoted, &pr.HasBookmarked,
			&pr.Author.UserID, &pr.Author.Username, &pr.Author.DisplayName,
			&pr.Author.Headline, &pr.Author.AvatarURL, &pr.Author.Availability,
			&pr.CreatedAt, &pr.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan feed project: %w", err)
		}
		pr.Normalize()
		out = append(out, pr)
	}
	return out, rows.Err()
}

func (s *PostgresProjectStore) GetBySlug(ctx context.Context, slug, viewerUserID string) (*domain.Project, error) {
	viewerExprUpvoted := "false"
	viewerExprBookmarked := "false"
	args := []any{strings.ToLower(strings.TrimSpace(slug))}
	if viewerUserID != "" {
		args = append(args, viewerUserID)
		viewerExprUpvoted = "EXISTS(SELECT 1 FROM project_upvotes pu WHERE pu.project_id = pr.id AND pu.user_id = $2::uuid)"
		viewerExprBookmarked = "EXISTS(SELECT 1 FROM project_bookmarks pb WHERE pb.project_id = pr.id AND pb.user_id = $2::uuid)"
	}

	query := fmt.Sprintf(`
		SELECT pr.id::text, pr.slug, pr.title, pr.tagline, pr.description, pr.stage,
		       pr.looking_for_cofounder, pr.tech_stack, pr.open_roles,
		       pr.repo_url, pr.demo_url, pr.cover_image_url,
		       pr.upvotes_count, pr.comments_count,
		       %s AS has_upvoted,
		       %s AS has_bookmarked,
		       u.id::text, u.username, p.display_name, p.headline, p.avatar_url, p.availability,
		       pr.created_at, pr.updated_at
		FROM projects pr
		JOIN users u ON u.id = pr.user_id
		JOIN profiles p ON p.user_id = u.id
		WHERE pr.slug = $1
	`, viewerExprUpvoted, viewerExprBookmarked)

	var pr domain.Project
	err := s.pool.QueryRow(ctx, query, args...).Scan(
		&pr.ID, &pr.Slug, &pr.Title, &pr.Tagline, &pr.Description, &pr.Stage,
		&pr.LookingForCofounder, &pr.TechStack, &pr.OpenRoles,
		&pr.RepoURL, &pr.DemoURL, &pr.CoverImageURL,
		&pr.UpvotesCount, &pr.CommentsCount,
		&pr.HasUpvoted, &pr.HasBookmarked,
		&pr.Author.UserID, &pr.Author.Username, &pr.Author.DisplayName,
		&pr.Author.Headline, &pr.Author.AvatarURL, &pr.Author.Availability,
		&pr.CreatedAt, &pr.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get project by slug: %w", err)
	}
	pr.Normalize()
	return &pr, nil
}

func (s *PostgresProjectStore) Create(ctx context.Context, in CreateProjectInput) (*domain.Project, error) {
	if in.TechStack == nil {
		in.TechStack = []string{}
	}
	if in.OpenRoles == nil {
		in.OpenRoles = []string{}
	}

	var slug string
	err := s.pool.QueryRow(ctx, `
		INSERT INTO projects (
			user_id, slug, title, tagline, description, stage,
			looking_for_cofounder, tech_stack, open_roles,
			repo_url, demo_url, cover_image_url
		)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING slug
	`,
		in.UserID, in.Slug, in.Title, in.Tagline, in.Description, string(in.Stage),
		in.LookingForCofounder, in.TechStack, in.OpenRoles,
		in.RepoURL, in.DemoURL, in.CoverImageURL,
	).Scan(&slug)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrAlreadyExists
		}
		return nil, fmt.Errorf("insert project: %w", err)
	}
	return s.GetBySlug(ctx, slug, in.UserID)
}

func (s *PostgresProjectStore) Update(ctx context.Context, in UpdateProjectInput) (*domain.Project, error) {
	if in.TechStack == nil {
		in.TechStack = []string{}
	}
	if in.OpenRoles == nil {
		in.OpenRoles = []string{}
	}

	tag, err := s.pool.Exec(ctx, `
		UPDATE projects
		SET title = $3,
		    tagline = $4,
		    description = $5,
		    stage = $6,
		    looking_for_cofounder = $7,
		    tech_stack = $8,
		    open_roles = $9,
		    repo_url = $10,
		    demo_url = $11,
		    cover_image_url = $12,
		    updated_at = now()
		WHERE slug = $1 AND user_id = $2::uuid
	`,
		strings.ToLower(strings.TrimSpace(in.Slug)), in.UserID,
		in.Title, in.Tagline, in.Description, string(in.Stage),
		in.LookingForCofounder, in.TechStack, in.OpenRoles,
		in.RepoURL, in.DemoURL, in.CoverImageURL,
	)
	if err != nil {
		return nil, fmt.Errorf("update project: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return s.GetBySlug(ctx, in.Slug, in.UserID)
}

func (s *PostgresProjectStore) Delete(ctx context.Context, slug, userID string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM projects WHERE slug = $1 AND user_id = $2::uuid`,
		strings.ToLower(strings.TrimSpace(slug)), userID)
	if err != nil {
		return fmt.Errorf("delete project: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresProjectStore) ToggleUpvote(ctx context.Context, slug, userID string) (*ToggleResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin upvote tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var projectID string
	err = tx.QueryRow(ctx, `SELECT id::text FROM projects WHERE slug = $1`, strings.ToLower(strings.TrimSpace(slug))).Scan(&projectID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lookup project for upvote: %w", err)
	}

	tag, err := tx.Exec(ctx, `DELETE FROM project_upvotes WHERE project_id = $1::uuid AND user_id = $2::uuid`, projectID, userID)
	if err != nil {
		return nil, fmt.Errorf("delete upvote: %w", err)
	}

	var active bool
	var count int
	if tag.RowsAffected() > 0 {
		active = false
		err = tx.QueryRow(ctx, `
			UPDATE projects SET upvotes_count = GREATEST(upvotes_count - 1, 0)
			WHERE id = $1::uuid RETURNING upvotes_count
		`, projectID).Scan(&count)
	} else {
		active = true
		if _, err = tx.Exec(ctx, `INSERT INTO project_upvotes (project_id, user_id) VALUES ($1::uuid, $2::uuid)`, projectID, userID); err != nil {
			return nil, fmt.Errorf("insert upvote: %w", err)
		}
		err = tx.QueryRow(ctx, `
			UPDATE projects SET upvotes_count = upvotes_count + 1
			WHERE id = $1::uuid RETURNING upvotes_count
		`, projectID).Scan(&count)
	}
	if err != nil {
		return nil, fmt.Errorf("update upvotes_count: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit upvote: %w", err)
	}
	return &ToggleResult{Active: active, Count: count}, nil
}

func (s *PostgresProjectStore) ToggleBookmark(ctx context.Context, slug, userID string) (*ToggleResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin bookmark tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var projectID string
	err = tx.QueryRow(ctx, `SELECT id::text FROM projects WHERE slug = $1`, strings.ToLower(strings.TrimSpace(slug))).Scan(&projectID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lookup project for bookmark: %w", err)
	}

	tag, err := tx.Exec(ctx, `DELETE FROM project_bookmarks WHERE project_id = $1::uuid AND user_id = $2::uuid`, projectID, userID)
	if err != nil {
		return nil, fmt.Errorf("delete bookmark: %w", err)
	}

	active := false
	if tag.RowsAffected() == 0 {
		active = true
		if _, err := tx.Exec(ctx, `INSERT INTO project_bookmarks (project_id, user_id) VALUES ($1::uuid, $2::uuid)`, projectID, userID); err != nil {
			return nil, fmt.Errorf("insert bookmark: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit bookmark: %w", err)
	}
	return &ToggleResult{Active: active}, nil
}

func (s *PostgresProjectStore) ListComments(ctx context.Context, slug string) ([]domain.ProjectComment, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.id::text, c.project_id::text, c.parent_id::text, c.body,
		       u.id::text, u.username, p.display_name, p.headline, p.avatar_url, p.availability,
		       c.created_at, c.updated_at
		FROM project_comments c
		JOIN projects pr ON pr.id = c.project_id
		JOIN users u ON u.id = c.user_id
		JOIN profiles p ON p.user_id = u.id
		WHERE pr.slug = $1
		ORDER BY c.created_at ASC
	`, strings.ToLower(strings.TrimSpace(slug)))
	if err != nil {
		return nil, fmt.Errorf("list comments: %w", err)
	}
	defer rows.Close()

	out := make([]domain.ProjectComment, 0)
	for rows.Next() {
		var c domain.ProjectComment
		if err := rows.Scan(
			&c.ID, &c.ProjectID, &c.ParentID, &c.Body,
			&c.Author.UserID, &c.Author.Username, &c.Author.DisplayName,
			&c.Author.Headline, &c.Author.AvatarURL, &c.Author.Availability,
			&c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan comment: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *PostgresProjectStore) CreateComment(ctx context.Context, slug, userID string, parentID *string, body string) (*domain.ProjectComment, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin comment tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var projectID string
	err = tx.QueryRow(ctx, `SELECT id::text FROM projects WHERE slug = $1`, strings.ToLower(strings.TrimSpace(slug))).Scan(&projectID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lookup project for comment: %w", err)
	}

	var commentID string
	err = tx.QueryRow(ctx, `
		INSERT INTO project_comments (project_id, user_id, parent_id, body)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4)
		RETURNING id::text
	`, projectID, userID, parentID, body).Scan(&commentID)
	if err != nil {
		return nil, fmt.Errorf("insert comment: %w", err)
	}

	if _, err := tx.Exec(ctx, `UPDATE projects SET comments_count = comments_count + 1 WHERE id = $1::uuid`, projectID); err != nil {
		return nil, fmt.Errorf("increment comments_count: %w", err)
	}

	var out domain.ProjectComment
	err = tx.QueryRow(ctx, `
		SELECT c.id::text, c.project_id::text, c.parent_id::text, c.body,
		       u.id::text, u.username, p.display_name, p.headline, p.avatar_url, p.availability,
		       c.created_at, c.updated_at
		FROM project_comments c
		JOIN users u ON u.id = c.user_id
		JOIN profiles p ON p.user_id = u.id
		WHERE c.id = $1::uuid
	`, commentID).Scan(
		&out.ID, &out.ProjectID, &out.ParentID, &out.Body,
		&out.Author.UserID, &out.Author.Username, &out.Author.DisplayName,
		&out.Author.Headline, &out.Author.AvatarURL, &out.Author.Availability,
		&out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("load created comment: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit comment: %w", err)
	}
	return &out, nil
}

func (s *PostgresProjectStore) DeleteComment(ctx context.Context, slug, commentID, userID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin delete comment tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var projectID string
	err = tx.QueryRow(ctx, `
		DELETE FROM project_comments c
		USING projects pr
		WHERE c.project_id = pr.id
		  AND pr.slug = $1
		  AND c.id = $2::uuid
		  AND c.user_id = $3::uuid
		RETURNING pr.id::text
	`, strings.ToLower(strings.TrimSpace(slug)), commentID, userID).Scan(&projectID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("delete comment: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE projects
		SET comments_count = (SELECT COUNT(*) FROM project_comments WHERE project_id = $1::uuid)
		WHERE id = $1::uuid
	`, projectID); err != nil {
		return fmt.Errorf("recompute comments_count: %w", err)
	}

	return tx.Commit(ctx)
}
