-- +goose Up
-- One owner signs in with a login ID and password (ADR 0007). PINs, helpers
-- and auto-lock are gone; people.pin_hash and local_settings.auto_lock_minutes
-- stay unused until a later release drops them (AGENTS.md §7.3).

-- The owner's sign-in. Local only: the password hash never leaves this laptop.
CREATE TABLE owner_login (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    person_id     TEXT NOT NULL REFERENCES people (id),
    login         TEXT NOT NULL CHECK (length(login) BETWEEN 3 AND 40 AND login = lower(login)),
    email         TEXT NOT NULL DEFAULT '' CHECK (length(email) <= 254),
    password_hash BLOB NOT NULL CHECK (length(password_hash) > 0),
    created_at    TEXT NOT NULL,
    updated_at    TEXT NOT NULL
);

-- The signed-in session, kept across restarts: at most 15 days from sign-in
-- and 7 days without use (PRD F5).
CREATE TABLE owner_session (
    id           INTEGER PRIMARY KEY CHECK (id = 1),
    person_id    TEXT NOT NULL REFERENCES people (id),
    started_at   TEXT NOT NULL,
    last_used_at TEXT NOT NULL
);

-- +goose Down
-- Forward-only (AGENTS.md §7.3): no down migration.
SELECT 'down migrations are not supported';
