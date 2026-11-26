-- Table: billing_usage
CREATE TABLE billing_usage (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
 subscription_id UUID, metric VARCHAR(64) NOT NULL, quantity BIGINT NOT NULL CHECK (quantity>=0), unit VARCHAR(32) NOT NULL,
 source_type VARCHAR(64), source_id UUID, idempotency_key VARCHAR(255) NOT NULL, period_start DATE NOT NULL, period_end DATE NOT NULL,
 metadata JSONB NOT NULL DEFAULT '{}'::jsonb, recorded_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 FOREIGN KEY (tenant_id,subscription_id) REFERENCES billing_subscriptions(tenant_id,id), UNIQUE (tenant_id,idempotency_key), UNIQUE (tenant_id,id)
);
CREATE INDEX idx_billing_usage_period ON billing_usage(tenant_id,period_start,period_end,metric);
