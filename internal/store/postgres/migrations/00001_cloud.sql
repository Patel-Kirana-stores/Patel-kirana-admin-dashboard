-- +goose Up
-- The cloud copy of the shop (AGENTS.md §4 rule 5, ADR 0010). The laptop
-- pushes its outbox here directly; there is no server in between.
--
-- Everything lives in schema pks, which Supabase's REST and GraphQL APIs do
-- not expose, and every table has Row Level Security with no policies, so
-- the anon and authenticated keys can read nothing even if the schema is
-- exposed one day. Only the database login the laptop uses can write.

CREATE TABLE pks.stores (
    id         uuid PRIMARY KEY,
    name       text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE pks.devices (
    id            uuid PRIMARY KEY,
    store_id      uuid NOT NULL REFERENCES pks.stores (id),
    name          text NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    first_seen_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE pks.people (
    id          uuid PRIMARY KEY,
    store_id    uuid NOT NULL REFERENCES pks.stores (id),
    name        text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    role        text NOT NULL CHECK (role IN ('owner', 'helper')),
    active      boolean NOT NULL,
    created_at  timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL,
    device_id   uuid NOT NULL,
    received_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE pks.customers (
    id                 uuid PRIMARY KEY,
    store_id           uuid NOT NULL REFERENCES pks.stores (id),
    name               text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    phone              text NOT NULL CHECK (length(phone) <= 20),
    note               text NOT NULL CHECK (length(note) <= 200),
    credit_limit_paise bigint CHECK (credit_limit_paise IS NULL OR credit_limit_paise > 0),
    active             boolean NOT NULL,
    created_at         timestamptz NOT NULL,
    updated_at         timestamptz NOT NULL,
    updated_by         uuid NOT NULL,
    device_id          uuid NOT NULL,
    received_at        timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX customers_by_store ON pks.customers (store_id, name);

CREATE TABLE pks.categories (
    id          uuid PRIMARY KEY,
    store_id    uuid NOT NULL REFERENCES pks.stores (id),
    parent_id   uuid REFERENCES pks.categories (id),
    name        text NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    name_mr     text NOT NULL CHECK (length(name_mr) <= 60),
    active      boolean NOT NULL,
    created_at  timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL,
    updated_by  uuid NOT NULL,
    device_id   uuid NOT NULL,
    received_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE pks.products (
    id               uuid PRIMARY KEY,
    store_id         uuid NOT NULL REFERENCES pks.stores (id),
    name             text NOT NULL CHECK (length(name) BETWEEN 1 AND 80),
    name_mr          text NOT NULL CHECK (length(name_mr) <= 80),
    brand            text NOT NULL CHECK (length(brand) <= 40),
    size             text NOT NULL CHECK (length(size) <= 20),
    category         text NOT NULL CHECK (length(category) <= 40),
    supplier         text NOT NULL CHECK (length(supplier) <= 60),
    aliases          text[] NOT NULL,
    selling_paise    bigint NOT NULL CHECK (selling_paise > 0),
    mrp_paise        bigint CHECK (mrp_paise IS NULL OR mrp_paise > 0),
    purchase_paise   bigint CHECK (purchase_paise IS NULL OR purchase_paise > 0),
    active           boolean NOT NULL,
    price_checked_at timestamptz NOT NULL,
    created_at       timestamptz NOT NULL,
    updated_at       timestamptz NOT NULL,
    updated_by       uuid NOT NULL,
    device_id        uuid NOT NULL,
    received_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX products_by_store ON pks.products (store_id, name);

-- Append-only price history (AGENTS.md §7.2).
CREATE TABLE pks.price_changes (
    id                uuid PRIMARY KEY,
    store_id          uuid NOT NULL REFERENCES pks.stores (id),
    product_id        uuid NOT NULL REFERENCES pks.products (id),
    old_selling_paise bigint,
    new_selling_paise bigint NOT NULL CHECK (new_selling_paise > 0),
    old_mrp_paise     bigint,
    new_mrp_paise     bigint,
    source            text NOT NULL CHECK (source IN ('manual', 'import', 'invoice')),
    changed_by        uuid NOT NULL,
    changed_at        timestamptz NOT NULL,
    received_at       timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX price_changes_by_product ON pks.price_changes (product_id, changed_at);

CREATE SEQUENCE pks.ledger_seq;

-- The khata (AGENTS.md §7.1): append-only, enforced by the triggers below.
CREATE TABLE pks.ledger_entries (
    id                uuid PRIMARY KEY,
    store_id          uuid NOT NULL REFERENCES pks.stores (id),
    customer_id       uuid NOT NULL REFERENCES pks.customers (id),
    kind              text NOT NULL CHECK (kind IN ('udhaar', 'received', 'opening', 'reversal')),
    payment_method    text NOT NULL CHECK (payment_method IN ('', 'cash', 'upi')),
    direction         smallint NOT NULL CHECK (direction IN (-1, 1)),
    amount_paise      bigint NOT NULL CHECK (amount_paise > 0 AND amount_paise <= 100000000),
    reverses_entry_id uuid UNIQUE REFERENCES pks.ledger_entries (id),
    note              text NOT NULL CHECK (length(note) <= 200),
    created_at        timestamptz NOT NULL,
    created_by        uuid NOT NULL,
    device_id         uuid NOT NULL,
    received_at       timestamptz NOT NULL DEFAULT now(),
    seq               bigint NOT NULL UNIQUE DEFAULT nextval('pks.ledger_seq'),
    CHECK ((kind = 'reversal') = (reverses_entry_id IS NOT NULL))
);

CREATE INDEX ledger_by_customer ON pks.ledger_entries (store_id, customer_id, created_at);

-- +goose StatementBegin
CREATE FUNCTION pks.append_only() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION '% is append-only', TG_TABLE_NAME;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER ledger_entries_append_only BEFORE UPDATE OR DELETE ON pks.ledger_entries
    FOR EACH ROW EXECUTE FUNCTION pks.append_only();
CREATE TRIGGER ledger_entries_no_truncate BEFORE TRUNCATE ON pks.ledger_entries
    FOR EACH STATEMENT EXECUTE FUNCTION pks.append_only();
CREATE TRIGGER price_changes_append_only BEFORE UPDATE OR DELETE ON pks.price_changes
    FOR EACH ROW EXECUTE FUNCTION pks.append_only();

-- Balances as the owner would read them in the Supabase table editor.
CREATE VIEW pks.customer_balances WITH (security_invoker = true) AS
SELECT c.store_id, c.id AS customer_id, c.name, c.phone,
       COALESCE(SUM(e.direction * e.amount_paise), 0) AS balance_paise,
       COUNT(e.id) AS entries
FROM pks.customers c
LEFT JOIN pks.ledger_entries e ON e.customer_id = c.id
GROUP BY c.store_id, c.id, c.name, c.phone;

ALTER TABLE pks.stores ENABLE ROW LEVEL SECURITY;
ALTER TABLE pks.devices ENABLE ROW LEVEL SECURITY;
ALTER TABLE pks.people ENABLE ROW LEVEL SECURITY;
ALTER TABLE pks.customers ENABLE ROW LEVEL SECURITY;
ALTER TABLE pks.categories ENABLE ROW LEVEL SECURITY;
ALTER TABLE pks.products ENABLE ROW LEVEL SECURITY;
ALTER TABLE pks.price_changes ENABLE ROW LEVEL SECURITY;
ALTER TABLE pks.ledger_entries ENABLE ROW LEVEL SECURITY;

-- Supabase's API roles get nothing here. They don't exist in a plain
-- Postgres (tests), so look before revoking.
-- +goose StatementBegin
DO $$
DECLARE r text;
BEGIN
    FOREACH r IN ARRAY ARRAY['anon', 'authenticated'] LOOP
        IF EXISTS (SELECT FROM pg_roles WHERE rolname = r) THEN
            EXECUTE format('REVOKE ALL ON SCHEMA pks FROM %I', r);
            EXECUTE format('REVOKE ALL ON ALL TABLES IN SCHEMA pks FROM %I', r);
        END IF;
    END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- Forward-only (AGENTS.md §7.3): no down migration.
SELECT 'down migrations are not supported';
