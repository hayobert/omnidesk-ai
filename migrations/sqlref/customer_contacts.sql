-- Table: customer_contacts
-- Maintained schema reference. Apply schema changes through versioned migrations.
CREATE TABLE customer_contacts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    customer_id UUID NOT NULL,
    contact_type VARCHAR(20) NOT NULL CHECK (contact_type IN ('email','phone','other')),
    value VARCHAR(320) NOT NULL,
    normalized_value VARCHAR(320) NOT NULL,
    label VARCHAR(64),
    is_primary BOOLEAN NOT NULL DEFAULT false,
    is_verified BOOLEAN NOT NULL DEFAULT false,
    verified_at TIMESTAMPTZ,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT customer_contacts_tenant_id_id_key UNIQUE (tenant_id,id),
    CONSTRAINT customer_contacts_customer_fk FOREIGN KEY (tenant_id,customer_id)
        REFERENCES customers(tenant_id,id) ON DELETE CASCADE,
    CONSTRAINT customer_contacts_normalized_not_empty CHECK (length(trim(normalized_value)) > 0)
);
CREATE INDEX idx_customer_contacts_customer ON customer_contacts(tenant_id,customer_id,created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_customer_contacts_lookup ON customer_contacts(tenant_id,contact_type,normalized_value) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX uq_customer_contacts_per_customer_value ON customer_contacts(tenant_id,customer_id,contact_type,normalized_value) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX uq_customer_contacts_primary ON customer_contacts(tenant_id,customer_id,contact_type) WHERE is_primary AND deleted_at IS NULL;

-- Search indexes maintained by migration 000009_customer_search_indexes.
CREATE INDEX idx_customer_contacts_value_trgm
    ON customer_contacts USING gin (value gin_trgm_ops)
    WHERE deleted_at IS NULL;
CREATE INDEX idx_customer_contacts_normalized_trgm
    ON customer_contacts USING gin (normalized_value gin_trgm_ops)
    WHERE deleted_at IS NULL;
CREATE INDEX idx_customer_contacts_phone_digits_trgm
    ON customer_contacts USING gin ((regexp_replace(normalized_value, '[^0-9]', '', 'g')) gin_trgm_ops)
    WHERE deleted_at IS NULL;
