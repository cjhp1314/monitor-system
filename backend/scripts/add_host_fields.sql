-- 为主机表添加新字段的迁移脚本
-- 状态、CPU使用率、内存使用率、根分区使用率
-- 注意：如果字段已存在会报错，但可以忽略

USE monitor_system;

-- 添加状态字段（0=UP, 1=DOWN, 2=未知），默认值为2
ALTER TABLE hosts 
  ADD COLUMN status INT NOT NULL DEFAULT 2 COMMENT '状态：0=UP, 1=DOWN, 2=未知';

-- 添加CPU使用率字段
ALTER TABLE hosts 
  ADD COLUMN cpu_usage DOUBLE DEFAULT 0 COMMENT 'CPU使用率(%)';

-- 添加内存使用率字段
ALTER TABLE hosts 
  ADD COLUMN memory_usage DOUBLE DEFAULT 0 COMMENT '内存使用率(%)';

-- 添加根分区使用率字段
ALTER TABLE hosts 
  ADD COLUMN disk_usage DOUBLE DEFAULT 0 COMMENT '根分区使用率(%)';

