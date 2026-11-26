-- See migrations/000016_p017_support_operations.up.sql
SELECT id,tenant_id,conversation_id,author_id,body,created_at,updated_at FROM conversation_internal_notes WHERE tenant_id=$1 AND conversation_id=$2 ORDER BY created_at DESC;
