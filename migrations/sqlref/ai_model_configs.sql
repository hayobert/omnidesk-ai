-- Table: ai_model_configs

-- Maintained schema reference. Apply schema changes through a new versioned migration.

CREATE TABLE ai_model_configs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    provider VARCHAR(64) NOT NULL,
    model_name VARCHAR(128) NOT NULL,
    purpose VARCHAR(32) NOT NULL DEFAULT 'chat'
        CHECK (purpose IN ('chat','embedding','rerank')),
    encrypted_credentials BYTEA,
    base_url TEXT,
    config JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_default BOOLEAN NOT NULL DEFAULT false,
    status VARCHAR(20) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active','disabled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id)
);

CREATE UNIQUE INDEX uq_ai_default_model
    ON ai_model_configs(tenant_id, purpose)
    WHERE is_default = true AND status = 'active';
