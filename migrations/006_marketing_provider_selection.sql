-- 营销活动 / 邮件模板可以指定发送渠道（SMTP 服务商）。
-- 为空时沿用历史行为：优先使用当前启用的邮件渠道，否则使用部署环境变量。
-- 该行为已由 007 调整为按默认渠道/显式 provider_id 选择，仅为历史迁移说明。

ALTER TABLE public.marketing_campaigns ADD COLUMN IF NOT EXISTS provider_id uuid;
ALTER TABLE public.marketing_templates ADD COLUMN IF NOT EXISTS provider_id uuid;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'marketing_campaigns_tenant_id_provider_id_fkey'
    ) THEN
        ALTER TABLE public.marketing_campaigns
            ADD CONSTRAINT marketing_campaigns_tenant_id_provider_id_fkey
            FOREIGN KEY (tenant_id, provider_id)
            REFERENCES public.marketing_providers(tenant_id, id)
            ON DELETE SET NULL;
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'marketing_templates_tenant_id_provider_id_fkey'
    ) THEN
        ALTER TABLE public.marketing_templates
            ADD CONSTRAINT marketing_templates_tenant_id_provider_id_fkey
            FOREIGN KEY (tenant_id, provider_id)
            REFERENCES public.marketing_providers(tenant_id, id)
            ON DELETE SET NULL;
    END IF;
END $$;
