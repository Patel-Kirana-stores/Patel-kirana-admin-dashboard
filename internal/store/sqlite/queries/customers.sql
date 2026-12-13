-- name: ListCustomers :many
SELECT id, name, phone, note, whatsapp_opt_in_at, credit_limit_paise, active, created_at, updated_at
FROM customers
WHERE store_id = ?
ORDER BY name, id;

-- name: UpsertCustomer :exec
INSERT INTO customers (id, store_id, name, phone, note, credit_limit_paise, active, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (id) DO UPDATE SET
    name = excluded.name,
    phone = excluded.phone,
    note = excluded.note,
    credit_limit_paise = excluded.credit_limit_paise,
    active = excluded.active,
    updated_at = excluded.updated_at
WHERE customers.store_id = excluded.store_id;

-- name: ListFlows :many
SELECT customer_id, kind, direction * amount_paise AS signed, created_at
FROM ledger_entries
WHERE store_id = ?
ORDER BY customer_id, rowid;

-- name: DayTotals :many
SELECT kind, payment_method, CAST(COALESCE(SUM(amount_paise), 0) AS INTEGER) AS total, COUNT(*) AS entries
FROM ledger_entries e
WHERE e.store_id = ? AND e.created_at >= ? AND e.created_at < ?
  AND e.kind IN ('udhaar', 'received')
  AND NOT EXISTS (SELECT 1 FROM ledger_entries r WHERE r.reverses_entry_id = e.id)
GROUP BY kind, payment_method;
