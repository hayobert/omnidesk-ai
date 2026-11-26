-- See migrations/000016_p017_support_operations.up.sql
SELECT tenant_id,team_id,user_id,created_at FROM support_team_members WHERE tenant_id=$1 AND team_id=$2;
