package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MediaAsset struct {
	ID          string
	UserID      string
	Kind        string
	ContentType string
	SizeBytes   int
	Data        []byte
	CreatedAt   time.Time
}

type MediaStore interface {
	SaveImage(ctx context.Context, userID, kind, contentType string, data []byte) (*MediaAsset, error)
	GetImage(ctx context.Context, id string) (*MediaAsset, error)
}

type PostgresMediaStore struct {
	pool *pgxpool.Pool
}

func NewPostgresMediaStore(pool *pgxpool.Pool) *PostgresMediaStore {
	return &PostgresMediaStore{pool: pool}
}

func (s *PostgresMediaStore) SaveImage(ctx context.Context, userID, kind, contentType string, data []byte) (*MediaAsset, error) {
	var m MediaAsset
	err := s.pool.QueryRow(ctx, `
		INSERT INTO media_uploads (user_id, kind, content_type, size_bytes, data)
		VALUES ($1::uuid, $2, $3, $4, $5)
		RETURNING id::text, user_id::text, kind, content_type, size_bytes, created_at
	`, userID, kind, contentType, len(data), data).Scan(
		&m.ID, &m.UserID, &m.Kind, &m.ContentType, &m.SizeBytes, &m.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert media upload: %w", err)
	}
	return &m, nil
}

func (s *PostgresMediaStore) GetImage(ctx context.Context, id string) (*MediaAsset, error) {
	var m MediaAsset
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, user_id::text, kind, content_type, size_bytes, data, created_at
		FROM media_uploads
		WHERE id = $1::uuid
	`, id).Scan(
		&m.ID, &m.UserID, &m.Kind, &m.ContentType, &m.SizeBytes, &m.Data, &m.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get media upload: %w", err)
	}
	return &m, nil
}
