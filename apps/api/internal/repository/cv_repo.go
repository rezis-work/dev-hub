package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CreateCVInput struct {
	UserID         string
	ParentCVID     *string
	Title          string
	ShareSlug      string
	Template       string
	IsPublic       bool
	TargetCompany  string
	TargetRole     string
	JobURL         string
	JobDescription string
	MatchScore     *int
	TailorSummary  *domain.CVTailorSummary
	Content        domain.CVContent
}

type UpdateCVInput struct {
	ID       string
	UserID   string
	Title    string
	Template string
	IsPublic bool
	Content  domain.CVContent
	Note     string
}

type CVStore interface {
	ListByUser(ctx context.Context, userID string) ([]domain.CV, error)
	GetByIDForUser(ctx context.Context, cvID, userID string) (*domain.CV, error)
	GetPublicBySlug(ctx context.Context, slug string) (*domain.CV, error)
	ListPublicByUsername(ctx context.Context, username string) ([]domain.CV, error)
	Create(ctx context.Context, in CreateCVInput) (*domain.CV, error)
	Update(ctx context.Context, in UpdateCVInput) (*domain.CV, error)
	Delete(ctx context.Context, cvID, userID string) error
}

type PostgresCVStore struct {
	pool *pgxpool.Pool
}

func NewPostgresCVStore(pool *pgxpool.Pool) *PostgresCVStore {
	return &PostgresCVStore{pool: pool}
}

const cvSelectColumns = `
	c.id::text, c.user_id::text, u.username, c.parent_cv_id::text, c.title, c.share_slug,
	c.template, c.is_public, c.target_company, c.target_role, c.job_url, c.job_description,
	c.match_score, c.tailor_summary, c.content, c.created_at, c.updated_at
`

func (s *PostgresCVStore) ListByUser(ctx context.Context, userID string) ([]domain.CV, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+cvSelectColumns+`
		FROM cvs c
		JOIN users u ON u.id = c.user_id
		WHERE c.user_id = $1::uuid
		ORDER BY c.updated_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list cvs: %w", err)
	}
	defer rows.Close()

	return scanCVRows(rows)
}

func (s *PostgresCVStore) GetByIDForUser(ctx context.Context, cvID, userID string) (*domain.CV, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT `+cvSelectColumns+`
		FROM cvs c
		JOIN users u ON u.id = c.user_id
		WHERE c.id = $1::uuid AND c.user_id = $2::uuid
	`, cvID, userID)
	cv, err := scanSingleCVRow(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get cv: %w", err)
	}
	return cv, nil
}

func (s *PostgresCVStore) GetPublicBySlug(ctx context.Context, slug string) (*domain.CV, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT `+cvSelectColumns+`
		FROM cvs c
		JOIN users u ON u.id = c.user_id
		WHERE c.share_slug = $1 AND c.is_public = true
	`, strings.ToLower(strings.TrimSpace(slug)))
	cv, err := scanSingleCVRow(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get public cv: %w", err)
	}
	return cv, nil
}

func (s *PostgresCVStore) ListPublicByUsername(ctx context.Context, username string) ([]domain.CV, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+cvSelectColumns+`
		FROM cvs c
		JOIN users u ON u.id = c.user_id
		WHERE u.username = $1 AND c.is_public = true
		ORDER BY c.updated_at DESC
	`, strings.ToLower(strings.TrimSpace(username)))
	if err != nil {
		return nil, fmt.Errorf("list public cvs by username: %w", err)
	}
	defer rows.Close()

	return scanCVRows(rows)
}

func (s *PostgresCVStore) Create(ctx context.Context, in CreateCVInput) (*domain.CV, error) {
	in.Content.Normalize()
	payload, err := json.Marshal(in.Content)
	if err != nil {
		return nil, fmt.Errorf("marshal cv content: %w", err)
	}

	tailorPayload := []byte("{}")
	if in.TailorSummary != nil {
		if b, mErr := json.Marshal(in.TailorSummary); mErr == nil {
			tailorPayload = b
		}
	}

	var cv domain.CV
	var rawContent, rawTailor []byte
	err = s.pool.QueryRow(ctx, `
		INSERT INTO cvs (
			user_id, parent_cv_id, title, share_slug, template, is_public,
			target_company, target_role, job_url, job_description, match_score, tailor_summary, content
		)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12::jsonb, $13::jsonb)
		RETURNING id::text, user_id::text, parent_cv_id::text, title, share_slug, template, is_public,
		          target_company, target_role, job_url, job_description, match_score, tailor_summary,
		          content, created_at, updated_at
	`,
		in.UserID, in.ParentCVID, in.Title, in.ShareSlug, in.Template, in.IsPublic,
		in.TargetCompany, in.TargetRole, in.JobURL, in.JobDescription, in.MatchScore, tailorPayload, payload,
	).Scan(
		&cv.ID, &cv.UserID, &cv.ParentCVID, &cv.Title, &cv.ShareSlug, &cv.Template, &cv.IsPublic,
		&cv.TargetCompany, &cv.TargetRole, &cv.JobURL, &cv.JobDescription, &cv.MatchScore, &rawTailor,
		&rawContent, &cv.CreatedAt, &cv.UpdatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrAlreadyExists
		}
		return nil, fmt.Errorf("insert cv: %w", err)
	}
	_ = json.Unmarshal(rawContent, &cv.Content)
	cv.Content.Normalize()
	cv.TailorSummary = decodeTailorSummary(rawTailor)
	return &cv, nil
}

func (s *PostgresCVStore) Update(ctx context.Context, in UpdateCVInput) (*domain.CV, error) {
	in.Content.Normalize()
	payload, err := json.Marshal(in.Content)
	if err != nil {
		return nil, fmt.Errorf("marshal cv content: %w", err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin cv update tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Snapshot prior content before overwriting
	var prevContent []byte
	err = tx.QueryRow(ctx, `SELECT content FROM cvs WHERE id = $1::uuid AND user_id = $2::uuid`, in.ID, in.UserID).Scan(&prevContent)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load prior cv: %w", err)
	}

	_, _ = tx.Exec(ctx, `INSERT INTO cv_versions (cv_id, note, content) VALUES ($1::uuid, $2, $3::jsonb)`, in.ID, in.Note, prevContent)

	var cv domain.CV
	var rawContent, rawTailor []byte
	err = tx.QueryRow(ctx, `
		UPDATE cvs
		SET title = $3,
		    template = $4,
		    is_public = $5,
		    content = $6::jsonb,
		    updated_at = now()
		WHERE id = $1::uuid AND user_id = $2::uuid
		RETURNING id::text, user_id::text, parent_cv_id::text, title, share_slug, template, is_public,
		          target_company, target_role, job_url, job_description, match_score, tailor_summary,
		          content, created_at, updated_at
	`, in.ID, in.UserID, in.Title, in.Template, in.IsPublic, payload).Scan(
		&cv.ID, &cv.UserID, &cv.ParentCVID, &cv.Title, &cv.ShareSlug, &cv.Template, &cv.IsPublic,
		&cv.TargetCompany, &cv.TargetRole, &cv.JobURL, &cv.JobDescription, &cv.MatchScore, &rawTailor,
		&rawContent, &cv.CreatedAt, &cv.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("update cv: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit cv update: %w", err)
	}

	_ = json.Unmarshal(rawContent, &cv.Content)
	cv.Content.Normalize()
	cv.TailorSummary = decodeTailorSummary(rawTailor)
	return &cv, nil
}

func (s *PostgresCVStore) Delete(ctx context.Context, cvID, userID string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM cvs WHERE id = $1::uuid AND user_id = $2::uuid`, cvID, userID)
	if err != nil {
		return fmt.Errorf("delete cv: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func decodeTailorSummary(raw []byte) *domain.CVTailorSummary {
	if len(raw) == 0 || string(raw) == "{}" || string(raw) == "null" {
		return nil
	}
	var out domain.CVTailorSummary
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	if len(out.MatchedSkills) == 0 && len(out.MissingSkills) == 0 && len(out.KeyChanges) == 0 && len(out.Advice) == 0 && out.CoverPitch == "" {
		return nil
	}
	return &out
}

func scanSingleCVRow(row pgx.Row) (*domain.CV, error) {
	var cv domain.CV
	var rawContent, rawTailor []byte
	if err := row.Scan(
		&cv.ID, &cv.UserID, &cv.AuthorUsername, &cv.ParentCVID, &cv.Title, &cv.ShareSlug,
		&cv.Template, &cv.IsPublic, &cv.TargetCompany, &cv.TargetRole, &cv.JobURL, &cv.JobDescription,
		&cv.MatchScore, &rawTailor, &rawContent, &cv.CreatedAt, &cv.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(rawContent, &cv.Content); err != nil {
		return nil, fmt.Errorf("unmarshal cv: %w", err)
	}
	cv.Content.Normalize()
	cv.TailorSummary = decodeTailorSummary(rawTailor)
	return &cv, nil
}

func scanCVRows(rows pgx.Rows) ([]domain.CV, error) {
	out := make([]domain.CV, 0)
	for rows.Next() {
		var cv domain.CV
		var rawContent, rawTailor []byte
		if err := rows.Scan(
			&cv.ID, &cv.UserID, &cv.AuthorUsername, &cv.ParentCVID, &cv.Title, &cv.ShareSlug,
			&cv.Template, &cv.IsPublic, &cv.TargetCompany, &cv.TargetRole, &cv.JobURL, &cv.JobDescription,
			&cv.MatchScore, &rawTailor, &rawContent, &cv.CreatedAt, &cv.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan cv: %w", err)
		}
		if err := json.Unmarshal(rawContent, &cv.Content); err != nil {
			return nil, fmt.Errorf("unmarshal cv: %w", err)
		}
		cv.Content.Normalize()
		cv.TailorSummary = decodeTailorSummary(rawTailor)
		out = append(out, cv)
	}
	return out, rows.Err()
}
