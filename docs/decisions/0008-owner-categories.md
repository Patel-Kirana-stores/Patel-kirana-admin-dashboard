# 0008: The owner's own categories, and product names in two languages

Date: 2026-12-13 · Status: accepted · Replaces [0006](0006-built-in-shelves.md)

## Context

ADR 0006 gave every shop the same built-in list of shelves. The owner asked for
their own categories and subcategories instead, arranged the way their shop is,
and for product names in English and Marathi.

## Decision

- **Categories are data**, in a `categories` table (two levels, `name` and
  `name_mr`), managed by the owner and synced like products. A product's
  `category` column holds the ID of a category or subcategory, or nothing.
- **Deleting keeps the row**, inactive, so the change reaches other devices.
  Its products stay and read as "Not sorted".
- **Suggestions are learned**, not built in: the words of a new product are
  compared with the products already in each category, and with the category's
  own names (both languages). A word spread over many categories counts for
  little; sizes count for nothing. It runs over the in-memory catalogue.
- **CSV** rows may name an existing category ("Grocery > Rice"). The file never
  creates categories; other rows are suggested or left not sorted.
- `products.name_mr` holds the Marathi name. It is shown under the English name
  and is searchable. It is not part of a product's identity (name, brand, size).

## Consequences

- A new shop has no categories and no suggestions until the owner sorts a few
  products.
- Text stored by the built-in list (`staples/rice`) reads as "Not sorted". Only
  development laptops have any.
- Migration 00005 rebuilds the `outbox` table, because SQLite cannot widen a
  CHECK; queued changes are copied in order (tested).
