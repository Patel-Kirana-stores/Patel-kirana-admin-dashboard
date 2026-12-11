# AGENTS.md: Engineering rules for Patel Kirana Stores

These rules apply to **every** change in this repository, whether written by a person or an AI agent. They exist so that the app is **fast**, **never loses data**, has **safe APIs**, and is **proven by tests**.

- **What** we are building → [PRD.md](PRD.md)
- **How it looks** → [DESIGN.md](DESIGN.md)
- **How we build it** → this file

If a rule here conflicts with a request, say so instead of silently breaking it. If a rule is wrong, change this file in the same PR and explain why.

**Check current docs, not memory.** Library APIs change. Before using Wails, sqlc, pgx, modernc SQLite, goose, Svelte or the WhatsApp/AI APIs, read the version's official docs or the module source in the Go module cache.

---

## 1. Stack

| Layer | Choice | Why |
|---|---|---|
| Language | **Go**, latest stable release at M0 (check go.dev/dl), pinned with `go` + `toolchain` lines in `go.mod` | Compiled, memory-safe, single binary, fast |
| Desktop shell | **Wails** (v2; v3 only if stable at M0, see PRD §10) | Go engine + web UI in a native Windows window via WebView2; ~10–15 MB |
| Desktop UI | **Svelte 5 + TypeScript (strict) + Vite**, plain CSS with tokens | Compiles to tiny JS; no UI or CSS framework |
| Local DB | **SQLite** via `modernc.org/sqlite` (pure Go, no CGO) | Offline, crash-safe, simple Windows builds |
| Cloud API | **Go** `net/http` standard library (method + path routing), no web framework | Fewer dependencies, full control |
| Cloud DB | **PostgreSQL** (Supabase, paid plan, Mumbai region) via `github.com/jackc/pgx/v5` + `pgxpool` | ACID, constraints, PITR. Plain Postgres connection only: **no Supabase SDK**, so we can move providers in an afternoon |
| SQL | **sqlc** (type-safe generated Go from SQL), separate query sets for SQLite and Postgres | No ORM, no SQL built from strings |
| Migrations | **goose**, migrations embedded with `embed.FS`, run at startup | Same tool for both databases |
| Logging | `log/slog` (JSON) | Standard library |
| IDs | UUIDv7 (`github.com/google/uuid`) | Unique offline, time-ordered for good index locality |
| Phone (M6) | Flutter + SQLite, same sync API | See PRD F10 |

**Adding a dependency** requires a short justification in the PR: what it does, why the standard library isn't enough, its maintenance status, and its licence (MIT/BSD/Apache only). Run `govulncheck` after adding it. Prefer the standard library.

## 2. Repository layout

One Go module at the root (monorepo).

```
patel-kirana-stores/
├─ apps/
│  ├─ desktop/                 # Wails app (package main): main.go, app.go, wails.json
│  │  ├─ bindings/             # Structs whose methods the UI calls (thin: validate → call internal → map errors)
│  │  └─ frontend/             # Svelte + TS
│  │     ├─ src/lib/components/ # Button, Input, AmountInput, SyncBadge… (one per file)
│  │     ├─ src/lib/screens/    # Unlock, Prices, Khata, Settings
│  │     ├─ src/lib/stores/     # Svelte stores (UI state only; data comes from Go)
│  │     └─ src/styles/tokens.css
│  └─ server/                  # Cloud API
│     └─ cmd/server/main.go
├─ internal/                   # All business logic; nothing here imports apps/
│  ├─ money/                   # Paise type, parsing, formatting
│  ├─ ledger/                  # Khata rules: entries, reversals, balances
│  ├─ catalog/                 # Products, prices, price history, search index
│  ├─ customers/
│  ├─ auth/                    # PIN hashing, roles, device tokens, owner login
│  ├─ sync/                    # Outbox, push/pull client, shared protocol types
│  ├─ api/                     # Server HTTP handlers, middleware, problem+json errors
│  ├─ store/
│  │  ├─ sqlite/               # sqlc output + repo implementations + migrations/
│  │  └─ postgres/             # sqlc output + repo implementations + migrations/
│  ├─ backup/
│  ├─ invoice/                 # P1: AI invoice reading (server side)
│  ├─ whatsapp/                # P1: Meta Cloud API client (server side)
│  └─ testutil/                # Fixtures, fake clock, Postgres test container helpers
├─ scripts/                    # Dev tooling (seed data, chaos tests runner)
├─ docs/decisions/             # Short ADRs: NNNN-title.md
├─ PRD.md · DESIGN.md · AGENTS.md · README.md
└─ go.mod
```

**Import rules**
- Domain packages (`money`, `ledger`, `catalog`, `customers`, `auth`, `sync`) **never** import `store/*`, `api`, Wails or `net/http`. They define the interfaces they need; `store/*` implements them.
- `apps/*` only wires things together (config, dependency injection, startup). No business logic in `apps/`.
- No package-level mutable state. No `init()` that does work.
- No circular dependencies; `go vet` and lint must stay clean.

## 3. Commands

```bash
# Desktop
cd apps/desktop && wails dev            # dev mode with hot reload (also serves the UI on localhost for Playwright)
cd apps/desktop && wails build -clean   # produces build/bin/StoreManager.exe

# Server
go run ./apps/server/cmd/server

# Quality (run before every commit)
gofmt -l . && go vet ./...
golangci-lint run
go test -race -shuffle=on ./...
go test -tags=integration -race ./...   # needs Docker for the Postgres test container
govulncheck ./...
cd apps/desktop/frontend && npm run check && npm run lint && npm run test

# Code generation
sqlc generate
```

Keep `README.md` and this section in sync with the real commands.

## 4. Architecture

```
┌──────────── StoreManager.exe (Windows laptop) ────────────┐
│ Svelte UI ──calls──▶ Go bindings ──▶ internal/* domain    │
│                                        │                  │
│                                  SQLite (WAL) + outbox    │
│                                        │ background sync  │
└────────────────────────────────────────┼──────────────────┘
                                         ▼ HTTPS, device token
                           Go API server (apps/server)
                                         │
                              PostgreSQL (Supabase, Mumbai)
                                         │
                   WhatsApp Cloud API · AI vision · object storage (P1)
```

**Local-first rules (non-negotiable)**
1. The UI **only** talks to Go bindings. The frontend never calls the network.
2. Every user action reads and writes **local SQLite only** and returns. Nothing a user does waits on the network.
3. Every write that must reach the cloud is written **in the same SQLite transaction** as an outbox row. If the transaction commits, the change will eventually sync; if it doesn't, neither exists.
4. The sync worker is the **only** code that talks to the server from the desktop.
5. The cloud is the master copy for restore and for other devices, but the shop must work for days without it.

## 5. Go code rules

### 5.1 Style
- `gofmt` + `goimports`; code follows *Effective Go* and the Go Code Review Comments.
- Names: short, clear, no stutter (`ledger.Entry`, not `ledger.LedgerEntry`). Exported identifiers have doc comments starting with their name.
- Files and packages: lowercase, no underscores (except `_test.go`). One concept per file.
- Functions ≤ ~60 lines; extract helpers when they grow. Return early instead of nesting.
- Comments explain **why**, not what.
- No dead code, no commented-out code, no `fmt.Println` debugging in commits.

### 5.2 Types and money
- Money is **always** `money.Paise` (`int64`). Never `float32/float64` for money, anywhere, including JSON (send integers) and SQL (`BIGINT`/`INTEGER`).
- Parse user input with `money.Parse("110.50")` → `Paise(11050)`; reject more than 2 decimals, negatives and values above the per-entry limit (₹10,00,000).
- Use distinct types for IDs (`type CustomerID uuid.UUID`) so they can't be mixed up.
- Time: store `time.Time` in UTC; convert to Asia/Kolkata only in the UI layer. Inject a `Clock` interface in code that needs "now" so tests are deterministic.
- Enums are typed string constants with a `Valid()` method, checked at every boundary.

### 5.3 Errors
- Return errors; never `panic` except for impossible programmer errors at startup.
- Wrap with context: `fmt.Errorf("add entry for customer %s: %w", id, err)`.
- Domain errors are sentinel values or typed errors (`ledger.ErrAmountInvalid`, `auth.ErrForbidden`), checked with `errors.Is/As`.
- Map errors to user messages and HTTP codes **only at the edge** (bindings, API handlers). Never show raw error strings to users or API clients.
- Check every error. `errcheck` is on. `_ =` needs a comment explaining why.

### 5.4 Context, concurrency, resources
- Every function that does I/O takes `ctx context.Context` as its first parameter and respects cancellation.
- Every goroutine has an owner, a way to stop (`ctx`), and is waited for on shutdown (`errgroup` or `sync.WaitGroup`). No fire-and-forget goroutines.
- Protect shared state with a mutex or own it in a single goroutine; never both. Run tests with `-race` always.
- Close everything you open (`defer rows.Close()`, `defer resp.Body.Close()`). `bodyclose` and `sqlclosecheck` linters are on.
- Graceful shutdown: on exit, stop accepting work, flush the outbox attempt, close DB cleanly (SQLite checkpoint).

### 5.5 Configuration and secrets
- Config comes from environment variables (server) or the app config file + Windows Credential Manager (desktop), parsed once into a typed `Config` struct and validated at startup. Missing or invalid config fails fast with a clear message.
- **Secrets never live in the repo, logs, the frontend, or SQLite.** The desktop device token lives in Windows Credential Manager (`github.com/zalando/go-keyring`). The Meta and AI API keys live only on the server.
- `.env*` files are git-ignored. Provide `.env.example` with fake values.

### 5.6 Logging
- `slog` with JSON output; desktop logs to a rotating file in the app data folder (keep 7 × 5 MB), server logs to stdout.
- Log events, not noise: startup, sync results, errors, security events (failed PINs, token revocations).
- **Never log** PINs, passwords, tokens, full phone numbers (mask to last 4 digits), or request bodies containing customer data.

## 6. Performance

### 6.1 Budgets (checked in CI or by benchmark)

| What | Budget (reference laptop: i3, 8 GB, SSD) |
|---|---|
| App cold start → interactive search box | ≤ 1.0 s |
| Search, keystroke → results painted (3,000 products) | ≤ 30 ms; Go search call ≤ 2 ms |
| Save khata entry (bind call → committed) | ≤ 20 ms |
| Open customer with 1,000 entries | ≤ 50 ms |
| Desktop RAM (incl. WebView2) | ≤ 200 MB |
| `StoreManager.exe` size | ≤ 25 MB |
| Frontend JS, gzip | ≤ 60 KB |
| Frontend CSS, gzip | ≤ 12 KB |
| Server p95 latency `/v1/sync/push` (100 ops) | ≤ 150 ms (excluding network) |
| Server memory at idle | ≤ 60 MB |

### 6.2 How to stay fast
- **Search** runs on an in-memory index in Go (normalised names + aliases, prefix map + trigram set for typos), built at startup and updated on every product change. No SQL `LIKE` per keystroke.
- **SQLite**: one writer connection (serialised writes), a small read pool; pragmas at open:
  `journal_mode=WAL`, `synchronous=FULL`, `foreign_keys=ON`, `busy_timeout=5000`, `temp_store=MEMORY`.
  `synchronous=FULL` is deliberate: a confirmed khata entry must survive a power cut.
- Every query used in a list has an index; check with `EXPLAIN QUERY PLAN` (SQLite) / `EXPLAIN ANALYZE` (Postgres) when adding it.
- Avoid N+1: load lists with one query. Paginate anything that can grow without bound (ledger history, sync pull).
- Preallocate slices when the size is known; avoid allocations in the search hot path (`go test -bench . -benchmem`).
- Bindings return exactly the data a screen needs (view models), not whole tables.
- **Benchmarks are required** for search, add-entry, balance and sync push. CI fails if one regresses by more than 20 % against `main`.
- Profile before optimising (`pprof`); put the numbers in the PR.

### 6.3 Frontend speed and loading
- No UI library, no CSS framework, no web fonts, no icon font (inline SVG imports only).
- Code-split screens that aren't on the first view (Reports, Invoices, Settings).
- The shell (top bar + card frames) renders immediately; data from Go fills it within 100 ms.
- **Loading rules** (see DESIGN.md §8): local operations never show a spinner; network operations show inline progress only after 300 ms; no full-screen loaders except the first-run download; no skeletons for local data.
- Never block input. Long work (CSV import, invoice upload) runs in a Go goroutine and reports progress through Wails events.

## 7. Data rules

### 7.1 Khata ledger (the most important code in the repo)
- `ledger_entries` is **append-only**. No UPDATE, no DELETE: enforced by database triggers in **both** SQLite and Postgres, and by having no update/delete query in sqlc at all.
- Each entry: `id` (UUIDv7, created on the device), `store_id`, `customer_id`, `kind` (`udhaar` | `received` | `opening` | `reversal`), `direction` (+1 increases what the customer owes, −1 decreases it), `amount_paise BIGINT CHECK (amount_paise > 0)`, `reverses_entry_id` (required for `reversal`, unique so one entry can be reversed only once), `note`, `created_at` (device clock, UTC), `created_by` (person), `device_id`, `received_at` and `seq` (server-assigned).
- **Balance = Σ direction × amount.** A cached balance may exist for speed, but tests must prove it always equals the sum, and it is recomputed on startup.
- A reversal must reference an entry of the same customer and store, has the opposite direction and the same amount, and needs an owner and a reason.

### 7.2 Other tables (sketch)
- `stores`, `people` (name, role `owner|helper`, `pin_hash` argon2id), `devices` (name, `token_hash`, `revoked_at`).
- `products` (name, brand, size, unit, category, aliases, `selling_paise`, `mrp_paise`, `purchase_paise` nullable, `price_checked_at`, `active`, `updated_at`, `seq`).
- `price_changes`: append-only history (old/new selling and MRP, source `manual|import|invoice`, `invoice_id`, who, when).
- `customers` (name, phone, note, `whatsapp_opt_in_at`, `credit_limit_paise`, `active`, `updated_at`, `seq`).
- Desktop only: `outbox` (id, entity, entity_id, op, payload JSON, created_at, attempts, last_error, sent_at), `sync_state` (last pulled `seq`).
- **Every cloud table has `store_id`**, and every query filters by it.

### 7.3 Migrations
- Forward-only, numbered, embedded, run automatically at startup inside a transaction.
- Never edit a merged migration; add a new one.
- Every migration is tested: apply all migrations to an empty DB in CI, for SQLite and for Postgres.
- Destructive changes (dropping a column) take two releases: stop using it, then drop it.

## 8. Sync protocol

1. **Push** `POST /v1/sync/push` with up to 200 outbox operations: `{ops: [{id, entity, entity_id, op, payload, created_at}]}`.
   - Server validates each op with the same domain rules as the desktop, applies it in a transaction, and inserts with `ON CONFLICT (id) DO NOTHING`, so a replay is harmless.
   - Response lists `accepted` IDs and `rejected` IDs with reasons. The desktop marks accepted ones as sent and keeps rejected ones visible in the "Problem" badge for the owner. Rejected entries are never silently dropped.
2. **Pull** `GET /v1/sync/pull?after=<seq>&limit=500` returns changes with `seq > after` in order, across all tables, for this store only. The desktop applies them and stores the new cursor in the same transaction.
3. **Conflicts:** ledger entries can't conflict (append-only, unique IDs). Products and customers use last-write-wins by server receipt order; the losing price change is still kept in `price_changes`.
4. **Retry:** exponential backoff with jitter (1 s → 5 min max). Sync runs every 5 s when there's pending work and every 60 s otherwise, and immediately when connectivity returns.
5. **Ordering:** ops are pushed in local creation order; a reversal is never pushed before the entry it reverses.
6. **Observability:** the desktop exposes pending count, oldest pending age and last error to the SyncBadge.

## 9. API rules (cloud server)

### 9.1 Design
- REST over HTTPS, JSON, versioned under `/v1/`. Breaking changes need `/v2/`; old versions stay until every device has updated.
- Request and response types live in `internal/api` (or `internal/sync` for sync types) and are shared by the client and server, so they can't drift.
- Errors use **RFC 9457 problem+json**: `{type, title, status, detail, code, errors: [{field, message}]}`. No stack traces, SQL or internal messages in responses.
- Endpoints (v1): `POST /v1/auth/login` · `POST /v1/devices` (register; owner) · `GET /v1/devices` · `DELETE /v1/devices/{id}` (revoke; owner) · `POST /v1/sync/push` · `GET /v1/sync/pull` · `GET /healthz` · `GET /readyz`. P1: `POST /v1/invoices`, `GET /v1/invoices/{id}`, `POST /v1/whatsapp/messages`, `POST /v1/webhooks/whatsapp`.

### 9.2 Every handler must
1. **Authenticate:** `Authorization: Bearer <device token>`. Tokens are 32 random bytes from `crypto/rand`, shown once, stored only as SHA-256 hashes, revocable. Owner login uses argon2id password hashes and returns a short-lived session used only to register devices.
2. **Authorise:** check the role for the action (owner vs helper) **and** that every resource belongs to the caller's `store_id`. Tenant isolation is also enforced in Postgres with **Row Level Security**, using `SET LOCAL app.store_id` per transaction.
3. **Limit:** `http.MaxBytesReader` (1 MB JSON, 10 MB invoice uploads); rate limit per device and per IP (login: 5/min per IP with growing lockout; sync: 60/min per device); max 200 ops per push, max 500 rows per pull.
4. **Decode strictly:** `json.Decoder` with `DisallowUnknownFields()`; reject trailing data.
5. **Validate** every field with the domain rules (types, ranges, lengths, enums, UUID format) before touching the database. Return 422 with field errors.
6. **Use parameterised queries only** (sqlc). Never build SQL with string concatenation.
7. **Be idempotent** where retries happen (sync, invoice upload, WhatsApp send) using client-generated IDs.
8. **Time out:** server `ReadHeaderTimeout 5s`, `ReadTimeout 15s`, `WriteTimeout 30s`, `IdleTimeout 60s`; per-request `context.WithTimeout` 10 s; Postgres `statement_timeout` 5 s.
9. **Log** method, route, status, duration, device ID and a request ID (also returned as `X-Request-ID`), with no bodies.
10. Set security headers: `Strict-Transport-Security`, `X-Content-Type-Options: nosniff`, `Cache-Control: no-store` on API responses. No CORS (only our apps call the API).

### 9.3 Webhooks and third parties
- WhatsApp webhooks: verify `X-Hub-Signature-256` with the app secret using `hmac.Equal`, and answer the verification challenge. Reject anything unsigned.
- Outbound calls (Meta, AI): `http.Client` with timeouts, retries with backoff for 5xx/429 only, circuit-break after repeated failures, and never block a user request on them (queue + worker).
- WhatsApp sends require a recorded opt-in and an approved template. Every message names **Patel Kirana Stores**.
- AI invoice results are **suggestions**: stored as a draft, never applied without owner approval.

### 9.4 API safety checklist (run after every feature that touches the API)

Every new or changed endpoint ships with tests for **all** of these:

- [ ] Happy path returns the documented status and body
- [ ] No token → 401; malformed token → 401; revoked token → 401
- [ ] Helper calling an owner-only action → 403
- [ ] Resource from **another store** → 404 (never reveal it exists), for every ID in the request
- [ ] Malformed JSON → 400; unknown field → 400; oversized body → 413
- [ ] Each invalid field (wrong type, out of range, too long, bad enum, bad UUID) → 422 with that field named
- [ ] Replaying the same request → same result, no duplicate rows
- [ ] Rate limit exceeded → 429 with `Retry-After`
- [ ] Database error → 500 problem+json with no internal details leaked
- [ ] A fuzz test (`go test -fuzz`) on the request decoder/validator
- [ ] Logs contain no secrets or customer data (asserted in the test)

## 10. Security

- **PINs:** argon2id (`golang.org/x/crypto/argon2`), per-person salt; 5 failed tries → 30 s wait, doubling. Compare with `subtle.ConstantTimeCompare`.
- **Local data at rest:** the SQLite file sits in the user's app data folder with user-only permissions. The device token is in Windows Credential Manager, never in the file.
- **Transport:** HTTPS only (TLS 1.2+), certificate verification never disabled.
- **Desktop updates (M4):** downloads are verified with an ed25519 signature (public key compiled into the app) before replacing the binary.
- **Roles enforced in Go**, in the bindings and on the server, never only in the UI.
- **Least privilege:** the server's Postgres role can't drop tables or bypass RLS; migrations run with a separate role.
- **Scanners in CI:** `govulncheck`, `gosec` (via golangci-lint), `npm audit --omit=dev` for the frontend. High-severity findings block merging.
- **OWASP API Top 10** is the review checklist for every API PR (object-level authorisation, authentication, property-level authorisation, resource consumption, function-level authorisation, unsafe consumption of third-party APIs, and so on).
- Security-relevant events (failed logins, device registration and revocation, reversals) are written to an append-only `audit_log` table.

## 11. Frontend rules

- Svelte 5 with runes, TypeScript `strict`, no `any`. Components < ~150 lines; one component per file; `PascalCase.svelte`.
- Styling only through `tokens.css` variables (DESIGN.md §3–5). No hard-coded colours or sizes in components.
- Data comes from Go bindings (generated TS) through small typed wrappers in `src/lib/api/`. Components never import generated bindings directly.
- UI state (selected tab, open dialog) in Svelte stores; **business data is never computed in the frontend** (balances, totals and validation results come from Go). The frontend may pre-validate for instant feedback, but Go is the authority.
- Every interactive element is keyboard accessible and matches the keyboard map in DESIGN.md §9.
- Strings live in `src/lib/i18n/en.ts` from day one (Hindi in P1). No copy hard-coded in components.

## 12. Testing

Tests are how we prove the app never loses money or data. A feature without its tests is not done.

### 12.1 What to test, by layer

| Layer | Tests | Minimum coverage |
|---|---|---|
| `money`, `ledger`, `sync` | Table-driven unit tests + **property tests** + **fuzz tests** | **95 %** statements |
| Other `internal/*` domain | Table-driven unit tests | 85 % |
| `store/sqlite`, `store/postgres` | Integration tests against a **real** SQLite file and a **real** Postgres (testcontainers-go). No mocks for the database. | 85 % |
| `internal/api` handlers | `httptest` tests covering the full §9.4 checklist per endpoint | 85 % |
| Desktop bindings | Unit tests with a real SQLite temp file | 80 % |
| Frontend | Vitest for components and wrappers; Playwright against `wails dev` for key flows | 80 % of `src/lib` logic |

Coverage is a floor, not a goal: a test must assert behaviour, not just execute lines.

### 12.2 Required special suites
1. **Ledger properties:** for any random sequence of entries and reversals, balance = Σ direction × amount; a reversal brings the balance back exactly; no entry can be reversed twice; amounts are always > 0.
2. **Sync chaos:** simulate two devices and a server with random network failures, timeouts after the server committed (lost responses), duplicate pushes, out-of-order delivery and process kills. Afterwards every device and the server hold **exactly the same set of entries: none lost, none duplicated**. Runs on every PR (short) and nightly (long, 30 min).
3. **Crash / power-cut:** a child process writes entries and is killed at random moments; on reopen `PRAGMA integrity_check` returns `ok` and every entry acknowledged before the kill is present.
4. **Migrations:** all migrations apply cleanly to an empty DB and to a DB seeded with the previous release's data.
5. **Restore:** back up → wipe → restore → data identical (checksum of all rows).
6. **Benchmarks:** search, add entry, balance, sync push (see §6.1).
7. **E2E smoke (Playwright):** unlock → search a product → add udhaar → see balance → go offline → add entry → come online → badge shows "All saved".

### 12.3 Test style
- Table-driven with `t.Run(name, ...)`; `t.Parallel()` where safe.
- Fake clock and deterministic IDs in unit tests; real time only in integration tests.
- Test names describe behaviour: `TestReverse_RejectsSecondReversalOfSameEntry`.
- No sleeping in tests to wait for things; use channels, polling with a deadline, or the fake clock.
- Fixtures through builders in `internal/testutil`, not giant shared SQL files.
- Every bug fix starts with a failing test that reproduces it.

### 12.4 CI pipeline (every PR; must be green to merge)
1. `gofmt` check, `go vet`, `golangci-lint` (enabled: `errcheck`, `staticcheck`, `gosec`, `revive`, `bodyclose`, `sqlclosecheck`, `noctx`, `contextcheck`, `errorlint`, `gocritic`).
2. `go test -race -shuffle=on ./...` with coverage thresholds enforced per package.
3. Integration tests with Postgres; sync chaos (short); crash test; migrations test.
4. `govulncheck ./...`; `npm audit --omit=dev`.
5. Frontend: `svelte-check`, ESLint, Vitest, bundle size check (§6.1).
6. `wails build` on `windows-latest`; Playwright E2E smoke.
7. Benchmarks compared with `main` (`benchstat`); > 20 % regression fails.

Nightly: long sync chaos run, 10-minute fuzzing per fuzz target, restore drill against a staging database.

## 13. Operations and backups

- Server: `/healthz` (process alive), `/readyz` (database reachable). Structured logs; alert on 5xx rate, sync rejection rate, and backup failures.
- Backups: Supabase daily backups + point-in-time recovery; a nightly `pg_dump`, encrypted (age), sent to a second provider and kept 30 days; a desktop daily SQLite backup (online backup API) kept 30 days.
- **Monthly restore drill:** restore the latest dump into a scratch database and run the restore test suite against it. Record the result in `docs/ops/restore-log.md`.
- Server deploys as a small container (distroless base image), Mumbai region, at least 2 instances once there's more than one store.

## 14. Definition of done

A change is done when:

- [ ] It does what the PRD says, including its acceptance criteria.
- [ ] Tests for the change are written and pass, coverage thresholds hold, and every API change has passed the §9.4 checklist.
- [ ] `gofmt`, `go vet`, `golangci-lint`, `govulncheck`, frontend checks: all clean.
- [ ] Performance budgets hold (benchmarks for hot paths).
- [ ] Works offline; sync behaviour verified for anything that writes data.
- [ ] UI matches DESIGN.md, is keyboard accessible, shows "Patel Kirana Stores" in the top bar, and follows the loading rules.
- [ ] No secrets or customer data in code, logs or fixtures.
- [ ] Docs updated: PRD (scope), DESIGN (new tokens/components), AGENTS (new rules), an ADR in `docs/decisions/` for any significant choice.

## 15. Git

- Branch per change: `feat/khata-quick-entry`, `fix/sync-retry-backoff`.
- Conventional commits: `feat:`, `fix:`, `perf:`, `refactor:`, `test:`, `docs:`, `chore:`.
- Small PRs with a description, screenshots for UI changes, and benchmark numbers for performance-sensitive changes.
- Never commit `.env*`, databases, backups, logs or build output.
