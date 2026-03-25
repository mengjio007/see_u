-- SeeU 直播平台数据库初始化脚本

-- ========== 创建数据库 ==========
CREATE DATABASE IF NOT EXISTS see_u_user DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE DATABASE IF NOT EXISTS see_u_room DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE DATABASE IF NOT EXISTS see_u_live DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE DATABASE IF NOT EXISTS see_u_wallet DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE DATABASE IF NOT EXISTS see_u_gift DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE DATABASE IF NOT EXISTS see_u_im DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- ========== 用户服务 ==========
USE see_u_user;

CREATE TABLE IF NOT EXISTS `user` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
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

CREATE TABLE IF NOT EXISTS `user_relation` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `user_id` BIGINT NOT NULL,
    `follow_id` BIGINT NOT NULL,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE INDEX `uk_user_follow` (`user_id`, `follow_id`),
    INDEX `idx_follow_id` (`follow_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 插入测试用户
INSERT INTO `user` (`phone`, `password_hash`, `nickname`, `avatar`, `status`) VALUES
('13800000001', '$2a$10$N9qo8uLOickgx2ZMRZoMye', '主播小王', 'https://i.pravatar.cc/150?u=1', 1),
('13800000002', '$2a$10$N9qo8uLOickgx2ZMRZoMye', '观众小李', 'https://i.pravatar.cc/150?u=2', 1),
('13800000003', '$2a$10$N9qo8uLOickgx2ZMRZoMye', '观众小张', 'https://i.pravatar.cc/150?u=3', 1);

-- ========== 直播间服务 ==========
USE see_u_room;

CREATE TABLE IF NOT EXISTS `room` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `owner_id` BIGINT NOT NULL,
    `title` VARCHAR(128) NOT NULL DEFAULT '',
    `cover` VARCHAR(256) NOT NULL DEFAULT '',
    `category` VARCHAR(64) NOT NULL DEFAULT '',
    `tags` VARCHAR(512) NOT NULL DEFAULT '[]',
    `status` TINYINT NOT NULL DEFAULT 2 COMMENT '0关闭 1直播中 2未开播',
    `online_count` BIGINT NOT NULL DEFAULT 0,
    `total_viewers` BIGINT NOT NULL DEFAULT 0,
    `started_at` DATETIME NULL,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_owner` (`owner_id`),
    INDEX `idx_category` (`category`),
    INDEX `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 插入测试房间
INSERT INTO `room` (`owner_id`, `title`, `cover`, `category`, `tags`, `status`) VALUES
(1, '游戏直播-王者荣耀', 'https://picsum.photos/400/300?random=1', '游戏', '["王者荣耀","手游"]', 1),
(1, '聊天互动', 'https://picsum.photos/400/300?random=2', '聊天', '["聊天","互动"]', 2),
(2, '音乐分享', 'https://picsum.photos/400/300?random=3', '音乐', '["音乐","分享"]', 2);

-- ========== 流媒体服务 ==========
USE see_u_live;

CREATE TABLE IF NOT EXISTS `stream` (
    `room_id` BIGINT PRIMARY KEY,
    `stream_key` VARCHAR(64) NOT NULL,
    `is_active` TINYINT NOT NULL DEFAULT 0,
    `start_time` DATETIME NULL,
    `bitrate` BIGINT NOT NULL DEFAULT 0,
    `resolution` VARCHAR(32) NOT NULL DEFAULT '',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE INDEX `uk_stream_key` (`stream_key`),
    INDEX `idx_active` (`is_active`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ========== 钱包服务 ==========
USE see_u_wallet;

CREATE TABLE IF NOT EXISTS `account` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `user_id` BIGINT UNIQUE NOT NULL,
    `balance` BIGINT NOT NULL DEFAULT 0 COMMENT '可用余额(分)',
    `frozen` BIGINT NOT NULL DEFAULT 0 COMMENT '冻结金额(分)',
    `total_income` BIGINT NOT NULL DEFAULT 0,
    `total_expense` BIGINT NOT NULL DEFAULT 0,
    `version` BIGINT NOT NULL DEFAULT 0,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ledger` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `request_id` VARCHAR(64) UNIQUE NOT NULL,
    `user_id` BIGINT NOT NULL,
    `type` TINYINT NOT NULL COMMENT '1扣款 2充值 3转入 4转出',
    `amount` BIGINT NOT NULL,
    `balance_before` BIGINT NOT NULL,
    `balance_after` BIGINT NOT NULL,
    `biz_type` VARCHAR(32) NOT NULL,
    `biz_id` VARCHAR(64) NOT NULL DEFAULT '',
    `description` VARCHAR(256) NOT NULL DEFAULT '',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_user_time` (`user_id`, `created_at`),
    INDEX `idx_request_id` (`request_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 初始化用户账户(每个用户100元)
INSERT INTO `account` (`user_id`, `balance`) VALUES
(1, 10000),
(2, 10000),
(3, 10000);

-- ========== 礼物服务 ==========
USE see_u_gift;

CREATE TABLE IF NOT EXISTS `gift` (
    `gift_id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `name` VARCHAR(64) NOT NULL,
    `icon` VARCHAR(256) NOT NULL DEFAULT '',
    `animation` VARCHAR(256) NOT NULL DEFAULT '',
    `price` BIGINT NOT NULL DEFAULT 0 COMMENT '价格(分)',
    `type` TINYINT NOT NULL DEFAULT 1 COMMENT '1普通 2连击 3全屏',
    `sort` INT NOT NULL DEFAULT 0,
    `enabled` TINYINT NOT NULL DEFAULT 1,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_enabled` (`enabled`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `gift_record` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `order_id` VARCHAR(64) UNIQUE NOT NULL,
    `user_id` BIGINT NOT NULL,
    `room_id` BIGINT NOT NULL,
    `to_user_id` BIGINT NOT NULL,
    `gift_id` BIGINT NOT NULL,
    `gift_name` VARCHAR(64) NOT NULL,
    `count` INT NOT NULL DEFAULT 1,
    `total_price` BIGINT NOT NULL DEFAULT 0,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_user` (`user_id`),
    INDEX `idx_room` (`room_id`),
    INDEX `idx_to_user` (`to_user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 插入礼物数据
INSERT INTO `gift` (`name`, `icon`, `price`, `type`, `sort`) VALUES
('鲜花', '🌹', 10, 1, 1),
('棒棒糖', '🍭', 50, 1, 2),
('啤酒', '🍺', 100, 1, 3),
('么么哒', '💋', 520, 2, 4),
('火箭', '🚀', 1000, 3, 5),
('跑车', '🚗', 5000, 3, 6),
('飞机', '✈️', 10000, 3, 7),
('游艇', '🛥️', 50000, 3, 8),
('城堡', '🏰', 100000, 3, 9);

-- ========== 即时通讯服务 ==========
USE see_u_im;

CREATE TABLE IF NOT EXISTS `message` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `conversation_id` BIGINT NOT NULL,
    `from_user_id` BIGINT NOT NULL,
    `to_user_id` BIGINT NOT NULL,
    `type` TINYINT NOT NULL DEFAULT 1 COMMENT '1文字 2图片 3礼物通知',
    `content` VARCHAR(1024) NOT NULL DEFAULT '',
    `is_read` TINYINT NOT NULL DEFAULT 0,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_conv` (`conversation_id`),
    INDEX `idx_from` (`from_user_id`),
    INDEX `idx_to` (`to_user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `conversation` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `user_id` BIGINT NOT NULL,
    `other_user_id` BIGINT NOT NULL,
    `last_message` VARCHAR(256) NOT NULL DEFAULT '',
    `unread_count` BIGINT NOT NULL DEFAULT 0,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE INDEX `uk_user_other` (`user_id`, `other_user_id`),
    INDEX `idx_other_user` (`other_user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `notification` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `user_id` BIGINT NOT NULL,
    `type` TINYINT NOT NULL DEFAULT 1 COMMENT '1系统 2开播提醒 3礼物',
    `title` VARCHAR(128) NOT NULL DEFAULT '',
    `content` VARCHAR(512) NOT NULL DEFAULT '',
    `is_read` TINYINT NOT NULL DEFAULT 0,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 插入测试通知
INSERT INTO `notification` (`user_id`, `type`, `title`, `content`) VALUES
(2, 2, '开播提醒', '你关注的主播"主播小王"开播了'),
(3, 2, '开播提醒', '你关注的主播"主播小王"开播了'),
(1, 1, '系统通知', '欢迎来到SeeU直播平台！');
