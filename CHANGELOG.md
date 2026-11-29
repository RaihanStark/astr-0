# Changelog

All notable changes to **ASTR-0** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.4.0] - 2026-11-30

### Added
- **Toggle Mining & Overcharge:** Replaced manual single-click mining with continuous `Standard` (`2` fuel/sec, `+10%` heat/sec) and `Overcharge` (`2x` output, `4` fuel/sec, `+35%` heat/sec) laser modes, plus live `Rich Vein` surges.
- **Corporate Contracts Board:** Added a rotating 3-contract mission board (`Contracts` tab) with `mine_iron`, `mine_titanium`, and `clear_rocks` objectives, progress tracking, bonus credit payouts, abandon, and board refresh.
- **Orbital Bank & Debt System:** Added voluntary loans (`100 cr` / `250 cr`, `+20%` origination fee, `500 cr` debt cap), `10%` interest per dock, a `5`-dock grace period before Repo Seizure (impounds cargo and downgrades highest rig module `> Lv.1`), and custom slider / numeric-input + `Max` debt repayment in the Orbital Station UI.
- **Persistent Ship Position (`Docked`):** Saved `Docked` status in backend `State` (`save.json`) with `arrive` / `undock` actions so refreshes and cross-browser sessions preserve whether the rig is at the Orbital Station or Mining Bridge, and viewing `Contracts` or `Field Guide` no longer undocks the ship.

### Changed
- **Hardcore Emergency Tow & Overheat Rebalance:** Increased `OverheatHullDamage` to `25`, set Emergency Tow to `50 cr` max (`+15` fuel, `+25` hull patch, `30%` cargo impounded) with automatic Orbital Bank bailout debt when credits are insufficient.
- **Save Migration v4:** Incremented `CurrentSaveVersion` to `4` in `internal/game/save.go`.

## [0.3.1] - 2026-11-29

### Changed
- **Exponential Upgrade Curve:** Switched all 4 rig upgrades (`Drill`, `Cargo Bay`, `Heatsink`, `Fuel Tank`) from linear scaling to `1.65x` exponential scaling (rounded to nearest `5 cr`) so mid- and late-tier upgrades scale with compounding cargo income.
- **Fuel Economy Rebalance:** Increased `ScanFuelCost` to `10` (from `5`) and `DockFuelCost` to `15` (from `10`) so fuel management and `Fuel Tank` upgrades matter.
- **Emergency Tow Safeguard:** Emergency Tow now grants `25` emergency fuel (instead of filling the entire `MaxFuel` tank) for `25 cr` max, closing the free-refuel exploit.
- **Overheat Penalty:** Increased `OverheatHullDamage` to `15` (from `10`) and `HullRepairPricePerUnit` to `2 cr/unit` (from `1 cr/unit`).
- **UI Polish:** Added `@lucide/svelte` + custom 2D painted item icons (`docs/ICONS.md`), separated Station Services and Rig Upgrades tables, added docking confirmation dialog, made layout mobile-responsive, and expanded Field Guide tables.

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
