-- +goose Up
-- Times are TEXT in UTC, fixed width ("2006-01-02T15:04:05.000000000Z"), so
-- they sort correctly as strings. IDs are UUIDv7 strings created on a device.

CREATE TABLE stores (
    id         TEXT PRIMARY KEY CHECK (length(id) = 36),
    name       TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE people (
    id         TEXT PRIMARY KEY CHECK (length(id) = 36),
    store_id   TEXT NOT NULL REFERENCES stores (id),
    name       TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    role       TEXT NOT NULL CHECK (role IN ('owner', 'helper')),
    pin_hash   BLOB,
    active     INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0, 1)),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE customers (
    id                 TEXT PRIMARY KEY CHECK (length(id) = 36),
    store_id           TEXT NOT NULL REFERENCES stores (id),
    name               TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    phone              TEXT NOT NULL DEFAULT '' CHECK (length(phone) <= 20),
    note               TEXT NOT NULL DEFAULT '' CHECK (length(note) <= 200),
    whatsapp_opt_in_at TEXT,
    credit_limit_paise INTEGER CHECK (credit_limit_paise IS NULL OR credit_limit_paise >= 0),
    active             INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0, 1)),
    created_at         TEXT NOT NULL,
    updated_at         TEXT NOT NULL
);

CREATE INDEX customers_by_store ON customers (store_id, name);

-- The khata. Append-only: the triggers below refuse UPDATE and DELETE, and
-- no sqlc query updates or deletes it (AGENTS.md §7.1).
CREATE TABLE ledger_entries (
    id                TEXT PRIMARY KEY CHECK (length(id) = 36),
    store_id          TEXT NOT NULL REFERENCES stores (id),
    customer_id       TEXT NOT NULL REFERENCES customers (id),
    kind              TEXT NOT NULL CHECK (kind IN ('udhaar', 'received', 'opening', 'reversal')),
    direction         INTEGER NOT NULL CHECK (direction IN (-1, 1)),
    amount_paise      INTEGER NOT NULL CHECK (amount_paise > 0 AND amount_paise <= 100000000),
    reverses_entry_id TEXT UNIQUE REFERENCES ledger_entries (id),
    note              TEXT NOT NULL DEFAULT '' CHECK (length(note) <= 200),
    created_at        TEXT NOT NULL,
    created_by        TEXT NOT NULL REFERENCES people (id),
    device_id         TEXT NOT NULL CHECK (length(device_id) = 36),
    CHECK ((kind = 'reversal') = (reverses_entry_id IS NOT NULL)),
    CHECK (kind <> 'udhaar' OR direction = 1),
    CHECK (kind <> 'received' OR direction = -1),
    CHECK (kind <> 'reversal' OR length(trim(note)) > 0)
);

-- rowid is the local append order; equal keys in this index stay in rowid order.
CREATE INDEX ledger_entries_by_customer ON ledger_entries (store_id, customer_id);

-- +goose StatementBegin
CREATE TRIGGER ledger_entries_no_update BEFORE UPDATE ON ledger_entries
BEGIN
    SELECT RAISE(ABORT, 'ledger_entries is append-only');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER ledger_entries_no_delete BEFORE DELETE ON ledger_entries
BEGIN
    SELECT RAISE(ABORT, 'ledger_entries is append-only');
END;
-- +goose StatementEnd

-- A reversal must mirror an earlier, non-reversal entry of the same store and
-- customer: same amount, opposite direction.
-- +goose StatementBegin
CREATE TRIGGER ledger_entries_reversal_mirrors BEFORE INSERT ON ledger_entries
WHEN NEW.kind = 'reversal'
BEGIN
    SELECT RAISE(ABORT, 'reversal does not mirror its entry')
    WHERE NOT EXISTS (
        SELECT 1 FROM ledger_entries t
        WHERE t.id = NEW.reverses_entry_id
          AND t.store_id = NEW.store_id
          AND t.customer_id = NEW.customer_id
          AND t.kind <> 'reversal'
          AND t.amount_paise = NEW.amount_paise
          AND t.direction = -NEW.direction
    );
END;
-- +goose StatementEnd

-- Server-assigned seq and receipt time, kept apart so ledger_entries rows
-- never change. A row here means "saved in the cloud". Insert-only too.
CREATE TABLE ledger_entry_sync (
    entry_id    TEXT PRIMARY KEY REFERENCES ledger_entries (id),
    seq         INTEGER NOT NULL UNIQUE CHECK (seq > 0),
    received_at TEXT NOT NULL
);

-- +goose StatementBegin
CREATE TRIGGER ledger_entry_sync_no_update BEFORE UPDATE ON ledger_entry_sync
BEGIN
    SELECT RAISE(ABORT, 'ledger_entry_sync is insert-only');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER ledger_entry_sync_no_delete BEFORE DELETE ON ledger_entry_sync
BEGIN
    SELECT RAISE(ABORT, 'ledger_entry_sync is insert-only');
END;
-- +goose StatementEnd

-- Changes waiting to reach the cloud, written in the same transaction as the
-- change itself (AGENTS.md §4 rule 3). rowid is the push order.
CREATE TABLE outbox (
    id         TEXT PRIMARY KEY CHECK (length(id) = 36),
    entity     TEXT NOT NULL CHECK (entity IN ('ledger_entry', 'customer', 'product', 'person')),
    entity_id  TEXT NOT NULL CHECK (length(entity_id) = 36),
    op         TEXT NOT NULL CHECK (op IN ('insert', 'upsert')),
    payload    TEXT NOT NULL CHECK (json_valid(payload)),
    created_at TEXT NOT NULL,
    attempts   INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    last_error TEXT,
    sent_at    TEXT
);

CREATE INDEX outbox_pending ON outbox (sent_at) WHERE sent_at IS NULL;

CREATE TABLE sync_state (
    id              INTEGER PRIMARY KEY CHECK (id = 1),
    last_pulled_seq INTEGER NOT NULL DEFAULT 0 CHECK (last_pulled_seq >= 0)
);

INSERT INTO sync_state (id, last_pulled_seq) VALUES (1, 0);

-- +goose Down
-- Forward-only (AGENTS.md §7.3): no down migration.
SELECT 'down migrations are not supported';
