-- Table: billing_invoices
CREATE TABLE billing_invoices (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
 subscription_id UUID, invoice_no VARCHAR(64) NOT NULL, status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','open','paid','void','uncollectible')),
 currency CHAR(3) NOT NULL DEFAULT 'USD', subtotal_minor BIGINT NOT NULL DEFAULT 0, tax_minor BIGINT NOT NULL DEFAULT 0,
 total_minor BIGINT NOT NULL DEFAULT 0, period_start DATE, period_end DATE, due_at TIMESTAMPTZ, paid_at TIMESTAMPTZ,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 FOREIGN KEY (tenant_id,subscription_id) REFERENCES billing_subscriptions(tenant_id,id), UNIQUE (tenant_id,id), UNIQUE (tenant_id,invoice_no)
);
