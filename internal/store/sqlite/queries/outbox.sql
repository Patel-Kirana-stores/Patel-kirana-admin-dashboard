-- name: ListPendingOutbox :many
-- Refused rows go last so they never hold up the rest.
SELECT id, entity, entity_id, op, payload FROM outbox
WHERE sent_at IS NULL
ORDER BY last_error IS NOT NULL, rowid
LIMIT ?;

-- name: MarkOutboxSent :exec
UPDATE outbox SET sent_at = ?, last_error = NULL, attempts = attempts + 1 WHERE id = ?;

-- name: MarkOutboxRefused :exec
UPDATE outbox SET last_error = ?, attempts = attempts + 1 WHERE id = ?;

-- name: InsertLedgerEntrySync :exec
INSERT INTO ledger_entry_sync (entry_id, seq, received_at) VALUES (?, ?, ?)
ON CONFLICT (entry_id) DO NOTHING;

-- name: CountRefusedOutbox :one
SELECT COUNT(*) FROM outbox WHERE sent_at IS NULL AND last_error IS NOT NULL;
