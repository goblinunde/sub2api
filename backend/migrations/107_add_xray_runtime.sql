CREATE TABLE IF NOT EXISTS xray_subscriptions (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    url TEXT NOT NULL UNIQUE,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    user_agent VARCHAR(255) NOT NULL DEFAULT '',
    refresh_interval_minutes INT NOT NULL DEFAULT 60,
    last_sync_at TIMESTAMPTZ,
    last_sync_status VARCHAR(20) NOT NULL DEFAULT 'never',
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_xray_subscriptions_enabled
    ON xray_subscriptions (enabled);

CREATE INDEX IF NOT EXISTS idx_xray_subscriptions_last_sync_status
    ON xray_subscriptions (last_sync_status);

CREATE TABLE IF NOT EXISTS xray_nodes (
    id BIGSERIAL PRIMARY KEY,
    subscription_id BIGINT NOT NULL REFERENCES xray_subscriptions(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    protocol VARCHAR(20) NOT NULL,
    server VARCHAR(255) NOT NULL,
    server_port INT NOT NULL,
    raw_link TEXT NOT NULL,
    node_hash VARCHAR(64) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    tls_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    network VARCHAR(30) NOT NULL DEFAULT 'tcp',
    security_mode VARCHAR(30) NOT NULL DEFAULT 'none',
    metadata_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_xray_nodes_subscription_id
    ON xray_nodes (subscription_id);

CREATE INDEX IF NOT EXISTS idx_xray_nodes_protocol
    ON xray_nodes (protocol);

CREATE INDEX IF NOT EXISTS idx_xray_nodes_enabled
    ON xray_nodes (enabled);

CREATE UNIQUE INDEX IF NOT EXISTS idx_xray_nodes_subscription_hash
    ON xray_nodes (subscription_id, node_hash);

CREATE TABLE IF NOT EXISTS xray_instances (
    id BIGSERIAL PRIMARY KEY,
    node_id BIGINT NOT NULL REFERENCES xray_nodes(id) ON DELETE RESTRICT,
    name VARCHAR(100) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    listen_host VARCHAR(255) NOT NULL DEFAULT '127.0.0.1',
    listen_port INT NOT NULL,
    inbound_type VARCHAR(20) NOT NULL DEFAULT 'socks5',
    status VARCHAR(20) NOT NULL DEFAULT 'stopped',
    pid INT,
    config_path TEXT,
    log_path TEXT,
    last_started_at TIMESTAMPTZ,
    last_stopped_at TIMESTAMPTZ,
    last_error TEXT,
    auto_start BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_xray_instances_node_id
    ON xray_instances (node_id);

CREATE INDEX IF NOT EXISTS idx_xray_instances_status
    ON xray_instances (status);

CREATE INDEX IF NOT EXISTS idx_xray_instances_is_default
    ON xray_instances (is_default);

CREATE UNIQUE INDEX IF NOT EXISTS idx_xray_instances_listen_host_port
    ON xray_instances (listen_host, listen_port);

ALTER TABLE accounts
    ADD COLUMN IF NOT EXISTS xray_instance_id BIGINT;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'accounts_xray_instance_id_fkey'
    ) THEN
        ALTER TABLE accounts
            ADD CONSTRAINT accounts_xray_instance_id_fkey
            FOREIGN KEY (xray_instance_id)
            REFERENCES xray_instances(id)
            ON DELETE SET NULL;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_accounts_xray_instance_id
    ON accounts (xray_instance_id);
