-- Table: role_permissions

-- Maintained schema reference. Apply schema changes through a new versioned migration.

CREATE TABLE role_permissions (
    tenant_id UUID NOT NULL,
    role_id UUID NOT NULL,
    permission_id UUID NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, role_id, permission_id),
    FOREIGN KEY (tenant_id, role_id) REFERENCES roles(tenant_id, id) ON DELETE CASCADE
);

-- Supporting index for permission-to-role lookup.
CREATE INDEX idx_role_permissions_tenant_permission
    ON role_permissions (tenant_id, permission_id);
