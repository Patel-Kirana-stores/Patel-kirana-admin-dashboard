# 0016: Installer and self-update without a paid certificate

Date: 2026-12-14 · Status: accepted

## Context

The owner wants to install the app once and have it stay current. A
code-signing certificate costs money every year, and the Microsoft Store
adds a review process; neither is wanted for one shop (AGENTS.md §10 asks
for ed25519-verified updates).

## Decision

- **Installer:** the Wails NSIS installer, installed **per user**
  (`%LOCALAPPDATA%\Programs\StoreManager`). No admin prompt, and the app
  can replace its own exe. Shop data stays in `%LOCALAPPDATA%\PatelKiranaStores`
  and is never touched by installing, updating or uninstalling.
- **No code-signing certificate.** The first time, Windows SmartScreen may
  say "Windows protected your PC": More info → Run anyway, once. The update
  path below doesn't depend on Windows trusting the file.
- **Signed releases:** `go run ./scripts/release sign` writes `latest.json`:
  the manifest (version, https address, SHA-256, size, notes, date) and an
  ed25519 signature of its exact bytes. The private key was made by
  `scripts/release keygen` and lives only on the owner's laptop (and its
  backup), never in the repo or CI. The public key is compiled into the app
  (`apps/desktop/update.go`).
- **Feed:** production builds look at
  `https://github.com/Patel-Kirana-stores/Patel-kirana-admin-dashboard/releases/latest/download/latest.json`
  (a public repository, so no login is needed). Dev and test builds never
  look. `UPDATE_FEED=…` on the build points a build elsewhere.
- **Releasing a version:** raise the version in `apps/desktop/main.go`,
  `build/config.yml` and `build/windows/info.json` (a test keeps them
  equal); `wails3 package`; then sign and publish:
  `go run ./scripts/release sign -key <key file> -exe apps/desktop/bin/StoreManager.exe -version X.Y.Z -url https://github.com/Patel-Kirana-stores/Patel-kirana-admin-dashboard/releases/download/vX.Y.Z/StoreManager.exe -notes "…" -out latest.json`
  and `gh release create vX.Y.Z apps/desktop/bin/StoreManager.exe apps/desktop/bin/StoreManager-amd64-installer.exe latest.json`.
- **Checking:** two minutes after start, then daily (hourly after a
  failure). Only https, redirects only to https, feed ≤ 64 KB, exe ≤ 64 MB,
  strict JSON. A feed with a wrong signature, or a download whose size or
  SHA-256 differs from the signed manifest, is refused and logged as an
  error. A version not newer than the running one is ignored.
- **Installing:** the download waits beside the exe as
  `StoreManager.new.exe`. When the app closes it is renamed into place
  (Windows allows renaming a running exe), so the next start runs it; the
  owner may also press Restart now in Settings. The replaced exe is kept as
  `StoreManager.old.exe` until the next start. Nothing interrupts the
  counter.
- This is the third network call the desktop makes (AGENTS.md §4 rule 4).

## Consequences

- Losing the private key means installed apps can't take updates; they
  keep working, and the owner reinstalls once with a new key's build. Keep
  the key file backed up.
- Database changes ship as goose migrations that run at the next start,
  as they already do.
