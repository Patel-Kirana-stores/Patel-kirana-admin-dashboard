-- +goose Up
-- The owner's recovery key (ADR 0014): an argon2id hash like the password,
-- local only. Empty until one is made; a login from before has none.
ALTER TABLE owner_login ADD COLUMN recovery_hash BLOB;
ALTER TABLE owner_login ADD COLUMN recovery_at TEXT NOT NULL DEFAULT '';

-- +goose Down
-- Forward-only (AGENTS.md §7.3): no down migration.
SELECT 'down migrations are not supported';
