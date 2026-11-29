# ASTR-0

A lean, extensible terminal-based asteroid and planetary mining game written in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss).

## Run

```bash
go run ./cmd/astr-0
```

## Test

```bash
go test ./...
```

## Controls (V0.1)
- `Space` (or `m`) — Mine current asteroid
- `s` — Scan for a new asteroid
- `d` — Dock & sell all cargo
- `u` — Upgrade drill
- `c` — Expand cargo bay
- `q` / `Ctrl+C` — Quit

## Project Layout
- `cmd/astr-0/` — Application entry point
- `internal/game/` — Pure game state, data tables, and actions
- `internal/ui/` — Bubble Tea model and Lip Gloss styling
- `docs/DESIGN.md` — Living game design document & roadmap
