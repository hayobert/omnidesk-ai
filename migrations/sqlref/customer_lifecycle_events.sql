-- P020 reference query; canonical schema is migrations/000022_p020_customer_operations.up.sql
SELECT id,tenant_id,customer_id,from_stage,to_stage,reason,changed_by,created_at FROM customer_lifecycle_events WHERE tenant_id=$1 AND customer_id=$2 ORDER BY created_at DESC;
