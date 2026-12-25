package repository

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/devhub/software-engineer-hub/apps/api/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CreateConnectionInput struct {
	SenderID          string
	RecipientUsername string
	ProjectSlug       string
	RoleTitle         string
	Pitch             string
}

type DiscoveryStore interface {
	SaveProfileEmbedding(ctx context.Context, userID, vectorLiteral string) error
	SaveProjectEmbedding(ctx context.Context, projectID, vectorLiteral string) error
	ListBuilders(ctx context.Context, filter domain.BuilderFilter, queryVectorLiteral string) ([]domain.BuilderCard, error)
	ListStartups(ctx context.Context, filter domain.StartupFilter, viewerUserID, queryVectorLiteral string) ([]domain.StartupCard, error)

	CreateConnectionRequest(ctx context.Context, in CreateConnectionInput) (*domain.ConnectionRequest, error)
	ListConnectionRequests(ctx context.Context, userID string) (incoming []domain.ConnectionRequest, outgoing []domain.ConnectionRequest, err error)
	RespondConnectionRequest(ctx context.Context, requestID, recipientID string, accept bool) (*domain.ConnectionRequest, *domain.ConversationSummary, error)

	GetOrCreateConversationByUsername(ctx context.Context, userID, peerUsername, projectSlug string) (*domain.ConversationSummary, error)
	ListConversations(ctx context.Context, userID string) ([]domain.ConversationSummary, error)
	ListMessages(ctx context.Context, conversationID, userID string) ([]domain.Message, error)
	SendMessage(ctx context.Context, conversationID, senderID, body string) (*domain.Message, string, error) // returns message + peerUserID
}

type PostgresDiscoveryStore struct {
	pool *pgxpool.Pool
}

func NewPostgresDiscoveryStore(pool *pgxpool.Pool) *PostgresDiscoveryStore {
	return &PostgresDiscoveryStore{pool: pool}
}

func (s *PostgresDiscoveryStore) SaveProfileEmbedding(ctx context.Context, userID, vectorLiteral string) error {
	if vectorLiteral == "" {
		return nil
	}
	_, err := s.pool.Exec(ctx, `UPDATE profiles SET embedding = $2::vector WHERE user_id = $1::uuid`, userID, vectorLiteral)
	return err
}

func (s *PostgresDiscoveryStore) SaveProjectEmbedding(ctx context.Context, projectID, vectorLiteral string) error {
	if vectorLiteral == "" {
		return nil
	}
	_, err := s.pool.Exec(ctx, `UPDATE projects SET embedding = $2::vector WHERE id = $1::uuid`, projectID, vectorLiteral)
	return err
}

func (s *PostgresDiscoveryStore) ListBuilders(ctx context.Context, filter domain.BuilderFilter, queryVectorLiteral string) ([]domain.BuilderCard, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 50 {
		limit = 30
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
	if rd := strings.TrimSpace(filter.RoleDomain); rd != "" && domain.IsValidRoleDomain(rd) {
		where = append(where, fmt.Sprintf("p.role_domain = %s", nextArg(rd)))
	}
	if av := strings.TrimSpace(filter.Availability); av != "" && domain.IsValidAvailability(av) {
		where = append(where, fmt.Sprintf("p.availability = %s", nextArg(av)))
	}
	if skill := strings.TrimSpace(filter.Skill); skill != "" {
		where = append(where, fmt.Sprintf("EXISTS(SELECT 1 FROM unnest(p.skills) sk WHERE lower(sk) = %s)", nextArg(strings.ToLower(skill))))
	}

	scoreExpr := "0.0::float8"
	orderBy := "CASE WHEN p.availability = 'looking_for_cofounder' THEN 0 ELSE 1 END, p.updated_at DESC"

	if queryVectorLiteral != "" {
		vecArg := nextArg(queryVectorLiteral)
		scoreExpr = fmt.Sprintf("CASE WHEN p.embedding IS NOT NULL THEN (1.0 - (p.embedding <=> %s::vector)) ELSE 0.0 END", vecArg)
		if q := strings.TrimSpace(filter.Query); q != "" {
			qLike := nextArg("%" + strings.ToLower(q) + "%")
			// Combine vector similarity with keyword boost so newly created/unindexed rows still rank well
			scoreExpr = fmt.Sprintf(`(
				CASE WHEN p.embedding IS NOT NULL THEN GREATEST(1.0 - (p.embedding <=> %s::vector), 0.0) ELSE 0.0 END
				+ CASE WHEN lower(p.display_name || ' ' || p.headline || ' ' || p.bio || ' ' || array_to_string(p.skills, ' ')) LIKE %s THEN 0.25 ELSE 0.0 END
			)`, vecArg, qLike)
		}
		orderBy = "semantic_score DESC, p.updated_at DESC"
	} else if q := strings.TrimSpace(filter.Query); q != "" {
		qLike := nextArg("%" + strings.ToLower(q) + "%")
		where = append(where, fmt.Sprintf("lower(u.username || ' ' || p.display_name || ' ' || p.headline || ' ' || p.bio || ' ' || array_to_string(p.skills, ' ')) LIKE %s", qLike))
	}

	limitArg := nextArg(limit)

	query := fmt.Sprintf(`
		SELECT u.id::text, u.username, p.display_name, p.headline, p.bio, p.location,
		       p.avatar_url, p.github_url, p.role_domain, p.availability, p.years_experience, p.skills,
		       (SELECT COUNT(*) FROM projects pr WHERE pr.user_id = u.id) AS projects_count,
		       COALESCE((SELECT c.share_slug FROM cvs c WHERE c.user_id = u.id AND c.is_public = true ORDER BY c.updated_at DESC LIMIT 1), '') AS public_cv_slug,
		       %s AS semantic_score,
		       u.created_at
		FROM users u
		JOIN profiles p ON p.user_id = u.id
		WHERE %s
		ORDER BY %s
		LIMIT %s
	`, scoreExpr, strings.Join(where, " AND "), orderBy, limitArg)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list builders: %w", err)
	}
	defer rows.Close()

	out := make([]domain.BuilderCard, 0)
	for rows.Next() {
		var b domain.BuilderCard
		var rawScore float64
		if err := rows.Scan(
			&b.UserID, &b.Username, &b.DisplayName, &b.Headline, &b.Bio, &b.Location,
			&b.AvatarURL, &b.GitHubURL, &b.RoleDomain, &b.Availability, &b.YearsExperience, &b.Skills,
			&b.ProjectsCount, &b.PublicCVSlug, &rawScore, &b.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan builder: %w", err)
		}
		if b.Skills == nil {
			b.Skills = []string{}
		}
		if queryVectorLiteral != "" && rawScore > 0 {
			b.MatchScore = clampMatchScore(rawScore)
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *PostgresDiscoveryStore) ListStartups(ctx context.Context, filter domain.StartupFilter, viewerUserID, queryVectorLiteral string) ([]domain.StartupCard, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 50 {
		limit = 30
	}

	args := []any{}
	argPos := 1
	nextArg := func(v any) string {
		args = append(args, v)
		p := fmt.Sprintf("$%d", argPos)
		argPos++
		return p
	}

	viewerUpvoted := "false"
	viewerBookmarked := "false"
	if viewerUserID != "" {
		vArg := nextArg(viewerUserID)
		viewerUpvoted = fmt.Sprintf("EXISTS(SELECT 1 FROM project_upvotes pu WHERE pu.project_id = pr.id AND pu.user_id = %s::uuid)", vArg)
		viewerBookmarked = fmt.Sprintf("EXISTS(SELECT 1 FROM project_bookmarks pb WHERE pb.project_id = pr.id AND pb.user_id = %s::uuid)", vArg)
	}

	where := []string{"(pr.looking_for_cofounder = true OR cardinality(pr.open_roles) > 0)"}
	if st := strings.TrimSpace(filter.Stage); st != "" && domain.IsValidProjectStage(st) {
		where = append(where, fmt.Sprintf("pr.stage = %s", nextArg(st)))
	}
	if role := strings.TrimSpace(filter.Role); role != "" {
		where = append(where, fmt.Sprintf("EXISTS(SELECT 1 FROM unnest(pr.open_roles) r WHERE lower(r) LIKE %s)", nextArg("%"+strings.ToLower(role)+"%")))
	}
	if tag := strings.TrimSpace(filter.Tag); tag != "" {
		where = append(where, fmt.Sprintf("EXISTS(SELECT 1 FROM unnest(pr.tech_stack) t WHERE lower(t) = %s)", nextArg(strings.ToLower(tag))))
	}

	scoreExpr := "0.0::float8"
	orderBy := "pr.upvotes_count DESC, pr.created_at DESC"
	if queryVectorLiteral != "" {
		vecArg := nextArg(queryVectorLiteral)
		scoreExpr = fmt.Sprintf("CASE WHEN pr.embedding IS NOT NULL THEN GREATEST(1.0 - (pr.embedding <=> %s::vector), 0.0) ELSE 0.0 END", vecArg)
		if q := strings.TrimSpace(filter.Query); q != "" {
			qLike := nextArg("%" + strings.ToLower(q) + "%")
			scoreExpr = fmt.Sprintf(`(
				CASE WHEN pr.embedding IS NOT NULL THEN GREATEST(1.0 - (pr.embedding <=> %s::vector), 0.0) ELSE 0.0 END
				+ CASE WHEN lower(pr.title || ' ' || pr.tagline || ' ' || pr.description || ' ' || array_to_string(pr.open_roles, ' ')) LIKE %s THEN 0.25 ELSE 0.0 END
			)`, vecArg, qLike)
		}
		orderBy = "semantic_score DESC, pr.created_at DESC"
	} else if q := strings.TrimSpace(filter.Query); q != "" {
		qLike := nextArg("%" + strings.ToLower(q) + "%")
		where = append(where, fmt.Sprintf("lower(pr.title || ' ' || pr.tagline || ' ' || pr.description || ' ' || array_to_string(pr.open_roles, ' ')) LIKE %s", qLike))
	}

	limitArg := nextArg(limit)

	query := fmt.Sprintf(`
		SELECT pr.id::text, pr.slug, pr.title, pr.tagline, pr.description, pr.stage,
		       pr.looking_for_cofounder, pr.tech_stack, pr.open_roles,
		       pr.repo_url, pr.demo_url, pr.cover_image_url,
		       pr.upvotes_count, pr.comments_count,
		       %s AS has_upvoted,
		       %s AS has_bookmarked,
		       u.id::text, u.username, p.display_name, p.headline, p.avatar_url, p.availability,
		       pr.created_at, pr.updated_at,
		       %s AS semantic_score
		FROM projects pr
		JOIN users u ON u.id = pr.user_id
		JOIN profiles p ON p.user_id = u.id
		WHERE %s
		ORDER BY %s
		LIMIT %s
	`, viewerUpvoted, viewerBookmarked, scoreExpr, strings.Join(where, " AND "), orderBy, limitArg)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list startups: %w", err)
	}
	defer rows.Close()

	out := make([]domain.StartupCard, 0)
	for rows.Next() {
		var card domain.StartupCard
		var rawScore float64
		if err := rows.Scan(
			&card.ID, &card.Slug, &card.Title, &card.Tagline, &card.Description, &card.Stage,
			&card.LookingForCofounder, &card.TechStack, &card.OpenRoles,
			&card.RepoURL, &card.DemoURL, &card.CoverImageURL,
			&card.UpvotesCount, &card.CommentsCount,
			&card.HasUpvoted, &card.HasBookmarked,
			&card.Author.UserID, &card.Author.Username, &card.Author.DisplayName,
			&card.Author.Headline, &card.Author.AvatarURL, &card.Author.Availability,
			&card.CreatedAt, &card.UpdatedAt, &rawScore,
		); err != nil {
			return nil, fmt.Errorf("scan startup card: %w", err)
		}
		card.Project.Normalize()
		if queryVectorLiteral != "" && rawScore > 0 {
			card.MatchScore = clampMatchScore(rawScore)
		}
		out = append(out, card)
	}
	return out, rows.Err()
}

func (s *PostgresDiscoveryStore) CreateConnectionRequest(ctx context.Context, in CreateConnectionInput) (*domain.ConnectionRequest, error) {
	var recipientID string
	err := s.pool.QueryRow(ctx, `SELECT id::text FROM users WHERE username = $1`,
		strings.ToLower(strings.TrimPrefix(strings.TrimSpace(in.RecipientUsername), "@"))).Scan(&recipientID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lookup recipient: %w", err)
	}
	if recipientID == in.SenderID {
		return nil, errors.New("cannot send a connection request to yourself")
	}

	var projectID *string
	if slug := strings.TrimSpace(in.ProjectSlug); slug != "" {
		var pid string
		if err := s.pool.QueryRow(ctx, `SELECT id::text FROM projects WHERE slug = $1`, strings.ToLower(slug)).Scan(&pid); err == nil {
			projectID = &pid
		}
	}

	var reqID string
	err = s.pool.QueryRow(ctx, `
		INSERT INTO connection_requests (sender_id, recipient_id, project_id, role_title, pitch)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5)
		RETURNING id::text
	`, in.SenderID, recipientID, projectID, in.RoleTitle, in.Pitch).Scan(&reqID)
	if err != nil {
		return nil, fmt.Errorf("insert connection request: %w", err)
	}

	return s.getConnectionRequestByID(ctx, reqID)
}

func (s *PostgresDiscoveryStore) ListConnectionRequests(ctx context.Context, userID string) ([]domain.ConnectionRequest, []domain.ConnectionRequest, error) {
	incoming, err := s.queryConnections(ctx, `cr.recipient_id = $1::uuid`, userID)
	if err != nil {
		return nil, nil, err
	}
	outgoing, err := s.queryConnections(ctx, `cr.sender_id = $1::uuid`, userID)
	if err != nil {
		return nil, nil, err
	}
	return incoming, outgoing, nil
}

func (s *PostgresDiscoveryStore) RespondConnectionRequest(ctx context.Context, requestID, recipientID string, accept bool) (*domain.ConnectionRequest, *domain.ConversationSummary, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("begin respond tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	nextStatus := string(domain.ConnectionDeclined)
	if accept {
		nextStatus = string(domain.ConnectionAccepted)
	}

	var senderID string
	var projectID *string
	var roleTitle, pitch string
	err = tx.QueryRow(ctx, `
		UPDATE connection_requests
		SET status = $3, updated_at = now()
		WHERE id = $1::uuid AND recipient_id = $2::uuid AND status = 'pending'
		RETURNING sender_id::text, project_id::text, role_title, pitch
	`, requestID, recipientID, nextStatus).Scan(&senderID, &projectID, &roleTitle, &pitch)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("update connection status: %w", err)
	}

	var convID string
	if accept {
		userA, userB := canonicalPair(senderID, recipientID)
		err = tx.QueryRow(ctx, `
			INSERT INTO conversations (user_a, user_b, project_id)
			VALUES ($1::uuid, $2::uuid, $3::uuid)
			ON CONFLICT (user_a, user_b) DO UPDATE SET updated_at = now()
			RETURNING id::text
		`, userA, userB, projectID).Scan(&convID)
		if err != nil {
			return nil, nil, fmt.Errorf("upsert conversation on accept: %w", err)
		}

		introLine := pitch
		if roleTitle != "" {
			introLine = fmt.Sprintf("[Intro · %s] %s", roleTitle, pitch)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO messages (conversation_id, sender_id, body)
			VALUES ($1::uuid, $2::uuid, $3)
		`, convID, senderID, introLine); err != nil {
			return nil, nil, fmt.Errorf("seed intro message: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, fmt.Errorf("commit respond tx: %w", err)
	}

	updatedReq, err := s.getConnectionRequestByID(ctx, requestID)
	if err != nil {
		return nil, nil, err
	}

	var convSummary *domain.ConversationSummary
	if convID != "" {
		if convs, err := s.ListConversations(ctx, recipientID); err == nil {
			for i := range convs {
				if convs[i].ID == convID {
					convSummary = &convs[i]
					break
				}
			}
		}
	}
	return updatedReq, convSummary, nil
}

func (s *PostgresDiscoveryStore) GetOrCreateConversationByUsername(ctx context.Context, userID, peerUsername, projectSlug string) (*domain.ConversationSummary, error) {
	var peerID string
	err := s.pool.QueryRow(ctx, `SELECT id::text FROM users WHERE username = $1`,
		strings.ToLower(strings.TrimPrefix(strings.TrimSpace(peerUsername), "@"))).Scan(&peerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lookup peer user: %w", err)
	}
	if peerID == userID {
		return nil, errors.New("cannot start a conversation with yourself")
	}

	var projectID *string
	if slug := strings.TrimSpace(projectSlug); slug != "" {
		var pid string
		if err := s.pool.QueryRow(ctx, `SELECT id::text FROM projects WHERE slug = $1`, strings.ToLower(slug)).Scan(&pid); err == nil {
			projectID = &pid
		}
	}

	userA, userB := canonicalPair(userID, peerID)
	var convID string
	err = s.pool.QueryRow(ctx, `
		INSERT INTO conversations (user_a, user_b, project_id)
		VALUES ($1::uuid, $2::uuid, $3::uuid)
		ON CONFLICT (user_a, user_b) DO UPDATE SET updated_at = now()
		RETURNING id::text
	`, userA, userB, projectID).Scan(&convID)
	if err != nil {
		return nil, fmt.Errorf("upsert conversation: %w", err)
	}

	convs, err := s.ListConversations(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range convs {
		if convs[i].ID == convID {
			return &convs[i], nil
		}
	}
	return nil, ErrNotFound
}

func (s *PostgresDiscoveryStore) ListConversations(ctx context.Context, userID string) ([]domain.ConversationSummary, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.id::text,
		       peer_u.id::text, peer_u.username, peer_p.display_name, peer_p.headline, peer_p.avatar_url,
		       COALESCE(pr.slug, ''), COALESCE(pr.title, ''),
		       COALESCE(lm.body, ''), lm.created_at,
		       c.updated_at
		FROM conversations c
		JOIN users peer_u ON peer_u.id = CASE WHEN c.user_a = $1::uuid THEN c.user_b ELSE c.user_a END
		JOIN profiles peer_p ON peer_p.user_id = peer_u.id
		LEFT JOIN projects pr ON pr.id = c.project_id
		LEFT JOIN LATERAL (
			SELECT m.body, m.created_at
			FROM messages m
			WHERE m.conversation_id = c.id
			ORDER BY m.created_at DESC
			LIMIT 1
		) lm ON true
		WHERE c.user_a = $1::uuid OR c.user_b = $1::uuid
		ORDER BY COALESCE(lm.created_at, c.updated_at) DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list conversations: %w", err)
	}
	defer rows.Close()

	out := make([]domain.ConversationSummary, 0)
	for rows.Next() {
		var item domain.ConversationSummary
		if err := rows.Scan(
			&item.ID,
			&item.Peer.UserID, &item.Peer.Username, &item.Peer.DisplayName, &item.Peer.Headline, &item.Peer.AvatarURL,
			&item.ProjectSlug, &item.ProjectTitle,
			&item.LastMessage, &item.LastMessageAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan conversation: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *PostgresDiscoveryStore) ListMessages(ctx context.Context, conversationID, userID string) ([]domain.Message, error) {
	var isMember bool
	if err := s.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM conversations WHERE id = $1::uuid AND (user_a = $2::uuid OR user_b = $2::uuid))
	`, conversationID, userID).Scan(&isMember); err != nil {
		return nil, fmt.Errorf("verify conversation membership: %w", err)
	}
	if !isMember {
		return nil, ErrNotFound
	}

	rows, err := s.pool.Query(ctx, `
		SELECT m.id::text, m.conversation_id::text,
		       u.id::text, u.username, p.display_name, p.headline, p.avatar_url,
		       m.body, m.created_at
		FROM messages m
		JOIN users u ON u.id = m.sender_id
		JOIN profiles p ON p.user_id = u.id
		WHERE m.conversation_id = $1::uuid
		ORDER BY m.created_at ASC
		LIMIT 200
	`, conversationID)
	if err != nil {
		return nil, fmt.Errorf("list messages: %w", err)
	}
	defer rows.Close()

	out := make([]domain.Message, 0)
	for rows.Next() {
		var msg domain.Message
		if err := rows.Scan(
			&msg.ID, &msg.ConversationID,
			&msg.Sender.UserID, &msg.Sender.Username, &msg.Sender.DisplayName, &msg.Sender.Headline, &msg.Sender.AvatarURL,
			&msg.Body, &msg.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}
		out = append(out, msg)
	}
	return out, rows.Err()
}

func (s *PostgresDiscoveryStore) SendMessage(ctx context.Context, conversationID, senderID, body string) (*domain.Message, string, error) {
	var userA, userB string
	err := s.pool.QueryRow(ctx, `
		SELECT user_a::text, user_b::text
		FROM conversations
		WHERE id = $1::uuid AND (user_a = $2::uuid OR user_b = $2::uuid)
	`, conversationID, senderID).Scan(&userA, &userB)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", fmt.Errorf("lookup conversation for send: %w", err)
	}

	peerID := userA
	if userA == senderID {
		peerID = userB
	}

	var msgID string
	err = s.pool.QueryRow(ctx, `
		INSERT INTO messages (conversation_id, sender_id, body)
		VALUES ($1::uuid, $2::uuid, $3)
		RETURNING id::text
	`, conversationID, senderID, body).Scan(&msgID)
	if err != nil {
		return nil, "", fmt.Errorf("insert message: %w", err)
	}

	_, _ = s.pool.Exec(ctx, `UPDATE conversations SET updated_at = now() WHERE id = $1::uuid`, conversationID)

	var msg domain.Message
	err = s.pool.QueryRow(ctx, `
		SELECT m.id::text, m.conversation_id::text,
		       u.id::text, u.username, p.display_name, p.headline, p.avatar_url,
		       m.body, m.created_at
		FROM messages m
		JOIN users u ON u.id = m.sender_id
		JOIN profiles p ON p.user_id = u.id
		WHERE m.id = $1::uuid
	`, msgID).Scan(
		&msg.ID, &msg.ConversationID,
		&msg.Sender.UserID, &msg.Sender.Username, &msg.Sender.DisplayName, &msg.Sender.Headline, &msg.Sender.AvatarURL,
		&msg.Body, &msg.CreatedAt,
	)
	if err != nil {
		return nil, "", fmt.Errorf("load sent message: %w", err)
	}

	return &msg, peerID, nil
}

func (s *PostgresDiscoveryStore) getConnectionRequestByID(ctx context.Context, id string) (*domain.ConnectionRequest, error) {
	items, err := s.queryConnections(ctx, `cr.id = $1::uuid`, id)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, ErrNotFound
	}
	return &items[0], nil
}

func (s *PostgresDiscoveryStore) queryConnections(ctx context.Context, whereClause string, arg any) ([]domain.ConnectionRequest, error) {
	query := fmt.Sprintf(`
		SELECT cr.id::text,
		       su.id::text, su.username, sp.display_name, sp.headline, sp.avatar_url,
		       ru.id::text, ru.username, rp.display_name, rp.headline, rp.avatar_url,
		       cr.project_id::text, COALESCE(pr.slug, ''), COALESCE(pr.title, ''),
		       cr.role_title, cr.pitch, cr.status, cr.created_at, cr.updated_at
		FROM connection_requests cr
		JOIN users su ON su.id = cr.sender_id
		JOIN profiles sp ON sp.user_id = su.id
		JOIN users ru ON ru.id = cr.recipient_id
		JOIN profiles rp ON rp.user_id = ru.id
		LEFT JOIN projects pr ON pr.id = cr.project_id
		WHERE %s
		ORDER BY cr.created_at DESC
		LIMIT 50
	`, whereClause)

	rows, err := s.pool.Query(ctx, query, arg)
	if err != nil {
		return nil, fmt.Errorf("query connection requests: %w", err)
	}
	defer rows.Close()

	out := make([]domain.ConnectionRequest, 0)
	for rows.Next() {
		var r domain.ConnectionRequest
		if err := rows.Scan(
			&r.ID,
			&r.Sender.UserID, &r.Sender.Username, &r.Sender.DisplayName, &r.Sender.Headline, &r.Sender.AvatarURL,
			&r.Recipient.UserID, &r.Recipient.Username, &r.Recipient.DisplayName, &r.Recipient.Headline, &r.Recipient.AvatarURL,
			&r.ProjectID, &r.ProjectSlug, &r.ProjectTitle,
			&r.RoleTitle, &r.Pitch, &r.Status, &r.CreatedAt, &r.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan connection request: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func canonicalPair(a, b string) (string, string) {
	if a < b {
		return a, b
	}
	return b, a
}

func clampMatchScore(raw float64) int {
	// Map cosine similarity (~0.05..0.85+) cleanly to a human-friendly 1..99 percentage.
	pct := int(math.Round(math.Min(1.0, math.Max(0.0, raw)) * 100))
	if pct > 99 {
		return 99
	}
	if pct < 1 {
		return 1
	}
	return pct
}
