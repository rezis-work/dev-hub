-- Video Calls & Founder/Interview Meetings (powered by Stream Video)

CREATE TABLE IF NOT EXISTS meetings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    call_id TEXT NOT NULL UNIQUE,
    conversation_id UUID REFERENCES conversations(id) ON DELETE SET NULL,
    host_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    guest_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    title TEXT NOT NULL,
    meeting_type TEXT NOT NULL DEFAULT 'cofounder_sync',
    agenda TEXT NOT NULL DEFAULT '',
    scheduled_for TIMESTAMPTZ,
    duration_minutes INT NOT NULL DEFAULT 30,
    status TEXT NOT NULL DEFAULT 'scheduled',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_meetings_host ON meetings (host_user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_meetings_guest ON meetings (guest_user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_meetings_conversation ON meetings (conversation_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_meetings_scheduled ON meetings (scheduled_for ASC) WHERE status IN ('scheduled', 'live');
