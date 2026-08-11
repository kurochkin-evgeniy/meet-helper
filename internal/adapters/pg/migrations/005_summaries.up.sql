CREATE TABLE summaries (
    id         BIGSERIAL PRIMARY KEY,
    meeting_id BIGINT NOT NULL UNIQUE REFERENCES meetings(id) ON DELETE CASCADE,
    text       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
ALTER TABLE summaries ADD COLUMN fts tsvector
    GENERATED ALWAYS AS (to_tsvector('russian', text)) STORED;
CREATE INDEX idx_summaries_fts ON summaries USING GIN (fts);
