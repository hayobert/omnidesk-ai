-- Table: ticket_events
CREATE TABLE ticket_events (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), tenant_id UUID NOT NULL, ticket_id UUID NOT NULL,
 actor_id UUID, event_type VARCHAR(64) NOT NULL, payload JSONB NOT NULL DEFAULT '{}'::jsonb, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 FOREIGN KEY (tenant_id,ticket_id) REFERENCES tickets(tenant_id,id) ON DELETE CASCADE, UNIQUE (tenant_id,id)
);
CREATE INDEX idx_ticket_events_timeline ON ticket_events(tenant_id,ticket_id,created_at);
