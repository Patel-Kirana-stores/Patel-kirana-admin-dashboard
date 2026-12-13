-- name: InsertWhatsAppOpened :exec
INSERT INTO whatsapp_opened (id, customer_id, entry_id, kind, lang, opened_at) VALUES (?, ?, ?, ?, ?, ?);

-- name: SetMessageLang :exec
UPDATE local_settings SET message_lang = ? WHERE id = 1;

-- name: GetMessageLang :one
SELECT message_lang FROM local_settings WHERE id = 1;

-- name: ListMessagedEntries :many
SELECT DISTINCT entry_id FROM whatsapp_opened
WHERE customer_id = ? AND entry_id IS NOT NULL;

-- name: ListLastReminders :many
SELECT customer_id, CAST(max(opened_at) AS TEXT) AS last_at FROM whatsapp_opened
WHERE kind = 'reminder'
GROUP BY customer_id;
