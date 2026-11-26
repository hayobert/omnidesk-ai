-- Table: conversation_assignments

-- Maintained schema reference. Apply schema changes through a new versioned migration.

CREATE TABLE conversation_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    conversation_id UUID NOT NULL,
    agent_id UUID NOT NULL,
    assigned_by UUID,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    unassigned_at TIMESTAMPTZ,
    FOREIGN KEY (tenant_id, conversation_id) REFERENCES conversations(tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, agent_id) REFERENCES users(tenant_id, id),
    FOREIGN KEY (tenant_id, assigned_by) REFERENCES users(tenant_id, id)
);

CREATE INDEX idx_assignments_active
    ON conversation_assignments(tenant_id, agent_id, assigned_at DESC)
    WHERE unassigned_at IS NULL;
