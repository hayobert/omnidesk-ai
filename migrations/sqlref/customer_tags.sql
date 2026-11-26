-- Table: customer_tags
-- Maintained schema reference. Apply schema changes through versioned migrations.
CREATE TABLE customer_tags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(64) NOT NULL,
    color VARCHAR(16),
    description VARCHAR(255),
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT customer_tags_tenant_id_id_key UNIQUE (tenant_id,id)
);
CREATE UNIQUE INDEX uq_customer_tags_tenant_name ON customer_tags(tenant_id,lower(name)) WHERE deleted_at IS NULL;
CREATE INDEX idx_customer_tags_tenant_created ON customer_tags(tenant_id,created_at DESC) WHERE deleted_at IS NULL;
