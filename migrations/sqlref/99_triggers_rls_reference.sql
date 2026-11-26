-- Reference snapshot from migration 000001; production changes go through versioned migrations.
-- updated_at triggers
DO $$
DECLARE t TEXT;
BEGIN
    FOREACH t IN ARRAY ARRAY[
        'accounts','tenants','tenant_settings','users','channels','customers',
        'conversations','ai_model_configs','knowledge_bases','documents'
    ]
    LOOP
        EXECUTE format('CREATE TRIGGER trg_%I_updated_at BEFORE UPDATE ON %I FOR EACH ROW EXECUTE FUNCTION set_updated_at()', t, t);
    END LOOP;
END $$;

-- Tenant RLS. The app must SET LOCAL app.tenant_id within every transaction.
DO $$
DECLARE t TEXT;
BEGIN
    FOREACH t IN ARRAY ARRAY[
        'tenant_settings','users','roles','user_roles','role_permissions',
        'refresh_tokens','api_keys','channels','customers','customer_identities','customer_segment_members',
        'conversations','conversation_assignments','conversation_events','messages',
        'message_attachments','ai_model_configs','prompt_versions','ai_runs',
        'ai_tool_calls','knowledge_bases','documents','document_chunks',
        'audit_logs','usage_records','idempotency_keys','workspace_invite_links'
    ]
    LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format(
            'CREATE POLICY tenant_isolation ON %I USING (tenant_id = nullif(current_setting(''app.tenant_id'', true), '''')::uuid) WITH CHECK (tenant_id = nullif(current_setting(''app.tenant_id'', true), '''')::uuid)',
            t
        );
    END LOOP;
END $$;

-- Seed global permission catalog. Tenant roles are created during tenant onboarding.
INSERT INTO permissions(code, description) VALUES
 ('tenant.read','Read tenant profile'),
 ('tenant.update','Update tenant profile'),
 ('users.read','Read users'),
 ('users.manage','Invite and manage users'),
 ('roles.manage','Manage roles and permissions'),
 ('customers.read','Read customers'),
 ('customers.manage','Manage customers'),
 ('conversations.read','Read conversations'),
 ('conversations.assign','Assign conversations'),
 ('conversations.reply','Reply as agent'),
 ('knowledge.read','Read knowledge bases'),
 ('knowledge.manage','Manage knowledge bases'),
 ('ai.config.manage','Manage AI configuration'),
 ('analytics.read','Read analytics'),
 ('audit.read','Read audit logs')
ON CONFLICT (code) DO NOTHING;
