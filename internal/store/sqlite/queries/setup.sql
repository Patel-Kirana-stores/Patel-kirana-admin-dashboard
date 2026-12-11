-- name: InsertStore :exec
INSERT INTO stores (id, name, created_at, updated_at) VALUES (?, ?, ?, ?);

-- name: InsertPerson :exec
INSERT INTO people (id, store_id, name, role, pin_hash, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: InsertCustomer :exec
INSERT INTO customers (id, store_id, name, phone, note, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?);
