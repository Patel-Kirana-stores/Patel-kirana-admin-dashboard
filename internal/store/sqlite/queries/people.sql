-- name: GetOwner :one
SELECT id, name, role, active, created_at, updated_at
FROM people
WHERE store_id = ? AND role = 'owner' AND active = 1
ORDER BY created_at, id
LIMIT 1;

-- name: UpdatePerson :exec
UPDATE people SET name = ?, role = ?, active = ?, updated_at = ?
WHERE id = ? AND store_id = ?;

-- name: GetOwnerLogin :one
SELECT person_id, login, email, password_hash, recovery_hash, recovery_at, created_at, updated_at FROM owner_login WHERE id = 1;

-- name: SaveOwnerLogin :exec
INSERT INTO owner_login (id, person_id, login, email, password_hash, recovery_hash, recovery_at, created_at, updated_at)
VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (id) DO UPDATE SET
    person_id = excluded.person_id, login = excluded.login, email = excluded.email,
    password_hash = excluded.password_hash, recovery_hash = excluded.recovery_hash,
    recovery_at = excluded.recovery_at, updated_at = excluded.updated_at;

-- name: GetOwnerSession :one
SELECT person_id, started_at, last_used_at FROM owner_session WHERE id = 1;

-- name: SaveOwnerSession :exec
INSERT INTO owner_session (id, person_id, started_at, last_used_at) VALUES (1, ?, ?, ?)
ON CONFLICT (id) DO UPDATE SET
    person_id = excluded.person_id, started_at = excluded.started_at, last_used_at = excluded.last_used_at;

-- name: ClearOwnerSession :exec
DELETE FROM owner_session WHERE id = 1;

-- name: GetFailures :one
SELECT failures, locked_until FROM pin_failures WHERE person_id = ?;

-- name: SetFailures :exec
INSERT INTO pin_failures (person_id, failures, locked_until) VALUES (?, ?, ?)
ON CONFLICT (person_id) DO UPDATE SET failures = excluded.failures, locked_until = excluded.locked_until;

-- name: ClearFailures :exec
DELETE FROM pin_failures WHERE person_id = ?;

-- name: InsertAudit :exec
INSERT INTO audit_log (id, store_id, at, person_id, event, detail) VALUES (?, ?, ?, ?, ?, ?);

-- name: ListAudit :many
SELECT id, at, person_id, event, detail FROM audit_log
WHERE store_id = ?
ORDER BY at DESC, id DESC
LIMIT ?;
