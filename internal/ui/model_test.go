package ui

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"astr-0/internal/game"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func newTestModel() (Model, *game.State) {
	state := game.NewState(rand.New(rand.NewSource(7)))
	return NewModel(state), state
}

func TestModelInitAndWindowResize(t *testing.T) {
	m, _ := newTestModel()
	if cmd := m.Init(); cmd == nil {
		t.Fatal("expected non-nil tick Init cmd")
	}

	sizes := []tea.WindowSizeMsg{
		{Width: 60, Height: 20},
		{Width: 100, Height: 30},
		{Width: 180, Height: 50},
	}

	for _, sz := range sizes {
		updated, _ := m.Update(sz)
		m = updated.(Model)
		view := m.View()
		if !strings.Contains(view, "ASTR-0 // RIG OS") {
			t.Fatalf("expected header in view for size %dx%d", sz.Width, sz.Height)
		}
		if !strings.Contains(view, "Fuel:") {
			t.Fatalf("expected Fuel telemetry in view for size %dx%d", sz.Width, sz.Height)
		}
		if !strings.Contains(view, "TARGET SCANNER") {
			t.Fatalf("expected TARGET SCANNER in view for size %dx%d", sz.Width, sz.Height)
		}
		if !strings.Contains(view, "CARGO BAY") {
			t.Fatalf("expected CARGO BAY in view for size %dx%d", sz.Width, sz.Height)
		}
		if !strings.Contains(view, "COMMS & TELEMETRY LOG") {
			t.Fatalf("expected COMMS & TELEMETRY LOG in view for size %dx%d", sz.Width, sz.Height)
		}
	}
}

func TestModelKeybindings(t *testing.T) {
	m, state := newTestModel()
	state.Target.RemainingMass = 10

	// Mine with Spacebar
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
	m = updated.(Model)
	if state.Ship.CargoUsed() != 1 {
		t.Fatalf("expected Spacebar to mine 1t, got %dt", state.Ship.CargoUsed())
	}

	// Mine with 'm'
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = updated.(Model)
	if state.Ship.CargoUsed() != 2 {
		t.Fatalf("expected 'm' to mine 1t, got %dt", state.Ship.CargoUsed())
	}

	// Passive cooling tick reduces heat.
	heatBefore := state.Ship.Heat
	updated, tickCmd := m.Update(tickMsg(time.Now()))
	m = updated.(Model)
	if tickCmd == nil {
		t.Fatal("expected tickMsg to schedule next tick cmd")
	}
	if state.Ship.Heat != heatBefore-game.PassiveCoolPerTick {
		t.Fatalf("expected heat to cool from %d to %d, got %d", heatBefore, heatBefore-game.PassiveCoolPerTick, state.Ship.Heat)
	}

	// Scan with 's'
	oldRock := state.Target.Name
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = updated.(Model)
	if state.Target.Name == oldRock {
		t.Fatalf("expected 's' to scan a new asteroid, still got %s", oldRock)
	}

	// Dock at Station with 'd' -> opens Orbital Station modal, cools drill.
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	m = updated.(Model)
	if !m.showStation {
		t.Fatal("expected 'd' to open orbital station modal")
	}
	if state.Ship.Heat != 0 {
		t.Fatalf("expected arriving at station to cool drill to 0, got %d", state.Ship.Heat)
	}
	if !strings.Contains(m.View(), "WELCOME TO ORBITAL STATION") {
		t.Fatal("expected WELCOME TO ORBITAL STATION in station modal view")
	}

	// Quick-select '1' (Sell Cargo) and '2' (Refuel & Repair).
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	m = updated.(Model)
	if state.Ship.CargoUsed() != 0 || state.Ship.Credits == 0 {
		t.Fatalf("expected '1' to sell cargo for credits, got cargo=%d credits=%d", state.Ship.CargoUsed(), state.Ship.Credits)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = updated.(Model)
	if state.Ship.Fuel != state.Ship.MaxFuel {
		t.Fatalf("expected '2' to refuel to max, got %d/%d", state.Ship.Fuel, state.Ship.MaxFuel)
	}

	// Navigate with 'j' from Refuel & Repair (index 1) to Laser Drill (index 2) and buy with Enter.
	state.Ship.Credits = 400
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if state.Ship.DrillLevel != 2 {
		t.Fatalf("expected Enter on Laser Drill to upgrade to Lv.2, got Lv.%d", state.Ship.DrillLevel)
	}

	// Quick-buy Cargo ('4'), Heatsink ('5'), and Fuel Tank ('6').
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'4'}})
	m = updated.(Model)
	if state.Ship.CargoCapacity != 15 {
		t.Fatalf("expected '4' to upgrade cargo to 15t, got %dt", state.Ship.CargoCapacity)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	m = updated.(Model)
	if state.Ship.HeatsinkLevel != 2 {
		t.Fatalf("expected '5' to upgrade heatsink to Lv.2, got Lv.%d", state.Ship.HeatsinkLevel)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'6'}})
	m = updated.(Model)
	if state.Ship.MaxFuel != 125 {
		t.Fatalf("expected '6' to expand fuel tank to 125, got %d", state.Ship.MaxFuel)
	}

	// Undock with Esc.
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)
	if m.showStation {
		t.Fatal("expected Esc to undock from orbital station")
	}

	// Quit with 'q' and Ctrl+C
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Fatal("expected quit command on 'q'")
	}
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("expected quit command on Ctrl+C")
	}
}

func TestRenderColorBarEdgeCases(t *testing.T) {
	if got := renderColorBar(5, 0, 10, lipgloss.Color("39")); !strings.HasPrefix(got, "[") || !strings.HasSuffix(got, "]") {
		t.Fatalf("unexpected bar format for max=0: %q", got)
	}
	if got := renderColorBar(-2, 10, 10, lipgloss.Color("39")); !strings.Contains(got, "░") {
		t.Fatalf("expected empty blocks for negative current: %q", got)
	}
	if got := renderColorBar(99, 10, 10, lipgloss.Color("39")); !strings.Contains(got, "█") {
		t.Fatalf("expected filled blocks when current > max: %q", got)
	}
}

func TestCodexToggleAndReadOnlyGuard(t *testing.T) {
	m, state := newTestModel()
	state.Target.RemainingMass = 10

	// Toggle into Codex with '?'
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m = updated.(Model)
	if !m.showCodex {
		t.Fatal("expected '?' to open codex")
	}

	view := m.View()
	for _, want := range []string{"FIELD GUIDE & CODEX", "ASTEROID CLASSES", "BODY SIZE TIERS", "ORE VALUATION", "RIG SYSTEMS & RULES"} {
		if !strings.Contains(view, want) {
			t.Fatalf("expected %q in codex view", want)
		}
	}

	// Mining key should be ignored while reading the codex.
	cargoBefore := state.Ship.CargoUsed()
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
	m = updated.(Model)
	if state.Ship.CargoUsed() != cargoBefore {
		t.Fatal("expected mining input to be ignored while codex is open")
	}

	// Esc closes codex back to bridge.
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)
	if m.showCodex {
		t.Fatal("expected Esc to close codex")
	}
	if !strings.Contains(m.View(), "TARGET SCANNER") {
		t.Fatal("expected bridge view after closing codex")
	}
}
