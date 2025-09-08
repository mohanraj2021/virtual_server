-- Enable UUID generation extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE server_types (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,
    hourly_rate DECIMAL(10, 2) NOT NULL
);

CREATE TABLE servers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    region VARCHAR(50) NOT NULL,
    type_id INT REFERENCES server_types(id) ON DELETE RESTRICT,
    status VARCHAR(20) NOT NULL CHECK (status IN ('pending', 'running', 'stopped', 'terminated')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    start_time TIMESTAMPTZ,
    total_active_seconds BIGINT NOT NULL DEFAULT 0,
    ip INET
);

CREATE TABLE server_logs (
    id SERIAL PRIMARY KEY,
    server_id UUID NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
    event_type VARCHAR(20) NOT NULL CHECK (event_type IN ('created', 'started', 'stopped', 'rebooted', 'terminated')),
    timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    details TEXT
);