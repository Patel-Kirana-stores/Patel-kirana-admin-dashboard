-- +goose Up
-- WhatsApp messages are opened in the owner's own WhatsApp from a wa.me link
-- (PRD F7). This laptop remembers which message was opened when, so the
-- screen can show "sent on WhatsApp" and when a reminder last went out. The
-- message text and phone number are not stored. Local only: never synced.
CREATE TABLE whatsapp_opened (
    id          TEXT PRIMARY KEY CHECK (length(id) = 36),
    customer_id TEXT NOT NULL REFERENCES customers (id),
    entry_id    TEXT REFERENCES ledger_entries (id),
    kind        TEXT NOT NULL CHECK (kind IN ('udhaar', 'received', 'opening', 'reversal', 'reminder')),
    lang        TEXT NOT NULL CHECK (lang IN ('en', 'mr')),
    opened_at   TEXT NOT NULL,
    CHECK ((kind = 'reminder') = (entry_id IS NULL))
);

CREATE INDEX whatsapp_opened_customer ON whatsapp_opened (customer_id, opened_at);

-- The language the last message was written in, offered first next time.
ALTER TABLE local_settings ADD COLUMN message_lang TEXT NOT NULL DEFAULT 'mr'
    CHECK (message_lang IN ('en', 'mr'));

-- +goose Down
-- Forward-only (AGENTS.md §7.3): no down migration.
SELECT 'down migrations are not supported';
