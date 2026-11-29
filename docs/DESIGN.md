# ASTR-0 — Design Document

> **Concept:** You operate **ASTR-0**, a solo frontier mining rig in deep space. Scan asteroids, extract ore, manage cargo and ship systems, sell at orbital stations, and upgrade your rig to reach deeper planetary sectors.

---

## Architecture Principles
- **`internal/game/`** holds all state, math, and rules with **zero TUI dependencies** so it stays unit-testable and UI-agnostic.
- **`internal/ui/`** is a thin Bubble Tea + Lip Gloss layer that renders `game.State` and dispatches player actions.
- Build **lean and playable first**, then layer systems onto the same clean state model.

---

## V0.1 — Lean Core (Current)
**Goal:** A complete, playable micro-loop in the terminal.

- **Location:** *The Dust Ring* (single sector, infinite scanned asteroids)
- **Ores:**
  - **Iron** — common, `10 cr/t`
  - **Titanium** — rare, `35 cr/t`
- **Ship Stats:**
  - `Credits` (starts at `0 cr`)
  - `Cargo` (starts at `0 / 10t`)
  - `Drill Level` (starts at `Lv.1`, mines `1t` per action; scales `+1t` per level)
- **Actions:**
  - `[m]` **Mine** — extract ore from the current asteroid up to drill power, remaining rock mass, and free cargo space.
  - `[s]` **Scan** — locate a new random asteroid (`C-Type`, `S-Type`, or `M-Type`).
  - `[d]` **Dock & Sell** — sell all cargo at the station for Credits.
  - `[u]` **Upgrade Drill** — spend Credits (`50 * level` cr) to increase drill power.

---

## Roadmap (Future Versions)

### V0.2 — Risk & Resource Management
- **Fuel & Refuel:** Scanning a new asteroid costs `5` fuel (out of `100`). Docking sells ore and refuels (`1 cr/unit`), with an emergency tow (`25 cr` max) if you run dry at `0` fuel.
- **Drill Heat & Hull:** Mining generates `+15%` heat per pulse and cools passively (`-10%` every `500ms`). Hitting `100%` triggers **Overheat** (locks the drill and deals `-10` hull damage) until the drill cools back to `0%` (or you dock). Hull repairs at station (`1 cr/unit`, with emergency patch if at `0` hull).
- **Cargo Bay Upgrade:** Expand max tonnage (`+5t`) at the station (`[c]`).
- **JSON Save/Load:** Auto-saves rig state to `<UserConfigDir>/astr-0/save.json` on dock/upgrade/quit and resumes automatically on launch.

### V0.3 — Multi-Sector & Planetary Mining
- **Star Chart View:** Travel between *The Dust Ring*, *Vesta Cluster*, *Jovian Moons*, and *Anomaly Sector*.
- **Planetary Gravity Wells:** Higher fuel cost to escape moons/planets, offset by rarer ores (Platinum, Helium-3, Exotic Matter).
- **Random Events:** Micrometeorite strikes, rich vein discoveries, solar flares.

### V0.4 — Persistence & Automation
- **JSON Save/Load:** Auto-save rig state to `~/.local/share/astr-0/save.json`.
- **Real-time Tick Mode:** Optional auto-mining drones via Bubble Tea `tea.Tick`.
