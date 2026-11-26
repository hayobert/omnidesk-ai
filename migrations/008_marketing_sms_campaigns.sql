-- 营销活动 / 模板支持短信渠道；收件人同时记录邮箱或手机号。
ALTER TABLE public.marketing_campaigns ADD COLUMN IF NOT EXISTS channel character varying(10) DEFAULT 'email'::character varying NOT NULL;
ALTER TABLE public.marketing_templates ADD COLUMN IF NOT EXISTS channel character varying(10) DEFAULT 'email'::character varying NOT NULL;
ALTER TABLE public.marketing_recipients ADD COLUMN IF NOT EXISTS phone character varying(32) DEFAULT ''::character varying NOT NULL;
ALTER TABLE public.marketing_recipients ADD COLUMN IF NOT EXISTS provider_message_id character varying(128) DEFAULT ''::character varying NOT NULL;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'marketing_campaigns_channel_check') THEN
        ALTER TABLE public.marketing_campaigns
            ADD CONSTRAINT marketing_campaigns_channel_check
            CHECK (((channel)::text = ANY ((ARRAY['email'::character varying, 'sms'::character varying])::text[])));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'marketing_templates_channel_check') THEN
        ALTER TABLE public.marketing_templates
            ADD CONSTRAINT marketing_templates_channel_check
            CHECK (((channel)::text = ANY ((ARRAY['email'::character varying, 'sms'::character varying])::text[])));
    END IF;
END $$;
