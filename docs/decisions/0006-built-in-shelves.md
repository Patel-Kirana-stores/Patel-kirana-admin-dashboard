# 0006: Built-in shelves (categories and subcategories), suggested from the name

Date: 2026-12-12 · Status: replaced by [0008](0008-owner-categories.md)

## Context

Until now a product's category was free text that nobody filled in the same
way twice ("Staples", "Dal", "Spices"). The owner pointed out the problem in
plain words: how is anyone supposed to know which category a product belongs
to? The Prices list also had no way to walk the shop one shelf at a time, and no
pages: it showed the 50 most looked-up products and nothing else unless you
searched.

How large retail back offices handle this:

- Shopify's product list combines search, filters and saved views in one bar,
  50 rows a page.
- Square groups items into categories, with subcategories under a parent, for
  reports and for the POS grid.
- GoFrugal has an item category, which can be made mandatory, with category
  values as a level under it.
- Table-design guides (Elastic EUI, LogRocket, SAP) put filters before
  pagination: pages help only once filters cut a long list down.

## Decision

- **A fixed, built-in list of shelves**: eight groups (Staples, Packaged food,
  Beverages, Dairy bread and eggs, Personal care, Household, Baby care, Other),
  most of them with parts (Staples › Rice and poha). The list is the same in
  every shop and lives in Go (`internal/catalog/category.go`).
  - It is fixed so that helpers never invent categories and the list is the same
    on every device. A shop that needs its own parts can have them later; see
    the consequences below.
- **Stored in the existing `category` column as a key**: `staples/rice`,
  `staples`, or empty for not sorted.
  - This needs no migration, no sqlc change and no change to the sync payload.
  - The keys are ASCII and stable. Labels can change without touching data.
- **Old free text is still read.** A label or key ("Staples", "Rice") maps to
  its shelf. Any other non-empty text (the owner did sort it) goes where the
  product's name suggests, or to Other. It is rewritten as a key the next time
  the product is saved.
- **Suggested from the name.** Every part has keywords, and brands that make
  only one kind of thing: English, Hindi in Latin letters, and Devanagari
  (`chawal`, `चावल`, `Parachute`).
  - Matches in the name count most, then local names, then the brand.
  - A brand weighs more than a word, so "Parachute oil" is hair oil, not cooking
    oil.
  - Brands that make many kinds of thing (Fortune, Tata) are left out.
- **Where suggestions apply:**
  - A new product takes the suggestion until the owner picks a shelf.
  - A saved product without a shelf is only *offered* one ("Use it"); nothing is
    changed unasked.
  - The owner's form refuses unknown shelves (`ErrCategoryUnknown`).
  - A CSV row's category may be a shelf, or a whole group that the name refines.
    Anything else in that column is replaced by a suggestion, and an empty cell
    keeps the existing shelf.
- **Paged browsing in Go.**
  - `Catalog.Page` searches (or lists A–Z), counts matches per shelf and part,
    and cuts a page of 25.
  - It works on index positions and copies only the page: 0.46 ms for 3,000
    products on the reference-class laptop (budget 2 ms).
  - The empty-search "most looked up" list is gone. Looked-up counts still
    break ties between equally good search results.

## Consequences

- Prices UI: shelf chips with counts, a second row for the parts, 25 rows a
  page with Previous/Next and PgUp/PgDn. Adding or editing a product happens on
  one centred page instead of a side panel, with a two-step shelf picker.
- Reports (P1) can group sales and price changes by shelf without cleaning data.
- Shops that need their own parts will need a small `shelves` table (synced like
  products) and an owner screen. The key format (`group/part`) leaves room for
  that. It is not built yet.
- Keyword suggestions can be wrong. They are always shown as "Suggested from the
  name", and changing the shelf takes two clicks.
