-- Table: permissions

-- Maintained schema reference. Apply schema changes through a new versioned migration.

CREATE TABLE permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(128) NOT NULL UNIQUE,
    description TEXT
);

-- P009: conversation lifecycle management.
INSERT INTO permissions(code, description)
VALUES ('conversations.manage', 'Create, update, resolve and close conversations')
ON CONFLICT (code) DO NOTHING;

-- P010: channel and API key administration.
INSERT INTO permissions(code, description) VALUES
    ('channels.read', 'Read and inspect communication channels'),
    ('channels.manage', 'Create and manage communication channels'),
    ('api_keys.manage', 'Create and revoke tenant API keys')
ON CONFLICT (code) DO NOTHING;
