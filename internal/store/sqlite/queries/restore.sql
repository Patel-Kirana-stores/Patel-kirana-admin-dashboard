-- name: ShopCounts :one
SELECT
    (SELECT count(*) FROM local_identity) AS identities,
    (SELECT count(*) FROM people) AS people,
    (SELECT count(*) FROM customers) AS customers,
    (SELECT count(*) FROM categories) AS categories,
    (SELECT count(*) FROM products) AS products,
    (SELECT count(*) FROM price_changes) AS price_changes,
    (SELECT count(*) FROM ledger_entries) AS entries,
    (SELECT count(*) FROM ledger_entry_sync) AS synced_entries,
    (SELECT count(*) FROM outbox) AS outbox,
    (SELECT count(*) FROM owner_login) AS logins,
    CAST((SELECT COALESCE(sum(direction * amount_paise), 0) FROM ledger_entries) AS INTEGER) AS balance,
    (SELECT last_pulled_seq FROM sync_state WHERE id = 1) AS last_pulled_seq;

-- name: SetPulledSeq :exec
UPDATE sync_state SET last_pulled_seq = ? WHERE id = 1;
