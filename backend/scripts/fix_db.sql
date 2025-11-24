-- 修复现有数据库表结构的脚本
-- 如果遇到 "BLOB/TEXT column 'username' used in key specification" 错误，运行此脚本

USE monitor_system;

-- 删除旧的唯一索引
ALTER TABLE users DROP INDEX IF EXISTS idx_users_username;
ALTER TABLE users DROP INDEX IF EXISTS username;

-- 修改 username 字段类型并重新创建唯一索引
ALTER TABLE users 
  MODIFY COLUMN username VARCHAR(100) NOT NULL,
  ADD UNIQUE INDEX idx_users_username (username);

-- 修改其他字段类型（如果需要）
ALTER TABLE users 
  MODIFY COLUMN password VARCHAR(255) NOT NULL;

ALTER TABLE users 
  MODIFY COLUMN email VARCHAR(255);

-- 修复 alert_rules 表
ALTER TABLE alert_rules 
  MODIFY COLUMN name VARCHAR(200) NOT NULL;

ALTER TABLE alert_rules 
  MODIFY COLUMN description TEXT;

ALTER TABLE alert_rules 
  MODIFY COLUMN metric VARCHAR(100) NOT NULL;

ALTER TABLE alert_rules 
  MODIFY COLUMN condition VARCHAR(10) NOT NULL;

