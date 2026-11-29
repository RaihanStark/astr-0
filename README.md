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

## Controls (V0.2)
- `Space` (or `m`) — Mine current asteroid (generates heat; cools automatically over time)
- `s` — Scan for a new asteroid (`-5` fuel)
- `d` — Dock, sell cargo, cool drill, refuel & repair
- `u` — Upgrade drill
- `c` — Expand cargo bay
- `h` — Upgrade heatsink (faster passive cooling)
- `f` — Expand fuel tank (`+25` capacity)
- `?` — Toggle in-game Field Guide & Codex
- `q` / `Ctrl+C` — Save & quit

Progress auto-saves to your user config directory (`astr-0/save.json`) on dock, upgrade, and quit, and resumes automatically on next launch.

## Project Layout
- `cmd/astr-0/` — Application entry point
- `internal/game/` — Pure game state, data tables, and actions
- `internal/ui/` — Bubble Tea model and Lip Gloss styling
- `docs/DESIGN.md` — Living game design document & roadmap
