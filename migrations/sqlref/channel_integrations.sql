-- Table: channel_integrations. Credentials are encrypted application-side.
CREATE TABLE channel_integrations (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), tenant_id UUID NOT NULL, channel_id UUID NOT NULL,
 provider VARCHAR(32) NOT NULL CHECK (provider IN ('whatsapp','telegram')),
 external_account_id VARCHAR(255), encrypted_credentials BYTEA NOT NULL, webhook_secret_hash CHAR(64),
 config JSONB NOT NULL DEFAULT '{}'::jsonb,
 status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active','disabled','error')),
 last_webhook_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 FOREIGN KEY (tenant_id,channel_id) REFERENCES channels(tenant_id,id) ON DELETE CASCADE,
 UNIQUE (tenant_id,id), UNIQUE (tenant_id,channel_id), UNIQUE (provider,external_account_id)
);
CREATE INDEX idx_channel_integrations_provider ON channel_integrations(provider,external_account_id) WHERE status='active';
