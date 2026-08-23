-- Enable trigram extension for text similarity
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- Report type enum
CREATE TYPE report_type AS ENUM (
    'lost',
    'found'
);

-- Single reports table for both lost and found reports
CREATE TABLE reports (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    type        report_type NOT NULL,

    title       TEXT        NOT NULL,
    description TEXT,

    category    TEXT        NOT NULL,
    color       TEXT,

    location    TEXT        NOT NULL,

    occurred_at TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),

    deleted_at  TIMESTAMPTZ
);

-- Index on type for efficient filtering of lost/found candidates
CREATE INDEX idx_reports_type
    ON reports (type);

-- Index on occurred_at for time-window candidate queries
CREATE INDEX idx_reports_occurred_at
    ON reports (occurred_at);

-- Index on category for equality filtering
CREATE INDEX idx_reports_category
    ON reports (category);

-- Index on location for equality and contains checks
CREATE INDEX idx_reports_location
    ON reports (location);

-- Trigram GIN index on lowercased combined text for similarity queries
CREATE INDEX idx_reports_text_trgm
    ON reports
    USING GIN (
        lower(title || ' ' || COALESCE(description, ''))
        gin_trgm_ops
    );
