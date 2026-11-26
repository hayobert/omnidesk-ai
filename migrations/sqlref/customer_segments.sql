-- P020 reference query; canonical schema is migrations/000022_p020_customer_operations.up.sql
SELECT id,tenant_id,name,description,criteria,created_by,created_at,updated_at,deleted_at FROM customer_segments WHERE tenant_id=$1 AND deleted_at IS NULL;
