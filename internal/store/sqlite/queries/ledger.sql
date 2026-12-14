-- name: InsertLedgerEntry :exec
INSERT INTO ledger_entries (
    id, store_id, customer_id, kind, direction, amount_paise,
    reverses_entry_id, note, created_at, created_by, device_id, payment_method
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListLedgerEntries :many
SELECT e.id, e.store_id, e.customer_id, e.kind, e.direction, e.amount_paise,
       e.reverses_entry_id, e.note, e.created_at, e.created_by, e.device_id, e.payment_method,
       s.seq AS synced_seq
FROM ledger_entries e
LEFT JOIN ledger_entry_sync s ON s.entry_id = e.id
WHERE e.store_id = ? AND e.customer_id = ?
ORDER BY e.rowid;

-- name: CustomerBalance :one
SELECT CAST(COALESCE(SUM(direction * amount_paise), 0) AS INTEGER) AS balance
FROM ledger_entries
WHERE store_id = ? AND customer_id = ?;

-- name: InsertOutbox :exec
INSERT INTO outbox (id, entity, entity_id, op, payload, created_at)
VALUES (?, ?, ?, ?, ?, ?);

-- name: CountPendingOutbox :one
SELECT COUNT(*) FROM outbox WHERE sent_at IS NULL;
