-- Table: billing_invoice_items
CREATE TABLE billing_invoice_items (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), tenant_id UUID NOT NULL, invoice_id UUID NOT NULL,
 description VARCHAR(255) NOT NULL, metric VARCHAR(64), quantity BIGINT NOT NULL DEFAULT 1,
 unit_price_minor BIGINT NOT NULL DEFAULT 0, amount_minor BIGINT NOT NULL DEFAULT 0,
 metadata JSONB NOT NULL DEFAULT '{}'::jsonb, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 FOREIGN KEY (tenant_id,invoice_id) REFERENCES billing_invoices(tenant_id,id) ON DELETE CASCADE, UNIQUE (tenant_id,id)
);
CREATE INDEX idx_billing_invoice_items ON billing_invoice_items(tenant_id,invoice_id);
