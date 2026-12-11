-- +goose Up
-- M2: khata customers, PIN unlock with lockout, auto-lock, and the audit log.

-- Dues and day totals scan entries by time; this keeps them off a full scan.
CREATE INDEX ledger_entries_by_time ON ledger_entries (store_id, created_at);

-- Active customers are found by phone to refuse a second customer with the
-- same number. Several inactive customers may share one.
CREATE INDEX customers_by_phone ON customers (store_id, phone) WHERE phone <> '' AND active = 1;

-- Failed PIN tries per person, kept on disk so restarting the app doesn't
-- reset the lockout (AGENTS.md §10). A success deletes the row.
CREATE TABLE pin_failures (
    person_id    TEXT PRIMARY KEY REFERENCES people (id),
    failures     INTEGER NOT NULL CHECK (failures > 0),
    locked_until TEXT
);

-- Security events: failed and locked PINs, PIN and people changes,
-- reversals and undos (AGENTS.md §10). Append-only like the khata.
CREATE TABLE audit_log (
    id        TEXT PRIMARY KEY CHECK (length(id) = 36),
    store_id  TEXT NOT NULL REFERENCES stores (id),
    at        TEXT NOT NULL,
    person_id TEXT REFERENCES people (id),
    event     TEXT NOT NULL CHECK (length(event) BETWEEN 1 AND 40),
    detail    TEXT NOT NULL DEFAULT '' CHECK (length(detail) <= 300)
);

CREATE INDEX audit_log_by_time ON audit_log (store_id, at);

-- +goose StatementBegin
CREATE TRIGGER audit_log_no_update BEFORE UPDATE ON audit_log
BEGIN
    SELECT RAISE(ABORT, 'audit_log is append-only');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER audit_log_no_delete BEFORE DELETE ON audit_log
BEGIN
    SELECT RAISE(ABORT, 'audit_log is append-only');
END;
-- +goose StatementEnd

-- Minutes of no use before the app locks itself (PRD F5, default 10).
ALTER TABLE local_settings ADD COLUMN auto_lock_minutes INTEGER NOT NULL DEFAULT 10
    CHECK (auto_lock_minutes BETWEEN 1 AND 120);

-- +goose Down
-- Forward-only (AGENTS.md §7.3): no down migration.
SELECT 'down migrations are not supported';
