-- OmniDesk schema initialization.
-- 单一初始化脚本：最终 schema 基本以 CREATE 定义，约束尽量回写进 CREATE TABLE，
-- 由 scripts/init-db.sh 在空库上执行一次。
-- psql 变量 app_db_user / app_db_password 用于创建最小权限运行角色。
--
-- ALTER 语句仅出现在以下初始化场景，均不是增量变更：
--   - ENABLE / FORCE ROW LEVEL SECURITY：PostgreSQL 没有对应的 CREATE 形式，
--     且必须由表所有者显式开启，否则策略不生效；
--   - 动态 ALTER ROLE：按 psql 变量初始化运行角色的登录密码等属性（每次执行都会覆盖密码）；
--   - 两处 ALTER TABLE ADD CONSTRAINT：marketing_campaigns / marketing_templates 建表早于
--     marketing_providers，渠道外键只能在 provider 表创建后补建。

\set ON_ERROR_STOP on

-- ---------------------------------------------------------------- extensions
CREATE EXTENSION IF NOT EXISTS citext WITH SCHEMA public;
CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;
CREATE EXTENSION IF NOT EXISTS pgcrypto WITH SCHEMA public;
CREATE EXTENSION IF NOT EXISTS vector WITH SCHEMA public;

-- ---------------------------------------------------------------- runtime role
SELECT format(
    'CREATE ROLE %I LOGIN PASSWORD %L NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOBYPASSRLS',
    :'app_db_user', :'app_db_password')
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = :'app_db_user') \gexec

SELECT format(
    'ALTER ROLE %I WITH LOGIN PASSWORD %L NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOBYPASSRLS',
    :'app_db_user', :'app_db_password') \gexec

SELECT format('GRANT CONNECT ON DATABASE %I TO %I', current_database(), :'app_db_user') \gexec


-- ---------------------------------------------------------------- tables
CREATE TABLE public.accounts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    email public.citext NOT NULL,
    password_hash text NOT NULL,
    display_name character varying(128) NOT NULL,
    avatar text,
    status character varying(20) DEFAULT 'active'::character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT accounts_status_check CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'invited'::character varying, 'disabled'::character varying, 'locked'::character varying])::text[]))),
    CONSTRAINT accounts_pkey PRIMARY KEY (id),
    CONSTRAINT accounts_email_key UNIQUE (email)
);

CREATE TABLE public.tenants (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    personal_account_id uuid,
    name character varying(128) NOT NULL,
    slug character varying(64) NOT NULL,
    status character varying(20) DEFAULT 'active'::character varying NOT NULL,
    plan_code character varying(32) DEFAULT 'free'::character varying NOT NULL,
    timezone character varying(64) DEFAULT 'UTC'::character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT tenants_status_check CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'suspended'::character varying, 'pending'::character varying, 'deleted'::character varying])::text[]))),
    CONSTRAINT tenants_pkey PRIMARY KEY (id),
    CONSTRAINT tenants_slug_key UNIQUE (slug),
    CONSTRAINT tenants_personal_account_id_key UNIQUE (personal_account_id),
    CONSTRAINT tenants_personal_account_id_fkey FOREIGN KEY (personal_account_id) REFERENCES public.accounts(id) ON DELETE SET NULL
);

CREATE TABLE public.users (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    account_id uuid,
    email public.citext NOT NULL,
    password_hash text NOT NULL,
    display_name character varying(128) NOT NULL,
    avatar text,
    status character varying(20) DEFAULT 'active'::character varying NOT NULL,
    last_login_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT users_status_check CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'invited'::character varying, 'disabled'::character varying, 'locked'::character varying])::text[]))),
    CONSTRAINT users_pkey PRIMARY KEY (id),
    CONSTRAINT users_tenant_id_email_key UNIQUE (tenant_id, email),
    CONSTRAINT users_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT users_tenant_id_account_id_key UNIQUE (tenant_id, account_id),
    CONSTRAINT users_account_id_fkey FOREIGN KEY (account_id) REFERENCES public.accounts(id) ON DELETE SET NULL,
    CONSTRAINT users_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.agent_presence (
    tenant_id uuid NOT NULL,
    user_id uuid NOT NULL,
    status character varying(16) DEFAULT 'offline'::character varying NOT NULL,
    max_concurrent integer DEFAULT 5 NOT NULL,
    last_seen_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT agent_presence_max_concurrent_check CHECK (((max_concurrent >= 1) AND (max_concurrent <= 100))),
    CONSTRAINT agent_presence_status_check CHECK (((status)::text = ANY ((ARRAY['available'::character varying, 'busy'::character varying, 'away'::character varying, 'offline'::character varying])::text[]))),
    CONSTRAINT agent_presence_pkey PRIMARY KEY (tenant_id, user_id),
    CONSTRAINT agent_presence_tenant_id_user_id_fkey FOREIGN KEY (tenant_id, user_id) REFERENCES public.users(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.ai_model_configs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    provider character varying(64) NOT NULL,
    model_name character varying(128) NOT NULL,
    purpose character varying(32) DEFAULT 'chat'::character varying NOT NULL,
    encrypted_credentials bytea,
    base_url text,
    config jsonb DEFAULT '{}'::jsonb NOT NULL,
    is_default boolean DEFAULT false NOT NULL,
    status character varying(20) DEFAULT 'active'::character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ai_model_configs_purpose_check CHECK (((purpose)::text = ANY ((ARRAY['chat'::character varying, 'embedding'::character varying, 'rerank'::character varying])::text[]))),
    CONSTRAINT ai_model_configs_status_check CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'disabled'::character varying])::text[]))),
    CONSTRAINT ai_model_configs_pkey PRIMARY KEY (id),
    CONSTRAINT ai_model_configs_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT ai_model_configs_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.channels (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    name character varying(128) NOT NULL,
    type character varying(32) NOT NULL,
    public_key character varying(128) NOT NULL,
    allowed_origins text[] DEFAULT '{}'::text[] NOT NULL,
    config jsonb DEFAULT '{}'::jsonb NOT NULL,
    status character varying(20) DEFAULT 'active'::character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT channels_status_check CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'disabled'::character varying])::text[]))),
    CONSTRAINT channels_type_check CHECK (((type)::text = ANY ((ARRAY['web'::character varying, 'api'::character varying, 'whatsapp'::character varying, 'telegram'::character varying])::text[]))),
    CONSTRAINT channels_pkey PRIMARY KEY (id),
    CONSTRAINT channels_public_key_key UNIQUE (public_key),
    CONSTRAINT channels_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT channels_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.customers (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    display_name character varying(128),
    email public.citext,
    phone character varying(32),
    metadata jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    lifecycle_stage character varying(24) DEFAULT 'new'::character varying NOT NULL,
    lifecycle_updated_at timestamp with time zone DEFAULT now() NOT NULL,
    owner_user_id uuid,
    last_contact_at timestamp with time zone,
    CONSTRAINT customers_lifecycle_stage_check CHECK (((lifecycle_stage)::text = ANY ((ARRAY['new'::character varying, 'active'::character varying, 'at_risk'::character varying, 'dormant'::character varying, 'churned'::character varying])::text[]))),
    CONSTRAINT customers_pkey PRIMARY KEY (id),
    CONSTRAINT customers_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT customers_owner_fk FOREIGN KEY (tenant_id, owner_user_id) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT customers_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.support_teams (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    name character varying(120) NOT NULL,
    description text,
    is_default boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT support_teams_pkey PRIMARY KEY (id),
    CONSTRAINT support_teams_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT support_teams_tenant_id_name_key UNIQUE (tenant_id, name),
    CONSTRAINT support_teams_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.conversations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    channel_id uuid NOT NULL,
    subject character varying(255),
    status character varying(20) DEFAULT 'open'::character varying NOT NULL,
    handling_mode character varying(20) DEFAULT 'ai'::character varying NOT NULL,
    priority smallint DEFAULT 0 NOT NULL,
    assigned_user_id uuid,
    last_message_at timestamp with time zone,
    closed_at timestamp with time zone,
    version bigint DEFAULT 1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    team_id uuid,
    CONSTRAINT conversations_handling_mode_check CHECK (((handling_mode)::text = ANY ((ARRAY['ai'::character varying, 'human'::character varying])::text[]))),
    CONSTRAINT conversations_priority_check CHECK (((priority >= 0) AND (priority <= 5))),
    CONSTRAINT conversations_status_check CHECK (((status)::text = ANY ((ARRAY['open'::character varying, 'pending'::character varying, 'resolved'::character varying, 'closed'::character varying])::text[]))),
    CONSTRAINT conversations_pkey PRIMARY KEY (id),
    CONSTRAINT conversations_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT conversations_tenant_id_assigned_user_id_fkey FOREIGN KEY (tenant_id, assigned_user_id) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT conversations_tenant_id_channel_id_fkey FOREIGN KEY (tenant_id, channel_id) REFERENCES public.channels(tenant_id, id),
    CONSTRAINT conversations_tenant_id_customer_id_fkey FOREIGN KEY (tenant_id, customer_id) REFERENCES public.customers(tenant_id, id),
    CONSTRAINT fk_conversations_support_team FOREIGN KEY (tenant_id, team_id) REFERENCES public.support_teams(tenant_id, id) ON DELETE RESTRICT
);

CREATE TABLE public.prompt_versions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    name character varying(128) NOT NULL,
    version integer NOT NULL,
    content text NOT NULL,
    variables jsonb DEFAULT '[]'::jsonb NOT NULL,
    status character varying(20) DEFAULT 'draft'::character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT prompt_versions_status_check CHECK (((status)::text = ANY ((ARRAY['draft'::character varying, 'active'::character varying, 'archived'::character varying])::text[]))),
    CONSTRAINT prompt_versions_pkey PRIMARY KEY (id),
    CONSTRAINT prompt_versions_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT prompt_versions_tenant_id_name_version_key UNIQUE (tenant_id, name, version),
    CONSTRAINT prompt_versions_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.ai_runs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    conversation_id uuid NOT NULL,
    input_message_id uuid NOT NULL,
    output_message_id uuid,
    model_config_id uuid,
    prompt_version_id uuid,
    provider character varying(64),
    model_name character varying(128),
    status character varying(20) DEFAULT 'queued'::character varying NOT NULL,
    input_tokens integer DEFAULT 0 NOT NULL,
    output_tokens integer DEFAULT 0 NOT NULL,
    latency_ms bigint,
    error_code character varying(64),
    error_message text,
    trace_id character varying(64),
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    completed_at timestamp with time zone,
    attempt_count integer DEFAULT 0 NOT NULL,
    CONSTRAINT ai_runs_attempt_count_check CHECK ((attempt_count >= 0)),
    CONSTRAINT ai_runs_status_check CHECK (((status)::text = ANY ((ARRAY['queued'::character varying, 'running'::character varying, 'success'::character varying, 'failed'::character varying, 'cancelled'::character varying])::text[]))),
    CONSTRAINT ai_runs_pkey PRIMARY KEY (id),
    CONSTRAINT ai_runs_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT ai_runs_tenant_id_conversation_id_fkey FOREIGN KEY (tenant_id, conversation_id) REFERENCES public.conversations(tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT ai_runs_tenant_id_model_config_id_fkey FOREIGN KEY (tenant_id, model_config_id) REFERENCES public.ai_model_configs(tenant_id, id),
    CONSTRAINT ai_runs_tenant_id_prompt_version_id_fkey FOREIGN KEY (tenant_id, prompt_version_id) REFERENCES public.prompt_versions(tenant_id, id)
);

CREATE TABLE public.ai_tool_calls (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    ai_run_id uuid NOT NULL,
    tool_name character varying(128) NOT NULL,
    arguments jsonb DEFAULT '{}'::jsonb NOT NULL,
    result_summary jsonb DEFAULT '{}'::jsonb NOT NULL,
    status character varying(20) NOT NULL,
    duration_ms bigint,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ai_tool_calls_status_check CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'success'::character varying, 'failed'::character varying, 'denied'::character varying])::text[]))),
    CONSTRAINT ai_tool_calls_pkey PRIMARY KEY (id),
    CONSTRAINT ai_tool_calls_tenant_id_ai_run_id_fkey FOREIGN KEY (tenant_id, ai_run_id) REFERENCES public.ai_runs(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.analytics_saved_reports (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    name character varying(120) NOT NULL,
    report_type character varying(32) NOT NULL,
    config jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT analytics_saved_reports_config_check CHECK ((jsonb_typeof(config) = 'object'::text)),
    CONSTRAINT analytics_saved_reports_name_check CHECK (((length(TRIM(BOTH FROM name)) >= 1) AND (length(TRIM(BOTH FROM name)) <= 120))),
    CONSTRAINT analytics_saved_reports_report_type_check CHECK (((report_type)::text = ANY ((ARRAY['conversations'::character varying, 'channels'::character varying, 'agents'::character varying, 'ai_usage'::character varying])::text[]))),
    CONSTRAINT analytics_saved_reports_pkey PRIMARY KEY (id),
    CONSTRAINT analytics_saved_reports_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT analytics_saved_reports_tenant_id_name_key UNIQUE (tenant_id, name),
    CONSTRAINT analytics_saved_reports_tenant_id_created_by_fkey FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT analytics_saved_reports_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.api_keys (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    name character varying(128) NOT NULL,
    key_prefix character varying(16) NOT NULL,
    key_hash text NOT NULL,
    scopes text[] DEFAULT '{}'::text[] NOT NULL,
    last_used_at timestamp with time zone,
    expires_at timestamp with time zone,
    revoked_at timestamp with time zone,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT api_keys_key_hash_key UNIQUE (key_hash),
    CONSTRAINT api_keys_pkey PRIMARY KEY (id),
    CONSTRAINT api_keys_tenant_id_created_by_fkey FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT api_keys_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.audit_logs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    actor_type character varying(20) NOT NULL,
    actor_id uuid,
    action character varying(128) NOT NULL,
    resource_type character varying(64),
    resource_id uuid,
    ip_address inet,
    user_agent text,
    request_id character varying(128),
    details jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT audit_logs_pkey PRIMARY KEY (id),
    CONSTRAINT audit_logs_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.billing_plans (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    code character varying(64) NOT NULL,
    name character varying(128) NOT NULL,
    description text,
    currency character(3) DEFAULT 'USD'::bpchar NOT NULL,
    price_minor bigint DEFAULT 0 NOT NULL,
    billing_interval character varying(16) DEFAULT 'month'::character varying NOT NULL,
    limits jsonb DEFAULT '{}'::jsonb NOT NULL,
    features jsonb DEFAULT '{}'::jsonb NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT billing_plans_billing_interval_check CHECK (((billing_interval)::text = ANY ((ARRAY['month'::character varying, 'year'::character varying])::text[]))),
    CONSTRAINT billing_plans_price_minor_check CHECK ((price_minor >= 0)),
    CONSTRAINT billing_plans_code_key UNIQUE (code),
    CONSTRAINT billing_plans_pkey PRIMARY KEY (id)
);

CREATE TABLE public.billing_subscriptions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    plan_id uuid NOT NULL,
    status character varying(20) DEFAULT 'trialing'::character varying NOT NULL,
    currency character(3) DEFAULT 'USD'::bpchar NOT NULL,
    current_period_start timestamp with time zone DEFAULT date_trunc('month'::text, now()) NOT NULL,
    current_period_end timestamp with time zone DEFAULT (date_trunc('month'::text, now()) + '1 mon'::interval) NOT NULL,
    cancel_at_period_end boolean DEFAULT false NOT NULL,
    external_customer_id character varying(255),
    external_subscription_id character varying(255),
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT billing_subscriptions_status_check CHECK (((status)::text = ANY ((ARRAY['trialing'::character varying, 'active'::character varying, 'past_due'::character varying, 'cancelled'::character varying, 'expired'::character varying])::text[]))),
    CONSTRAINT billing_subscriptions_pkey PRIMARY KEY (id),
    CONSTRAINT billing_subscriptions_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT billing_subscriptions_plan_id_fkey FOREIGN KEY (plan_id) REFERENCES public.billing_plans(id),
    CONSTRAINT billing_subscriptions_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.billing_invoices (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    subscription_id uuid,
    invoice_no character varying(64) NOT NULL,
    status character varying(20) DEFAULT 'draft'::character varying NOT NULL,
    currency character(3) DEFAULT 'USD'::bpchar NOT NULL,
    subtotal_minor bigint DEFAULT 0 NOT NULL,
    tax_minor bigint DEFAULT 0 NOT NULL,
    total_minor bigint DEFAULT 0 NOT NULL,
    period_start date,
    period_end date,
    due_at timestamp with time zone,
    paid_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT billing_invoices_status_check CHECK (((status)::text = ANY ((ARRAY['draft'::character varying, 'open'::character varying, 'paid'::character varying, 'void'::character varying, 'uncollectible'::character varying])::text[]))),
    CONSTRAINT billing_invoices_pkey PRIMARY KEY (id),
    CONSTRAINT billing_invoices_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT billing_invoices_tenant_id_invoice_no_key UNIQUE (tenant_id, invoice_no),
    CONSTRAINT billing_invoices_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE,
    CONSTRAINT billing_invoices_tenant_id_subscription_id_fkey FOREIGN KEY (tenant_id, subscription_id) REFERENCES public.billing_subscriptions(tenant_id, id)
);

CREATE TABLE public.billing_invoice_items (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    invoice_id uuid NOT NULL,
    description character varying(255) NOT NULL,
    metric character varying(64),
    quantity bigint DEFAULT 1 NOT NULL,
    unit_price_minor bigint DEFAULT 0 NOT NULL,
    amount_minor bigint DEFAULT 0 NOT NULL,
    metadata jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT billing_invoice_items_pkey PRIMARY KEY (id),
    CONSTRAINT billing_invoice_items_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT billing_invoice_items_tenant_id_invoice_id_fkey FOREIGN KEY (tenant_id, invoice_id) REFERENCES public.billing_invoices(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.billing_usage (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    subscription_id uuid,
    metric character varying(64) NOT NULL,
    quantity bigint NOT NULL,
    unit character varying(32) NOT NULL,
    source_type character varying(64),
    source_id uuid,
    idempotency_key character varying(255) NOT NULL,
    period_start date NOT NULL,
    period_end date NOT NULL,
    metadata jsonb DEFAULT '{}'::jsonb NOT NULL,
    recorded_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT billing_usage_quantity_check CHECK ((quantity >= 0)),
    CONSTRAINT billing_usage_pkey PRIMARY KEY (id),
    CONSTRAINT billing_usage_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT billing_usage_tenant_id_idempotency_key_key UNIQUE (tenant_id, idempotency_key),
    CONSTRAINT billing_usage_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE,
    CONSTRAINT billing_usage_tenant_id_subscription_id_fkey FOREIGN KEY (tenant_id, subscription_id) REFERENCES public.billing_subscriptions(tenant_id, id)
);

CREATE TABLE public.messages (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    conversation_id uuid NOT NULL,
    sender_type character varying(20) NOT NULL,
    sender_id uuid,
    message_type character varying(20) DEFAULT 'text'::character varying NOT NULL,
    content text,
    metadata jsonb DEFAULT '{}'::jsonb NOT NULL,
    client_message_id character varying(128),
    sequence_no bigint NOT NULL,
    status character varying(20) DEFAULT 'sent'::character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT messages_message_type_check CHECK (((message_type)::text = ANY ((ARRAY['text'::character varying, 'image'::character varying, 'file'::character varying, 'audio'::character varying, 'event'::character varying])::text[]))),
    CONSTRAINT messages_sender_type_check CHECK (((sender_type)::text = ANY ((ARRAY['customer'::character varying, 'agent'::character varying, 'ai'::character varying, 'system'::character varying])::text[]))),
    CONSTRAINT messages_status_check CHECK (((status)::text = ANY ((ARRAY['queued'::character varying, 'streaming'::character varying, 'sent'::character varying, 'failed'::character varying, 'cancelled'::character varying])::text[]))),
    CONSTRAINT messages_pkey PRIMARY KEY (id),
    CONSTRAINT messages_tenant_id_conversation_id_sequence_no_key UNIQUE (tenant_id, conversation_id, sequence_no),
    CONSTRAINT messages_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT messages_tenant_id_conversation_id_fkey FOREIGN KEY (tenant_id, conversation_id) REFERENCES public.conversations(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.channel_deliveries (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    channel_id uuid NOT NULL,
    conversation_id uuid NOT NULL,
    message_id uuid NOT NULL,
    provider character varying(32) NOT NULL,
    provider_message_id character varying(255),
    idempotency_key character varying(255) NOT NULL,
    status character varying(20) DEFAULT 'queued'::character varying NOT NULL,
    attempt_count integer DEFAULT 0 NOT NULL,
    next_attempt_at timestamp with time zone DEFAULT now() NOT NULL,
    last_error text,
    sent_at timestamp with time zone,
    delivered_at timestamp with time zone,
    read_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT channel_deliveries_attempt_count_check CHECK ((attempt_count >= 0)),
    CONSTRAINT channel_deliveries_status_check CHECK (((status)::text = ANY ((ARRAY['queued'::character varying, 'sending'::character varying, 'sent'::character varying, 'delivered'::character varying, 'read'::character varying, 'failed'::character varying, 'dead'::character varying])::text[]))),
    CONSTRAINT channel_deliveries_pkey PRIMARY KEY (id),
    CONSTRAINT channel_deliveries_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT channel_deliveries_tenant_id_idempotency_key_key UNIQUE (tenant_id, idempotency_key),
    CONSTRAINT channel_deliveries_tenant_id_channel_id_fkey FOREIGN KEY (tenant_id, channel_id) REFERENCES public.channels(tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT channel_deliveries_tenant_id_conversation_id_fkey FOREIGN KEY (tenant_id, conversation_id) REFERENCES public.conversations(tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT channel_deliveries_tenant_id_message_id_fkey FOREIGN KEY (tenant_id, message_id) REFERENCES public.messages(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.channel_integrations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    channel_id uuid NOT NULL,
    provider character varying(32) NOT NULL,
    external_account_id character varying(255),
    encrypted_credentials bytea NOT NULL,
    webhook_secret_hash character(64),
    config jsonb DEFAULT '{}'::jsonb NOT NULL,
    status character varying(20) DEFAULT 'active'::character varying NOT NULL,
    last_webhook_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT channel_integrations_provider_check CHECK (((provider)::text = ANY ((ARRAY['whatsapp'::character varying, 'telegram'::character varying])::text[]))),
    CONSTRAINT channel_integrations_status_check CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'disabled'::character varying, 'error'::character varying])::text[]))),
    CONSTRAINT channel_integrations_pkey PRIMARY KEY (id),
    CONSTRAINT channel_integrations_provider_external_account_id_key UNIQUE (provider, external_account_id),
    CONSTRAINT channel_integrations_tenant_id_channel_id_key UNIQUE (tenant_id, channel_id),
    CONSTRAINT channel_integrations_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT channel_integrations_tenant_id_channel_id_fkey FOREIGN KEY (tenant_id, channel_id) REFERENCES public.channels(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.channel_webhook_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    channel_id uuid NOT NULL,
    provider character varying(32) NOT NULL,
    provider_event_id character varying(255) NOT NULL,
    event_type character varying(128) NOT NULL,
    payload jsonb NOT NULL,
    processed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT channel_webhook_events_pkey PRIMARY KEY (id),
    CONSTRAINT channel_webhook_events_tenant_id_channel_id_provider_provid_key UNIQUE (tenant_id, channel_id, provider, provider_event_id),
    CONSTRAINT channel_webhook_events_tenant_id_channel_id_fkey FOREIGN KEY (tenant_id, channel_id) REFERENCES public.channels(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.conversation_assignments (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    conversation_id uuid NOT NULL,
    agent_id uuid NOT NULL,
    assigned_by uuid,
    assigned_at timestamp with time zone DEFAULT now() NOT NULL,
    unassigned_at timestamp with time zone,
    CONSTRAINT conversation_assignments_pkey PRIMARY KEY (id),
    CONSTRAINT conversation_assignments_tenant_id_agent_id_fkey FOREIGN KEY (tenant_id, agent_id) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT conversation_assignments_tenant_id_assigned_by_fkey FOREIGN KEY (tenant_id, assigned_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT conversation_assignments_tenant_id_conversation_id_fkey FOREIGN KEY (tenant_id, conversation_id) REFERENCES public.conversations(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.conversation_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    conversation_id uuid NOT NULL,
    actor_type character varying(20) NOT NULL,
    actor_id uuid,
    event_type character varying(64) NOT NULL,
    payload jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT conversation_events_actor_type_check CHECK (((actor_type)::text = ANY ((ARRAY['customer'::character varying, 'agent'::character varying, 'ai'::character varying, 'system'::character varying])::text[]))),
    CONSTRAINT conversation_events_pkey PRIMARY KEY (id),
    CONSTRAINT conversation_events_tenant_id_conversation_id_fkey FOREIGN KEY (tenant_id, conversation_id) REFERENCES public.conversations(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.conversation_internal_notes (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    conversation_id uuid NOT NULL,
    author_id uuid NOT NULL,
    body text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT conversation_internal_notes_body_check CHECK (((length(TRIM(BOTH FROM body)) >= 1) AND (length(TRIM(BOTH FROM body)) <= 10000))),
    CONSTRAINT conversation_internal_notes_pkey PRIMARY KEY (id),
    CONSTRAINT conversation_internal_notes_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT conversation_internal_notes_tenant_id_author_id_fkey FOREIGN KEY (tenant_id, author_id) REFERENCES public.users(tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT conversation_internal_notes_tenant_id_conversation_id_fkey FOREIGN KEY (tenant_id, conversation_id) REFERENCES public.conversations(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.customer_attributes (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    attribute_key character varying(100) NOT NULL,
    value jsonb NOT NULL,
    created_by uuid,
    updated_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT customer_attributes_pkey PRIMARY KEY (id),
    CONSTRAINT customer_attributes_tenant_id_customer_id_attribute_key_key UNIQUE (tenant_id, customer_id, attribute_key),
    CONSTRAINT customer_attributes_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT customer_attributes_tenant_id_created_by_fkey FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT customer_attributes_tenant_id_customer_id_fkey FOREIGN KEY (tenant_id, customer_id) REFERENCES public.customers(tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT customer_attributes_tenant_id_updated_by_fkey FOREIGN KEY (tenant_id, updated_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL
);

CREATE TABLE public.customer_contacts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    contact_type character varying(20) NOT NULL,
    value character varying(320) NOT NULL,
    normalized_value character varying(320) NOT NULL,
    label character varying(64),
    is_primary boolean DEFAULT false NOT NULL,
    is_verified boolean DEFAULT false NOT NULL,
    verified_at timestamp with time zone,
    metadata jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT customer_contacts_contact_type_check CHECK (((contact_type)::text = ANY ((ARRAY['email'::character varying, 'phone'::character varying, 'other'::character varying])::text[]))),
    CONSTRAINT customer_contacts_normalized_not_empty CHECK ((length(TRIM(BOTH FROM normalized_value)) > 0)),
    CONSTRAINT customer_contacts_pkey PRIMARY KEY (id),
    CONSTRAINT customer_contacts_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT customer_contacts_customer_fk FOREIGN KEY (tenant_id, customer_id) REFERENCES public.customers(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.customer_followups (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    assigned_user_id uuid,
    title character varying(180) NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    status character varying(20) DEFAULT 'open'::character varying NOT NULL,
    priority character varying(16) DEFAULT 'normal'::character varying NOT NULL,
    due_at timestamp with time zone,
    completed_at timestamp with time zone,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT customer_followups_priority_check CHECK (((priority)::text = ANY ((ARRAY['low'::character varying, 'normal'::character varying, 'high'::character varying, 'urgent'::character varying])::text[]))),
    CONSTRAINT customer_followups_status_check CHECK (((status)::text = ANY ((ARRAY['open'::character varying, 'in_progress'::character varying, 'completed'::character varying, 'cancelled'::character varying])::text[]))),
    CONSTRAINT customer_followups_title_check CHECK ((length(TRIM(BOTH FROM title)) > 0)),
    CONSTRAINT customer_followups_pkey PRIMARY KEY (id),
    CONSTRAINT customer_followups_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT customer_followups_tenant_id_assigned_user_id_fkey FOREIGN KEY (tenant_id, assigned_user_id) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT customer_followups_tenant_id_created_by_fkey FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT customer_followups_tenant_id_customer_id_fkey FOREIGN KEY (tenant_id, customer_id) REFERENCES public.customers(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.customer_identities (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    channel_id uuid NOT NULL,
    external_id character varying(255) NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT customer_identities_pkey PRIMARY KEY (id),
    CONSTRAINT customer_identities_tenant_id_channel_id_external_id_key UNIQUE (tenant_id, channel_id, external_id),
    CONSTRAINT customer_identities_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT customer_identities_tenant_id_channel_id_fkey FOREIGN KEY (tenant_id, channel_id) REFERENCES public.channels(tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT customer_identities_tenant_id_customer_id_fkey FOREIGN KEY (tenant_id, customer_id) REFERENCES public.customers(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.customer_lifecycle_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    from_stage character varying(24),
    to_stage character varying(24) NOT NULL,
    reason character varying(255) DEFAULT ''::character varying NOT NULL,
    changed_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT customer_lifecycle_events_to_stage_check CHECK (((to_stage)::text = ANY ((ARRAY['new'::character varying, 'active'::character varying, 'at_risk'::character varying, 'dormant'::character varying, 'churned'::character varying])::text[]))),
    CONSTRAINT customer_lifecycle_events_pkey PRIMARY KEY (id),
    CONSTRAINT customer_lifecycle_events_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT customer_lifecycle_events_tenant_id_changed_by_fkey FOREIGN KEY (tenant_id, changed_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT customer_lifecycle_events_tenant_id_customer_id_fkey FOREIGN KEY (tenant_id, customer_id) REFERENCES public.customers(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.customer_notes (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    author_id uuid NOT NULL,
    content text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT customer_notes_content_not_empty CHECK ((length(TRIM(BOTH FROM content)) > 0)),
    CONSTRAINT customer_notes_pkey PRIMARY KEY (id),
    CONSTRAINT customer_notes_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT customer_notes_customer_fk FOREIGN KEY (tenant_id, customer_id) REFERENCES public.customers(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.customer_segments (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    name character varying(120) NOT NULL,
    description character varying(500) DEFAULT ''::character varying NOT NULL,
    criteria jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT customer_segments_criteria_check CHECK ((jsonb_typeof(criteria) = 'object'::text)),
    CONSTRAINT customer_segments_pkey PRIMARY KEY (id),
    CONSTRAINT customer_segments_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT customer_segments_tenant_id_created_by_fkey FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT customer_segments_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.customer_segment_members (
    tenant_id uuid NOT NULL,
    segment_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    included boolean DEFAULT true NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT customer_segment_members_pkey PRIMARY KEY (tenant_id, segment_id, customer_id),
    CONSTRAINT customer_segment_members_tenant_id_segment_id_fkey FOREIGN KEY (tenant_id, segment_id) REFERENCES public.customer_segments(tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT customer_segment_members_tenant_id_customer_id_fkey FOREIGN KEY (tenant_id, customer_id) REFERENCES public.customers(tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT customer_segment_members_tenant_id_created_by_fkey FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL
);

CREATE TABLE public.customer_tags (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    name character varying(64) NOT NULL,
    color character varying(16),
    description character varying(255),
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT customer_tags_pkey PRIMARY KEY (id),
    CONSTRAINT customer_tags_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT customer_tags_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.customer_tag_relations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    tag_id uuid NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT customer_tag_relations_pkey PRIMARY KEY (id),
    CONSTRAINT customer_tag_relations_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT customer_tag_relations_unique UNIQUE (tenant_id, customer_id, tag_id),
    CONSTRAINT customer_tag_relations_customer_fk FOREIGN KEY (tenant_id, customer_id) REFERENCES public.customers(tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT customer_tag_relations_tag_fk FOREIGN KEY (tenant_id, tag_id) REFERENCES public.customer_tags(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.customer_timeline_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    actor_type character varying(20) NOT NULL,
    actor_id uuid,
    event_type character varying(64) NOT NULL,
    title character varying(255) NOT NULL,
    payload jsonb DEFAULT '{}'::jsonb NOT NULL,
    occurred_at timestamp with time zone DEFAULT now() NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT customer_timeline_events_actor_type_check CHECK (((actor_type)::text = ANY ((ARRAY['customer'::character varying, 'agent'::character varying, 'ai'::character varying, 'system'::character varying])::text[]))),
    CONSTRAINT customer_timeline_events_pkey PRIMARY KEY (id),
    CONSTRAINT customer_timeline_events_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT customer_timeline_events_tenant_id_customer_id_fkey FOREIGN KEY (tenant_id, customer_id) REFERENCES public.customers(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.knowledge_bases (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    name character varying(128) NOT NULL,
    description text,
    embedding_provider character varying(64),
    embedding_model character varying(128),
    embedding_dimension integer,
    status character varying(20) DEFAULT 'active'::character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT knowledge_bases_embedding_dimension_check CHECK (((embedding_dimension IS NULL) OR (embedding_dimension > 0))),
    CONSTRAINT knowledge_bases_status_check CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'disabled'::character varying, 'indexing'::character varying])::text[]))),
    CONSTRAINT knowledge_bases_pkey PRIMARY KEY (id),
    CONSTRAINT knowledge_bases_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT knowledge_bases_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.documents (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    knowledge_base_id uuid NOT NULL,
    filename character varying(255) NOT NULL,
    storage_key text NOT NULL,
    mime_type character varying(128) NOT NULL,
    file_size bigint NOT NULL,
    checksum_sha256 character(64),
    status character varying(20) DEFAULT 'uploaded'::character varying NOT NULL,
    error_message text,
    version integer DEFAULT 1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    extracted_text text,
    CONSTRAINT documents_file_size_check CHECK ((file_size >= 0)),
    CONSTRAINT documents_status_check CHECK (((status)::text = ANY ((ARRAY['uploaded'::character varying, 'processing'::character varying, 'indexed'::character varying, 'failed'::character varying, 'deleted'::character varying])::text[]))),
    CONSTRAINT documents_pkey PRIMARY KEY (id),
    CONSTRAINT documents_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT documents_tenant_id_knowledge_base_id_fkey FOREIGN KEY (tenant_id, knowledge_base_id) REFERENCES public.knowledge_bases(tenant_id, id)
);

CREATE TABLE public.document_chunks (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    knowledge_base_id uuid NOT NULL,
    document_id uuid NOT NULL,
    chunk_index integer NOT NULL,
    content text NOT NULL,
    embedding public.vector,
    embedding_model character varying(128),
    embedding_dimension integer,
    metadata jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT document_chunks_pkey PRIMARY KEY (id),
    CONSTRAINT document_chunks_tenant_id_document_id_chunk_index_key UNIQUE (tenant_id, document_id, chunk_index),
    CONSTRAINT document_chunks_tenant_id_document_id_fkey FOREIGN KEY (tenant_id, document_id) REFERENCES public.documents(tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT document_chunks_tenant_id_knowledge_base_id_fkey FOREIGN KEY (tenant_id, knowledge_base_id) REFERENCES public.knowledge_bases(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.document_versions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    document_id uuid NOT NULL,
    version integer NOT NULL,
    filename character varying(255) NOT NULL,
    storage_key text NOT NULL,
    mime_type character varying(128) NOT NULL,
    file_size bigint NOT NULL,
    checksum_sha256 character(64),
    extracted_text text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT document_versions_file_size_check CHECK ((file_size >= 0)),
    CONSTRAINT document_versions_version_check CHECK ((version > 0)),
    CONSTRAINT document_versions_pkey PRIMARY KEY (id),
    CONSTRAINT document_versions_tenant_id_document_id_version_key UNIQUE (tenant_id, document_id, version),
    CONSTRAINT document_versions_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT document_versions_tenant_id_document_id_fkey FOREIGN KEY (tenant_id, document_id) REFERENCES public.documents(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.idempotency_keys (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    idempotency_key character varying(255) NOT NULL,
    request_hash character(64) NOT NULL,
    response_status integer,
    response_body jsonb,
    state character varying(20) DEFAULT 'processing'::character varying NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT idempotency_keys_state_check CHECK (((state)::text = ANY ((ARRAY['processing'::character varying, 'completed'::character varying, 'failed'::character varying])::text[]))),
    CONSTRAINT idempotency_keys_pkey PRIMARY KEY (id),
    CONSTRAINT idempotency_keys_tenant_id_idempotency_key_key UNIQUE (tenant_id, idempotency_key),
    CONSTRAINT idempotency_keys_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.knowledge_index_jobs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    knowledge_base_id uuid NOT NULL,
    document_id uuid NOT NULL,
    status character varying(20) DEFAULT 'queued'::character varying NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    available_at timestamp with time zone DEFAULT now() NOT NULL,
    locked_at timestamp with time zone,
    last_error text,
    started_at timestamp with time zone,
    completed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT knowledge_index_jobs_attempts_check CHECK ((attempts >= 0)),
    CONSTRAINT knowledge_index_jobs_status_check CHECK (((status)::text = ANY ((ARRAY['queued'::character varying, 'processing'::character varying, 'completed'::character varying, 'failed'::character varying])::text[]))),
    CONSTRAINT knowledge_index_jobs_pkey PRIMARY KEY (id),
    CONSTRAINT knowledge_index_jobs_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT knowledge_index_jobs_tenant_id_document_id_fkey FOREIGN KEY (tenant_id, document_id) REFERENCES public.documents(tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT knowledge_index_jobs_tenant_id_knowledge_base_id_fkey FOREIGN KEY (tenant_id, knowledge_base_id) REFERENCES public.knowledge_bases(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.marketing_campaigns (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    name character varying(160) NOT NULL,
    subject character varying(240) NOT NULL,
    body_html text NOT NULL,
    body_text text DEFAULT ''::text NOT NULL,
    segment_id uuid,
    provider_id uuid,
    channel character varying(10) DEFAULT 'email'::character varying NOT NULL,
    status character varying(20) DEFAULT 'draft'::character varying NOT NULL,
    scheduled_at timestamp with time zone,
    started_at timestamp with time zone,
    completed_at timestamp with time zone,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    worker_locked_at timestamp with time zone,
    CONSTRAINT marketing_campaigns_channel_check CHECK (((channel)::text = ANY ((ARRAY['email'::character varying, 'sms'::character varying])::text[]))),
    CONSTRAINT marketing_campaigns_name_check CHECK ((length(TRIM(BOTH FROM name)) > 0)),
    CONSTRAINT marketing_campaigns_status_check CHECK (((status)::text = ANY ((ARRAY['draft'::character varying, 'ready'::character varying, 'scheduled'::character varying, 'sending'::character varying, 'completed'::character varying, 'paused'::character varying, 'failed'::character varying, 'cancelled'::character varying])::text[]))),
    CONSTRAINT marketing_campaigns_subject_check CHECK ((length(TRIM(BOTH FROM subject)) > 0)),
    CONSTRAINT marketing_campaigns_pkey PRIMARY KEY (id),
    CONSTRAINT marketing_campaigns_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT marketing_campaigns_tenant_id_created_by_fkey FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT marketing_campaigns_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE,
    CONSTRAINT marketing_campaigns_tenant_id_segment_id_fkey FOREIGN KEY (tenant_id, segment_id) REFERENCES public.customer_segments(tenant_id, id)
);

CREATE TABLE public.marketing_recipients (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    campaign_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    email character varying(320) NOT NULL,
    phone character varying(32) DEFAULT ''::character varying NOT NULL,
    provider_message_id character varying(128) DEFAULT ''::character varying NOT NULL,
    recipient_token uuid DEFAULT gen_random_uuid() NOT NULL,
    status character varying(20) DEFAULT 'queued'::character varying NOT NULL,
    error_message character varying(500),
    queued_at timestamp with time zone DEFAULT now() NOT NULL,
    sent_at timestamp with time zone,
    opened_at timestamp with time zone,
    clicked_at timestamp with time zone,
    attempt_count integer DEFAULT 0 NOT NULL,
    next_attempt_at timestamp with time zone,
    locked_at timestamp with time zone,
    delivered_at timestamp with time zone,
    bounced_at timestamp with time zone,
    complained_at timestamp with time zone,
    CONSTRAINT marketing_recipients_status_check CHECK (((status)::text = ANY ((ARRAY['queued'::character varying, 'sent'::character varying, 'failed'::character varying, 'suppressed'::character varying])::text[]))),
    CONSTRAINT marketing_recipients_pkey PRIMARY KEY (id),
    CONSTRAINT marketing_recipients_recipient_token_key UNIQUE (recipient_token),
    CONSTRAINT marketing_recipients_tenant_id_campaign_id_customer_id_key UNIQUE (tenant_id, campaign_id, customer_id),
    CONSTRAINT marketing_recipients_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT marketing_recipients_tenant_id_campaign_id_fkey FOREIGN KEY (tenant_id, campaign_id) REFERENCES public.marketing_campaigns(tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT marketing_recipients_tenant_id_customer_id_fkey FOREIGN KEY (tenant_id, customer_id) REFERENCES public.customers(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.marketing_clicks (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    recipient_id uuid NOT NULL,
    click_token uuid DEFAULT gen_random_uuid() NOT NULL,
    target_url text NOT NULL,
    clicked_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT marketing_clicks_target_url_check CHECK ((target_url ~ '^https?://'::text)),
    CONSTRAINT marketing_clicks_click_token_key UNIQUE (click_token),
    CONSTRAINT marketing_clicks_pkey PRIMARY KEY (id),
    CONSTRAINT marketing_clicks_tenant_id_recipient_id_fkey FOREIGN KEY (tenant_id, recipient_id) REFERENCES public.marketing_recipients(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.marketing_consents (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    channel character varying(20) NOT NULL,
    status character varying(20) NOT NULL,
    source character varying(80) DEFAULT 'manual'::character varying NOT NULL,
    captured_at timestamp with time zone DEFAULT now() NOT NULL,
    withdrawn_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT marketing_consents_channel_check CHECK (((channel)::text = ANY ((ARRAY['email'::character varying, 'sms'::character varying, 'whatsapp'::character varying, 'web_push'::character varying])::text[]))),
    CONSTRAINT marketing_consents_status_check CHECK (((status)::text = ANY ((ARRAY['granted'::character varying, 'withdrawn'::character varying, 'unknown'::character varying])::text[]))),
    CONSTRAINT marketing_consents_pkey PRIMARY KEY (id),
    CONSTRAINT marketing_consents_tenant_id_customer_id_channel_key UNIQUE (tenant_id, customer_id, channel),
    CONSTRAINT marketing_consents_tenant_id_customer_id_fkey FOREIGN KEY (tenant_id, customer_id) REFERENCES public.customers(tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT marketing_consents_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.marketing_delivery_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    recipient_id uuid,
    provider character varying(40) NOT NULL,
    provider_event_id character varying(255),
    event_type character varying(30) NOT NULL,
    event_payload jsonb DEFAULT '{}'::jsonb NOT NULL,
    occurred_at timestamp with time zone DEFAULT now() NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT marketing_delivery_events_event_type_check CHECK (((event_type)::text = ANY ((ARRAY['accepted'::character varying, 'delivered'::character varying, 'deferred'::character varying, 'bounced'::character varying, 'complained'::character varying, 'unsubscribed'::character varying, 'failed'::character varying])::text[]))),
    CONSTRAINT marketing_delivery_events_pkey PRIMARY KEY (id),
    CONSTRAINT marketing_delivery_events_tenant_id_provider_provider_event_key UNIQUE (tenant_id, provider, provider_event_id),
    CONSTRAINT marketing_delivery_events_tenant_id_recipient_id_fkey FOREIGN KEY (tenant_id, recipient_id) REFERENCES public.marketing_recipients(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.marketing_providers (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    channel character varying(20) NOT NULL,
    provider character varying(40) NOT NULL,
    display_name character varying(120) NOT NULL,
    config_encrypted text DEFAULT ''::text NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    is_default boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT marketing_providers_channel_check CHECK (((channel)::text = ANY ((ARRAY['email'::character varying, 'sms'::character varying, 'whatsapp'::character varying])::text[]))),
    CONSTRAINT marketing_providers_pkey PRIMARY KEY (id),
    CONSTRAINT marketing_providers_tenant_id_channel_display_name_key UNIQUE (tenant_id, channel, display_name),
    CONSTRAINT marketing_providers_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT marketing_providers_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX idx_marketing_providers_default_email
    ON public.marketing_providers(tenant_id)
    WHERE channel = 'email' AND is_default;

-- marketing_campaigns 建表早于 marketing_providers，渠道外键在 provider 表创建后补上。
ALTER TABLE ONLY public.marketing_campaigns
    ADD CONSTRAINT marketing_campaigns_tenant_id_provider_id_fkey
    FOREIGN KEY (tenant_id, provider_id) REFERENCES public.marketing_providers(tenant_id, id) ON DELETE SET NULL;

CREATE TABLE public.marketing_suppressions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    email character varying(320) NOT NULL,
    reason character varying(40) DEFAULT 'unsubscribe'::character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT marketing_suppressions_pkey PRIMARY KEY (id),
    CONSTRAINT marketing_suppressions_tenant_id_email_key UNIQUE (tenant_id, email),
    CONSTRAINT marketing_suppressions_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.marketing_templates (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    name character varying(160) NOT NULL,
    category character varying(60) DEFAULT 'general'::character varying NOT NULL,
    subject character varying(240) DEFAULT ''::character varying NOT NULL,
    body_html text DEFAULT ''::text NOT NULL,
    body_text text DEFAULT ''::text NOT NULL,
    provider_id uuid,
    channel character varying(10) DEFAULT 'email'::character varying NOT NULL,
    is_system boolean DEFAULT false NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT marketing_templates_channel_check CHECK (((channel)::text = ANY ((ARRAY['email'::character varying, 'sms'::character varying])::text[]))),
    CONSTRAINT marketing_templates_pkey PRIMARY KEY (id),
    CONSTRAINT marketing_templates_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT marketing_templates_tenant_id_created_by_fkey FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT marketing_templates_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

ALTER TABLE ONLY public.marketing_templates
    ADD CONSTRAINT marketing_templates_tenant_id_provider_id_fkey
    FOREIGN KEY (tenant_id, provider_id) REFERENCES public.marketing_providers(tenant_id, id) ON DELETE SET NULL;

CREATE TABLE public.member_invitations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    user_id uuid NOT NULL,
    email public.citext NOT NULL,
    token_hash character(64) NOT NULL,
    invited_by uuid NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    accepted_at timestamp with time zone,
    revoked_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT member_invitations_pkey PRIMARY KEY (id),
    CONSTRAINT member_invitations_token_hash_key UNIQUE (token_hash),
    CONSTRAINT member_invitations_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE,
    CONSTRAINT member_invitations_tenant_id_invited_by_fkey FOREIGN KEY (tenant_id, invited_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT member_invitations_tenant_id_user_id_fkey FOREIGN KEY (tenant_id, user_id) REFERENCES public.users(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.workspace_invite_links (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    token_hash character(64) NOT NULL,
    role_ids text[] NOT NULL,
    invited_by uuid NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    used_count bigint DEFAULT 0 NOT NULL,
    max_uses bigint DEFAULT 0 NOT NULL,
    revoked_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT workspace_invite_links_pkey PRIMARY KEY (id),
    CONSTRAINT workspace_invite_links_token_hash_key UNIQUE (token_hash),
    CONSTRAINT workspace_invite_links_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE,
    CONSTRAINT workspace_invite_links_tenant_id_invited_by_fkey FOREIGN KEY (tenant_id, invited_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL
);

CREATE TABLE public.message_attachments (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    message_id uuid NOT NULL,
    storage_key text NOT NULL,
    filename character varying(255) NOT NULL,
    mime_type character varying(128) NOT NULL,
    file_size bigint NOT NULL,
    checksum_sha256 character(64),
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT message_attachments_file_size_check CHECK ((file_size >= 0)),
    CONSTRAINT message_attachments_pkey PRIMARY KEY (id),
    CONSTRAINT message_attachments_tenant_id_message_id_fkey FOREIGN KEY (tenant_id, message_id) REFERENCES public.messages(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.outbox_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    aggregate_type character varying(64) NOT NULL,
    aggregate_id uuid NOT NULL,
    event_type character varying(128) NOT NULL,
    payload jsonb DEFAULT '{}'::jsonb NOT NULL,
    status character varying(20) DEFAULT 'pending'::character varying NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    available_at timestamp with time zone DEFAULT now() NOT NULL,
    locked_at timestamp with time zone,
    published_at timestamp with time zone,
    last_error text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT outbox_events_attempts_check CHECK ((attempts >= 0)),
    CONSTRAINT outbox_events_status_check CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'processing'::character varying, 'published'::character varying, 'dead'::character varying])::text[]))),
    CONSTRAINT outbox_events_pkey PRIMARY KEY (id),
    CONSTRAINT outbox_events_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT outbox_events_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.permissions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    code character varying(128) NOT NULL,
    description text,
    CONSTRAINT permissions_code_key UNIQUE (code),
    CONSTRAINT permissions_pkey PRIMARY KEY (id)
);

CREATE TABLE public.platform_audit_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    actor_label character varying(120) DEFAULT 'platform-admin'::character varying NOT NULL,
    action character varying(120) NOT NULL,
    resource_type character varying(64) NOT NULL,
    resource_id uuid,
    details jsonb DEFAULT '{}'::jsonb NOT NULL,
    ip_address inet,
    user_agent text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT platform_audit_events_pkey PRIMARY KEY (id)
);

CREATE TABLE public.quality_scorecards (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    name character varying(120) NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT quality_scorecards_pkey PRIMARY KEY (id),
    CONSTRAINT quality_scorecards_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT quality_scorecards_tenant_id_created_by_fkey FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT quality_scorecards_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.quality_criteria (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    scorecard_id uuid NOT NULL,
    name character varying(100) NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    weight smallint NOT NULL,
    sort_order smallint DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT quality_criteria_weight_check CHECK (((weight >= 1) AND (weight <= 100))),
    CONSTRAINT quality_criteria_pkey PRIMARY KEY (id),
    CONSTRAINT quality_criteria_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT quality_criteria_tenant_id_scorecard_id_fkey FOREIGN KEY (tenant_id, scorecard_id) REFERENCES public.quality_scorecards(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.quality_reviews (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    conversation_id uuid NOT NULL,
    agent_id uuid,
    reviewer_id uuid,
    review_type character varying(20) NOT NULL,
    status character varying(20) NOT NULL,
    overall_score smallint,
    summary text DEFAULT ''::text NOT NULL,
    strengths jsonb DEFAULT '[]'::jsonb NOT NULL,
    improvements jsonb DEFAULT '[]'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    completed_at timestamp with time zone,
    CONSTRAINT quality_reviews_overall_score_check CHECK (((overall_score >= 0) AND (overall_score <= 100))),
    CONSTRAINT quality_reviews_review_type_check CHECK (((review_type)::text = ANY ((ARRAY['ai'::character varying, 'manual'::character varying])::text[]))),
    CONSTRAINT quality_reviews_status_check CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'completed'::character varying, 'disputed'::character varying])::text[]))),
    CONSTRAINT quality_reviews_pkey PRIMARY KEY (id),
    CONSTRAINT quality_reviews_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT quality_reviews_tenant_id_agent_id_fkey FOREIGN KEY (tenant_id, agent_id) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT quality_reviews_tenant_id_conversation_id_fkey FOREIGN KEY (tenant_id, conversation_id) REFERENCES public.conversations(tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT quality_reviews_tenant_id_reviewer_id_fkey FOREIGN KEY (tenant_id, reviewer_id) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL
);

CREATE TABLE public.quality_flags (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    review_id uuid NOT NULL,
    category character varying(80) NOT NULL,
    severity character varying(20) NOT NULL,
    evidence text DEFAULT ''::text NOT NULL,
    recommendation text DEFAULT ''::text NOT NULL,
    status character varying(20) DEFAULT 'open'::character varying NOT NULL,
    resolution_note text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT quality_flags_severity_check CHECK (((severity)::text = ANY ((ARRAY['low'::character varying, 'medium'::character varying, 'high'::character varying, 'critical'::character varying])::text[]))),
    CONSTRAINT quality_flags_status_check CHECK (((status)::text = ANY ((ARRAY['open'::character varying, 'resolved'::character varying, 'dismissed'::character varying])::text[]))),
    CONSTRAINT quality_flags_pkey PRIMARY KEY (id),
    CONSTRAINT quality_flags_tenant_id_review_id_fkey FOREIGN KEY (tenant_id, review_id) REFERENCES public.quality_reviews(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.quality_review_criteria (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    review_id uuid NOT NULL,
    criterion_name character varying(120) NOT NULL,
    score smallint NOT NULL,
    feedback text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT quality_review_criteria_score_check CHECK (((score >= 0) AND (score <= 100))),
    CONSTRAINT quality_review_criteria_pkey PRIMARY KEY (id),
    CONSTRAINT quality_review_criteria_tenant_id_review_id_fkey FOREIGN KEY (tenant_id, review_id) REFERENCES public.quality_reviews(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.quick_replies (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    shortcut character varying(64) NOT NULL,
    title character varying(160) NOT NULL,
    content text NOT NULL,
    visibility character varying(16) DEFAULT 'team'::character varying NOT NULL,
    created_by uuid NOT NULL,
    updated_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    archived_at timestamp with time zone,
    CONSTRAINT quick_replies_content_check CHECK (((length(TRIM(BOTH FROM content)) >= 1) AND (length(TRIM(BOTH FROM content)) <= 10000))),
    CONSTRAINT quick_replies_visibility_check CHECK (((visibility)::text = ANY ((ARRAY['team'::character varying, 'private'::character varying])::text[]))),
    CONSTRAINT quick_replies_pkey PRIMARY KEY (id),
    CONSTRAINT quick_replies_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT quick_replies_tenant_id_shortcut_key UNIQUE (tenant_id, shortcut),
    CONSTRAINT quick_replies_tenant_id_created_by_fkey FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT quick_replies_tenant_id_updated_by_fkey FOREIGN KEY (tenant_id, updated_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL
);

CREATE TABLE public.refresh_tokens (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    user_id uuid NOT NULL,
    token_hash text NOT NULL,
    family_id uuid NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    revoked_at timestamp with time zone,
    replaced_by uuid,
    user_agent text,
    ip_address inet,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT refresh_tokens_pkey PRIMARY KEY (id),
    CONSTRAINT refresh_tokens_token_hash_key UNIQUE (token_hash),
    CONSTRAINT refresh_tokens_tenant_id_user_id_fkey FOREIGN KEY (tenant_id, user_id) REFERENCES public.users(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.roles (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    code character varying(64) NOT NULL,
    name character varying(128) NOT NULL,
    description text,
    is_system boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT roles_pkey PRIMARY KEY (id),
    CONSTRAINT roles_tenant_id_code_key UNIQUE (tenant_id, code),
    CONSTRAINT roles_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT roles_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.role_permissions (
    tenant_id uuid NOT NULL,
    role_id uuid NOT NULL,
    permission_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT role_permissions_pkey PRIMARY KEY (tenant_id, role_id, permission_id),
    CONSTRAINT role_permissions_permission_id_fkey FOREIGN KEY (permission_id) REFERENCES public.permissions(id) ON DELETE CASCADE,
    CONSTRAINT role_permissions_tenant_id_role_id_fkey FOREIGN KEY (tenant_id, role_id) REFERENCES public.roles(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.sla_policies (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    name character varying(120) NOT NULL,
    first_response_seconds integer NOT NULL,
    resolution_seconds integer NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    is_default boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT sla_policies_first_response_seconds_check CHECK (((first_response_seconds >= 60) AND (first_response_seconds <= 2592000))),
    CONSTRAINT sla_policies_resolution_seconds_check CHECK (((resolution_seconds >= 300) AND (resolution_seconds <= 7776000))),
    CONSTRAINT sla_policies_pkey PRIMARY KEY (id),
    CONSTRAINT sla_policies_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT sla_policies_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.support_team_members (
    tenant_id uuid NOT NULL,
    team_id uuid NOT NULL,
    user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT support_team_members_pkey PRIMARY KEY (tenant_id, team_id, user_id),
    CONSTRAINT support_team_members_tenant_id_team_id_fkey FOREIGN KEY (tenant_id, team_id) REFERENCES public.support_teams(tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT support_team_members_tenant_id_user_id_fkey FOREIGN KEY (tenant_id, user_id) REFERENCES public.users(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.tenant_settings (
    tenant_id uuid NOT NULL,
    settings jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT tenant_settings_pkey PRIMARY KEY (tenant_id),
    CONSTRAINT tenant_settings_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.tickets (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    ticket_no bigint GENERATED ALWAYS AS IDENTITY ( SEQUENCE NAME public.tickets_ticket_no_seq START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1 ) NOT NULL,
    customer_id uuid NOT NULL,
    conversation_id uuid,
    subject character varying(255) NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    status character varying(20) DEFAULT 'open'::character varying NOT NULL,
    priority character varying(16) DEFAULT 'normal'::character varying NOT NULL,
    source character varying(32) DEFAULT 'manual'::character varying NOT NULL,
    assigned_user_id uuid,
    assigned_team_id uuid,
    due_at timestamp with time zone,
    resolved_at timestamp with time zone,
    closed_at timestamp with time zone,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT tickets_priority_check CHECK (((priority)::text = ANY ((ARRAY['low'::character varying, 'normal'::character varying, 'high'::character varying, 'urgent'::character varying])::text[]))),
    CONSTRAINT tickets_status_check CHECK (((status)::text = ANY ((ARRAY['open'::character varying, 'pending'::character varying, 'in_progress'::character varying, 'resolved'::character varying, 'closed'::character varying])::text[]))),
    CONSTRAINT tickets_pkey PRIMARY KEY (id),
    CONSTRAINT tickets_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT tickets_tenant_id_ticket_no_key UNIQUE (tenant_id, ticket_no),
    CONSTRAINT tickets_tenant_id_assigned_user_id_fkey FOREIGN KEY (tenant_id, assigned_user_id) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT tickets_tenant_id_conversation_id_fkey FOREIGN KEY (tenant_id, conversation_id) REFERENCES public.conversations(tenant_id, id),
    CONSTRAINT tickets_tenant_id_created_by_fkey FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT tickets_tenant_id_customer_id_fkey FOREIGN KEY (tenant_id, customer_id) REFERENCES public.customers(tenant_id, id)
);

CREATE TABLE public.ticket_comments (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    ticket_id uuid NOT NULL,
    author_type character varying(20) NOT NULL,
    author_id uuid,
    body text NOT NULL,
    is_internal boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ticket_comments_author_type_check CHECK (((author_type)::text = ANY ((ARRAY['agent'::character varying, 'customer'::character varying, 'ai'::character varying, 'system'::character varying])::text[]))),
    CONSTRAINT ticket_comments_pkey PRIMARY KEY (id),
    CONSTRAINT ticket_comments_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT ticket_comments_tenant_id_ticket_id_fkey FOREIGN KEY (tenant_id, ticket_id) REFERENCES public.tickets(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.ticket_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    ticket_id uuid NOT NULL,
    actor_id uuid,
    event_type character varying(64) NOT NULL,
    payload jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ticket_events_pkey PRIMARY KEY (id),
    CONSTRAINT ticket_events_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT ticket_events_tenant_id_ticket_id_fkey FOREIGN KEY (tenant_id, ticket_id) REFERENCES public.tickets(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.usage_records (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    metric character varying(64) NOT NULL,
    quantity bigint DEFAULT 0 NOT NULL,
    unit character varying(32) NOT NULL,
    source_type character varying(64),
    source_id uuid,
    recorded_at timestamp with time zone DEFAULT now() NOT NULL,
    metadata jsonb DEFAULT '{}'::jsonb NOT NULL,
    CONSTRAINT usage_records_pkey PRIMARY KEY (id),
    CONSTRAINT usage_records_tenant_id_fkey FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE
);

CREATE TABLE public.user_roles (
    tenant_id uuid NOT NULL,
    user_id uuid NOT NULL,
    role_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT user_roles_pkey PRIMARY KEY (tenant_id, user_id, role_id),
    CONSTRAINT user_roles_tenant_id_role_id_fkey FOREIGN KEY (tenant_id, role_id) REFERENCES public.roles(tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT user_roles_tenant_id_user_id_fkey FOREIGN KEY (tenant_id, user_id) REFERENCES public.users(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.workflow_definitions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    name character varying(160) NOT NULL,
    description character varying(1000),
    status character varying(16) DEFAULT 'draft'::character varying NOT NULL,
    trigger_type character varying(64) NOT NULL,
    conditions jsonb DEFAULT '[]'::jsonb NOT NULL,
    actions jsonb DEFAULT '[]'::jsonb NOT NULL,
    version integer DEFAULT 1 NOT NULL,
    created_by uuid NOT NULL,
    updated_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT workflow_definitions_actions_check CHECK ((jsonb_typeof(actions) = 'array'::text)),
    CONSTRAINT workflow_definitions_conditions_check CHECK ((jsonb_typeof(conditions) = 'array'::text)),
    CONSTRAINT workflow_definitions_status_check CHECK (((status)::text = ANY ((ARRAY['draft'::character varying, 'active'::character varying, 'paused'::character varying, 'archived'::character varying])::text[]))),
    CONSTRAINT workflow_definitions_trigger_type_check CHECK (((trigger_type)::text = ANY ((ARRAY['conversation.created'::character varying, 'message.received'::character varying, 'message.queued'::character varying, 'conversation.status_changed'::character varying, 'conversation.priority_changed'::character varying, 'conversation.assigned'::character varying, 'conversation.unassigned'::character varying, 'conversation.transferred'::character varying])::text[]))),
    CONSTRAINT workflow_definitions_version_check CHECK ((version > 0)),
    CONSTRAINT workflow_definitions_pkey PRIMARY KEY (id),
    CONSTRAINT workflow_definitions_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT workflow_definitions_tenant_id_name_key UNIQUE (tenant_id, name),
    CONSTRAINT workflow_definitions_tenant_id_created_by_fkey FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL,
    CONSTRAINT workflow_definitions_tenant_id_updated_by_fkey FOREIGN KEY (tenant_id, updated_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL
);

CREATE TABLE public.workflow_runs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    workflow_id uuid NOT NULL,
    workflow_version integer NOT NULL,
    event_id uuid NOT NULL,
    event_type character varying(64) NOT NULL,
    status character varying(16) DEFAULT 'queued'::character varying NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    trigger_payload jsonb DEFAULT '{}'::jsonb NOT NULL,
    definition_snapshot jsonb NOT NULL,
    result jsonb DEFAULT '{}'::jsonb NOT NULL,
    last_error text,
    available_at timestamp with time zone DEFAULT now() NOT NULL,
    locked_at timestamp with time zone,
    started_at timestamp with time zone,
    completed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT workflow_runs_attempts_check CHECK ((attempts >= 0)),
    CONSTRAINT workflow_runs_status_check CHECK (((status)::text = ANY ((ARRAY['queued'::character varying, 'running'::character varying, 'succeeded'::character varying, 'failed'::character varying, 'skipped'::character varying])::text[]))),
    CONSTRAINT workflow_runs_pkey PRIMARY KEY (id),
    CONSTRAINT workflow_runs_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT workflow_runs_tenant_id_workflow_id_event_id_key UNIQUE (tenant_id, workflow_id, event_id),
    CONSTRAINT workflow_runs_tenant_id_workflow_id_fkey FOREIGN KEY (tenant_id, workflow_id) REFERENCES public.workflow_definitions(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE public.workflow_run_steps (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    workflow_run_id uuid NOT NULL,
    step_order integer NOT NULL,
    action_type character varying(64) NOT NULL,
    status character varying(16) NOT NULL,
    input jsonb DEFAULT '{}'::jsonb NOT NULL,
    output jsonb DEFAULT '{}'::jsonb NOT NULL,
    error_message text,
    started_at timestamp with time zone DEFAULT now() NOT NULL,
    completed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT workflow_run_steps_status_check CHECK (((status)::text = ANY ((ARRAY['succeeded'::character varying, 'failed'::character varying])::text[]))),
    CONSTRAINT workflow_run_steps_step_order_check CHECK ((step_order >= 0)),
    CONSTRAINT workflow_run_steps_pkey PRIMARY KEY (id),
    CONSTRAINT workflow_run_steps_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT workflow_run_steps_tenant_id_workflow_run_id_step_order_key UNIQUE (tenant_id, workflow_run_id, step_order),
    CONSTRAINT workflow_run_steps_tenant_id_workflow_run_id_fkey FOREIGN KEY (tenant_id, workflow_run_id) REFERENCES public.workflow_runs(tenant_id, id) ON DELETE CASCADE
);


-- ---------------------------------------------------------------- functions
CREATE FUNCTION public.account_workspaces(p_account_id uuid) RETURNS TABLE(tenant_id uuid, name character varying, slug character varying, member_id uuid, member_status character varying, is_personal boolean, role_codes text[], joined_at timestamp with time zone)
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
 SELECT t.id, t.name, t.slug, u.id, u.status,
        (t.personal_account_id IS NOT NULL AND t.personal_account_id = p_account_id) AS is_personal,
        COALESCE(array_agg(r.code ORDER BY r.code) FILTER (WHERE r.code IS NOT NULL), ARRAY[]::text[]) AS role_codes,
        u.created_at AS joined_at
 FROM users u
 JOIN tenants t ON t.id = u.tenant_id
 LEFT JOIN user_roles ur ON ur.tenant_id = u.tenant_id AND ur.user_id = u.id
 LEFT JOIN roles r ON r.tenant_id = ur.tenant_id AND r.id = ur.role_id
 WHERE u.account_id = p_account_id AND u.status = 'active' AND t.status = 'active'
 GROUP BY t.id, t.name, t.slug, u.id, u.status, t.personal_account_id, u.created_at
 ORDER BY is_personal DESC, joined_at ASC, t.name, t.slug;
$$;

CREATE FUNCTION public.claim_knowledge_index_job(p_stale_seconds integer DEFAULT 300) RETURNS TABLE(id uuid, tenant_id uuid, knowledge_base_id uuid, document_id uuid)
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
DECLARE picked knowledge_index_jobs%ROWTYPE;
BEGIN
  SELECT * INTO picked
  FROM knowledge_index_jobs
  WHERE (status = 'queued' AND available_at <= now())
     OR (status = 'processing' AND locked_at < now() - make_interval(secs => GREATEST(p_stale_seconds, 30)))
  ORDER BY available_at, created_at
  FOR UPDATE SKIP LOCKED
  LIMIT 1;
  IF NOT FOUND THEN RETURN; END IF;
  UPDATE knowledge_index_jobs
     SET status='processing', attempts=attempts+1, locked_at=now(),
         started_at=COALESCE(started_at, now()), last_error=NULL
   WHERE knowledge_index_jobs.id=picked.id;
  RETURN QUERY SELECT picked.id, picked.tenant_id, picked.knowledge_base_id, picked.document_id;
END;
$$;

CREATE FUNCTION public.claim_outbox_events(p_limit integer, p_lease_seconds integer) RETURNS TABLE(event_id uuid, event_tenant_id uuid, event_type character varying, event_payload jsonb, event_attempts integer)
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'pg_catalog', 'public'
    AS $$
    WITH candidates AS (
        SELECT o.id
        FROM public.outbox_events o
        WHERE
            (o.status = 'pending' AND o.available_at <= clock_timestamp())
            OR
            (o.status = 'processing'
             AND o.locked_at < clock_timestamp() - make_interval(secs => GREATEST(p_lease_seconds, 1)))
        ORDER BY o.created_at, o.id
        LIMIT LEAST(GREATEST(p_limit, 1), 100)
        FOR UPDATE SKIP LOCKED
    )
    UPDATE public.outbox_events o
       SET status = 'processing',
           locked_at = clock_timestamp(),
           attempts = o.attempts + 1
      FROM candidates c
     WHERE o.id = c.id
    RETURNING o.id, o.tenant_id, o.event_type, o.payload, o.attempts
$$;

CREATE FUNCTION public.claim_workflow_run(p_stale_seconds integer DEFAULT 300) RETURNS TABLE(id uuid, tenant_id uuid)
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
DECLARE picked workflow_runs%ROWTYPE;
BEGIN
 UPDATE workflow_runs
 SET status='failed',locked_at=NULL,completed_at=now(),updated_at=now(),
     last_error=COALESCE(last_error,'workflow run exceeded retry limit')
 WHERE status='running' AND attempts>=5
   AND locked_at < now()-make_interval(secs=>GREATEST(p_stale_seconds,30));
 SELECT * INTO picked FROM workflow_runs
 WHERE attempts<5 AND (
   (status='queued' AND available_at<=now()) OR
   (status='running' AND locked_at<now()-make_interval(secs=>GREATEST(p_stale_seconds,30)))
 )
 ORDER BY available_at,created_at
 FOR UPDATE SKIP LOCKED LIMIT 1;
 IF NOT FOUND THEN RETURN; END IF;
 UPDATE workflow_runs SET status='running',attempts=attempts+1,locked_at=now(),
   started_at=COALESCE(started_at,now()),updated_at=now()
 WHERE workflow_runs.id=picked.id;
 RETURN QUERY SELECT picked.id,picked.tenant_id;
END;
$$;

CREATE FUNCTION public.mark_outbox_failed(p_event_id uuid, p_error text, p_retry_seconds integer) RETURNS boolean
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'pg_catalog', 'public'
    AS $$
BEGIN
    UPDATE public.outbox_events
       SET status = CASE WHEN attempts >= 12 THEN 'dead' ELSE 'pending' END,
           available_at = clock_timestamp()
               + make_interval(secs => LEAST(GREATEST(p_retry_seconds, 1), 3600)),
           locked_at = NULL,
           last_error = LEFT(COALESCE(p_error, 'unknown publish error'), 2000)
     WHERE id = p_event_id AND status = 'processing';
    RETURN FOUND;
END
$$;

CREATE FUNCTION public.mark_outbox_published(p_event_id uuid) RETURNS boolean
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'pg_catalog', 'public'
    AS $$
BEGIN
    UPDATE public.outbox_events
       SET status = 'published',
           published_at = clock_timestamp(),
           locked_at = NULL,
           last_error = NULL
     WHERE id = p_event_id AND status = 'processing';
    RETURN FOUND;
END
$$;

CREATE FUNCTION public.marketing_claim_due_campaigns(p_limit integer DEFAULT 10) RETURNS TABLE(tenant_id uuid, campaign_id uuid)
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
 WITH due AS (
  SELECT c.id,c.tenant_id FROM marketing_campaigns c
  WHERE c.deleted_at IS NULL
    AND (c.status='scheduled' AND c.scheduled_at<=now()
      OR c.status='sending' AND EXISTS (
        SELECT 1 FROM marketing_recipients r
        WHERE r.tenant_id=c.tenant_id AND r.campaign_id=c.id AND r.status='queued'
          AND (r.next_attempt_at IS NULL OR r.next_attempt_at<=now())
      ))
    AND (c.worker_locked_at IS NULL OR c.worker_locked_at<now()-interval '10 minutes')
  ORDER BY COALESCE(c.scheduled_at,c.started_at,c.created_at)
  FOR UPDATE SKIP LOCKED
  LIMIT LEAST(GREATEST(p_limit,1),100)
 ), claimed AS (
  UPDATE marketing_campaigns c SET status='sending',
    started_at=COALESCE(c.started_at,now()),worker_locked_at=now(),updated_at=now()
  FROM due WHERE c.id=due.id AND c.tenant_id=due.tenant_id
  RETURNING c.tenant_id,c.id
 )
 SELECT tenant_id,id FROM claimed;
$$;

CREATE FUNCTION public.marketing_track_click(p_token uuid) RETURNS text
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
DECLARE target TEXT;
DECLARE recipient_uuid UUID;
BEGIN
 SELECT target_url,recipient_id INTO target,recipient_uuid
 FROM marketing_clicks WHERE click_token=p_token LIMIT 1;
 IF NOT FOUND THEN RETURN NULL; END IF;
 UPDATE marketing_clicks SET clicked_at=COALESCE(clicked_at,now()) WHERE click_token=p_token;
 UPDATE marketing_recipients SET clicked_at=COALESCE(clicked_at,now()) WHERE id=recipient_uuid;
 RETURN target;
END;
$$;

CREATE FUNCTION public.marketing_track_open(p_token uuid) RETURNS void
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
 UPDATE marketing_recipients SET opened_at=COALESCE(opened_at,now()) WHERE recipient_token=p_token;
$$;

CREATE FUNCTION public.marketing_unsubscribe(p_token uuid) RETURNS boolean
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
DECLARE recipient_row marketing_recipients%ROWTYPE;
BEGIN
 SELECT * INTO recipient_row FROM marketing_recipients WHERE recipient_token=p_token LIMIT 1;
 IF NOT FOUND THEN RETURN FALSE; END IF;
 INSERT INTO marketing_suppressions(tenant_id,email,reason)
 VALUES(recipient_row.tenant_id,lower(recipient_row.email),'unsubscribe')
 ON CONFLICT(tenant_id,email) DO NOTHING;
 UPDATE marketing_recipients SET status='suppressed' WHERE recipient_token=p_token;
 RETURN TRUE;
END;
$$;

CREATE FUNCTION public.platform_count_tenants(p_query text DEFAULT ''::text, p_status text DEFAULT ''::text) RETURNS bigint
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
 SELECT count(*) FROM tenants t
 WHERE t.status<>'deleted'
 AND (COALESCE(p_query,'')='' OR t.name ILIKE '%'||p_query||'%' OR t.slug ILIKE '%'||p_query||'%')
 AND (COALESCE(p_status,'')='' OR t.status=p_status);
$$;

CREATE FUNCTION public.platform_list_audit(p_limit integer DEFAULT 50) RETURNS SETOF jsonb
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
 SELECT jsonb_build_object('id',id,'actor_label',actor_label,'action',action,'resource_type',resource_type,
 'resource_id',resource_id,'details',details,'ip_address',host(ip_address),'created_at',created_at)
 FROM platform_audit_events ORDER BY created_at DESC LIMIT LEAST(GREATEST(COALESCE(p_limit,50),1),200);
$$;

CREATE FUNCTION public.platform_list_plans() RETURNS SETOF jsonb
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
 SELECT jsonb_build_object('id',id,'code',code,'name',name,'description',description,'currency',currency,
  'price_minor',price_minor,'billing_interval',billing_interval,'limits',limits,'features',features,'is_active',is_active)
 FROM billing_plans ORDER BY price_minor,code;
$$;

CREATE FUNCTION public.platform_list_tenants(p_query text DEFAULT ''::text, p_status text DEFAULT ''::text, p_limit integer DEFAULT 25, p_offset integer DEFAULT 0) RETURNS TABLE(id uuid, name character varying, slug character varying, status character varying, plan_code character varying, created_at timestamp with time zone, users_count bigint, customers_count bigint, conversations_count bigint)
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
 SELECT t.id,t.name,t.slug,t.status,t.plan_code,t.created_at,
  (SELECT count(*) FROM users u WHERE u.tenant_id=t.id),
  (SELECT count(*) FROM customers c WHERE c.tenant_id=t.id AND c.deleted_at IS NULL),
  (SELECT count(*) FROM conversations cv WHERE cv.tenant_id=t.id)
 FROM tenants t
 WHERE t.status<>'deleted'
  AND (COALESCE(p_query,'')='' OR t.name ILIKE '%'||p_query||'%' OR t.slug ILIKE '%'||p_query||'%')
  AND (COALESCE(p_status,'')='' OR t.status=p_status)
 ORDER BY t.created_at DESC
 LIMIT LEAST(GREATEST(COALESCE(p_limit,25),1),100)
 OFFSET GREATEST(COALESCE(p_offset,0),0);
$$;

CREATE FUNCTION public.platform_overview() RETURNS jsonb
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
 SELECT jsonb_build_object(
  'tenants_total',(SELECT count(*) FROM tenants WHERE status <> 'deleted'),
  'tenants_active',(SELECT count(*) FROM tenants WHERE status='active'),
  'tenants_suspended',(SELECT count(*) FROM tenants WHERE status='suspended'),
  'tenants_pending',(SELECT count(*) FROM tenants WHERE status='pending'),
  'users_total',(SELECT count(*) FROM users WHERE status='active'),
  'conversations_total',(SELECT count(*) FROM conversations),
  'conversations_30d',(SELECT count(*) FROM conversations WHERE created_at>=now()-interval '30 days'),
  'customers_total',(SELECT count(*) FROM customers WHERE deleted_at IS NULL),
  'messages_30d',(SELECT count(*) FROM messages WHERE created_at>=now()-interval '30 days'),
  'plans_active',(SELECT count(*) FROM billing_plans WHERE is_active=true)
 );
$$;

CREATE FUNCTION public.platform_tenant_usage(p_tenant_id uuid) RETURNS jsonb
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
DECLARE result JSONB;
BEGIN
 IF NOT EXISTS(SELECT 1 FROM tenants WHERE id=p_tenant_id AND status<>'deleted') THEN RAISE EXCEPTION 'tenant not found'; END IF;
 SELECT jsonb_build_object(
  'tenant_id',p_tenant_id,
  'period_start',date_trunc('month',now()),
  'users',(SELECT count(*) FROM users WHERE tenant_id=p_tenant_id AND status='active'),
  'customers',(SELECT count(*) FROM customers WHERE tenant_id=p_tenant_id AND deleted_at IS NULL),
  'conversations',(SELECT count(*) FROM conversations WHERE tenant_id=p_tenant_id),
  'messages_this_month',(SELECT count(*) FROM messages WHERE tenant_id=p_tenant_id AND created_at>=date_trunc('month',now())),
  'usage_records',(SELECT COALESCE(jsonb_agg(jsonb_build_object('metric',metric,'quantity',quantity,'unit',unit,'recorded_at',recorded_at) ORDER BY recorded_at DESC),'[]'::jsonb)
    FROM (SELECT metric,quantity,unit,recorded_at FROM usage_records WHERE tenant_id=p_tenant_id AND recorded_at>=date_trunc('month',now()) ORDER BY recorded_at DESC LIMIT 100) u)
 ) INTO result;
 RETURN result;
END;
$$;

CREATE FUNCTION public.platform_update_tenant(p_tenant_id uuid, p_status text, p_plan_code text, p_actor text, p_ip inet, p_user_agent text) RETURNS jsonb
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
DECLARE old_status TEXT; old_plan TEXT; result JSONB;
BEGIN
 IF p_status NOT IN ('active','suspended','pending') THEN RAISE EXCEPTION 'invalid tenant status'; END IF;
 IF NOT EXISTS(SELECT 1 FROM billing_plans WHERE code=p_plan_code AND is_active=true) THEN RAISE EXCEPTION 'invalid or inactive plan'; END IF;
 SELECT status,plan_code INTO old_status,old_plan FROM tenants WHERE id=p_tenant_id AND status<>'deleted' FOR UPDATE;
 IF NOT FOUND THEN RAISE EXCEPTION 'tenant not found'; END IF;
 UPDATE tenants SET status=p_status,plan_code=p_plan_code,updated_at=now() WHERE id=p_tenant_id;
 UPDATE billing_subscriptions
 SET plan_id=(SELECT id FROM billing_plans WHERE code=p_plan_code),
     currency=(SELECT currency FROM billing_plans WHERE code=p_plan_code),
     updated_at=now()
 WHERE tenant_id=p_tenant_id AND status IN ('trialing','active','past_due');
 IF NOT FOUND THEN
  INSERT INTO billing_subscriptions(tenant_id,plan_id,status,currency,current_period_start,current_period_end)
  SELECT p_tenant_id,id,'active',currency,date_trunc('month',now()),
   date_trunc('month',now()) + CASE WHEN billing_interval='year' THEN interval '1 year' ELSE interval '1 month' END
  FROM billing_plans WHERE code=p_plan_code;
 END IF;
 INSERT INTO platform_audit_events(actor_label,action,resource_type,resource_id,details,ip_address,user_agent)
 VALUES(COALESCE(NULLIF(p_actor,''),'platform-admin'),'tenant.updated','tenant',p_tenant_id,
 jsonb_build_object('old_status',old_status,'new_status',p_status,'old_plan',old_plan,'new_plan',p_plan_code),p_ip,p_user_agent);
 SELECT jsonb_build_object('id',id,'name',name,'slug',slug,'status',status,'plan_code',plan_code,'updated_at',updated_at)
 INTO result FROM tenants WHERE id=p_tenant_id;
 RETURN result;
END;
$$;

CREATE FUNCTION public.resolve_api_key(p_key_hash text) RETURNS TABLE(tenant_id uuid, api_key_id uuid, scopes text[], expires_at timestamp with time zone, revoked_at timestamp with time zone)
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'pg_catalog', 'public'
    AS $$
    SELECT k.tenant_id, k.id, k.scopes, k.expires_at, k.revoked_at
    FROM public.api_keys k
    WHERE k.key_hash = p_key_hash
    LIMIT 1
$$;

CREATE FUNCTION public.resolve_public_channel(p_public_key text) RETURNS TABLE(tenant_id uuid, channel_id uuid, channel_type character varying, allowed_origins text[], public_config jsonb, channel_status character varying, tenant_status character varying)
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'pg_catalog', 'public'
    AS $$
    SELECT c.tenant_id, c.id, c.type, c.allowed_origins, c.config, c.status, t.status
    FROM public.channels c
    JOIN public.tenants t ON t.id = c.tenant_id
    WHERE c.public_key = p_public_key
    LIMIT 1
$$;

CREATE FUNCTION public.set_updated_at() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$;

CREATE FUNCTION public.touch_api_key(p_api_key_id uuid) RETURNS boolean
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'pg_catalog', 'public'
    AS $$
BEGIN
    UPDATE public.api_keys
       SET last_used_at = clock_timestamp()
     WHERE id = p_api_key_id AND revoked_at IS NULL
       AND (expires_at IS NULL OR expires_at > clock_timestamp())
       AND (last_used_at IS NULL OR last_used_at < clock_timestamp() - INTERVAL '5 minutes');
    RETURN FOUND;
END
$$;

CREATE FUNCTION public.update_customer_last_contact() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  UPDATE customers AS customer_row
  SET last_contact_at=GREATEST(COALESCE(customer_row.last_contact_at,NEW.created_at),NEW.created_at),
      updated_at=GREATEST(customer_row.updated_at,NEW.created_at)
  FROM conversations AS conversation_row
  WHERE conversation_row.tenant_id=NEW.tenant_id
    AND conversation_row.id=NEW.conversation_id
    AND customer_row.tenant_id=conversation_row.tenant_id
    AND customer_row.id=conversation_row.customer_id;
  RETURN NEW;
END;
$$;

-- ---------------------------------------------------------------- indexes
CREATE INDEX idx_agent_presence_available ON public.agent_presence USING btree (tenant_id, status, updated_at DESC);

CREATE INDEX idx_ai_runs_analytics_created ON public.ai_runs USING btree (tenant_id, created_at DESC) INCLUDE (status, input_tokens, output_tokens, latency_ms);

CREATE INDEX idx_ai_runs_conversation ON public.ai_runs USING btree (tenant_id, conversation_id, created_at DESC);

CREATE INDEX idx_analytics_saved_reports_tenant_updated ON public.analytics_saved_reports USING btree (tenant_id, updated_at DESC);

CREATE INDEX idx_assignments_active ON public.conversation_assignments USING btree (tenant_id, agent_id, assigned_at DESC) WHERE (unassigned_at IS NULL);

CREATE INDEX idx_audit_logs_tenant_time ON public.audit_logs USING btree (tenant_id, created_at DESC);

CREATE INDEX idx_billing_invoice_items ON public.billing_invoice_items USING btree (tenant_id, invoice_id);

CREATE INDEX idx_billing_usage_period ON public.billing_usage USING btree (tenant_id, period_start, period_end, metric);

CREATE INDEX idx_channel_deliveries_analytics_created ON public.channel_deliveries USING btree (tenant_id, created_at DESC) INCLUDE (status, channel_id);

CREATE INDEX idx_channel_deliveries_retry ON public.channel_deliveries USING btree (status, next_attempt_at, created_at) WHERE ((status)::text = ANY ((ARRAY['queued'::character varying, 'failed'::character varying])::text[]));

CREATE INDEX idx_channel_integrations_provider ON public.channel_integrations USING btree (provider, external_account_id) WHERE ((status)::text = 'active'::text);

CREATE INDEX idx_conversation_events_tenant_created ON public.conversation_events USING btree (tenant_id, conversation_id, created_at DESC, id DESC);

CREATE INDEX idx_conversation_events_timeline ON public.conversation_events USING btree (tenant_id, conversation_id, created_at);

CREATE INDEX idx_conversation_internal_notes_timeline ON public.conversation_internal_notes USING btree (tenant_id, conversation_id, created_at DESC);

CREATE INDEX idx_conversations_analytics_closed ON public.conversations USING btree (tenant_id, closed_at DESC) WHERE (closed_at IS NOT NULL);

CREATE INDEX idx_conversations_analytics_created ON public.conversations USING btree (tenant_id, created_at DESC);

CREATE INDEX idx_conversations_assignee ON public.conversations USING btree (tenant_id, assigned_user_id, status);

CREATE INDEX idx_conversations_customer ON public.conversations USING btree (tenant_id, customer_id, created_at DESC);

CREATE INDEX idx_conversations_inbox ON public.conversations USING btree (tenant_id, status, last_message_at DESC);

CREATE INDEX idx_conversations_tenant_updated ON public.conversations USING btree (tenant_id, updated_at DESC, id DESC);

CREATE INDEX idx_customer_contacts_customer ON public.customer_contacts USING btree (tenant_id, customer_id, created_at DESC) WHERE (deleted_at IS NULL);

CREATE INDEX idx_customer_contacts_lookup ON public.customer_contacts USING btree (tenant_id, contact_type, normalized_value) WHERE (deleted_at IS NULL);

CREATE INDEX idx_customer_contacts_normalized_trgm ON public.customer_contacts USING gin (normalized_value public.gin_trgm_ops) WHERE (deleted_at IS NULL);

CREATE INDEX idx_customer_contacts_phone_digits_trgm ON public.customer_contacts USING gin (regexp_replace((normalized_value)::text, '[^0-9]'::text, ''::text, 'g'::text) public.gin_trgm_ops) WHERE (deleted_at IS NULL);

CREATE INDEX idx_customer_contacts_value_trgm ON public.customer_contacts USING gin (value public.gin_trgm_ops) WHERE (deleted_at IS NULL);

CREATE INDEX idx_customer_followups_assignee ON public.customer_followups USING btree (tenant_id, assigned_user_id, status, due_at);

CREATE INDEX idx_customer_followups_customer ON public.customer_followups USING btree (tenant_id, customer_id, created_at DESC);

CREATE INDEX idx_customer_followups_queue ON public.customer_followups USING btree (tenant_id, status, due_at, created_at);

CREATE INDEX idx_customer_identities_external_id_trgm ON public.customer_identities USING gin (external_id public.gin_trgm_ops);

CREATE INDEX idx_customer_identities_tenant_customer_channel ON public.customer_identities USING btree (tenant_id, customer_id, channel_id);

CREATE INDEX idx_customer_lifecycle_events ON public.customer_lifecycle_events USING btree (tenant_id, customer_id, created_at DESC);

CREATE INDEX idx_customer_notes_author ON public.customer_notes USING btree (tenant_id, author_id, created_at DESC);

CREATE INDEX idx_customer_notes_customer_created ON public.customer_notes USING btree (tenant_id, customer_id, created_at DESC) WHERE (deleted_at IS NULL);

CREATE INDEX idx_customer_segments_updated ON public.customer_segments USING btree (tenant_id, updated_at DESC) WHERE (deleted_at IS NULL);
CREATE INDEX idx_customer_segment_members_included ON public.customer_segment_members USING btree (tenant_id, segment_id, included, customer_id);

CREATE INDEX idx_customer_tag_relations_customer ON public.customer_tag_relations USING btree (tenant_id, customer_id, tag_id);

CREATE INDEX idx_customer_tag_relations_tag ON public.customer_tag_relations USING btree (tenant_id, tag_id, customer_id);

CREATE INDEX idx_customer_tags_tenant_created ON public.customer_tags USING btree (tenant_id, created_at DESC) WHERE (deleted_at IS NULL);

CREATE INDEX idx_customer_timeline ON public.customer_timeline_events USING btree (tenant_id, customer_id, occurred_at DESC);

CREATE INDEX idx_customers_display_name_trgm ON public.customers USING gin (display_name public.gin_trgm_ops) WHERE (deleted_at IS NULL);

CREATE INDEX idx_customers_email_trgm ON public.customers USING gin (((email)::text) public.gin_trgm_ops) WHERE (deleted_at IS NULL);

CREATE INDEX idx_customers_lifecycle ON public.customers USING btree (tenant_id, lifecycle_stage, updated_at DESC) WHERE (deleted_at IS NULL);

CREATE INDEX idx_customers_owner ON public.customers USING btree (tenant_id, owner_user_id) WHERE (deleted_at IS NULL);

CREATE INDEX idx_customers_phone_digits_trgm ON public.customers USING gin (regexp_replace((COALESCE(phone, ''::character varying))::text, '[^0-9]'::text, ''::text, 'g'::text) public.gin_trgm_ops) WHERE (deleted_at IS NULL);

CREATE INDEX idx_customers_phone_trgm ON public.customers USING gin (phone public.gin_trgm_ops) WHERE (deleted_at IS NULL);

CREATE INDEX idx_customers_tenant_created ON public.customers USING btree (tenant_id, created_at DESC);

CREATE INDEX idx_customers_tenant_updated ON public.customers USING btree (tenant_id, updated_at DESC) WHERE (deleted_at IS NULL);

CREATE INDEX idx_document_chunks_fts ON public.document_chunks USING gin (to_tsvector('simple'::regconfig, content));

CREATE INDEX idx_document_chunks_lookup ON public.document_chunks USING btree (tenant_id, knowledge_base_id, document_id);

CREATE INDEX idx_documents_kb ON public.documents USING btree (tenant_id, knowledge_base_id, created_at DESC);

CREATE INDEX idx_knowledge_index_jobs_queue ON public.knowledge_index_jobs USING btree (status, available_at, created_at) WHERE ((status)::text = ANY ((ARRAY['queued'::character varying, 'processing'::character varying])::text[]));

CREATE INDEX idx_knowledge_jobs_tenant_status_created ON public.knowledge_index_jobs USING btree (tenant_id, status, created_at DESC);

CREATE INDEX idx_marketing_campaigns_due ON public.marketing_campaigns USING btree (status, scheduled_at) WHERE (deleted_at IS NULL);

CREATE INDEX idx_marketing_campaigns_list ON public.marketing_campaigns USING btree (tenant_id, created_at DESC) WHERE (deleted_at IS NULL);

CREATE INDEX idx_marketing_clicks_recipient ON public.marketing_clicks USING btree (tenant_id, recipient_id);

CREATE INDEX idx_marketing_consents_customer ON public.marketing_consents USING btree (tenant_id, customer_id);

CREATE INDEX idx_marketing_delivery_events_recipient ON public.marketing_delivery_events USING btree (tenant_id, recipient_id, occurred_at DESC);

CREATE INDEX idx_marketing_recipients_customer ON public.marketing_recipients USING btree (tenant_id, customer_id, queued_at DESC);

CREATE INDEX idx_marketing_recipients_queue ON public.marketing_recipients USING btree (tenant_id, campaign_id, status, queued_at);

CREATE INDEX idx_marketing_templates_tenant ON public.marketing_templates USING btree (tenant_id, updated_at DESC) WHERE (deleted_at IS NULL);

CREATE INDEX idx_member_invitations_pending ON public.member_invitations USING btree (tenant_id, expires_at) WHERE ((accepted_at IS NULL) AND (revoked_at IS NULL));

CREATE INDEX idx_member_invitations_tenant_created ON public.member_invitations USING btree (tenant_id, created_at DESC);

CREATE INDEX idx_workspace_invite_links_pending ON public.workspace_invite_links USING btree (tenant_id, expires_at) WHERE (revoked_at IS NULL);

CREATE INDEX idx_workspace_invite_links_tenant_created ON public.workspace_invite_links USING btree (tenant_id, created_at DESC);

CREATE INDEX idx_messages_analytics_created ON public.messages USING btree (tenant_id, created_at DESC) INCLUDE (sender_type, status, conversation_id);

CREATE INDEX idx_messages_tenant_created ON public.messages USING btree (tenant_id, conversation_id, created_at DESC);

CREATE INDEX idx_messages_timeline ON public.messages USING btree (tenant_id, conversation_id, sequence_no DESC);

CREATE INDEX idx_outbox_pending ON public.outbox_events USING btree (status, available_at, created_at) WHERE ((status)::text = ANY ((ARRAY['pending'::character varying, 'processing'::character varying])::text[]));

CREATE INDEX idx_platform_audit_events_created ON public.platform_audit_events USING btree (created_at DESC);

CREATE INDEX idx_platform_audit_events_resource ON public.platform_audit_events USING btree (resource_type, resource_id, created_at DESC);

CREATE INDEX idx_quality_criteria_scorecard ON public.quality_criteria USING btree (tenant_id, scorecard_id, sort_order);

CREATE INDEX idx_quality_flags_open ON public.quality_flags USING btree (tenant_id, status, severity);

CREATE INDEX idx_quality_reviews_agent ON public.quality_reviews USING btree (tenant_id, agent_id, created_at DESC);

CREATE INDEX idx_quality_reviews_recent ON public.quality_reviews USING btree (tenant_id, created_at DESC);

CREATE INDEX idx_quick_replies_active ON public.quick_replies USING btree (tenant_id, visibility, updated_at DESC) WHERE (archived_at IS NULL);

CREATE INDEX idx_refresh_tokens_expiry ON public.refresh_tokens USING btree (expires_at);

CREATE INDEX idx_refresh_tokens_user ON public.refresh_tokens USING btree (tenant_id, user_id);

CREATE INDEX idx_role_permissions_tenant_permission ON public.role_permissions USING btree (tenant_id, permission_id);

CREATE INDEX idx_support_team_members_user ON public.support_team_members USING btree (tenant_id, user_id);

CREATE INDEX idx_ticket_comments_timeline ON public.ticket_comments USING btree (tenant_id, ticket_id, created_at);

CREATE INDEX idx_ticket_events_timeline ON public.ticket_events USING btree (tenant_id, ticket_id, created_at);

CREATE INDEX idx_tickets_assignee ON public.tickets USING btree (tenant_id, assigned_user_id, status);

CREATE INDEX idx_tickets_customer ON public.tickets USING btree (tenant_id, customer_id, created_at DESC);

CREATE INDEX idx_tickets_inbox ON public.tickets USING btree (tenant_id, status, priority, updated_at DESC);

CREATE INDEX idx_usage_records_tenant_time ON public.usage_records USING btree (tenant_id, recorded_at DESC);

CREATE INDEX idx_user_roles_tenant_role ON public.user_roles USING btree (tenant_id, role_id);

CREATE INDEX idx_workflow_definitions_trigger ON public.workflow_definitions USING btree (tenant_id, trigger_type, status, updated_at DESC);

CREATE INDEX idx_workflow_run_steps_run ON public.workflow_run_steps USING btree (tenant_id, workflow_run_id, step_order);

CREATE INDEX idx_workflow_runs_queue ON public.workflow_runs USING btree (status, available_at, created_at) WHERE ((status)::text = ANY ((ARRAY['queued'::character varying, 'running'::character varying])::text[]));

CREATE INDEX idx_workflow_runs_tenant_workflow ON public.workflow_runs USING btree (tenant_id, workflow_id, created_at DESC);

CREATE UNIQUE INDEX uq_ai_default_model ON public.ai_model_configs USING btree (tenant_id, purpose) WHERE ((is_default = true) AND ((status)::text = 'active'::text));

CREATE UNIQUE INDEX uq_ai_runs_input_message ON public.ai_runs USING btree (tenant_id, input_message_id);

CREATE UNIQUE INDEX uq_billing_subscription_current ON public.billing_subscriptions USING btree (tenant_id) WHERE ((status)::text = ANY ((ARRAY['trialing'::character varying, 'active'::character varying, 'past_due'::character varying])::text[]));

CREATE UNIQUE INDEX uq_channel_delivery_provider_message ON public.channel_deliveries USING btree (provider, provider_message_id) WHERE (provider_message_id IS NOT NULL);

CREATE UNIQUE INDEX uq_conversation_assignment_active ON public.conversation_assignments USING btree (tenant_id, conversation_id) WHERE (unassigned_at IS NULL);

CREATE UNIQUE INDEX uq_customer_contacts_per_customer_value ON public.customer_contacts USING btree (tenant_id, customer_id, contact_type, normalized_value) WHERE (deleted_at IS NULL);

CREATE UNIQUE INDEX uq_customer_contacts_primary ON public.customer_contacts USING btree (tenant_id, customer_id, contact_type) WHERE (is_primary AND (deleted_at IS NULL));

CREATE UNIQUE INDEX uq_customer_segments_name ON public.customer_segments USING btree (tenant_id, lower((name)::text)) WHERE (deleted_at IS NULL);

CREATE UNIQUE INDEX uq_customer_tags_tenant_name ON public.customer_tags USING btree (tenant_id, lower((name)::text)) WHERE (deleted_at IS NULL);

CREATE UNIQUE INDEX uq_knowledge_index_jobs_active_document ON public.knowledge_index_jobs USING btree (tenant_id, document_id) WHERE ((status)::text = ANY ((ARRAY['queued'::character varying, 'processing'::character varying])::text[]));

CREATE UNIQUE INDEX uq_messages_client_id ON public.messages USING btree (tenant_id, conversation_id, client_message_id) WHERE (client_message_id IS NOT NULL);

CREATE UNIQUE INDEX uq_prompt_versions_active ON public.prompt_versions USING btree (tenant_id, name) WHERE ((status)::text = 'active'::text);

CREATE UNIQUE INDEX uq_sla_policy_default ON public.sla_policies USING btree (tenant_id) WHERE (is_default AND enabled);

-- ---------------------------------------------------------------- triggers
CREATE TRIGGER trg_ai_model_configs_updated_at BEFORE UPDATE ON public.ai_model_configs FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER trg_billing_invoices_updated_at BEFORE UPDATE ON public.billing_invoices FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER trg_billing_plans_updated_at BEFORE UPDATE ON public.billing_plans FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER trg_billing_subscriptions_updated_at BEFORE UPDATE ON public.billing_subscriptions FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER trg_channel_integrations_updated_at BEFORE UPDATE ON public.channel_integrations FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER trg_channels_updated_at BEFORE UPDATE ON public.channels FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER trg_conversations_updated_at BEFORE UPDATE ON public.conversations FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER trg_customer_attributes_updated_at BEFORE UPDATE ON public.customer_attributes FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER trg_customers_updated_at BEFORE UPDATE ON public.customers FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER trg_documents_updated_at BEFORE UPDATE ON public.documents FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER trg_knowledge_bases_updated_at BEFORE UPDATE ON public.knowledge_bases FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER trg_messages_update_customer_last_contact AFTER INSERT ON public.messages FOR EACH ROW WHEN (((new.sender_type)::text = 'customer'::text)) EXECUTE FUNCTION public.update_customer_last_contact();

CREATE TRIGGER trg_tenant_settings_updated_at BEFORE UPDATE ON public.tenant_settings FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER trg_accounts_updated_at BEFORE UPDATE ON public.accounts FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER trg_tenants_updated_at BEFORE UPDATE ON public.tenants FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER trg_tickets_updated_at BEFORE UPDATE ON public.tickets FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TRIGGER trg_users_updated_at BEFORE UPDATE ON public.users FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

-- ---------------------------------------------------------------- row level security
ALTER TABLE ONLY public.agent_presence FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.ai_model_configs FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.ai_runs FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.ai_tool_calls FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.analytics_saved_reports FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.api_keys FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.audit_logs FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.billing_invoice_items FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.billing_invoices FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.billing_subscriptions FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.billing_usage FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.channel_deliveries FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.channel_integrations FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.channel_webhook_events FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.channels FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.conversation_assignments FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.conversation_events FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.conversation_internal_notes FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.conversations FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.customer_attributes FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.customer_contacts FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.customer_followups FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.customer_identities FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.customer_lifecycle_events FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.customer_notes FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.customer_segment_members FORCE ROW LEVEL SECURITY;
ALTER TABLE ONLY public.customer_segments FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.customer_tag_relations FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.customer_tags FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.customer_timeline_events FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.customers FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.document_chunks FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.document_versions FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.documents FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.idempotency_keys FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.knowledge_bases FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.knowledge_index_jobs FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.marketing_campaigns FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.marketing_clicks FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.marketing_consents FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.marketing_delivery_events FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.marketing_providers FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.marketing_recipients FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.marketing_suppressions FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.marketing_templates FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.member_invitations FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.message_attachments FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.messages FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.outbox_events FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.prompt_versions FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.quality_criteria FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.quality_flags FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.quality_review_criteria FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.quality_reviews FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.quality_scorecards FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.quick_replies FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.refresh_tokens FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.role_permissions FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.roles FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.sla_policies FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.support_team_members FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.support_teams FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.tenant_settings FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.ticket_comments FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.ticket_events FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.tickets FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.usage_records FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.user_roles FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.users FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.workflow_definitions FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.workflow_run_steps FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.workflow_runs FORCE ROW LEVEL SECURITY;

ALTER TABLE ONLY public.workspace_invite_links FORCE ROW LEVEL SECURITY;

ALTER TABLE public.agent_presence ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.ai_model_configs ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.ai_runs ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.ai_tool_calls ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.analytics_saved_reports ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.api_keys ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.audit_logs ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.billing_invoice_items ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.billing_invoices ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.billing_subscriptions ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.billing_usage ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.channel_deliveries ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.channel_integrations ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.channel_webhook_events ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.channels ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.conversation_assignments ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.conversation_events ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.conversation_internal_notes ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.conversations ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.customer_attributes ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.customer_contacts ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.customer_followups ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.customer_identities ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.customer_lifecycle_events ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.customer_notes ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.customer_segment_members ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.customer_segments ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.customer_tag_relations ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.customer_tags ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.customer_timeline_events ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.customers ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.document_chunks ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.document_versions ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.documents ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.idempotency_keys ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.knowledge_bases ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.knowledge_index_jobs ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.marketing_campaigns ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.marketing_clicks ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.marketing_consents ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.marketing_delivery_events ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.marketing_providers ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.marketing_recipients ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.marketing_suppressions ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.marketing_templates ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.member_invitations ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.message_attachments ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.messages ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.outbox_events ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.prompt_versions ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.quality_criteria ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.quality_flags ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.quality_review_criteria ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.quality_reviews ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.quality_scorecards ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.quick_replies ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.refresh_tokens ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.role_permissions ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.roles ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.sla_policies ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.support_team_members ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.support_teams ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.tenant_settings ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.ticket_comments ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.ticket_events ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.tickets ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.usage_records ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.user_roles ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.users ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.workflow_definitions ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.workflow_run_steps ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.workflow_runs ENABLE ROW LEVEL SECURITY;

ALTER TABLE public.workspace_invite_links ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON public.agent_presence USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.ai_model_configs USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.ai_runs USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.ai_tool_calls USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.analytics_saved_reports USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.api_keys USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.audit_logs USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.billing_invoice_items USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.billing_invoices USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.billing_subscriptions USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.billing_usage USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.channel_deliveries USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.channel_integrations USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.channel_webhook_events USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.channels USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.conversation_assignments USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.conversation_events USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.conversation_internal_notes USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.conversations USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.customer_attributes USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.customer_contacts USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.customer_followups USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.customer_identities USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.customer_lifecycle_events USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.customer_notes USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.customer_segment_members USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));
CREATE POLICY tenant_isolation ON public.customer_segments USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.customer_tag_relations USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.customer_tags USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.customer_timeline_events USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.customers USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.document_chunks USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.document_versions USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.documents USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.idempotency_keys USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.knowledge_bases USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.knowledge_index_jobs USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.marketing_campaigns USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.marketing_clicks USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.marketing_consents USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.marketing_delivery_events USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.marketing_providers USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.marketing_recipients USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.marketing_suppressions USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.marketing_templates USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.member_invitations USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.message_attachments USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.messages USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.outbox_events USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.prompt_versions USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.quality_criteria USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.quality_flags USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.quality_review_criteria USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.quality_reviews USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.quality_scorecards USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.quick_replies USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.refresh_tokens USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.role_permissions USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.roles USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.sla_policies USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.support_team_members USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.support_teams USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.tenant_settings USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.ticket_comments USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.ticket_events USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.tickets USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.usage_records USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.user_roles USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.users USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.workflow_definitions USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.workflow_run_steps USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.workflow_runs USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

CREATE POLICY tenant_isolation ON public.workspace_invite_links USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)) WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

-- ---------------------------------------------------------------- privileges
GRANT USAGE ON SCHEMA public TO omnidesk_app;

REVOKE ALL ON FUNCTION public.account_workspaces(p_account_id uuid) FROM PUBLIC;

GRANT ALL ON FUNCTION public.account_workspaces(p_account_id uuid) TO omnidesk_app;

REVOKE ALL ON FUNCTION public.claim_knowledge_index_job(p_stale_seconds integer) FROM PUBLIC;

GRANT ALL ON FUNCTION public.claim_knowledge_index_job(p_stale_seconds integer) TO omnidesk_app;

REVOKE ALL ON FUNCTION public.claim_outbox_events(p_limit integer, p_lease_seconds integer) FROM PUBLIC;

GRANT ALL ON FUNCTION public.claim_outbox_events(p_limit integer, p_lease_seconds integer) TO omnidesk_app;

REVOKE ALL ON FUNCTION public.claim_workflow_run(p_stale_seconds integer) FROM PUBLIC;

GRANT ALL ON FUNCTION public.claim_workflow_run(p_stale_seconds integer) TO omnidesk_app;

REVOKE ALL ON FUNCTION public.mark_outbox_failed(p_event_id uuid, p_error text, p_retry_seconds integer) FROM PUBLIC;

GRANT ALL ON FUNCTION public.mark_outbox_failed(p_event_id uuid, p_error text, p_retry_seconds integer) TO omnidesk_app;

REVOKE ALL ON FUNCTION public.mark_outbox_published(p_event_id uuid) FROM PUBLIC;

GRANT ALL ON FUNCTION public.mark_outbox_published(p_event_id uuid) TO omnidesk_app;

REVOKE ALL ON FUNCTION public.platform_count_tenants(p_query text, p_status text) FROM PUBLIC;

GRANT ALL ON FUNCTION public.platform_count_tenants(p_query text, p_status text) TO omnidesk_app;

REVOKE ALL ON FUNCTION public.platform_list_audit(p_limit integer) FROM PUBLIC;

GRANT ALL ON FUNCTION public.platform_list_audit(p_limit integer) TO omnidesk_app;

REVOKE ALL ON FUNCTION public.platform_list_plans() FROM PUBLIC;

GRANT ALL ON FUNCTION public.platform_list_plans() TO omnidesk_app;

REVOKE ALL ON FUNCTION public.platform_list_tenants(p_query text, p_status text, p_limit integer, p_offset integer) FROM PUBLIC;

GRANT ALL ON FUNCTION public.platform_list_tenants(p_query text, p_status text, p_limit integer, p_offset integer) TO omnidesk_app;

REVOKE ALL ON FUNCTION public.platform_overview() FROM PUBLIC;

GRANT ALL ON FUNCTION public.platform_overview() TO omnidesk_app;

REVOKE ALL ON FUNCTION public.platform_tenant_usage(p_tenant_id uuid) FROM PUBLIC;

GRANT ALL ON FUNCTION public.platform_tenant_usage(p_tenant_id uuid) TO omnidesk_app;

REVOKE ALL ON FUNCTION public.platform_update_tenant(p_tenant_id uuid, p_status text, p_plan_code text, p_actor text, p_ip inet, p_user_agent text) FROM PUBLIC;

GRANT ALL ON FUNCTION public.platform_update_tenant(p_tenant_id uuid, p_status text, p_plan_code text, p_actor text, p_ip inet, p_user_agent text) TO omnidesk_app;

REVOKE ALL ON FUNCTION public.resolve_api_key(p_key_hash text) FROM PUBLIC;

GRANT ALL ON FUNCTION public.resolve_api_key(p_key_hash text) TO omnidesk_app;

REVOKE ALL ON FUNCTION public.resolve_public_channel(p_public_key text) FROM PUBLIC;

GRANT ALL ON FUNCTION public.resolve_public_channel(p_public_key text) TO omnidesk_app;

REVOKE ALL ON FUNCTION public.touch_api_key(p_api_key_id uuid) FROM PUBLIC;

GRANT ALL ON FUNCTION public.touch_api_key(p_api_key_id uuid) TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.accounts TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.agent_presence TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.ai_model_configs TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.ai_runs TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.ai_tool_calls TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.analytics_saved_reports TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.api_keys TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.audit_logs TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.billing_invoice_items TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.billing_invoices TO omnidesk_app;

GRANT SELECT ON TABLE public.billing_plans TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.billing_subscriptions TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.billing_usage TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.channel_deliveries TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.channel_integrations TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.channel_webhook_events TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.channels TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.conversation_assignments TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.conversation_events TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.conversation_internal_notes TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.conversations TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.customer_attributes TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.customer_contacts TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.customer_followups TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.customer_identities TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.customer_lifecycle_events TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.customer_notes TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.customer_segment_members TO omnidesk_app;
GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.customer_segments TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.customer_tag_relations TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.customer_tags TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.customer_timeline_events TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.customers TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.document_chunks TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.document_versions TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.documents TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.idempotency_keys TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.knowledge_bases TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.knowledge_index_jobs TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.marketing_campaigns TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.marketing_clicks TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.marketing_consents TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.marketing_delivery_events TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.marketing_providers TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.marketing_recipients TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.marketing_suppressions TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.marketing_templates TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.member_invitations TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.message_attachments TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.messages TO omnidesk_app;

GRANT SELECT,INSERT ON TABLE public.outbox_events TO omnidesk_app;

GRANT SELECT ON TABLE public.permissions TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.prompt_versions TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.quality_criteria TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.quality_flags TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.quality_review_criteria TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.quality_reviews TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.quality_scorecards TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.quick_replies TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.refresh_tokens TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.role_permissions TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.roles TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.sla_policies TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.support_team_members TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.support_teams TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.tenant_settings TO omnidesk_app;

GRANT SELECT,INSERT,UPDATE ON TABLE public.tenants TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.ticket_comments TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.ticket_events TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.tickets TO omnidesk_app;

GRANT SELECT,USAGE ON SEQUENCE public.tickets_ticket_no_seq TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.usage_records TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.user_roles TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.users TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.workflow_definitions TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.workflow_run_steps TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.workflow_runs TO omnidesk_app;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.workspace_invite_links TO omnidesk_app;

-- ---------------------------------------------------------------- seed data
INSERT INTO public.billing_plans (id, code, name, description, currency, price_minor, billing_interval, limits, features, is_active, created_at, updated_at) VALUES
    ('b195463d-07ce-4c14-b60d-89fff8511284', 'free', 'Free', 'Starter plan', 'USD', '0', 'month', '{"agents": 2, "storage_bytes": 1073741824, "monthly_messages": 1000, "monthly_ai_tokens": 100000}', '{"channels": ["web", "api"], "knowledge_base": true}', 't', '2026-11-23 06:44:48.448202+00', '2026-11-23 06:44:48.448202+00'),
    ('5f8f9e07-0ba3-4cd7-9aff-b22e817d2c27', 'growth', 'Growth', 'For growing support teams', 'USD', '4900', 'month', '{"agents": 10, "storage_bytes": 10737418240, "monthly_messages": 25000, "monthly_ai_tokens": 2000000}', '{"channels": ["web", "api", "whatsapp", "telegram"], "knowledge_base": true}', 't', '2026-11-23 06:44:48.448202+00', '2026-11-23 06:44:48.448202+00'),
    ('1bef2d18-70de-4028-8e0a-c12672b42462', 'business', 'Business', 'For larger support operations', 'USD', '14900', 'month', '{"agents": 50, "storage_bytes": 107374182400, "monthly_messages": 150000, "monthly_ai_tokens": 10000000}', '{"channels": ["web", "api", "whatsapp", "telegram"], "knowledge_base": true, "priority_support": true}', 't', '2026-11-23 06:44:48.448202+00', '2026-11-23 06:44:48.448202+00');

INSERT INTO public.permissions (id, code, description) VALUES
    ('38945636-912d-49da-bb2d-ab7e4ffcc8a0', 'tenant.read', 'Read tenant profile'),
    ('0d347be3-02c7-4dac-aa72-bbda37f322b3', 'tenant.update', 'Update tenant profile'),
    ('63b03615-4770-427b-b409-47a3481689ba', 'users.read', 'Read users'),
    ('687bc5c2-76c0-43e0-8c3a-2966950c35fd', 'users.manage', 'Invite and manage users'),
    ('ab3c56d8-ec1c-426c-9fe4-b786b9ddbd57', 'roles.manage', 'Manage roles and permissions'),
    ('54066fa9-e5f7-410e-ab5e-32ed84d72d83', 'customers.read', 'Read customers'),
    ('74815617-fc25-493a-8cbc-11b957eaf076', 'customers.manage', 'Manage customers'),
    ('55897755-e007-4b82-baac-7df4e247dba2', 'conversations.read', 'Read conversations'),
    ('f06f71f8-9cb8-48fd-9861-dfcda825809d', 'conversations.assign', 'Assign conversations'),
    ('5689a001-46a3-4a1e-8238-697aa906c641', 'conversations.reply', 'Reply as agent'),
    ('ce587440-8e24-4deb-b00b-9398642837b0', 'knowledge.read', 'Read knowledge bases'),
    ('ae0b094d-ed27-4d66-9590-541a25992131', 'knowledge.manage', 'Manage knowledge bases'),
    ('fcdda33e-a0ee-4a76-90f2-d0adc0f012a2', 'ai.config.manage', 'Manage AI configuration'),
    ('dbbf2320-f6d8-4d03-9221-9ea5caba2cf1', 'analytics.read', 'Read analytics'),
    ('d27e51e8-070c-48b2-bd0a-eb19fe83b2e3', 'audit.read', 'Read audit logs'),
    ('93366acc-f0c7-4478-b758-1e386de5111f', 'conversations.manage', 'Create, update, resolve and close conversations'),
    ('931d5808-46c9-481b-bd73-d524e5cc9eab', 'channels.read', 'Read and inspect communication channels'),
    ('2f7f81e0-83ea-458a-b609-1c4a6a73f286', 'channels.manage', 'Create and manage communication channels'),
    ('5d962bb1-4ffe-4e43-945e-8a3f64d539e0', 'api_keys.manage', 'Create and revoke tenant API keys'),
    ('ea65781e-2a70-4208-a0ca-a9e25c4a1254', 'tickets.read', 'Read tickets'),
    ('057bb5ed-cac7-4024-b0b7-5f7baea674f6', 'tickets.manage', 'Create and manage tickets'),
    ('a39a9c87-496e-4542-a8b7-4b750e8770c4', 'billing.read', 'Read billing and usage'),
    ('8f6812a6-f674-4594-953c-d65d75c44ca5', 'billing.manage', 'Manage billing subscriptions and invoices'),
    ('125d6ae3-2597-4c3f-bfd1-00b39fc3b8cc', 'knowledge.search', 'Search knowledge bases'),
    ('d4c73e6e-294a-4880-8fbb-244006e427f2', 'integrations.manage', 'Manage external channel integrations'),
    ('86a92440-bb37-4e2f-ac73-6fe521503cbc', 'support.presence.manage', 'Update own agent presence and availability'),
    ('ba2bdcf1-0038-4386-bd38-398626bf874f', 'support.teams.manage', 'Manage support teams and team membership'),
    ('9b24c305-3f4b-4f99-8eca-f5a2285cacd3', 'support.notes.read', 'Read internal conversation notes'),
    ('39a97ea6-9ea0-4e5c-801d-9fdb34d3f638', 'support.notes.write', 'Create internal conversation notes'),
    ('8b1023b4-b8a0-46cf-ba5c-9c9d042e30bb', 'support.quick_replies.manage', 'Manage shared quick replies'),
    ('779bcc37-41b3-496a-93b0-ae264ba2e6a1', 'support.sla.manage', 'Manage SLA policies'),
    ('31368f2b-7d0f-415f-890d-1eb17f3ab57c', 'support.analytics.read', 'Read support operations analytics'),
    ('770c8387-92f3-4d63-9e57-7eca727de78e', 'workflows.read', 'Read workflow definitions and execution history'),
    ('46b9c035-71dd-400d-a5e5-8e6194107105', 'workflows.manage', 'Create, update, activate and archive workflows'),
    ('c8ae4d81-a361-4b72-bf75-6e49d2ac435d', 'workflows.runs.read', 'Read workflow execution history'),
    ('4a7a232e-25ab-400c-a527-779fbf81d37a', 'analytics.reports.manage', 'Create and delete saved analytics report views'),
    ('e12ca88d-4f7a-4614-bc5f-b5ee6c1d047e', 'crm.segments.manage', 'Create and manage customer segments'),
    ('09f5cb22-495d-444e-a51b-482c59f6ffdc', 'crm.followups.manage', 'Create and manage customer follow-up tasks'),
    ('df9101f4-9186-429b-85e3-16ae7345dcf1', 'crm.lifecycle.manage', 'Change customer lifecycle stages'),
    ('9b2523df-999f-4dd7-be01-3ff5191a68be', 'crm.analytics.read', 'View customer operations metrics'),
    ('e62e5b71-080e-476f-bfe4-77502d83dc2e', 'marketing.read', 'View marketing campaigns and engagement'),
    ('bd192ecb-9d0d-4e35-bf2e-ad2954541c3e', 'marketing.manage', 'Create and manage marketing campaigns'),
    ('2f1a692b-91fb-4c73-9d1b-546148b179e0', 'marketing.send', 'Send and schedule marketing campaigns'),
    ('e92c1e1b-7e3a-4946-a6dc-9deba31cab3b', 'marketing.templates.manage', 'Manage marketing templates'),
    ('c28b37db-2bfd-4c87-8bcd-b887b6cd87c1', 'marketing.providers.manage', 'Manage marketing channel providers'),
    ('5ba01086-7437-4e3d-b227-f479d00ebe11', 'marketing.consent.manage', 'Manage customer marketing consent'),
    ('c237dffc-4dea-4366-a71e-6fdd2f36dddb', 'quality.read', 'Read customer service quality reviews and reports'),
    ('b58d654b-c054-472a-b8b5-b9e42d6dbc2c', 'quality.manage', 'Create scorecards and manage quality reviews');
