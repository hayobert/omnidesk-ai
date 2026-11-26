SELECT id,tenant_id,name,description,status,trigger_type,conditions,actions,version,created_by,updated_by,created_at,updated_at FROM workflow_definitions WHERE tenant_id=$1 AND id=$2;
