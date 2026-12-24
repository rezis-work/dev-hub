package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RecordTokenUsageInput struct {
	UserID           string
	Feature          string
	Model            string
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
	ThreadID         *string
	DefaultLimit     int64
}

type AppendCopilotMessageInput struct {
	ThreadID   string
	Role       string
	Content    string
	Cards      []domain.CopilotCard
	ToolEvents []domain.CopilotToolEvent
	TokensUsed int
	Model      string
}

type CopilotStore interface {
	GetOrCreateQuota(ctx context.Context, userID string, defaultLimit int64) (*domain.AIQuota, error)
	RecordTokenUsage(ctx context.Context, in RecordTokenUsageInput) (*domain.AIQuota, error)

	ListThreads(ctx context.Context, userID string) ([]domain.CopilotThread, error)
	CreateThread(ctx context.Context, userID, title string) (*domain.CopilotThread, error)
	GetThread(ctx context.Context, threadID, userID string) (*domain.CopilotThread, error)
	UpdateThreadTitle(ctx context.Context, threadID, userID, title string) error
	DeleteThread(ctx context.Context, threadID, userID string) error
	ListThreadMessages(ctx context.Context, threadID, userID string) ([]domain.CopilotMessage, error)
	AppendMessage(ctx context.Context, in AppendCopilotMessageInput) (*domain.CopilotMessage, error)
}

type PostgresCopilotStore struct {
	pool *pgxpool.Pool
}

func NewPostgresCopilotStore(pool *pgxpool.Pool) *PostgresCopilotStore {
	return &PostgresCopilotStore{pool: pool}
}

func (s *PostgresCopilotStore) GetOrCreateQuota(ctx context.Context, userID string, defaultLimit int64) (*domain.AIQuota, error) {
	if defaultLimit <= 0 {
		defaultLimit = 50000
	}
	var q domain.AIQuota
	err := s.pool.QueryRow(ctx, `
		INSERT INTO user_ai_quotas (user_id, plan, token_limit, tokens_used)
		VALUES ($1::uuid, 'free', $2, 0)
		ON CONFLICT (user_id) DO NOTHING
		RETURNING user_id::text, plan, token_limit, tokens_used, period_start, updated_at
	`, userID, defaultLimit).Scan(
		&q.UserID, &q.Plan, &q.TokenLimit, &q.TokensUsed, &q.PeriodStart, &q.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		err = s.pool.QueryRow(ctx, `
			SELECT user_id::text, plan, token_limit, tokens_used, period_start, updated_at
			FROM user_ai_quotas
			WHERE user_id = $1::uuid
		`, userID).Scan(
			&q.UserID, &q.Plan, &q.TokenLimit, &q.TokensUsed, &q.PeriodStart, &q.UpdatedAt,
		)
	}
	if err != nil {
		return nil, fmt.Errorf("get/create ai quota: %w", err)
	}
	q.ComputeRemaining()
	return &q, nil
}

func (s *PostgresCopilotStore) RecordTokenUsage(ctx context.Context, in RecordTokenUsageInput) (*domain.AIQuota, error) {
	if in.DefaultLimit <= 0 {
		in.DefaultLimit = 50000
	}
	total := in.TotalTokens
	if total <= 0 {
		total = in.PromptTokens + in.CompletionTokens
	}
	if total < 0 {
		total = 0
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin token ledger tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var q domain.AIQuota
	err = tx.QueryRow(ctx, `
		INSERT INTO user_ai_quotas (user_id, plan, token_limit, tokens_used)
		VALUES ($1::uuid, 'free', $2, $3)
		ON CONFLICT (user_id) DO UPDATE
		SET tokens_used = user_ai_quotas.tokens_used + EXCLUDED.tokens_used,
		    updated_at = now()
		RETURNING user_id::text, plan, token_limit, tokens_used, period_start, updated_at
	`, in.UserID, in.DefaultLimit, total).Scan(
		&q.UserID, &q.Plan, &q.TokenLimit, &q.TokensUsed, &q.PeriodStart, &q.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("update user_ai_quotas: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO ai_token_ledger (user_id, feature, model, prompt_tokens, completion_tokens, total_tokens, thread_id)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7::uuid)
	`, in.UserID, in.Feature, in.Model, in.PromptTokens, in.CompletionTokens, total, in.ThreadID); err != nil {
		return nil, fmt.Errorf("insert ai_token_ledger: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit token usage: %w", err)
	}
	q.ComputeRemaining()
	return &q, nil
}

func (s *PostgresCopilotStore) ListThreads(ctx context.Context, userID string) ([]domain.CopilotThread, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, user_id::text, title, created_at, updated_at
		FROM copilot_threads
		WHERE user_id = $1::uuid
		ORDER BY updated_at DESC
		LIMIT 30
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list copilot threads: %w", err)
	}
	defer rows.Close()

	out := make([]domain.CopilotThread, 0)
	for rows.Next() {
		var t domain.CopilotThread
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan thread: %w", err)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *PostgresCopilotStore) CreateThread(ctx context.Context, userID, title string) (*domain.CopilotThread, error) {
	if title == "" {
		title = "New Copilot Chat"
	}
	var t domain.CopilotThread
	err := s.pool.QueryRow(ctx, `
		INSERT INTO copilot_threads (user_id, title)
		VALUES ($1::uuid, $2)
		RETURNING id::text, user_id::text, title, created_at, updated_at
	`, userID, title).Scan(&t.ID, &t.UserID, &t.Title, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create copilot thread: %w", err)
	}
	return &t, nil
}

func (s *PostgresCopilotStore) GetThread(ctx context.Context, threadID, userID string) (*domain.CopilotThread, error) {
	var t domain.CopilotThread
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, user_id::text, title, created_at, updated_at
		FROM copilot_threads
		WHERE id = $1::uuid AND user_id = $2::uuid
	`, threadID, userID).Scan(&t.ID, &t.UserID, &t.Title, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get copilot thread: %w", err)
	}
	return &t, nil
}

func (s *PostgresCopilotStore) UpdateThreadTitle(ctx context.Context, threadID, userID, title string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE copilot_threads
		SET title = $3, updated_at = now()
		WHERE id = $1::uuid AND user_id = $2::uuid
	`, threadID, userID, title)
	return err
}

func (s *PostgresCopilotStore) DeleteThread(ctx context.Context, threadID, userID string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM copilot_threads WHERE id = $1::uuid AND user_id = $2::uuid`, threadID, userID)
	if err != nil {
		return fmt.Errorf("delete copilot thread: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresCopilotStore) ListThreadMessages(ctx context.Context, threadID, userID string) ([]domain.CopilotMessage, error) {
	if _, err := s.GetThread(ctx, threadID, userID); err != nil {
		return nil, err
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id::text, thread_id::text, role, content, cards, tool_events, tokens_used, model, created_at
		FROM copilot_messages
		WHERE thread_id = $1::uuid
		ORDER BY created_at ASC
		LIMIT 100
	`, threadID)
	if err != nil {
		return nil, fmt.Errorf("list copilot messages: %w", err)
	}
	defer rows.Close()

	out := make([]domain.CopilotMessage, 0)
	for rows.Next() {
		var m domain.CopilotMessage
		var cardsRaw, toolsRaw []byte
		if err := rows.Scan(
			&m.ID, &m.ThreadID, &m.Role, &m.Content, &cardsRaw, &toolsRaw, &m.TokensUsed, &m.Model, &m.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan copilot message: %w", err)
		}
		_ = json.Unmarshal(cardsRaw, &m.Cards)
		_ = json.Unmarshal(toolsRaw, &m.ToolEvents)
		if m.Cards == nil {
			m.Cards = []domain.CopilotCard{}
		}
		if m.ToolEvents == nil {
			m.ToolEvents = []domain.CopilotToolEvent{}
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *PostgresCopilotStore) AppendMessage(ctx context.Context, in AppendCopilotMessageInput) (*domain.CopilotMessage, error) {
	cards := in.Cards
	if cards == nil {
		cards = []domain.CopilotCard{}
	}
	tools := in.ToolEvents
	if tools == nil {
		tools = []domain.CopilotToolEvent{}
	}
	cardsJSON, _ := json.Marshal(cards)
	toolsJSON, _ := json.Marshal(tools)

	var m domain.CopilotMessage
	err := s.pool.QueryRow(ctx, `
		INSERT INTO copilot_messages (thread_id, role, content, cards, tool_events, tokens_used, model)
		VALUES ($1::uuid, $2, $3, $4::jsonb, $5::jsonb, $6, $7)
		RETURNING id::text, thread_id::text, role, content, tokens_used, model, created_at
	`, in.ThreadID, in.Role, in.Content, cardsJSON, toolsJSON, in.TokensUsed, in.Model).Scan(
		&m.ID, &m.ThreadID, &m.Role, &m.Content, &m.TokensUsed, &m.Model, &m.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("append copilot message: %w", err)
	}
	m.Cards = cards
	m.ToolEvents = tools
	_, _ = s.pool.Exec(ctx, `UPDATE copilot_threads SET updated_at = now() WHERE id = $1::uuid`, in.ThreadID)
	return &m, nil
}
