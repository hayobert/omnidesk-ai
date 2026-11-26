-- Table: tickets
CREATE TABLE tickets (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), tenant_id UUID NOT NULL, ticket_no BIGINT GENERATED ALWAYS AS IDENTITY,
 customer_id UUID NOT NULL, conversation_id UUID, subject VARCHAR(255) NOT NULL, description TEXT NOT NULL DEFAULT '',
 status VARCHAR(20) NOT NULL DEFAULT 'open' CHECK (status IN ('open','pending','in_progress','resolved','closed')),
 priority VARCHAR(16) NOT NULL DEFAULT 'normal' CHECK (priority IN ('low','normal','high','urgent')),
 source VARCHAR(32) NOT NULL DEFAULT 'manual', assigned_user_id UUID, assigned_team_id UUID, due_at TIMESTAMPTZ,
 resolved_at TIMESTAMPTZ, closed_at TIMESTAMPTZ, created_by UUID, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 FOREIGN KEY (tenant_id,customer_id) REFERENCES customers(tenant_id,id),
 FOREIGN KEY (tenant_id,conversation_id) REFERENCES conversations(tenant_id,id),
 FOREIGN KEY (tenant_id,assigned_user_id) REFERENCES users(tenant_id,id),
 FOREIGN KEY (tenant_id,created_by) REFERENCES users(tenant_id,id), UNIQUE (tenant_id,id), UNIQUE (tenant_id,ticket_no)
);
CREATE INDEX idx_tickets_inbox ON tickets(tenant_id,status,priority,updated_at DESC);
CREATE INDEX idx_tickets_customer ON tickets(tenant_id,customer_id,created_at DESC);
CREATE INDEX idx_tickets_assignee ON tickets(tenant_id,assigned_user_id,status);
