-- 渠道不再区分启用 / 停用：所有配置均可选，只有「是否默认」决定未指定渠道时的去向。
ALTER TABLE public.marketing_providers ADD COLUMN IF NOT EXISTS is_default boolean DEFAULT false NOT NULL;

-- 历史 enabled 字段保留兼容，但不再参与路由；统一视为可用。
UPDATE public.marketing_providers SET enabled = true WHERE enabled = false;

-- 同一租户最多一个默认邮件渠道；环境变量作为没有默认渠道时的兜底。
CREATE UNIQUE INDEX IF NOT EXISTS idx_marketing_providers_default_email
    ON public.marketing_providers(tenant_id)
    WHERE channel = 'email' AND is_default;
