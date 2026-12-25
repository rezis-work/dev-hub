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

type MatchStore interface {
	GetSwipeDeck(ctx context.Context, viewerID string, viewerDomain domain.RoleDomain, mode string, limit int) ([]domain.SwipeDeckCard, string, error)
	RecordSwipe(ctx context.Context, swiperID string, targetType domain.SwipeTargetType, targetID string, direction domain.SwipeDirection, note string) (*domain.SwipeResult, error)
	ListIncomingSwipes(ctx context.Context, userID string) ([]domain.IncomingSwipe, error)
	RespondIncomingSwipe(ctx context.Context, swipeID, ownerUserID string, accept bool) (*domain.SwipeResult, error)
	ListMatches(ctx context.Context, userID string) ([]domain.MatchRecord, error)
	ResetPassedSwipes(ctx context.Context, userID string) error
}

type PostgresMatchStore struct {
	db *pgxpool.Pool
}

func NewPostgresMatchStore(db *pgxpool.Pool) *PostgresMatchStore {
	return &PostgresMatchStore{db: db}
}

func (s *PostgresMatchStore) GetSwipeDeck(
	ctx context.Context,
	viewerID string,
	viewerDomain domain.RoleDomain,
	mode string,
	limit int,
) ([]domain.SwipeDeckCard, string, error) {
	if limit <= 0 || limit > 40 {
		limit = 20
	}

	resolvedMode := strings.ToLower(strings.TrimSpace(mode))
	if resolvedMode == "" || resolvedMode == "auto" {
		if viewerDomain == domain.RoleDomainMarketing {
			resolvedMode = "startups"
		} else {
			resolvedMode = "marketing"
		}
	}

	if resolvedMode == "startups" {
		cards, err := s.fetchProjectDeck(ctx, viewerID, limit)
		return cards, resolvedMode, err
	}

	domainFilter := ""
	switch resolvedMode {
	case "marketing":
		domainFilter = string(domain.RoleDomainMarketing)
	case "engineering":
		domainFilter = string(domain.RoleDomainEngineering)
	default:
		resolvedMode = "all_people"
	}

	cards, err := s.fetchUserDeck(ctx, viewerID, domainFilter, limit)
	return cards, resolvedMode, err
}

func (s *PostgresMatchStore) fetchUserDeck(ctx context.Context, viewerID, roleDomain string, limit int) ([]domain.SwipeDeckCard, error) {
	rows, err := s.db.Query(ctx, `
		SELECT
			u.id::text,
			u.username,
			p.display_name,
			p.headline,
			p.bio,
			p.location,
			p.avatar_url,
			p.role_domain,
			p.availability,
			p.years_experience,
			p.skills,
			(SELECT COUNT(*) FROM projects pr WHERE pr.user_id = u.id) AS projects_count,
			EXISTS(
				SELECT 1 FROM swipes inc
				WHERE inc.swiper_user_id = u.id
				  AND inc.target_owner_id = $1::uuid
				  AND inc.direction IN ('like', 'super')
			) AS has_swiped_you,
			COALESCE((
				SELECT inc.note FROM swipes inc
				WHERE inc.swiper_user_id = u.id
				  AND inc.target_owner_id = $1::uuid
				  AND inc.direction IN ('like', 'super')
				ORDER BY inc.created_at DESC
				LIMIT 1
			), '') AS incoming_note
		FROM users u
		JOIN profiles p ON p.user_id = u.id
		WHERE u.id <> $1::uuid
		  AND ($2 = '' OR p.role_domain = $2)
		  AND NOT EXISTS (
			  SELECT 1 FROM swipes sw
			  WHERE sw.swiper_user_id = $1::uuid
				AND sw.target_type = 'user'
				AND sw.target_id = u.id
		  )
		  AND NOT EXISTS (
			  SELECT 1 FROM matches m
			  WHERE (m.user_one_id = LEAST($1::uuid, u.id) AND m.user_two_id = GREATEST($1::uuid, u.id))
		  )
		ORDER BY has_swiped_you DESC, p.updated_at DESC
		LIMIT $3
	`, viewerID, roleDomain, limit)
	if err != nil {
		return nil, fmt.Errorf("fetch user swipe deck: %w", err)
	}
	defer rows.Close()

	cards := make([]domain.SwipeDeckCard, 0)
	for rows.Next() {
		var (
			uid, uname, name, headline, bio, loc, avatar, rDomain, avail, incNote string
			years, projCount                                                      int
			skills                                                                []string
			hasSwiped                                                             bool
		)
		if err := rows.Scan(
			&uid, &uname, &name, &headline, &bio, &loc, &avatar,
			&rDomain, &avail, &years, &skills, &projCount, &hasSwiped, &incNote,
		); err != nil {
			return nil, fmt.Errorf("scan user deck card: %w", err)
		}
		if skills == nil {
			skills = []string{}
		}
		cards = append(cards, domain.SwipeDeckCard{
			TargetType:      domain.SwipeTargetUser,
			TargetID:        uid,
			OwnerUserID:     uid,
			Title:           name,
			Subtitle:        headline,
			Username:        uname,
			AvatarURL:       avatar,
			RoleDomain:      domain.NormalizeRoleDomain(rDomain),
			Availability:    domain.AvailabilityStatus(avail),
			Location:        loc,
			YearsExperience: years,
			Bio:             bio,
			Skills:          skills,
			ProjectsCount:   projCount,
			HasSwipedYou:    hasSwiped,
			IncomingNote:    incNote,
		})
	}
	return cards, rows.Err()
}

func (s *PostgresMatchStore) fetchProjectDeck(ctx context.Context, viewerID string, limit int) ([]domain.SwipeDeckCard, error) {
	rows, err := s.db.Query(ctx, `
		SELECT
			pr.id::text,
			pr.user_id::text,
			pr.slug,
			pr.title,
			pr.tagline,
			pr.description,
			pr.stage,
			pr.looking_for_cofounder,
			pr.tech_stack,
			pr.open_roles,
			pr.cover_image_url,
			pr.upvotes_count,
			u.username,
			p.display_name,
			p.avatar_url,
			p.role_domain,
			EXISTS(
				SELECT 1 FROM swipes inc
				WHERE inc.swiper_user_id = pr.user_id
				  AND inc.target_owner_id = $1::uuid
				  AND inc.direction IN ('like', 'super')
			) AS has_swiped_you,
			COALESCE((
				SELECT inc.note FROM swipes inc
				WHERE inc.swiper_user_id = pr.user_id
				  AND inc.target_owner_id = $1::uuid
				  AND inc.direction IN ('like', 'super')
				ORDER BY inc.created_at DESC
				LIMIT 1
			), '') AS incoming_note
		FROM projects pr
		JOIN users u ON u.id = pr.user_id
		JOIN profiles p ON p.user_id = u.id
		WHERE pr.user_id <> $1::uuid
		  AND NOT EXISTS (
			  SELECT 1 FROM swipes sw
			  WHERE sw.swiper_user_id = $1::uuid
				AND sw.target_type = 'project'
				AND sw.target_id = pr.id
		  )
		ORDER BY has_swiped_you DESC, pr.looking_for_cofounder DESC, pr.upvotes_count DESC, pr.created_at DESC
		LIMIT $2
	`, viewerID, limit)
	if err != nil {
		return nil, fmt.Errorf("fetch project swipe deck: %w", err)
	}
	defer rows.Close()

	cards := make([]domain.SwipeDeckCard, 0)
	for rows.Next() {
		var (
			pid, ownerID, slug, title, tagline, desc, stage, cover, uname, founderName, avatar, rDomain, incNote string
			cofounder, hasSwiped                                                                                 bool
			tech, roles                                                                                          []string
			upvotes                                                                                              int
		)
		if err := rows.Scan(
			&pid, &ownerID, &slug, &title, &tagline, &desc, &stage, &cofounder,
			&tech, &roles, &cover, &upvotes, &uname, &founderName, &avatar, &rDomain,
			&hasSwiped, &incNote,
		); err != nil {
			return nil, fmt.Errorf("scan project deck card: %w", err)
		}
		if tech == nil {
			tech = []string{}
		}
		if roles == nil {
			roles = []string{}
		}
		cards = append(cards, domain.SwipeDeckCard{
			TargetType:          domain.SwipeTargetProject,
			TargetID:            pid,
			OwnerUserID:         ownerID,
			Title:               title,
			Subtitle:            tagline,
			Username:            uname,
			Slug:                slug,
			AvatarURL:           avatar,
			CoverImageURL:       cover,
			RoleDomain:          domain.NormalizeRoleDomain(rDomain),
			Stage:               domain.ProjectStage(stage),
			Bio:                 desc,
			Skills:              tech,
			OpenRoles:           roles,
			LookingForCofounder: cofounder,
			UpvotesCount:        upvotes,
			HasSwipedYou:        hasSwiped,
			IncomingNote:        incNote,
		})
	}
	return cards, rows.Err()
}

func (s *PostgresMatchStore) RecordSwipe(
	ctx context.Context,
	swiperID string,
	targetType domain.SwipeTargetType,
	targetID string,
	direction domain.SwipeDirection,
	note string,
) (*domain.SwipeResult, error) {
	// 1. Resolve target owner & optional project ID
	var targetOwnerID string
	var projectID *string
	if targetType == domain.SwipeTargetUser {
		err := s.db.QueryRow(ctx, `SELECT id::text FROM users WHERE id = $1::uuid`, targetID).Scan(&targetOwnerID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrNotFound
			}
			return nil, fmt.Errorf("lookup swipe target user: %w", err)
		}
	} else {
		err := s.db.QueryRow(ctx, `SELECT user_id::text FROM projects WHERE id = $1::uuid`, targetID).Scan(&targetOwnerID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrNotFound
			}
			return nil, fmt.Errorf("lookup swipe target project: %w", err)
		}
		pid := targetID
		projectID = &pid
	}

	if targetOwnerID == swiperID {
		return nil, errors.New("cannot swipe on yourself or your own project")
	}

	// 2. Upsert swipe record
	var swipeID string
	err := s.db.QueryRow(ctx, `
		INSERT INTO swipes (swiper_user_id, target_type, target_id, target_owner_id, direction, note)
		VALUES ($1::uuid, $2, $3::uuid, $4::uuid, $5, $6)
		ON CONFLICT (swiper_user_id, target_type, target_id)
		DO UPDATE SET direction = EXCLUDED.direction, note = EXCLUDED.note, updated_at = NOW()
		RETURNING id::text
	`, swiperID, string(targetType), targetID, targetOwnerID, string(direction), strings.TrimSpace(note)).Scan(&swipeID)
	if err != nil {
		return nil, fmt.Errorf("upsert swipe: %w", err)
	}

	res := &domain.SwipeResult{
		Matched:       false,
		TargetOwnerID: targetOwnerID,
	}

	if direction == domain.SwipePass {
		return res, nil
	}

	// 3. Check if targetOwnerID already liked/super-liked swiperID (or one of swiperID's projects)
	var reciprocalProjectID string
	err = s.db.QueryRow(ctx, `
		SELECT COALESCE(CASE WHEN target_type = 'project' THEN target_id::text ELSE '' END, '')
		FROM swipes
		WHERE swiper_user_id = $1::uuid
		  AND target_owner_id = $2::uuid
		  AND direction IN ('like', 'super')
		ORDER BY created_at DESC
		LIMIT 1
	`, targetOwnerID, swiperID).Scan(&reciprocalProjectID)

	if err == nil {
		// Mutual match!
		if projectID == nil && reciprocalProjectID != "" {
			projectID = &reciprocalProjectID
		}
		matchRec, mErr := s.ensureMatchAndConversation(ctx, swiperID, targetOwnerID, projectID, strings.TrimSpace(note))
		if mErr != nil {
			return nil, mErr
		}
		res.Matched = true
		res.Match = matchRec
		return res, nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("check reciprocal swipe: %w", err)
	}

	// Not mutual yet — build incoming swipe payload for real-time SSE alert to target owner
	inc, incErr := s.loadIncomingSwipeByID(ctx, swipeID)
	if incErr == nil {
		res.Incoming = inc
	}
	return res, nil
}

func (s *PostgresMatchStore) ensureMatchAndConversation(
	ctx context.Context,
	userA, userB string,
	projectID *string,
	introNote string,
) (*domain.MatchRecord, error) {
	u1, u2 := canonicalPair(userA, userB)

	// Ensure 1:1 conversation exists between matched pair
	var convID string
	err := s.db.QueryRow(ctx, `
		SELECT id::text FROM conversations
		WHERE user_one_id = $1::uuid AND user_two_id = $2::uuid
	`, u1, u2).Scan(&convID)
	if errors.Is(err, pgx.ErrNoRows) {
		var projArg any
		if projectID != nil && *projectID != "" {
			projArg = *projectID
		}
		err = s.db.QueryRow(ctx, `
			INSERT INTO conversations (user_one_id, user_two_id, project_id)
			VALUES ($1::uuid, $2::uuid, $3::uuid)
			ON CONFLICT (user_one_id, user_two_id) DO UPDATE SET updated_at = NOW()
			RETURNING id::text
		`, u1, u2, projArg).Scan(&convID)
		if err != nil {
			return nil, fmt.Errorf("create match conversation: %w", err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("lookup match conversation: %w", err)
	}

	if introNote != "" {
		_, _ = s.db.Exec(ctx, `
			INSERT INTO messages (conversation_id, sender_id, body)
			VALUES ($1::uuid, $2::uuid, $3)
		`, convID, userA, introNote)
		_, _ = s.db.Exec(ctx, `UPDATE conversations SET updated_at = NOW() WHERE id = $1::uuid`, convID)
	}

	var projArg any
	if projectID != nil && *projectID != "" {
		projArg = *projectID
	}
	var matchID string
	err = s.db.QueryRow(ctx, `
		INSERT INTO matches (user_one_id, user_two_id, project_id, conversation_id)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid)
		ON CONFLICT (user_one_id, user_two_id)
		DO UPDATE SET conversation_id = COALESCE(matches.conversation_id, EXCLUDED.conversation_id)
		RETURNING id::text
	`, u1, u2, projArg, convID).Scan(&matchID)
	if err != nil {
		return nil, fmt.Errorf("upsert match: %w", err)
	}

	return s.getMatchForViewer(ctx, matchID, userA)
}

func (s *PostgresMatchStore) getMatchForViewer(ctx context.Context, matchID, viewerID string) (*domain.MatchRecord, error) {
	var m domain.MatchRecord
	var peerDomain string
	err := s.db.QueryRow(ctx, `
		SELECT
			m.id::text,
			COALESCE(m.conversation_id::text, ''),
			COALESCE(pr.slug, ''),
			COALESCE(pr.title, ''),
			m.created_at,
			pu.id::text, pu.username, pp.display_name, pp.headline, pp.avatar_url,
			pp.role_domain, pp.skills
		FROM matches m
		JOIN users pu ON pu.id = CASE WHEN m.user_one_id = $2::uuid THEN m.user_two_id ELSE m.user_one_id END
		JOIN profiles pp ON pp.user_id = pu.id
		LEFT JOIN projects pr ON pr.id = m.project_id
		WHERE m.id = $1::uuid
	`, matchID, viewerID).Scan(
		&m.ID, &m.ConversationID, &m.ProjectSlug, &m.ProjectTitle, &m.CreatedAt,
		&m.Peer.UserID, &m.Peer.Username, &m.Peer.DisplayName, &m.Peer.Headline, &m.Peer.AvatarURL,
		&peerDomain, &m.PeerSkills,
	)
	if err != nil {
		return nil, fmt.Errorf("load match record: %w", err)
	}
	m.PeerDomain = domain.NormalizeRoleDomain(peerDomain)
	if m.PeerSkills == nil {
		m.PeerSkills = []string{}
	}
	return &m, nil
}

func (s *PostgresMatchStore) loadIncomingSwipeByID(ctx context.Context, swipeID string) (*domain.IncomingSwipe, error) {
	var inc domain.IncomingSwipe
	var rDomain, tType, dir string
	err := s.db.QueryRow(ctx, `
		SELECT
			sw.id::text,
			sw.target_type,
			sw.target_id::text,
			sw.direction,
			sw.note,
			sw.created_at,
			u.id::text, u.username, p.display_name, p.headline, p.avatar_url,
			p.role_domain, p.skills,
			COALESCE(pr.slug, ''), COALESCE(pr.title, '')
		FROM swipes sw
		JOIN users u ON u.id = sw.swiper_user_id
		JOIN profiles p ON p.user_id = u.id
		LEFT JOIN projects pr ON sw.target_type = 'project' AND pr.id = sw.target_id
		WHERE sw.id = $1::uuid
	`, swipeID).Scan(
		&inc.SwipeID, &tType, &inc.TargetID, &dir, &inc.Note, &inc.CreatedAt,
		&inc.Swiper.UserID, &inc.Swiper.Username, &inc.Swiper.DisplayName, &inc.Swiper.Headline, &inc.Swiper.AvatarURL,
		&rDomain, &inc.SwiperSkills, &inc.ProjectSlug, &inc.ProjectTitle,
	)
	if err != nil {
		return nil, err
	}
	inc.TargetType = domain.SwipeTargetType(tType)
	inc.Direction = domain.SwipeDirection(dir)
	inc.SwiperDomain = domain.NormalizeRoleDomain(rDomain)
	if inc.SwiperSkills == nil {
		inc.SwiperSkills = []string{}
	}
	return &inc, nil
}

func (s *PostgresMatchStore) ListIncomingSwipes(ctx context.Context, userID string) ([]domain.IncomingSwipe, error) {
	rows, err := s.db.Query(ctx, `
		SELECT
			sw.id::text,
			sw.target_type,
			sw.target_id::text,
			sw.direction,
			sw.note,
			sw.created_at,
			u.id::text, u.username, p.display_name, p.headline, p.avatar_url,
			p.role_domain, p.skills,
			COALESCE(pr.slug, ''), COALESCE(pr.title, '')
		FROM swipes sw
		JOIN users u ON u.id = sw.swiper_user_id
		JOIN profiles p ON p.user_id = u.id
		LEFT JOIN projects pr ON sw.target_type = 'project' AND pr.id = sw.target_id
		WHERE sw.target_owner_id = $1::uuid
		  AND sw.direction IN ('like', 'super')
		  AND NOT EXISTS (
			  SELECT 1 FROM matches m
			  WHERE m.user_one_id = LEAST($1::uuid, sw.swiper_user_id)
				AND m.user_two_id = GREATEST($1::uuid, sw.swiper_user_id)
		  )
		  AND NOT EXISTS (
			  SELECT 1 FROM swipes my_sw
			  WHERE my_sw.swiper_user_id = $1::uuid
				AND my_sw.target_type = 'user'
				AND my_sw.target_id = sw.swiper_user_id
				AND my_sw.direction = 'pass'
		  )
		ORDER BY CASE sw.direction WHEN 'super' THEN 0 ELSE 1 END, sw.created_at DESC
		LIMIT 30
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list incoming swipes: %w", err)
	}
	defer rows.Close()

	out := make([]domain.IncomingSwipe, 0)
	for rows.Next() {
		var inc domain.IncomingSwipe
		var rDomain, tType, dir string
		if err := rows.Scan(
			&inc.SwipeID, &tType, &inc.TargetID, &dir, &inc.Note, &inc.CreatedAt,
			&inc.Swiper.UserID, &inc.Swiper.Username, &inc.Swiper.DisplayName, &inc.Swiper.Headline, &inc.Swiper.AvatarURL,
			&rDomain, &inc.SwiperSkills, &inc.ProjectSlug, &inc.ProjectTitle,
		); err != nil {
			return nil, fmt.Errorf("scan incoming swipe: %w", err)
		}
		inc.TargetType = domain.SwipeTargetType(tType)
		inc.Direction = domain.SwipeDirection(dir)
		inc.SwiperDomain = domain.NormalizeRoleDomain(rDomain)
		if inc.SwiperSkills == nil {
			inc.SwiperSkills = []string{}
		}
		out = append(out, inc)
	}
	return out, rows.Err()
}

func (s *PostgresMatchStore) RespondIncomingSwipe(ctx context.Context, swipeID, ownerUserID string, accept bool) (*domain.SwipeResult, error) {
	var swiperID, targetType, targetID string
	err := s.db.QueryRow(ctx, `
		SELECT swiper_user_id::text, target_type, target_id::text
		FROM swipes
		WHERE id = $1::uuid AND target_owner_id = $2::uuid AND direction IN ('like', 'super')
	`, swipeID, ownerUserID).Scan(&swiperID, &targetType, &targetID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("lookup incoming swipe: %w", err)
	}

	dir := domain.SwipePass
	if accept {
		dir = domain.SwipeLike
	}
	return s.RecordSwipe(ctx, ownerUserID, domain.SwipeTargetUser, swiperID, dir, "")
}

func (s *PostgresMatchStore) ListMatches(ctx context.Context, userID string) ([]domain.MatchRecord, error) {
	rows, err := s.db.Query(ctx, `
		SELECT
			m.id::text,
			COALESCE(m.conversation_id::text, ''),
			COALESCE(pr.slug, ''),
			COALESCE(pr.title, ''),
			m.created_at,
			pu.id::text, pu.username, pp.display_name, pp.headline, pp.avatar_url,
			pp.role_domain, pp.skills
		FROM matches m
		JOIN users pu ON pu.id = CASE WHEN m.user_one_id = $1::uuid THEN m.user_two_id ELSE m.user_one_id END
		JOIN profiles pp ON pp.user_id = pu.id
		LEFT JOIN projects pr ON pr.id = m.project_id
		WHERE m.user_one_id = $1::uuid OR m.user_two_id = $1::uuid
		ORDER BY m.created_at DESC
		LIMIT 40
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list matches: %w", err)
	}
	defer rows.Close()

	out := make([]domain.MatchRecord, 0)
	for rows.Next() {
		var m domain.MatchRecord
		var peerDomain string
		if err := rows.Scan(
			&m.ID, &m.ConversationID, &m.ProjectSlug, &m.ProjectTitle, &m.CreatedAt,
			&m.Peer.UserID, &m.Peer.Username, &m.Peer.DisplayName, &m.Peer.Headline, &m.Peer.AvatarURL,
			&peerDomain, &m.PeerSkills,
		); err != nil {
			return nil, fmt.Errorf("scan match: %w", err)
		}
		m.PeerDomain = domain.NormalizeRoleDomain(peerDomain)
		if m.PeerSkills == nil {
			m.PeerSkills = []string{}
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *PostgresMatchStore) ResetPassedSwipes(ctx context.Context, userID string) error {
	_, err := s.db.Exec(ctx, `
		DELETE FROM swipes
		WHERE swiper_user_id = $1::uuid AND direction = 'pass'
	`, userID)
	return err
}
