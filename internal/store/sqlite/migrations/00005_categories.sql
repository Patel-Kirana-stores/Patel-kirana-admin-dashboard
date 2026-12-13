-- +goose Up
-- The owner's own categories and subcategories (ADR 0008), and Marathi
-- product names.

-- A deleted category stays, inactive, so the change can reach other
-- devices; products still pointing at it read as not sorted.
CREATE TABLE categories (
    id         TEXT PRIMARY KEY CHECK (length(id) = 36),
    store_id   TEXT NOT NULL REFERENCES stores (id),
    parent_id  TEXT REFERENCES categories (id),
    name       TEXT NOT NULL CHECK (length(trim(name)) BETWEEN 1 AND 40),
    name_mr    TEXT NOT NULL DEFAULT '' CHECK (length(name_mr) <= 40),
    active     INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0, 1)),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    updated_by TEXT NOT NULL REFERENCES people (id)
);

CREATE INDEX categories_by_store ON categories (store_id);

ALTER TABLE products ADD COLUMN name_mr TEXT NOT NULL DEFAULT '' CHECK (length(name_mr) <= 80);

-- The outbox must accept categories. SQLite cannot change a CHECK, so the
-- table is rebuilt with every queued change carried over.
CREATE TABLE outbox_new (
    id         TEXT PRIMARY KEY CHECK (length(id) = 36),
    entity     TEXT NOT NULL CHECK (entity IN ('ledger_entry', 'customer', 'product', 'person', 'category')),
    entity_id  TEXT NOT NULL CHECK (length(entity_id) = 36),
    op         TEXT NOT NULL CHECK (op IN ('insert', 'upsert')),
    payload    TEXT NOT NULL CHECK (json_valid(payload)),
    created_at TEXT NOT NULL,
    attempts   INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    last_error TEXT,
    sent_at    TEXT
);

-- rowid is the push order, so it is kept.
INSERT INTO outbox_new (rowid, id, entity, entity_id, op, payload, created_at, attempts, last_error, sent_at)
SELECT rowid, id, entity, entity_id, op, payload, created_at, attempts, last_error, sent_at
FROM outbox
ORDER BY rowid;

DROP TABLE outbox;

ALTER TABLE outbox_new RENAME TO outbox;

CREATE INDEX outbox_pending ON outbox (sent_at) WHERE sent_at IS NULL;

-- +goose Down
-- Forward-only (AGENTS.md §7.3): no down migration.
SELECT 'down migrations are not supported';
