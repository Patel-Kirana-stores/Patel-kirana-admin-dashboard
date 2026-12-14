package postgres

// The push statements. Each reads the operation's JSON payload with
// jsonb_populate_record, so a payload key maps to the column of the same
// name. $1 is the payload, $2 the pushing store: a row whose store_id isn't
// $2 is never written.
const (
	insertLedgerEntry = `
INSERT INTO pks.ledger_entries (id, store_id, customer_id, kind, payment_method, direction,
    amount_paise, reverses_entry_id, note, created_at, created_by, device_id)
SELECT r.id, r.store_id, r.customer_id, r.kind, COALESCE(r.payment_method, ''), r.direction,
    r.amount_paise, r.reverses_entry_id, r.note, r.created_at, r.created_by, r.device_id
FROM jsonb_populate_record(NULL::pks.ledger_entries, $1::jsonb) r
WHERE r.store_id = $2::uuid
ON CONFLICT (id) DO NOTHING`

	upsertCustomer = `
INSERT INTO pks.customers (id, store_id, name, phone, note, credit_limit_paise, active,
    created_at, updated_at, updated_by, device_id)
SELECT r.id, r.store_id, r.name, r.phone, r.note, r.credit_limit_paise, r.active,
    r.created_at, r.updated_at, r.updated_by, r.device_id
FROM jsonb_populate_record(NULL::pks.customers, $1::jsonb) r
WHERE r.store_id = $2::uuid
ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, phone = EXCLUDED.phone, note = EXCLUDED.note,
    credit_limit_paise = EXCLUDED.credit_limit_paise, active = EXCLUDED.active,
    updated_at = EXCLUDED.updated_at, updated_by = EXCLUDED.updated_by,
    device_id = EXCLUDED.device_id, received_at = now()
WHERE pks.customers.store_id = EXCLUDED.store_id`

	upsertPerson = `
INSERT INTO pks.people (id, store_id, name, role, active, created_at, updated_at, device_id)
SELECT r.id, r.store_id, r.name, r.role, r.active, r.created_at, r.updated_at, r.device_id
FROM jsonb_populate_record(NULL::pks.people, $1::jsonb) r
WHERE r.store_id = $2::uuid
ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, role = EXCLUDED.role, active = EXCLUDED.active,
    updated_at = EXCLUDED.updated_at, device_id = EXCLUDED.device_id, received_at = now()
WHERE pks.people.store_id = EXCLUDED.store_id`

	upsertCategory = `
INSERT INTO pks.categories (id, store_id, parent_id, name, name_mr, active,
    created_at, updated_at, updated_by, device_id)
SELECT r.id, r.store_id, r.parent_id, r.name, r.name_mr, r.active,
    r.created_at, r.updated_at, r.updated_by, r.device_id
FROM jsonb_populate_record(NULL::pks.categories, $1::jsonb) r
WHERE r.store_id = $2::uuid
ON CONFLICT (id) DO UPDATE SET parent_id = EXCLUDED.parent_id, name = EXCLUDED.name,
    name_mr = EXCLUDED.name_mr, active = EXCLUDED.active, updated_at = EXCLUDED.updated_at,
    updated_by = EXCLUDED.updated_by, device_id = EXCLUDED.device_id, received_at = now()
WHERE pks.categories.store_id = EXCLUDED.store_id`

	upsertProduct = `
INSERT INTO pks.products (id, store_id, name, name_mr, brand, size, category, supplier, aliases,
    selling_paise, mrp_paise, purchase_paise, active, price_checked_at,
    created_at, updated_at, updated_by, device_id)
SELECT r.id, r.store_id, r.name, r.name_mr, r.brand, r.size, r.category, r.supplier, r.aliases,
    r.selling_paise, r.mrp_paise, r.purchase_paise, r.active, r.price_checked_at,
    r.created_at, r.updated_at, r.updated_by, r.device_id
FROM jsonb_populate_record(NULL::pks.products, $1::jsonb) r
WHERE r.store_id = $2::uuid
ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, name_mr = EXCLUDED.name_mr,
    brand = EXCLUDED.brand, size = EXCLUDED.size, category = EXCLUDED.category,
    supplier = EXCLUDED.supplier, aliases = EXCLUDED.aliases,
    selling_paise = EXCLUDED.selling_paise, mrp_paise = EXCLUDED.mrp_paise,
    purchase_paise = EXCLUDED.purchase_paise, active = EXCLUDED.active,
    price_checked_at = EXCLUDED.price_checked_at, updated_at = EXCLUDED.updated_at,
    updated_by = EXCLUDED.updated_by, device_id = EXCLUDED.device_id, received_at = now()
WHERE pks.products.store_id = EXCLUDED.store_id`

	// $3 is the product. Nothing happens when the payload has no price change.
	insertPriceChange = `
INSERT INTO pks.price_changes (id, store_id, product_id, old_selling_paise, new_selling_paise,
    old_mrp_paise, new_mrp_paise, source, changed_by, changed_at)
SELECT r.id, $2::uuid, $3::uuid, r.old_selling_paise, r.new_selling_paise,
    r.old_mrp_paise, r.new_mrp_paise, r.source, r.changed_by, r.changed_at
FROM jsonb_populate_record(NULL::pks.price_changes, $1::jsonb -> 'price_change') r
WHERE jsonb_typeof($1::jsonb -> 'price_change') = 'object'
ON CONFLICT (id) DO NOTHING`
)
