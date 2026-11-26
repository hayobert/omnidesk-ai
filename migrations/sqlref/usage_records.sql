-- Table: usage_records

-- Maintained schema reference. Apply schema changes through a new versioned migration.

CREATE TABLE usage_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    metric VARCHAR(64) NOT NULL,
    quantity BIGINT NOT NULL DEFAULT 0,
    unit VARCHAR(32) NOT NULL,
    source_type VARCHAR(64),
    source_id UUID,
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX idx_usage_records_tenant_time ON usage_records(tenant_id, recorded_at DESC);
