-- Table: billing_plans (global catalogue, intentionally not tenant-scoped)
CREATE TABLE billing_plans (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), code VARCHAR(64) NOT NULL UNIQUE, name VARCHAR(128) NOT NULL,
 description TEXT, currency CHAR(3) NOT NULL DEFAULT 'USD', price_minor BIGINT NOT NULL DEFAULT 0 CHECK (price_minor>=0),
 billing_interval VARCHAR(16) NOT NULL DEFAULT 'month' CHECK (billing_interval IN ('month','year')),
 limits JSONB NOT NULL DEFAULT '{}'::jsonb, features JSONB NOT NULL DEFAULT '{}'::jsonb,
 is_active BOOLEAN NOT NULL DEFAULT true, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
