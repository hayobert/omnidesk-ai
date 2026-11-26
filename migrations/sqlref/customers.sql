-- Table: customers
-- Maintained schema reference. Apply schema changes through versioned migrations.

CREATE TABLE customers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    display_name VARCHAR(128),
    email CITEXT,
    phone VARCHAR(32),
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    UNIQUE (tenant_id, id)
);

CREATE INDEX idx_customers_tenant_created ON customers(tenant_id, created_at DESC);
CREATE INDEX idx_customers_tenant_updated ON customers(tenant_id, updated_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_customers_display_name_trgm ON customers USING gin (display_name gin_trgm_ops) WHERE deleted_at IS NULL;
CREATE INDEX idx_customers_email_trgm ON customers USING gin ((email::text) gin_trgm_ops) WHERE deleted_at IS NULL;
CREATE INDEX idx_customers_phone_trgm ON customers USING gin (phone gin_trgm_ops) WHERE deleted_at IS NULL;
CREATE INDEX idx_customers_phone_digits_trgm ON customers USING gin ((regexp_replace(COALESCE(phone, ''), '[^0-9]', '', 'g')) gin_trgm_ops) WHERE deleted_at IS NULL;
