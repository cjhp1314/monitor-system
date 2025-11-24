-- 重置数据库脚本
-- 注意：此脚本会删除所有表，请谨慎使用！

-- 删除所有表
DROP TABLE IF EXISTS alert_rules;
DROP TABLE IF EXISTS users;

-- 注意：如果你使用的是 MySQL 8.0+，可能还需要删除相关的序列（如果存在）
-- 但对于 MySQL，通常不需要

-- 执行完此脚本后，重新运行 Go 程序，AutoMigrate 会自动创建新的表结构

