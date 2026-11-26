-- Table: customer_timeline_events
CREATE TABLE customer_timeline_events (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), tenant_id UUID NOT NULL, customer_id UUID NOT NULL,
 actor_type VARCHAR(20) NOT NULL CHECK (actor_type IN ('customer','agent','ai','system')),
 actor_id UUID, event_type VARCHAR(64) NOT NULL, title VARCHAR(255) NOT NULL,
 payload JSONB NOT NULL DEFAULT '{}'::jsonb, occurred_at TIMESTAMPTZ NOT NULL DEFAULT now(), created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 FOREIGN KEY (tenant_id,customer_id) REFERENCES customers(tenant_id,id) ON DELETE CASCADE, UNIQUE (tenant_id,id)
);
CREATE INDEX idx_customer_timeline ON customer_timeline_events(tenant_id,customer_id,occurred_at DESC);
