-- name: CreateServerType :one
INSERT INTO server_types (name, hourly_rate)
VALUES ($1, $2)
RETURNING *;

-- name: GetServerTypeByID :one
SELECT * FROM server_types WHERE id = $1;

-- name: GetServerTypeByName :one
SELECT * FROM server_types WHERE name = $1;

-- name: ListServerTypes :many
SELECT * FROM server_types ORDER BY id;

-- name: CreateServer :one
INSERT INTO servers (name, region, type_id, status)
VALUES ($1, $2, $3, 'pending')
RETURNING *;

-- name: GetServerByID :one
SELECT * FROM servers WHERE id = $1;

-- name: ListServer :many
SELECT * FROM servers ORDER BY id;


-- name: GetStoppedServer30Mins :many
SELECT id FROM servers where status = 'stopped' AND last_activity_time <= NOW() - INTERVAL '30 minutes' ORDER BY id;

-- name: ListActiveServers :many
SELECT * FROM servers where status = 'running' ORDER BY id;

-- name: UpdateServerStatus :one
UPDATE servers
SET status = $2, updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteServer :exec
DELETE FROM servers WHERE id = $1;

-- name: StartServer :one
UPDATE servers 
SET status = 'running',
    start_time = NOW(),
    updated_at = NOW()
WHERE id = $1 AND status IN ('pending', 'stopped')
RETURNING *;

-- name: StopServer :one
UPDATE servers 
SET total_active_seconds = total_active_seconds +
    EXTRACT(EPOCH FROM NOW() - start_time)::BIGINT,
    start_time = NULL,
    status = 'stopped',
    updated_at = NOW()
WHERE id = $1 AND status = 'running'
RETURNING *;

-- name: TerminateServer :one
UPDATE servers
SET status = 'terminated',
    updated_at = NOW()
WHERE id = $1 AND status != 'terminated'
RETURNING *;

-- name: BulkUpdateServers :execrows
UPDATE servers AS s
SET
    name = u.name,
    region = u.region,
    type_id = u.type_id,
    status = u.status,
    updated_at = NOW(),
    start_time = u.start_time,
    total_active_seconds = u.total_active_seconds,
    ip = u.ip
FROM (
    SELECT
        unnest($1::uuid[]) AS id,
        unnest($2::varchar[]) AS name,
        unnest($3::varchar[]) AS region,
        unnest($4::int[]) AS type_id,
        unnest($5::varchar[]) AS status,
        unnest($6::timestamptz[]) AS start_time,
        unnest($7::bigint[]) AS total_active_seconds,
        unnest($8::inet[]) AS ip
) AS u
WHERE s.id = u.id;

-- name: GetServerWithCost :one
SELECT 
    s.id,
    s.name,
    s.region,
    st.name AS type,
    s.status,
    s.created_at,
    s.updated_at,
    s.start_time,
    s.total_active_seconds,
    s.ip,
    (s.total_active_seconds + 
     CASE WHEN s.status = 'running' THEN EXTRACT(EPOCH FROM NOW() - s.start_time)::BIGINT ELSE 0 END
    ) AS current_uptime_seconds,
    CAST(((s.total_active_seconds + 
     CASE WHEN s.status = 'running' THEN EXTRACT(EPOCH FROM NOW() - s.start_time)::BIGINT ELSE 0 END
    ) * st.hourly_rate / 3600) AS FLOAT) AS total_cost
FROM servers s
JOIN server_types st ON s.type_id = st.id
WHERE s.id = $1;

-- name: UpdateServerState :exec
UPDATE servers
SET status = $2, start_time = CASE WHEN $2 = 'running' THEN NOW() ELSE NULL END,
    total_active_seconds = CASE 
        WHEN $2 = 'running' AND $1.status = 'running' THEN $1.total_active_seconds
        WHEN $2 = 'running' AND $1.status != 'running' THEN 0
        WHEN $2 IN ('stopped', 'terminated') AND $1.status = 'running' THEN 
            $1.total_active_seconds + EXTRACT(EPOCH FROM NOW() - $1.start_time)
        ELSE $1.total_active_seconds
    END,
    updated_at = NOW()
WHERE id = $1.id
RETURNING id, name, region, type_id, status, created_at, updated_at, start_time, total_active_seconds;

-- internal/db/sqlc/list_servers.sql
-- name: ListServers :many
-- param:1 region_filter string  Filter by region (optional)
-- param:2 status_filter string Filter by status (optional)
-- param:3 type_filter string  Filter by server type (optional)
-- param:4 limit int32        Number of items per page
-- param:5 offset int32        Offset for pagination

SELECT 
    s.id AS server_id,
    s.name AS server_name,
    s.region AS server_region,
    st.name AS server_type,
    s.status AS server_status,
    s.created_at AS server_created_at,
    s.updated_at AS server_updated_at,
    s.start_time AS server_start_time,
    s.total_active_seconds AS server_total_active_seconds,
    s.ip AS server_ip,
    (s.total_active_seconds + 
     CASE WHEN s.status = 'running' THEN EXTRACT(EPOCH FROM NOW() - s.start_time)::BIGINT ELSE 0 END
    ) AS server_current_uptime_seconds,
    CAST(((s.total_active_seconds + 
     CASE WHEN s.status = 'running' THEN EXTRACT(EPOCH FROM NOW() - s.start_time)::BIGINT ELSE 0 END
    ) * st.hourly_rate / 3600) AS FLOAT) AS server_total_cost
FROM servers s
JOIN server_types st ON s.type_id = st.id
WHERE 
    ($1::text IS NULL OR s.region = $1) AND  
    ($2::text IS NULL OR s.status = $2) AND  
    ($3::text IS NULL OR st.name = $3)      
ORDER BY s.created_at DESC
LIMIT $4 OFFSET $5;


-- name: LogServerEvent :one
INSERT INTO server_logs (server_id, event_type, details)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListServerLogs :many
SELECT * FROM server_logs WHERE server_id = $1 ORDER BY timestamp DESC;
