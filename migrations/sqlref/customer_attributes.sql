-- Table: customer_attributes
CREATE TABLE customer_attributes (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), tenant_id UUID NOT NULL, customer_id UUID NOT NULL,
 attribute_key VARCHAR(100) NOT NULL, value JSONB NOT NULL, created_by UUID, updated_by UUID,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 FOREIGN KEY (tenant_id,customer_id) REFERENCES customers(tenant_id,id) ON DELETE CASCADE,
 FOREIGN KEY (tenant_id,created_by) REFERENCES users(tenant_id,id), FOREIGN KEY (tenant_id,updated_by) REFERENCES users(tenant_id,id),
 UNIQUE (tenant_id,customer_id,attribute_key), UNIQUE (tenant_id,id)
);
