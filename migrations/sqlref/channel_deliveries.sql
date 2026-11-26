-- Table: channel_deliveries
CREATE TABLE channel_deliveries (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), tenant_id UUID NOT NULL, channel_id UUID NOT NULL,
 conversation_id UUID NOT NULL, message_id UUID NOT NULL, provider VARCHAR(32) NOT NULL,
 provider_message_id VARCHAR(255), idempotency_key VARCHAR(255) NOT NULL,
 status VARCHAR(20) NOT NULL DEFAULT 'queued' CHECK (status IN ('queued','sending','sent','delivered','read','failed','dead')),
 attempt_count INTEGER NOT NULL DEFAULT 0 CHECK (attempt_count>=0), next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 last_error TEXT, sent_at TIMESTAMPTZ, delivered_at TIMESTAMPTZ, read_at TIMESTAMPTZ,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 FOREIGN KEY (tenant_id,channel_id) REFERENCES channels(tenant_id,id) ON DELETE CASCADE,
 FOREIGN KEY (tenant_id,conversation_id) REFERENCES conversations(tenant_id,id) ON DELETE CASCADE,
 FOREIGN KEY (tenant_id,message_id) REFERENCES messages(tenant_id,id) ON DELETE CASCADE,
 UNIQUE (tenant_id,id), UNIQUE (tenant_id,idempotency_key)
);
CREATE UNIQUE INDEX uq_channel_delivery_provider_message ON channel_deliveries(provider,provider_message_id) WHERE provider_message_id IS NOT NULL;
CREATE INDEX idx_channel_deliveries_retry ON channel_deliveries(status,next_attempt_at,created_at) WHERE status IN ('queued','failed');
