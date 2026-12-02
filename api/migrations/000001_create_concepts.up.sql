-- Create concepts table
CREATE TABLE IF NOT EXISTS concepts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create concept_prerequisites join table representing prerequisite graph edges
CREATE TABLE IF NOT EXISTS concept_prerequisites (
    concept_id UUID NOT NULL REFERENCES concepts(id) ON DELETE CASCADE,
    prerequisite_id UUID NOT NULL REFERENCES concepts(id) ON DELETE CASCADE,
    PRIMARY KEY (concept_id, prerequisite_id),
    CONSTRAINT chk_no_self_prerequisite CHECK (concept_id <> prerequisite_id)
);

-- Index to optimize querying "which concepts require this prerequisite?"
CREATE INDEX IF NOT EXISTS idx_concept_prerequisites_prerequisite_id 
    ON concept_prerequisites(prerequisite_id);

