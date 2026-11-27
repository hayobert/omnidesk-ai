-- 个人资料基础操作：头像字段；成员删除外键级联见 003_member_deletion.sql。
-- 通过 psql 以数据库管理员执行；可重复执行。

\set ON_ERROR_STOP on

ALTER TABLE public.users ADD COLUMN IF NOT EXISTS avatar text;
ALTER TABLE public.accounts ADD COLUMN IF NOT EXISTS avatar text;
