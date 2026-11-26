-- Table: billing_subscriptions
CREATE TABLE billing_subscriptions (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
 plan_id UUID NOT NULL REFERENCES billing_plans(id), status VARCHAR(20) NOT NULL DEFAULT 'trialing' CHECK (status IN ('trialing','active','past_due','cancelled','expired')),
 currency CHAR(3) NOT NULL DEFAULT 'USD', current_period_start TIMESTAMPTZ NOT NULL DEFAULT date_trunc('month',now()),
 current_period_end TIMESTAMPTZ NOT NULL DEFAULT (date_trunc('month',now())+interval '1 month'),
 cancel_at_period_end BOOLEAN NOT NULL DEFAULT false, external_customer_id VARCHAR(255), external_subscription_id VARCHAR(255),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(), UNIQUE (tenant_id,id)
);
CREATE UNIQUE INDEX uq_billing_subscription_current ON billing_subscriptions(tenant_id) WHERE status IN ('trialing','active','past_due');
