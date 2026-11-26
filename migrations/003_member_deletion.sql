-- 移除成员时直接删除成员行：用户相关外键改为级联或 SET NULL。
-- 与 init.sql 保持一致；对已有库执行一次即可，重复执行安全。

\set ON_ERROR_STOP on

ALTER TABLE public.conversations
    DROP CONSTRAINT conversations_tenant_id_assigned_user_id_fkey,
    ADD CONSTRAINT conversations_tenant_id_assigned_user_id_fkey
        FOREIGN KEY (tenant_id, assigned_user_id) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.conversation_assignments
    DROP CONSTRAINT conversation_assignments_tenant_id_agent_id_fkey,
    ADD CONSTRAINT conversation_assignments_tenant_id_agent_id_fkey
        FOREIGN KEY (tenant_id, agent_id) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.conversation_assignments
    DROP CONSTRAINT conversation_assignments_tenant_id_assigned_by_fkey,
    ADD CONSTRAINT conversation_assignments_tenant_id_assigned_by_fkey
        FOREIGN KEY (tenant_id, assigned_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.conversation_internal_notes
    DROP CONSTRAINT conversation_internal_notes_tenant_id_author_id_fkey,
    ADD CONSTRAINT conversation_internal_notes_tenant_id_author_id_fkey
        FOREIGN KEY (tenant_id, author_id) REFERENCES public.users(tenant_id, id) ON DELETE CASCADE;

ALTER TABLE public.customer_attributes
    DROP CONSTRAINT customer_attributes_tenant_id_created_by_fkey,
    ADD CONSTRAINT customer_attributes_tenant_id_created_by_fkey
        FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.customer_attributes
    DROP CONSTRAINT customer_attributes_tenant_id_updated_by_fkey,
    ADD CONSTRAINT customer_attributes_tenant_id_updated_by_fkey
        FOREIGN KEY (tenant_id, updated_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.customer_followups
    DROP CONSTRAINT customer_followups_tenant_id_assigned_user_id_fkey,
    ADD CONSTRAINT customer_followups_tenant_id_assigned_user_id_fkey
        FOREIGN KEY (tenant_id, assigned_user_id) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.customer_followups
    DROP CONSTRAINT customer_followups_tenant_id_created_by_fkey,
    ADD CONSTRAINT customer_followups_tenant_id_created_by_fkey
        FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.customer_lifecycle_events
    DROP CONSTRAINT customer_lifecycle_events_tenant_id_changed_by_fkey,
    ADD CONSTRAINT customer_lifecycle_events_tenant_id_changed_by_fkey
        FOREIGN KEY (tenant_id, changed_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.customer_segments
    DROP CONSTRAINT customer_segments_tenant_id_created_by_fkey,
    ADD CONSTRAINT customer_segments_tenant_id_created_by_fkey
        FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.customer_segment_members
    DROP CONSTRAINT customer_segment_members_tenant_id_created_by_fkey,
    ADD CONSTRAINT customer_segment_members_tenant_id_created_by_fkey
        FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.marketing_campaigns
    DROP CONSTRAINT marketing_campaigns_tenant_id_created_by_fkey,
    ADD CONSTRAINT marketing_campaigns_tenant_id_created_by_fkey
        FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.marketing_templates
    DROP CONSTRAINT marketing_templates_tenant_id_created_by_fkey,
    ADD CONSTRAINT marketing_templates_tenant_id_created_by_fkey
        FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.member_invitations
    DROP CONSTRAINT member_invitations_tenant_id_invited_by_fkey,
    ADD CONSTRAINT member_invitations_tenant_id_invited_by_fkey
        FOREIGN KEY (tenant_id, invited_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.quality_reviews
    DROP CONSTRAINT quality_reviews_tenant_id_agent_id_fkey,
    ADD CONSTRAINT quality_reviews_tenant_id_agent_id_fkey
        FOREIGN KEY (tenant_id, agent_id) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.quality_reviews
    DROP CONSTRAINT quality_reviews_tenant_id_reviewer_id_fkey,
    ADD CONSTRAINT quality_reviews_tenant_id_reviewer_id_fkey
        FOREIGN KEY (tenant_id, reviewer_id) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.quality_scorecards
    DROP CONSTRAINT quality_scorecards_tenant_id_created_by_fkey,
    ADD CONSTRAINT quality_scorecards_tenant_id_created_by_fkey
        FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.quick_replies
    DROP CONSTRAINT quick_replies_tenant_id_created_by_fkey,
    ADD CONSTRAINT quick_replies_tenant_id_created_by_fkey
        FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.quick_replies
    DROP CONSTRAINT quick_replies_tenant_id_updated_by_fkey,
    ADD CONSTRAINT quick_replies_tenant_id_updated_by_fkey
        FOREIGN KEY (tenant_id, updated_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.workspace_invite_links
    DROP CONSTRAINT workspace_invite_links_tenant_id_invited_by_fkey,
    ADD CONSTRAINT workspace_invite_links_tenant_id_invited_by_fkey
        FOREIGN KEY (tenant_id, invited_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.workflow_definitions
    DROP CONSTRAINT workflow_definitions_tenant_id_created_by_fkey,
    ADD CONSTRAINT workflow_definitions_tenant_id_created_by_fkey
        FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.workflow_definitions
    DROP CONSTRAINT workflow_definitions_tenant_id_updated_by_fkey,
    ADD CONSTRAINT workflow_definitions_tenant_id_updated_by_fkey
        FOREIGN KEY (tenant_id, updated_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.customers
    DROP CONSTRAINT customers_owner_fk,
    ADD CONSTRAINT customers_owner_fk
        FOREIGN KEY (tenant_id, owner_user_id) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.analytics_saved_reports
    DROP CONSTRAINT analytics_saved_reports_tenant_id_created_by_fkey,
    ADD CONSTRAINT analytics_saved_reports_tenant_id_created_by_fkey
        FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.api_keys
    DROP CONSTRAINT api_keys_tenant_id_created_by_fkey,
    ADD CONSTRAINT api_keys_tenant_id_created_by_fkey
        FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.tickets
    DROP CONSTRAINT tickets_tenant_id_assigned_user_id_fkey,
    ADD CONSTRAINT tickets_tenant_id_assigned_user_id_fkey
        FOREIGN KEY (tenant_id, assigned_user_id) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;

ALTER TABLE public.tickets
    DROP CONSTRAINT tickets_tenant_id_created_by_fkey,
    ADD CONSTRAINT tickets_tenant_id_created_by_fkey
        FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id) ON DELETE SET NULL;
