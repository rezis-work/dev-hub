-- Per-job personalized CVs linked to a Master CV (with ATS score, job URL & tailoring notes)

ALTER TABLE cvs
    ADD COLUMN IF NOT EXISTS parent_cv_id UUID REFERENCES cvs(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS target_company TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS target_role TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS job_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS job_description TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS match_score INT,
    ADD COLUMN IF NOT EXISTS tailor_summary JSONB NOT NULL DEFAULT '{}'::jsonb;

CREATE INDEX IF NOT EXISTS idx_cvs_parent_cv_id ON cvs(parent_cv_id);
