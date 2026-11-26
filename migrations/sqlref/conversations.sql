-- Table: conversations

-- Maintained schema reference. Apply schema changes through a new versioned migration.

CREATE TABLE conversations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    customer_id UUID NOT NULL,
    channel_id UUID NOT NULL,
    subject VARCHAR(255),
    status VARCHAR(20) NOT NULL DEFAULT 'open'
        CHECK (status IN ('open','pending','resolved','closed')),
    handling_mode VARCHAR(20) NOT NULL DEFAULT 'ai'
        CHECK (handling_mode IN ('ai','human')),
    priority SMALLINT NOT NULL DEFAULT 0 CHECK (priority BETWEEN 0 AND 5),
    assigned_user_id UUID,
    last_message_at TIMESTAMPTZ,
    closed_at TIMESTAMPTZ,
    version BIGINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, customer_id) REFERENCES customers(tenant_id, id),
    FOREIGN KEY (tenant_id, channel_id) REFERENCES channels(tenant_id, id),
    FOREIGN KEY (tenant_id, assigned_user_id) REFERENCES users(tenant_id, id)
);

CREATE INDEX idx_conversations_inbox
    ON conversations(tenant_id, status, last_message_at DESC);

CREATE INDEX idx_conversations_customer
    ON conversations(tenant_id, customer_id, created_at DESC);

CREATE INDEX idx_conversations_assignee
    ON conversations(tenant_id, assigned_user_id, status);
