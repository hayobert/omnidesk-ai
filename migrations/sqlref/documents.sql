-- Table: documents

-- Maintained schema reference. Apply schema changes through a new versioned migration.

CREATE TABLE documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    knowledge_base_id UUID NOT NULL,
    filename VARCHAR(255) NOT NULL,
    storage_key TEXT NOT NULL,
    extracted_text TEXT,
    mime_type VARCHAR(128) NOT NULL,
    file_size BIGINT NOT NULL CHECK (file_size >= 0),
    checksum_sha256 CHAR(64),
    status VARCHAR(20) NOT NULL DEFAULT 'uploaded'
        CHECK (status IN ('uploaded','processing','indexed','failed','deleted')),
    error_message TEXT,
    version INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    FOREIGN KEY (tenant_id, knowledge_base_id) REFERENCES knowledge_bases(tenant_id, id),
    UNIQUE (tenant_id, id)
);

CREATE INDEX idx_documents_kb ON documents(tenant_id, knowledge_base_id, created_at DESC);
