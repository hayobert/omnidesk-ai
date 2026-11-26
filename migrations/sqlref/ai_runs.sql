-- Table: ai_runs

-- Maintained schema reference. Apply schema changes through a new versioned migration.

CREATE TABLE ai_runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    conversation_id UUID NOT NULL,
    input_message_id UUID NOT NULL,
    output_message_id UUID,
    model_config_id UUID,
    prompt_version_id UUID,
    provider VARCHAR(64),
    model_name VARCHAR(128),
    status VARCHAR(20) NOT NULL DEFAULT 'queued'
        CHECK (status IN ('queued','running','success','failed','cancelled')),
    attempt_count INTEGER NOT NULL DEFAULT 0 CHECK (attempt_count >= 0),\n    input_tokens INTEGER NOT NULL DEFAULT 0,
    output_tokens INTEGER NOT NULL DEFAULT 0,
    latency_ms BIGINT,
    error_code VARCHAR(64),
    error_message TEXT,
    trace_id VARCHAR(64),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ,
    -- Required as the referenced key for tenant-scoped foreign keys
    -- from ai_tool_calls and other AI runtime records.
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, conversation_id) REFERENCES conversations(tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, model_config_id) REFERENCES ai_model_configs(tenant_id, id),
    FOREIGN KEY (tenant_id, prompt_version_id) REFERENCES prompt_versions(tenant_id, id)
);

CREATE INDEX idx_ai_runs_conversation ON ai_runs(tenant_id, conversation_id, created_at DESC);

CREATE UNIQUE INDEX uq_ai_runs_input_message ON ai_runs(tenant_id, input_message_id);
