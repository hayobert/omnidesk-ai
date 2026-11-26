-- See migrations/000016_p017_support_operations.up.sql
SELECT id,tenant_id,shortcut,title,content,visibility,created_by,updated_by,created_at,updated_at,archived_at FROM quick_replies WHERE tenant_id=$1 AND archived_at IS NULL;
