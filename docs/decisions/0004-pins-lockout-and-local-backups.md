# 0004: PINs, lockout, undo and local backups

- Status: accepted
- Date: 2026-12-11 (M2)

## Context

M2 brings the khata and the people who touch it. PRD F5 asks for a PIN per
person with owner and helper roles, auto-lock, and AGENTS.md §10 for argon2id
PIN hashes, 5 wrong tries → 30 s wait doubling, constant-time compares and an
append-only audit log. PRD F3 asks that "a reversal needs the owner PIN and a
reason", and F4 for a daily local backup kept 30 days. A counter in a rush
also needs a fast way to fix a slip made a moment ago.

## Decision

**PIN hashing.** `golang.org/x/crypto/argon2` IDKey with RFC 9106's second
recommended option, scaled for a 4-core laptop: time 3, memory 64 MiB,
threads 4, 16-byte per-person salt from `crypto/rand`, 32-byte key. Stored as
`argon2id$v=19$m=65536,t=3,p=4$<salt>$<key>` (base64, no padding) so the
parameters can change later without a migration; a hash with other
parameters still verifies. Compared with `subtle.ConstantTimeCompare`. PINs
are 4–6 ASCII digits; all-same digits and straight runs (1234, 9876) are
refused, because a 4-digit PIN space is small already. About 86 ms per check
on an i5-6300U (`BenchmarkVerifyPIN`): unnoticeable at unlock, and a brute-forcer is held
back by the lockout, not the hash.

**Lockout.** Failures are counted per person in SQLite (`pin_failures`), so
restarting the app doesn't reset them: 5 free tries, then 30 s, doubling on
each further miss, capped at 1 hour. Success clears the count. Owner approval
PINs (reversals) count toward the same lockout. Every failure, lockout,
unlock, PIN change, people change, reversal and undo is written to
`audit_log` (append-only by trigger) in the same transaction as the change.

**Sessions.** The desktop starts locked; Go holds who is signed in and
refuses every binding call with `locked` once the idle time (default 10 min,
1–120 from Settings) has passed, so the UI can't be the only lock. The UI
also locks on its own idle timer and on `Ctrl+L`.

**Reversal always asks the owner PIN**, even when the owner is signed in,
so a reversal is always a deliberate, attributable act. **Undo** is the
exception for a slip: the owner may undo *their own* entry within 2 minutes
without a PIN. It is still a reversal entry (append-only ledger, ADR 0002),
with the fixed reason "Undone right after entry", and it is audited. Helpers
can't undo; they ask the owner to reverse.

**Local backups.** `VACUUM INTO` on the writer connection gives a
consistent, compacted copy while the app runs (modernc SQLite has no online
backup API binding). Written to a `.partial` file and renamed, so a crash
never leaves a half backup that looks whole. One automatic copy per day
(`store-YYYY-MM-DD.db`), checked hourly; manual ones carry the time. The
newest 30 are kept; pruning touches only files that match our names.

## Consequences

- A forgotten owner PIN can only be reset by another owner. M3's cloud login
  will add a recovery path; until then the shop is told to keep two owners.
- PIN checks cost ~86 ms and 64 MiB briefly; tests use tiny parameters.
- Backups sit on the same disk as the data. They protect against corruption
  and mistakes, not a dead disk; the cloud (M3) covers that.
