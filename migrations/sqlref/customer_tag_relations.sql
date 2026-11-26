-- Table: customer_tag_relations
-- Maintained schema reference. Apply schema changes through versioned migrations.
CREATE TABLE customer_tag_relations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    customer_id UUID NOT NULL,
    tag_id UUID NOT NULL,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT customer_tag_relations_tenant_id_id_key UNIQUE (tenant_id,id),
    CONSTRAINT customer_tag_relations_unique UNIQUE (tenant_id,customer_id,tag_id),
    CONSTRAINT customer_tag_relations_customer_fk FOREIGN KEY (tenant_id,customer_id)
        REFERENCES customers(tenant_id,id) ON DELETE CASCADE,
    CONSTRAINT customer_tag_relations_tag_fk FOREIGN KEY (tenant_id,tag_id)
        REFERENCES customer_tags(tenant_id,id) ON DELETE CASCADE
);
CREATE INDEX idx_customer_tag_relations_tag ON customer_tag_relations(tenant_id,tag_id,customer_id);
CREATE INDEX idx_customer_tag_relations_customer ON customer_tag_relations(tenant_id,customer_id,tag_id);
