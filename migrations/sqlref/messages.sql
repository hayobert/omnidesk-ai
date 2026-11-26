-- Table: messages

-- Maintained schema reference. Apply schema changes through a new versioned migration.

CREATE TABLE messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    conversation_id UUID NOT NULL,
    sender_type VARCHAR(20) NOT NULL CHECK (sender_type IN ('customer','agent','ai','system')),
    sender_id UUID,
    message_type VARCHAR(20) NOT NULL DEFAULT 'text'
        CHECK (message_type IN ('text','image','file','audio','event')),
    content TEXT,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    client_message_id VARCHAR(128),
    sequence_no BIGINT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'sent'
        CHECK (status IN ('queued','streaming','sent','failed','cancelled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, conversation_id) REFERENCES conversations(tenant_id, id) ON DELETE CASCADE,
    UNIQUE (tenant_id, conversation_id, sequence_no),
    UNIQUE (tenant_id, id)
);

CREATE UNIQUE INDEX uq_messages_client_id
    ON messages(tenant_id, conversation_id, client_message_id)
    WHERE client_message_id IS NOT NULL;

CREATE INDEX idx_messages_timeline
    ON messages(tenant_id, conversation_id, sequence_no DESC);
