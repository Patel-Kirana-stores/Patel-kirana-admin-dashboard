-- name: UpsertProduct :execrows
INSERT INTO products (
    id, store_id, name, brand, size, category, supplier, aliases,
    selling_paise, mrp_paise, purchase_paise, active,
    price_checked_at, created_at, updated_at, updated_by, name_mr
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (id) DO UPDATE SET
    name = excluded.name,
    brand = excluded.brand,
    size = excluded.size,
    category = excluded.category,
    supplier = excluded.supplier,
    aliases = excluded.aliases,
    selling_paise = excluded.selling_paise,
    mrp_paise = excluded.mrp_paise,
    purchase_paise = excluded.purchase_paise,
    active = excluded.active,
    price_checked_at = excluded.price_checked_at,
    updated_at = excluded.updated_at,
    updated_by = excluded.updated_by,
    name_mr = excluded.name_mr
WHERE products.store_id = excluded.store_id;

-- name: ListProducts :many
SELECT id, store_id, name, brand, size, category, supplier, aliases,
       selling_paise, mrp_paise, purchase_paise, active,
       price_checked_at, created_at, updated_at, updated_by, name_mr
FROM products
WHERE store_id = ?;

-- name: InsertPriceChange :exec
INSERT INTO price_changes (
    id, store_id, product_id, old_selling_paise, new_selling_paise,
    old_mrp_paise, new_mrp_paise, source, changed_by, changed_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListPriceChanges :many
SELECT id, store_id, product_id, old_selling_paise, new_selling_paise,
       old_mrp_paise, new_mrp_paise, source, changed_by, changed_at
FROM price_changes
WHERE store_id = ? AND product_id = ?
ORDER BY changed_at DESC, rowid DESC
LIMIT ?;

-- name: CountPriceChangesSince :one
SELECT COUNT(*) FROM price_changes WHERE store_id = ? AND changed_at >= ?;

-- name: RecordLookup :exec
INSERT INTO product_lookups (product_id, lookups, last_lookup_at) VALUES (?, 1, ?)
ON CONFLICT (product_id) DO UPDATE SET
    lookups = lookups + 1,
    last_lookup_at = excluded.last_lookup_at;

-- name: ListLookups :many
SELECT l.product_id, l.lookups
FROM product_lookups l
JOIN products p ON p.id = l.product_id
WHERE p.store_id = ?;

-- name: GetStaleDays :one
SELECT stale_days FROM local_settings WHERE id = 1;

-- name: SetStaleDays :exec
UPDATE local_settings SET stale_days = ? WHERE id = 1;

-- name: UpsertCategory :execrows
INSERT INTO categories (id, store_id, parent_id, name, name_mr, active, created_at, updated_at, updated_by)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (id) DO UPDATE SET
    name = excluded.name,
    name_mr = excluded.name_mr,
    active = excluded.active,
    updated_at = excluded.updated_at,
    updated_by = excluded.updated_by
WHERE categories.store_id = excluded.store_id;

-- name: ListCategories :many
SELECT id, store_id, parent_id, name, name_mr, active, created_at, updated_at, updated_by
FROM categories
WHERE store_id = ?;
