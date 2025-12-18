-- 启用UUID扩展
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- 创建 users 表
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    uuid UUID DEFAULT gen_random_uuid() UNIQUE NOT NULL,
    username VARCHAR(50) UNIQUE NOT NULL,
    nickname VARCHAR(100),
    phone VARCHAR(20),
    email VARCHAR(100) UNIQUE,
    password VARCHAR(255) NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 创建更新时间触发器函数
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- 为 users 表创建更新时间触发器
CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- 插入默认管理员用户（密码为明文 "admin123" 的 bcrypt 哈希）
INSERT INTO users (username, nickname, phone, email, password, is_active)
SELECT 'admin', 'Administrator', '13800138000', 'admin@example.com', '$2a$10$0nKFedmJ4DTzLz90CmXAYe1U.CigCL.Nrz.C3DYvEXsIlfyN4/9WS', true
WHERE NOT EXISTS (SELECT 1 FROM users WHERE username = 'admin');