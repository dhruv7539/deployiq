-- Enable extensions
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Incidents table with vector embeddings for RAG
CREATE TABLE IF NOT EXISTS incidents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    deployment TEXT NOT NULL,
    namespace TEXT NOT NULL,
    severity TEXT NOT NULL CHECK (severity IN ('critical', 'warning', 'info')),
    summary TEXT NOT NULL,
    diagnosis TEXT NOT NULL,
    root_cause TEXT DEFAULT '',
    resolution TEXT DEFAULT '',
    metrics_snapshot JSONB DEFAULT '{}',
    logs_snippet TEXT DEFAULT '',
    embedding vector(1536),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    resolved_at TIMESTAMPTZ
);

-- IVFFlat index for fast cosine similarity search
CREATE INDEX IF NOT EXISTS idx_incidents_embedding
    ON incidents USING ivfflat (embedding vector_cosine_ops)
    WITH (lists = 100);

CREATE INDEX IF NOT EXISTS idx_incidents_created_at ON incidents (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_incidents_deployment ON incidents (deployment, namespace);

-- Deploy history table
CREATE TABLE IF NOT EXISTS deploy_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    release_name TEXT NOT NULL,
    namespace TEXT NOT NULL,
    image TEXT NOT NULL,
    chart_version TEXT DEFAULT '',
    status TEXT NOT NULL CHECK (status IN ('success', 'failed', 'rolled_back', 'in_progress')),
    duration_ms INT DEFAULT 0,
    initiated_by TEXT DEFAULT 'cli',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_deploy_history_release ON deploy_history (release_name, namespace);
CREATE INDEX IF NOT EXISTS idx_deploy_history_created ON deploy_history (created_at DESC);
