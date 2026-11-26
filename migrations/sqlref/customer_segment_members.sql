-- Reference query for customer_segment_members; canonical schema is migrations/init.sql plus migrations/002_customer_segment_members.sql.
SELECT tenant_id,segment_id,customer_id,included,created_by,created_at FROM customer_segment_members WHERE tenant_id=$1 AND segment_id=$2;
