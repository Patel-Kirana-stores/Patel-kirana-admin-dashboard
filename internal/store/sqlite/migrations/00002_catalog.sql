-- +goose Up
-- M1: products, price history, lookups, and this laptop's identity.

-- Who this laptop is, until it registers with the cloud (M3). The first
-- start creates the store, an owner and a device ID; IDs are UUIDv7 made
-- here, and the server adopts them at registration.
CREATE TABLE local_identity (
    id         INTEGER PRIMARY KEY CHECK (id = 1),
    store_id   TEXT NOT NULL REFERENCES stores (id),
    device_id  TEXT NOT NULL CHECK (length(device_id) = 36),
    created_at TEXT NOT NULL
);

-- Settings that belong to this laptop only.
CREATE TABLE local_settings (
    id         INTEGER PRIMARY KEY CHECK (id = 1),
    stale_days INTEGER NOT NULL DEFAULT 30 CHECK (stale_days BETWEEN 1 AND 365)
);

INSERT INTO local_settings (id) VALUES (1);

-- Products are edited in place (last write wins when synced); every price
-- change is also kept in price_changes. A price is never zero: unknown MRP
-- and purchase prices are NULL. Selling above MRP is illegal in India.
CREATE TABLE products (
    id               TEXT PRIMARY KEY CHECK (length(id) = 36),
    store_id         TEXT NOT NULL REFERENCES stores (id),
    name             TEXT NOT NULL CHECK (length(trim(name)) BETWEEN 1 AND 80),
    brand            TEXT NOT NULL DEFAULT '' CHECK (length(brand) <= 40),
    size             TEXT NOT NULL DEFAULT '' CHECK (length(size) <= 20),
    category         TEXT NOT NULL DEFAULT '' CHECK (length(category) <= 40),
    supplier         TEXT NOT NULL DEFAULT '' CHECK (length(supplier) <= 60),
    aliases          TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(aliases) AND json_type(aliases) = 'array'),
    selling_paise    INTEGER NOT NULL CHECK (selling_paise BETWEEN 1 AND 100000000),
    mrp_paise        INTEGER CHECK (mrp_paise IS NULL OR (mrp_paise BETWEEN 1 AND 100000000 AND mrp_paise >= selling_paise)),
    purchase_paise   INTEGER CHECK (purchase_paise IS NULL OR purchase_paise BETWEEN 1 AND 100000000),
    active           INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0, 1)),
    price_checked_at TEXT NOT NULL,
    created_at       TEXT NOT NULL,
    updated_at       TEXT NOT NULL,
    updated_by       TEXT NOT NULL REFERENCES people (id)
);

CREATE INDEX products_by_store ON products (store_id);

-- Price history. Append-only like the khata: never updated or deleted.
CREATE TABLE price_changes (
    id                TEXT PRIMARY KEY CHECK (length(id) = 36),
    store_id          TEXT NOT NULL REFERENCES stores (id),
    product_id        TEXT NOT NULL REFERENCES products (id),
    old_selling_paise INTEGER CHECK (old_selling_paise IS NULL OR old_selling_paise BETWEEN 1 AND 100000000),
    new_selling_paise INTEGER NOT NULL CHECK (new_selling_paise BETWEEN 1 AND 100000000),
    old_mrp_paise     INTEGER CHECK (old_mrp_paise IS NULL OR old_mrp_paise BETWEEN 1 AND 100000000),
    new_mrp_paise     INTEGER CHECK (new_mrp_paise IS NULL OR new_mrp_paise BETWEEN 1 AND 100000000),
    source            TEXT NOT NULL CHECK (source IN ('manual', 'import', 'invoice')),
    changed_by        TEXT NOT NULL REFERENCES people (id),
    changed_at        TEXT NOT NULL
);

CREATE INDEX price_changes_by_product ON price_changes (store_id, product_id, changed_at);

-- +goose StatementBegin
CREATE TRIGGER price_changes_no_update BEFORE UPDATE ON price_changes
BEGIN
    SELECT RAISE(ABORT, 'price_changes is append-only');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER price_changes_no_delete BEFORE DELETE ON price_changes
BEGIN
    SELECT RAISE(ABORT, 'price_changes is append-only');
END;
-- +goose StatementEnd

-- How often each product was looked up on this laptop, for "most searched"
-- (DESIGN.md §6.2). Local only: never synced.
CREATE TABLE product_lookups (
    product_id     TEXT PRIMARY KEY REFERENCES products (id),
    lookups        INTEGER NOT NULL CHECK (lookups > 0),
    last_lookup_at TEXT NOT NULL
);

-- +goose Down
-- Forward-only (AGENTS.md §7.3): no down migration.
SELECT 'down migrations are not supported';
