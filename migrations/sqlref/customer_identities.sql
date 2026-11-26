-- Table: customer_identities

-- Maintained schema reference. Apply schema changes through a new versioned migration.

CREATE TABLE customer_identities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    customer_id UUID NOT NULL,
    channel_id UUID NOT NULL,
    external_id VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, customer_id) REFERENCES customers(tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, channel_id) REFERENCES channels(tenant_id, id) ON DELETE CASCADE,
    UNIQUE (tenant_id, channel_id, external_id),
    UNIQUE (tenant_id, id)
);

-- Search indexes maintained by migration 000009_customer_search_indexes.
CREATE INDEX idx_customer_identities_external_id_trgm
    ON customer_identities USING gin (external_id gin_trgm_ops);
CREATE INDEX idx_customer_identities_tenant_customer_channel
    ON customer_identities (tenant_id, customer_id, channel_id);
