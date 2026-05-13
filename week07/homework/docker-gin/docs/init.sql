-- 创建数据库 (如果不存在)
CREATE DATABASE IF NOT EXISTS `english_learning_db` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE `english_learning_db`;

-- 1. 用户表
CREATE TABLE IF NOT EXISTS `users` (
  `id` BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '用户主键ID',
  `username` VARCHAR(50) NOT NULL UNIQUE COMMENT '用户名，必须唯一',
  `password_hash` VARCHAR(255) NOT NULL COMMENT '哈希加密后的密码（严禁明文）',
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户认证表';

-- 2. 单词记录表
CREATE TABLE IF NOT EXISTS `words` (
  `id` BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '单词记录主键ID',
  `user_id` BIGINT NOT NULL COMMENT '关联的用户ID',
  `word` VARCHAR(100) NOT NULL COMMENT '查询的单词',
  `definition` TEXT NOT NULL COMMENT '单词释义',
  `examples` JSON NOT NULL COMMENT '3条例句（使用JSON格式存储更灵活）',
  `ai_provider` VARCHAR(50) NOT NULL COMMENT '提供解析的AI来源(如: DeepSeek)',
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '保存时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '软删除时间',
  -- 建立外键约束和索引，提升查询当前用户单词列表的速度
  FOREIGN KEY (`user_id`) REFERENCES `users`(`id`) ON DELETE CASCADE,
  INDEX `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户个人的单词本';