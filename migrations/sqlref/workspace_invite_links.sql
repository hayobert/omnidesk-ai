-- Table: workspace_invite_links
-- Apply schema changes only through versioned migrations.
CREATE TABLE workspace_invite_links (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    token_hash CHAR(64) NOT NULL UNIQUE,
    role_ids TEXT[] NOT NULL,
    invited_by UUID NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    used_count BIGINT NOT NULL DEFAULT 0,
    max_uses BIGINT NOT NULL DEFAULT 0,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, invited_by) REFERENCES users(tenant_id, id)
);
CREATE INDEX idx_workspace_invite_links_tenant_created
    ON workspace_invite_links(tenant_id, created_at DESC);
CREATE INDEX idx_workspace_invite_links_pending
    ON workspace_invite_links(tenant_id, expires_at)
    WHERE revoked_at IS NULL;
