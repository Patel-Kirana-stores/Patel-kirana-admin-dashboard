-- +goose Up
-- How each payment was received. Entries are append-only, so payments saved
-- before this stay without a method ('').
ALTER TABLE ledger_entries ADD COLUMN payment_method TEXT NOT NULL DEFAULT ''
    CHECK (payment_method IN ('', 'cash', 'upi') AND (payment_method = '' OR kind = 'received'));

-- +goose Down
-- Forward-only (AGENTS.md §7.3): no down migration.
SELECT 'down migrations are not supported';
