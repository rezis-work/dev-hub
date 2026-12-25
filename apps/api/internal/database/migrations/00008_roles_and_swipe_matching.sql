-- Role domains (Engineering vs Marketing & Growth) + Tinder-style swipe matching

ALTER TABLE profiles
    ADD COLUMN IF NOT EXISTS role_domain TEXT NOT NULL DEFAULT 'engineering';

CREATE INDEX IF NOT EXISTS idx_profiles_role_domain ON profiles (role_domain);

CREATE TABLE IF NOT EXISTS swipes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    swiper_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    target_type TEXT NOT NULL CHECK (target_type IN ('user', 'project')),
    target_id UUID NOT NULL,
    target_owner_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    direction TEXT NOT NULL CHECK (direction IN ('like', 'pass', 'super')),
    note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (swiper_user_id, target_type, target_id)
);

CREATE INDEX IF NOT EXISTS idx_swipes_swiper ON swipes (swiper_user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_swipes_target_owner ON swipes (target_owner_id, direction, created_at DESC);

CREATE TABLE IF NOT EXISTS matches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_one_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user_two_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    project_id UUID REFERENCES projects(id) ON DELETE SET NULL,
    conversation_id UUID REFERENCES conversations(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_one_id, user_two_id)
);

CREATE INDEX IF NOT EXISTS idx_matches_user_one ON matches (user_one_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_matches_user_two ON matches (user_two_id, created_at DESC);
