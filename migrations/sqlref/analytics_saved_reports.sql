-- See migrations/000020_p019_analytics_center.up.sql
SELECT id,tenant_id,name,report_type,config,created_by,created_at,updated_at FROM analytics_saved_reports WHERE tenant_id=$1 ORDER BY updated_at DESC;
