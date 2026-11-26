-- See migrations/000016_p017_support_operations.up.sql
SELECT tenant_id,user_id,status,max_concurrent,last_seen_at,updated_at FROM agent_presence WHERE tenant_id=$1 AND user_id=$2;
