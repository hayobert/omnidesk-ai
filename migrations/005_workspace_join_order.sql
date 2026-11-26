-- 让默认空间解析能按“个人空间优先，其次最早加入”排序。
-- 原 account_workspaces 返回值没有成员加入时间，这里重建函数增加 joined_at。
DROP FUNCTION IF EXISTS public.account_workspaces(uuid);

CREATE OR REPLACE FUNCTION public.account_workspaces(p_account_id uuid)
RETURNS TABLE(
    tenant_id uuid,
    name character varying,
    slug character varying,
    member_id uuid,
    member_status character varying,
    is_personal boolean,
    role_codes text[],
    joined_at timestamp with time zone
)
LANGUAGE sql SECURITY DEFINER
SET search_path TO 'public', 'pg_temp'
AS $$
 SELECT t.id, t.name, t.slug, u.id, u.status,
        (t.personal_account_id IS NOT NULL AND t.personal_account_id = p_account_id) AS is_personal,
        COALESCE(array_agg(r.code ORDER BY r.code) FILTER (WHERE r.code IS NOT NULL), ARRAY[]::text[]) AS role_codes,
        u.created_at AS joined_at
 FROM public.users u
 JOIN public.tenants t ON t.id = u.tenant_id
 LEFT JOIN public.user_roles ur ON ur.tenant_id = u.tenant_id AND ur.user_id = u.id
 LEFT JOIN public.roles r ON r.tenant_id = ur.tenant_id AND r.id = ur.role_id
 WHERE u.account_id = p_account_id AND u.status = 'active' AND t.status = 'active'
 GROUP BY t.id, t.name, t.slug, u.id, u.status, t.personal_account_id, u.created_at
 ORDER BY is_personal DESC, joined_at ASC, t.name, t.slug;
$$;

REVOKE ALL ON FUNCTION public.account_workspaces(uuid) FROM PUBLIC;
GRANT ALL ON FUNCTION public.account_workspaces(uuid) TO omnidesk_app;
