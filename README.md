# Patel Kirana Stores, Store Manager

A fast, offline-first Windows app for the counter at Patel Kirana Stores: instant price lookup and a digital khata (credit book) that never loses an entry, synced to the cloud when the internet is available.

- [PRD.md](PRD.md): what we're building and why
- [DESIGN.md](DESIGN.md): how it looks (darkest brown and white, light mode)
- [AGENTS.md](AGENTS.md): engineering rules, testing and security
- [docs/decisions/](docs/decisions/): architecture decision records

## Stack

Go · Wails v3 (desktop) · Svelte 5 + TypeScript (UI) · SQLite (local) · PostgreSQL (cloud) · sqlc · goose

## Getting started (Windows)

Tools, all installable without admin rights through [scoop](https://scoop.sh):

```powershell
scoop install go golangci-lint sqlc mingw nodejs
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
go install golang.org/x/vuln/cmd/govulncheck@latest
```

Docker Desktop is needed from milestone M3 (Postgres integration tests).

Build and run the desktop app:

```powershell
cd apps/desktop/frontend; npm ci; cd ..
wails3 dev      # hot reload
wails3 build    # → apps/desktop/bin/StoreManager.exe
```

The app keeps its database and logs in `%LOCALAPPDATA%\PatelKiranaStores`. Set `PKS_DATA_DIR` to an absolute path to use another folder while developing.

To try it with sample products (40 groceries, two deliberately broken rows):

```bash
go run ./scripts/seed -data C:/scratch/pks scripts/seed/products-sample.csv
```

then start the app with `PKS_DATA_DIR=C:/scratch/pks`.

Every other command (tests, lint, code generation, benchmarks) is in [AGENTS.md §3](AGENTS.md#3-commands).
