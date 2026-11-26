-- Table: ticket_comments
CREATE TABLE ticket_comments (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), tenant_id UUID NOT NULL, ticket_id UUID NOT NULL,
 author_type VARCHAR(20) NOT NULL CHECK (author_type IN ('agent','customer','ai','system')),
 author_id UUID, body TEXT NOT NULL, is_internal BOOLEAN NOT NULL DEFAULT false, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 FOREIGN KEY (tenant_id,ticket_id) REFERENCES tickets(tenant_id,id) ON DELETE CASCADE, UNIQUE (tenant_id,id)
);
CREATE INDEX idx_ticket_comments_timeline ON ticket_comments(tenant_id,ticket_id,created_at);
