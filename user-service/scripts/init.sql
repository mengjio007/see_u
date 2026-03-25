-- see_u_user 数据库初始化脚本

CREATE DATABASE IF NOT EXISTS see_u_user DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE see_u_user;

-- 用户主表
CREATE TABLE IF NOT EXISTS `user` (
    `id` BIGINT PRIMARY KEY,
    `phone` VARCHAR(20) UNIQUE NOT NULL,
    `password_hash` VARCHAR(128) NOT NULL,
    `nickname` VARCHAR(32) NOT NULL DEFAULT '',
    `avatar` VARCHAR(256) NOT NULL DEFAULT '',
    `bio` VARCHAR(200) NOT NULL DEFAULT '',
    `status` TINYINT NOT NULL DEFAULT 1,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_phone` (`phone`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 关注关系表
CREATE TABLE IF NOT EXISTS `user_relation` (
    `id` BIGINT PRIMARY KEY,
    `user_id` BIGINT NOT NULL,
    `follow_id` BIGINT NOT NULL,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE INDEX `uk_user_follow` (`user_id`, `follow_id`),
    INDEX `idx_follow_id` (`follow_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
