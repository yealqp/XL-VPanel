-- 创建数据库
CREATE DATABASE IF NOT EXISTS virtual_host_panel CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE virtual_host_panel;

-- 虚拟主机表
CREATE TABLE IF NOT EXISTS virtual_hosts (
    id INT AUTO_INCREMENT PRIMARY KEY,
    domain VARCHAR(255) NOT NULL UNIQUE,
    path VARCHAR(500) NOT NULL,
    php_version VARCHAR(10) DEFAULT '7.4',
    web_space_used DECIMAL(10,2) DEFAULT 0.00,
    web_space_limit DECIMAL(10,2) DEFAULT 300.00,  -- MB (300)
    db_space_used DECIMAL(10,2) DEFAULT 0.00,
    db_space_limit DECIMAL(10,2) DEFAULT 300.00,    -- MB (300)
    status ENUM('active', 'inactive') DEFAULT 'active',
    baota_site_id INT NULL,
    database_name VARCHAR(255) NULL,
    database_user VARCHAR(255) NULL,
    database_pass VARCHAR(255) NULL,
    ftp_user VARCHAR(255) NULL,
    ftp_pass VARCHAR(255) NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_domain (domain),
    INDEX idx_status (status),
    INDEX idx_deleted_at (deleted_at)
);

-- 配置表
CREATE TABLE IF NOT EXISTS configs (
    id INT AUTO_INCREMENT PRIMARY KEY,
    baota_url VARCHAR(500) DEFAULT '',
    baota_key VARCHAR(500) DEFAULT '',
    default_web_space_limit DECIMAL(10,2) DEFAULT 300.00,  -- MB (300)
    default_db_space_limit DECIMAL(10,2) DEFAULT 300.00,    -- MB (300)
    default_php_version VARCHAR(10) DEFAULT '7.4',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- 插入默认配置
INSERT INTO configs (default_web_space_limit, default_db_space_limit, default_php_version) 
VALUES (300.00, 300.00, '7.4') 
ON DUPLICATE KEY UPDATE id=id;

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    web_space_limit DECIMAL(10,2) DEFAULT 300.00,  -- MB (300)
    db_space_limit DECIMAL(10,2) DEFAULT 300.00,    -- MB (300)
    web_space_used DECIMAL(10,2) DEFAULT 0.00,       -- MB
    db_space_used DECIMAL(10,2) DEFAULT 0.00,        -- MB
    domain_limit INT DEFAULT 5,                      -- 域名数量限制，默认5个
    status ENUM('active', 'inactive') DEFAULT 'active',
    -- 宝塔相关信息
    baota_site_id INT NULL,
    domain VARCHAR(255) DEFAULT '',
    site_path VARCHAR(500) DEFAULT '',
    database_name VARCHAR(255) NULL,
    database_user VARCHAR(255) NULL,
    database_pass VARCHAR(255) NULL,
    database_host VARCHAR(255) DEFAULT '',
    ftp_user VARCHAR(255) NULL,
    ftp_pass VARCHAR(255) NULL,
    ftp_host VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_username (username),
    INDEX idx_status (status),
    INDEX idx_deleted_at (deleted_at)
);