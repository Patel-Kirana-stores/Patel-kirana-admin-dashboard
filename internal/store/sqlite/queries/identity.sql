-- name: GetIdentity :one
SELECT store_id, device_id FROM local_identity WHERE id = 1;

-- name: InsertIdentity :exec
INSERT INTO local_identity (id, store_id, device_id, created_at) VALUES (1, ?, ?, ?);

-- name: FirstOwner :one
SELECT id, name FROM people
WHERE store_id = ? AND role = 'owner' AND active = 1
ORDER BY created_at, id
LIMIT 1;

-- name: ListPeople :many
SELECT id, name FROM people WHERE store_id = ? ORDER BY created_at, id;
