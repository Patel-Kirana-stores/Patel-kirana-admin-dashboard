-- name: ListPeopleFull :many
SELECT id, name, role, pin_hash, active, created_at, updated_at
FROM people
WHERE store_id = ?
ORDER BY created_at, id;

-- name: UpdatePerson :exec
UPDATE people SET name = ?, role = ?, active = ?, updated_at = ?
WHERE id = ? AND store_id = ?;

-- name: SetPersonPIN :exec
UPDATE people SET pin_hash = ?, updated_at = ?
WHERE id = ? AND store_id = ?;

-- name: GetPinFailures :one
SELECT failures, locked_until FROM pin_failures WHERE person_id = ?;

-- name: SetPinFailures :exec
INSERT INTO pin_failures (person_id, failures, locked_until) VALUES (?, ?, ?)
ON CONFLICT (person_id) DO UPDATE SET failures = excluded.failures, locked_until = excluded.locked_until;

-- name: ClearPinFailures :exec
DELETE FROM pin_failures WHERE person_id = ?;

-- name: InsertAudit :exec
INSERT INTO audit_log (id, store_id, at, person_id, event, detail) VALUES (?, ?, ?, ?, ?, ?);

-- name: ListAudit :many
SELECT id, at, person_id, event, detail FROM audit_log
WHERE store_id = ?
ORDER BY at DESC, id DESC
LIMIT ?;

-- name: GetAutoLock :one
SELECT auto_lock_minutes FROM local_settings WHERE id = 1;

-- name: SetAutoLock :exec
UPDATE local_settings SET auto_lock_minutes = ? WHERE id = 1;
