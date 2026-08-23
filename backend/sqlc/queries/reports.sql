-- name: CreateReport :one
INSERT INTO reports (type, title, description, category, color, location, occurred_at)
VALUES (
    sqlc.arg(type),
    sqlc.arg(title),
    sqlc.narg(description),
    sqlc.arg(category),
    sqlc.narg(color),
    sqlc.arg(location),
    sqlc.arg(occurred_at)
)
RETURNING id, type, title, description, category, color, location, occurred_at, created_at;

-- name: ListReports :many
SELECT id, type, title, description, category, color, location, occurred_at, created_at
FROM reports
WHERE deleted_at IS NULL
ORDER BY occurred_at DESC;

-- name: ListReportsByType :many
SELECT id, type, title, description, category, color, location, occurred_at, created_at
FROM reports
WHERE deleted_at IS NULL
  AND type = sqlc.arg(type)
ORDER BY occurred_at DESC;

-- name: GetReportByID :one
SELECT id, type, title, description, category, color, location, occurred_at, created_at
FROM reports
WHERE id = sqlc.arg(id)
  AND deleted_at IS NULL;

-- name: GetCandidates :many
SELECT
    r.id,
    r.type,
    r.title,
    r.description,
    r.category,
    r.color,
    r.location,
    r.occurred_at,
    r.created_at,
    similarity(lower(r.title), lower(sqlc.arg(source_title)))::float8 AS title_sim,
    similarity(
        lower(r.title || ' ' || COALESCE(r.description, '')),
        lower(sqlc.arg(source_text))
    )::float8 AS text_sim
FROM reports r
WHERE r.type       = sqlc.arg(type)
  AND r.deleted_at IS NULL
  AND r.occurred_at BETWEEN sqlc.arg(window_start) AND sqlc.arg(window_end)
ORDER BY text_sim DESC;

-- name: CountReports :one
SELECT COUNT(*) FROM reports;
