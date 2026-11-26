-- See migrations/000016_p017_support_operations.up.sql
SELECT id,tenant_id,name,first_response_seconds,resolution_seconds,enabled,is_default,created_at,updated_at FROM sla_policies WHERE tenant_id=$1;
