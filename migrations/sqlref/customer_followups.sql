-- P020 reference query; canonical schema is migrations/000022_p020_customer_operations.up.sql
SELECT id,tenant_id,customer_id,assigned_user_id,title,description,status,priority,due_at,completed_at,created_by,created_at,updated_at FROM customer_followups WHERE tenant_id=$1 ORDER BY due_at;
