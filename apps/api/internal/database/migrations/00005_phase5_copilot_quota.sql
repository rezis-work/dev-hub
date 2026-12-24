-- Phase 5: Helper AI ("Hub Copilot") Threads, Persistent Messages & 50k Free-Plan Token Quota

CREATE TABLE IF NOT EXISTS user_ai_quotas (
    user_id      UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    plan         TEXT NOT NULL DEFAULT 'free' CHECK (plan IN ('free', 'pro')),
    token_limit  BIGINT NOT NULL DEFAULT 50000 CHECK (token_limit >= 0),
    tokens_used  BIGINT NOT NULL DEFAULT 0 CHECK (tokens_used >= 0),
    period_start TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS copilot_threads (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title      TEXT NOT NULL DEFAULT 'New Copilot Chat',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_copilot_threads_user ON copilot_threads(user_id, updated_at DESC);

CREATE TABLE IF NOT EXISTS copilot_messages (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    thread_id   UUID NOT NULL REFERENCES copilot_threads(id) ON DELETE CASCADE,
    role        TEXT NOT NULL CHECK (role IN ('user', 'assistant')),
    content     TEXT NOT NULL,
    cards       JSONB NOT NULL DEFAULT '[]'::jsonb,
    tool_events JSONB NOT NULL DEFAULT '[]'::jsonb,
    tokens_used INT NOT NULL DEFAULT 0,
    model       TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_copilot_messages_thread ON copilot_messages(thread_id, created_at ASC);

CREATE TABLE IF NOT EXISTS ai_token_ledger (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    feature           TEXT NOT NULL,
    model             TEXT NOT NULL DEFAULT '',
    prompt_tokens     INT NOT NULL DEFAULT 0,
    completion_tokens INT NOT NULL DEFAULT 0,
    total_tokens      INT NOT NULL DEFAULT 0,
    thread_id         UUID REFERENCES copilot_threads(id) ON DELETE SET NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_ai_token_ledger_user ON ai_token_ledger(user_id, created_at DESC);
