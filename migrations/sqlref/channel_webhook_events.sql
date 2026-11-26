-- Table: channel_webhook_events
CREATE TABLE channel_webhook_events (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), tenant_id UUID NOT NULL, channel_id UUID NOT NULL,
 provider VARCHAR(32) NOT NULL, provider_event_id VARCHAR(255) NOT NULL, event_type VARCHAR(128) NOT NULL,
 payload JSONB NOT NULL, processed_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 FOREIGN KEY (tenant_id,channel_id) REFERENCES channels(tenant_id,id) ON DELETE CASCADE,
 UNIQUE (tenant_id,channel_id,provider,provider_event_id)
);
