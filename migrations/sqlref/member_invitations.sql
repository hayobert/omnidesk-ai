-- Table: member_invitations
-- Apply schema changes only through versioned migrations.
CREATE TABLE member_invitations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    email CITEXT NOT NULL,
    token_hash CHAR(64) NOT NULL UNIQUE,
    invited_by UUID NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    accepted_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, user_id) REFERENCES users(tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, invited_by) REFERENCES users(tenant_id, id)
);
CREATE INDEX idx_member_invitations_tenant_created
    ON member_invitations(tenant_id, created_at DESC);
CREATE INDEX idx_member_invitations_pending
    ON member_invitations(tenant_id, expires_at)
    WHERE accepted_at IS NULL AND revoked_at IS NULL;
