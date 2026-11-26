-- 多工作空间增量迁移：全局账号 + 个人空间 + 角色绑定邀请链接。
-- 通过 psql 以数据库管理员执行；可重复执行。

\set ON_ERROR_STOP on

CREATE TABLE IF NOT EXISTS public.accounts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    email public.citext NOT NULL,
    password_hash text NOT NULL,
    display_name character varying(128) NOT NULL,
    status character varying(20) DEFAULT 'active'::character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT accounts_pkey PRIMARY KEY (id),
    CONSTRAINT accounts_email_key UNIQUE (email),
    CONSTRAINT accounts_status_check CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'invited'::character varying, 'disabled'::character varying, 'locked'::character varying])::text[])))
);

ALTER TABLE public.tenants ADD COLUMN IF NOT EXISTS personal_account_id uuid;
ALTER TABLE public.users ADD COLUMN IF NOT EXISTS account_id uuid;

-- 历史 users 行回填为全局账号；同一邮箱复用最早的密码/display_name。
INSERT INTO public.accounts (id, email, password_hash, display_name, status, created_at, updated_at)
SELECT gen_random_uuid(), u.email, u.password_hash, u.display_name, 'active', u.created_at, now()
FROM (
    SELECT DISTINCT ON (email) email, password_hash, display_name, created_at
    FROM public.users
    ORDER BY email, created_at, id
) u
WHERE NOT EXISTS (SELECT 1 FROM public.accounts a WHERE a.email = u.email);

UPDATE public.users u
SET account_id = a.id
FROM public.accounts a
WHERE u.account_id IS NULL AND u.email = a.email;

-- 旧账号若已经是某个空间的 owner，则把该空间标记为个人空间。
UPDATE public.tenants t
SET personal_account_id = owner.account_id
FROM (
    SELECT DISTINCT ON (u.account_id) u.account_id, ur.tenant_id
    FROM public.user_roles ur
    JOIN public.roles r ON r.tenant_id = ur.tenant_id AND r.id = ur.role_id AND r.code = 'owner'
    JOIN public.users u ON u.tenant_id = ur.tenant_id AND u.id = ur.user_id
    WHERE u.account_id IS NOT NULL
    ORDER BY u.account_id, u.created_at, ur.tenant_id
) owner
WHERE t.id = owner.tenant_id
  AND t.personal_account_id IS NULL
  AND NOT EXISTS (SELECT 1 FROM public.tenants p WHERE p.personal_account_id = owner.account_id);

CREATE UNIQUE INDEX IF NOT EXISTS tenants_personal_account_id_key
    ON public.tenants (personal_account_id);
CREATE UNIQUE INDEX IF NOT EXISTS users_tenant_id_account_id_key
    ON public.users (tenant_id, account_id);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'tenants_personal_account_id_fkey' AND conrelid = 'public.tenants'::regclass
    ) THEN
        ALTER TABLE public.tenants
            ADD CONSTRAINT tenants_personal_account_id_fkey
            FOREIGN KEY (personal_account_id) REFERENCES public.accounts(id) ON DELETE SET NULL;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'users_account_id_fkey' AND conrelid = 'public.users'::regclass
    ) THEN
        ALTER TABLE public.users
            ADD CONSTRAINT users_account_id_fkey
            FOREIGN KEY (account_id) REFERENCES public.accounts(id) ON DELETE SET NULL;
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS public.workspace_invite_links (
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
    CONSTRAINT workspace_invite_links_tenant_id_invited_by_fkey FOREIGN KEY (tenant_id, invited_by) REFERENCES public.users(tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_workspace_invite_links_pending
    ON public.workspace_invite_links (tenant_id, expires_at) WHERE revoked_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_workspace_invite_links_tenant_created
    ON public.workspace_invite_links (tenant_id, created_at DESC);

ALTER TABLE public.workspace_invite_links ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.workspace_invite_links FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON public.workspace_invite_links;
CREATE POLICY tenant_isolation ON public.workspace_invite_links
    USING ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid))
    WITH CHECK ((tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid));

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger
        WHERE tgname = 'trg_accounts_updated_at' AND tgrelid = 'public.accounts'::regclass
    ) THEN
        CREATE TRIGGER trg_accounts_updated_at
            BEFORE UPDATE ON public.accounts
            FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();
    END IF;
END $$;

CREATE OR REPLACE FUNCTION public.account_workspaces(p_account_id uuid) RETURNS TABLE(tenant_id uuid, name character varying, slug character varying, member_id uuid, member_status character varying, is_personal boolean, role_codes text[])
    LANGUAGE sql SECURITY DEFINER
    SET search_path TO 'public', 'pg_temp'
    AS $$
 SELECT t.id, t.name, t.slug, u.id, u.status,
        (t.personal_account_id IS NOT NULL AND t.personal_account_id = p_account_id) AS is_personal,
        COALESCE(array_agg(r.code ORDER BY r.code) FILTER (WHERE r.code IS NOT NULL), ARRAY[]::text[]) AS role_codes
 FROM public.users u
 JOIN public.tenants t ON t.id = u.tenant_id
 LEFT JOIN public.user_roles ur ON ur.tenant_id = u.tenant_id AND ur.user_id = u.id
 LEFT JOIN public.roles r ON r.tenant_id = ur.tenant_id AND r.id = ur.role_id
 WHERE u.account_id = p_account_id AND u.status = 'active' AND t.status = 'active'
 GROUP BY t.id, t.name, t.slug, u.id, u.status, t.personal_account_id
 ORDER BY (t.personal_account_id IS NOT NULL AND t.personal_account_id = p_account_id) DESC, t.name, t.slug;
$$;

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.accounts TO omnidesk_app;
GRANT SELECT,INSERT,UPDATE ON TABLE public.tenants TO omnidesk_app;
GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.workspace_invite_links TO omnidesk_app;
REVOKE ALL ON FUNCTION public.account_workspaces(p_account_id uuid) FROM PUBLIC;
GRANT ALL ON FUNCTION public.account_workspaces(p_account_id uuid) TO omnidesk_app;
