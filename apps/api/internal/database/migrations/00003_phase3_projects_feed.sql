-- Phase 3: Project Publishing, Interactive Feed, Upvotes, Bookmarks, and Threaded Comments

CREATE TABLE IF NOT EXISTS projects (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id               UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    slug                  TEXT NOT NULL UNIQUE,
    title                 TEXT NOT NULL,
    tagline               TEXT NOT NULL,
    description           TEXT NOT NULL DEFAULT '',
    stage                 TEXT NOT NULL DEFAULT 'building'
                          CHECK (stage IN ('idea', 'building', 'launched', 'growing')),
    looking_for_cofounder BOOLEAN NOT NULL DEFAULT false,
    tech_stack            TEXT[] NOT NULL DEFAULT '{}',
    open_roles            TEXT[] NOT NULL DEFAULT '{}',
    repo_url              TEXT NOT NULL DEFAULT '',
    demo_url              TEXT NOT NULL DEFAULT '',
    cover_image_url       TEXT NOT NULL DEFAULT '',
    upvotes_count         INT NOT NULL DEFAULT 0,
    comments_count        INT NOT NULL DEFAULT 0,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_projects_user_id ON projects(user_id);
CREATE INDEX IF NOT EXISTS idx_projects_created_at ON projects(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_projects_cofounder ON projects(looking_for_cofounder, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_projects_tech_stack_gin ON projects USING GIN (tech_stack);
CREATE INDEX IF NOT EXISTS idx_projects_open_roles_gin ON projects USING GIN (open_roles);

CREATE TABLE IF NOT EXISTS project_upvotes (
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (project_id, user_id)
);

CREATE TABLE IF NOT EXISTS project_bookmarks (
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (project_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_project_bookmarks_user_id ON project_bookmarks(user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS project_comments (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    parent_id  UUID REFERENCES project_comments(id) ON DELETE CASCADE,
    body       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_project_comments_project_id ON project_comments(project_id, created_at ASC);
