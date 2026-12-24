-- Phase 6+: Persistent Media Uploads (Profile Avatars & Project/Startup Cover Images)

CREATE TABLE IF NOT EXISTS media_uploads (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind         TEXT NOT NULL DEFAULT 'general' CHECK (kind IN ('avatar', 'project_cover', 'general')),
    content_type TEXT NOT NULL,
    size_bytes   INT NOT NULL CHECK (size_bytes > 0 AND size_bytes <= 5242880),
    data         BYTEA NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_media_uploads_user_id ON media_uploads(user_id, created_at DESC);
