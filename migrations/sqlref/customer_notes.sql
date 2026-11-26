-- Table: customer_notes
-- Maintained schema reference. Apply schema changes through versioned migrations.
CREATE TABLE customer_notes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    customer_id UUID NOT NULL,
    author_id UUID NOT NULL,
    content TEXT NOT NULL CHECK (length(trim(content)) > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT customer_notes_tenant_id_id_key UNIQUE (tenant_id,id),
    CONSTRAINT customer_notes_customer_fk FOREIGN KEY (tenant_id,customer_id)
        REFERENCES customers(tenant_id,id) ON DELETE CASCADE
);
CREATE INDEX idx_customer_notes_customer_created ON customer_notes(tenant_id,customer_id,created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_customer_notes_author ON customer_notes(tenant_id,author_id,created_at DESC);
