-- Phase 2: Structured Engineering CVs & Version Snapshots

CREATE TABLE IF NOT EXISTS cvs (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title      TEXT NOT NULL,
    share_slug TEXT NOT NULL UNIQUE,
    template   TEXT NOT NULL DEFAULT 'classic'
               CHECK (template IN ('classic', 'modern')),
    is_public  BOOLEAN NOT NULL DEFAULT false,
    content    JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_cvs_user_id ON cvs(user_id);
CREATE INDEX IF NOT EXISTS idx_cvs_public_slug ON cvs(share_slug) WHERE is_public = true;

CREATE TABLE IF NOT EXISTS cv_versions (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cv_id      UUID NOT NULL REFERENCES cvs(id) ON DELETE CASCADE,
    note       TEXT NOT NULL DEFAULT '',
    content    JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_cv_versions_cv_id ON cv_versions(cv_id, created_at DESC);
