# Changelog

All notable changes to **ASTR-0** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.3.0] - 2026-11-29

### Changed
- **Web-First Pivot (Go + Svelte):** Replaced the Bubble Tea TUI (`internal/ui`, `cmd/astr-0-web`) with a Svelte + Vite frontend (`frontend/`) embedded into the default `cmd/astr-0` Go binary (`internal/web/dist`).
- **Torn.com + KanoPlay Hybrid UI:** Added top navigation (`Bridge`, `Orbital Station`, `Field Guide`), Torn-style `Rig Summary` / `Vitals` / `Ore Manifest` sidebar, boss-style Target Mass HP bar, and critical-only alert banners.

### Added
- **Body Size Tiers:** Scanned bodies now roll `Fragment` (`1.0x`), `Asteroid` (`2.5x`, `+5%` Ti), or `Planetoid Core` (`5.0x`, `+10%` Ti).
- **Orbital Station & Upgrades:** Unified docking, cargo selling, refuel/repair (`-10` fuel to dock), and 4 upgrades (`Laser Drill`, `Cargo Bay`, `Heatsink`, `Fuel Tank`) into the Orbital Station view.
- **Save Migration v2:** Added `v1 -> v2` migration in `internal/game/save.go` for `HeatsinkLevel` and `SizeTier`.

## [0.2.0] - 2026-11-29

### Added
- **Fuel & Station Refueling:** Scanning a new asteroid (`[s]`) now costs `5` fuel; docking (`[d]`) refuels at `1 cr/unit` with an emergency tow (`25 cr` max) if you run dry at `0` fuel.
- **Drill Heat & Passive Cooling:** Mining generates `+15%` heat per pulse and cools passively (`-10%` every `500ms` via Bubble Tea `tea.Tick`).
- **Overheat Lockout & Hull Damage:** Reaching `100%` heat locks the drill and deals `-10` hull damage until the drill cools to `0%` (or you dock). Hull repairs on dock (`1 cr/unit`, with emergency patch at `0` hull).
- **Versioned JSON Save/Load:** Auto-saves rig state to `~/.config/astr-0/save.json` on dock, upgrade, and quit, with automatic resume on launch and a `SaveVersion` migration hook (`v0 -> v1`).
- **TUI Telemetry:** Added Fuel, Heat, and Hull bars, `LOW FUEL` / `OUT OF FUEL` / `OVERHEAT!` / `HULL CRITICAL` status badges, and expanded unit/UI test coverage.

## [0.1.0] - 2026-11-29

### Added
- **Lean Core Mining Loop:** Single sector (*The Dust Ring*) with `C-Type`, `S-Type`, and `M-Type` asteroids, **Iron** (`10 cr/t`) and **Titanium** (`35 cr/t`) ores, and `Space`/`m` mining, `[s]` scanning, and `[d]` docking.
- **Ship Upgrades:** `[u]` Upgrade Drill (`+1t/pulse`) and `[c]` Expand Cargo Bay (`+5t` capacity).
- **Full-Screen TUI:** Responsive Bubble Tea + Lip Gloss layout with ASCII asteroid scanner, progress bars, and color-coded comms log.
- **Documentation & Tests:** Added `docs/DESIGN.md`, `README.md`, and unit/UI tests for `internal/game` and `internal/ui`.
