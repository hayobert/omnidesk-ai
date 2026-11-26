-- See migrations/000016_p017_support_operations.up.sql
SELECT id,tenant_id,name,description,is_default,created_at,updated_at FROM support_teams WHERE tenant_id=$1;
