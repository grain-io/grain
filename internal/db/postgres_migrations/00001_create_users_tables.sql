-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS roles (
    name VARCHAR(64) PRIMARY KEY,
    description TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_name VARCHAR(64) NOT NULL REFERENCES roles(name) ON DELETE CASCADE,
    permission VARCHAR(64) NOT NULL,
    PRIMARY KEY (role_name, permission)
);

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    full_name VARCHAR(255) NOT NULL DEFAULT '',
    role VARCHAR(64) NOT NULL REFERENCES roles(name) ON UPDATE CASCADE,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);

-- Seed default roles
INSERT INTO roles (name, description) VALUES
    ('admin', 'Полный доступ ко всем ресурсам системы'),
    ('manager', 'Управление приложениями, кампаниями и просмотр аналитики'),
    ('analyst', 'Просмотр аналитических отчетов и данных кампаний'),
    ('viewer', 'Базовый просмотр отчетов')
ON CONFLICT (name) DO NOTHING;

-- Seed default permissions
INSERT INTO role_permissions (role_name, permission) VALUES
    ('admin', '*'),
    ('manager', 'events:read'),
    ('manager', 'events:write'),
    ('manager', 'apps:manage'),
    ('manager', 'campaigns:read'),
    ('manager', 'campaigns:write'),
    ('manager', 'reports:read'),
    ('manager', 'users:read'),
    ('analyst', 'events:read'),
    ('analyst', 'campaigns:read'),
    ('analyst', 'reports:read'),
    ('viewer', 'reports:read')
ON CONFLICT (role_name, permission) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS role_permissions;
DROP TABLE IF EXISTS roles;
-- +goose StatementEnd
