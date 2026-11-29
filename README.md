# ASTR-0

A browser-based asteroid and planetary mining management game built with **Go** and **Svelte**.

## Run

```bash
go run ./cmd/astr-0
# Open http://127.0.0.1:8080
```

## Frontend Development

```bash
cd frontend
npm install
npm run build   # builds into internal/web/dist for go:embed
```

## Test

```bash
go test ./...
```

## Save Data
Progress auto-saves to your user config directory (`astr-0/save.json`) on dock, upgrade, and quit, and resumes automatically on next launch.

## Project Layout
- `cmd/astr-0/` — Default web game server entry point
- `frontend/` — Svelte + Vite UI source (builds to `internal/web/dist`)
- `internal/game/` — Pure game state, data tables, and actions
- `internal/web/` — HTTP JSON API and embedded Svelte frontend
- `docs/DESIGN.md` — Living game design document & roadmap
