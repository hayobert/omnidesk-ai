-- 客户分群显式成员：支持在动态筛选结果之外手工加入/移除客户。
-- 通过 psql 以数据库管理员执行；可重复执行。

\set ON_ERROR_STOP on

CREATE TABLE IF NOT EXISTS public.customer_segment_members (
    tenant_id uuid NOT NULL,
    segment_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    included boolean DEFAULT true NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT customer_segment_members_pkey PRIMARY KEY (tenant_id, segment_id, customer_id)
);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'customer_segment_members_tenant_id_segment_id_fkey'
          AND conrelid = 'public.customer_segment_members'::regclass
    ) THEN
        ALTER TABLE public.customer_segment_members
            ADD CONSTRAINT customer_segment_members_tenant_id_segment_id_fkey
            FOREIGN KEY (tenant_id, segment_id) REFERENCES public.customer_segments(tenant_id, id) ON DELETE CASCADE;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'customer_segment_members_tenant_id_customer_id_fkey'
          AND conrelid = 'public.customer_segment_members'::regclass
    ) THEN
        ALTER TABLE public.customer_segment_members
            ADD CONSTRAINT customer_segment_members_tenant_id_customer_id_fkey
            FOREIGN KEY (tenant_id, customer_id) REFERENCES public.customers(tenant_id, id) ON DELETE CASCADE;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'customer_segment_members_tenant_id_created_by_fkey'
          AND conrelid = 'public.customer_segment_members'::regclass
    ) THEN
        ALTER TABLE public.customer_segment_members
            ADD CONSTRAINT customer_segment_members_tenant_id_created_by_fkey
            FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id);
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_customer_segment_members_included
    ON public.customer_segment_members (tenant_id, segment_id, included, customer_id);

ALTER TABLE public.customer_segment_members ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.customer_segment_members FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON public.customer_segment_members;
CREATE POLICY tenant_isolation ON public.customer_segment_members
    USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid))
    WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.customer_segment_members TO omnidesk_app;
