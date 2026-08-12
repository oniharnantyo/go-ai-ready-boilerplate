-- 0001: initial tasks table (rollback).
DROP INDEX IF EXISTS idx_tasks_status;
DROP INDEX IF EXISTS idx_tasks_created_at;
DROP TABLE IF EXISTS tasks;
