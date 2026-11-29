# ASTR-0

A lean, extensible terminal-based asteroid and planetary mining game written in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss).

## Run

**Terminal (TUI):**
```bash
go run ./cmd/astr-0
```

**Web Dashboard (Browser / Mouse + Keyboard):**
```bash
go run ./cmd/astr-0-web
# Open http://127.0.0.1:8080
```

## Test

```bash
go test ./...
```

## Controls
- `Space` (or `m`) — Mine current asteroid (generates heat; cools automatically over time)
- `s` — Scan for a new asteroid (`-5` fuel)
- `d` — Dock at Orbital Station (sell cargo, refuel/repair, and buy upgrades; `↑/↓` or `j/k`, `Enter` or `1-6`, `Esc`/`d` to undock)
- `?` — Toggle in-game Field Guide & Codex
- `q` / `Ctrl+C` — Save & quit

Progress auto-saves to your user config directory (`astr-0/save.json`) on dock, upgrade, and quit, and resumes automatically on next launch.

## Project Layout
- `cmd/astr-0/` — Terminal TUI entry point
- `cmd/astr-0-web/` — Local Web Dashboard entry point
- `internal/game/` — Pure game state, data tables, and actions
- `internal/ui/` — Bubble Tea model and Lip Gloss styling
- `internal/web/` — Embedded HTML/CSS/JS dashboard and HTTP JSON API
- `docs/DESIGN.md` — Living game design document & roadmap
