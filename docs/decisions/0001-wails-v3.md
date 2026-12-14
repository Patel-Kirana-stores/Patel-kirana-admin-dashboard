# 0001: Use Wails v3 for the desktop shell

Date: 2026-12-11 · Status: accepted · Decided by: owner

## Context

PRD §10 said: use Wails v3 only if it has a stable (non-alpha/beta) release at M0, otherwise v2.
At M0, Wails v3.0.0 had shipped as stable on 2026-10-26, and v3.1.0 (2026-11-01) is the latest stable tag on the Go module proxy.
Nightly `v3.2.0-nightly.*` builds also exist; we don't use them.

## Decision

Use **Wails v3**, pinned to a stable tag in `go.mod` (v3.1.0 at M0). Never depend on a nightly.

## Consequences

- CLI is `wails3` (`go install github.com/wailsapp/wails/v3/cmd/wails3@<stable tag>`), and it embeds the Task runner, so no separate install is needed.
- Project config is `Taskfile.yml` plus `build/config.yml`, not `wails.json`. `wails3 build` writes `bin/StoreManager.exe`.
- Go code is exposed through **services** (`application.NewService(&X{})`). The UI's Go structs live in `apps/desktop/services/`, and the generated TypeScript lives in `apps/desktop/frontend/bindings/`.
- v3 requires Go ≥ 1.26 (we use the latest stable Go).
- v3's **server mode** (`-tags server`) builds a GUI-less HTTP version of the app. We use it only as a Playwright E2E target, bound to 127.0.0.1, and it never ships.
- The v3 templates put event registration in `init()`. AGENTS.md §2 forbids `init()` that does work, so we register events in `main` instead.
- Wails v3 also ships a signed-update tool (`wails3 updater`). We'll evaluate it against AGENTS.md §10's ed25519 requirement at M4.
