package game

import (
	"fmt"
	"math/rand"
	"testing"
)

func TestNewStateDefaults(t *testing.T) {
	s := NewState(nil)

	if s.SectorName != "The Dust Ring" {
		t.Fatalf("expected sector 'The Dust Ring', got %q", s.SectorName)
	}
	if s.Ship.Credits != 0 {
		t.Fatalf("expected 0 starting credits, got %d", s.Ship.Credits)
	}
	if s.Ship.Fuel != 100 || s.Ship.MaxFuel != 100 {
		t.Fatalf("expected 100/100 starting fuel, got %d/%d", s.Ship.Fuel, s.Ship.MaxFuel)
	}
	if s.Ship.Heat != 0 || s.Ship.MaxHeat != 100 || s.Ship.Overheated {
		t.Fatalf("expected 0/100 cool starting heat, got %d/%d overheated=%v", s.Ship.Heat, s.Ship.MaxHeat, s.Ship.Overheated)
	}
	if s.Ship.Hull != 100 || s.Ship.MaxHull != 100 {
		t.Fatalf("expected 100/100 starting hull, got %d/%d", s.Ship.Hull, s.Ship.MaxHull)
	}
	if s.Ship.HeatsinkLevel != 1 || s.Ship.CoolingRate() != PassiveCoolPerTick {
		t.Fatalf("expected heatsink Lv.1 with cooling %d, got Lv.%d (%d)", PassiveCoolPerTick, s.Ship.HeatsinkLevel, s.Ship.CoolingRate())
	}
	if s.Target.SizeTier == "" {
		t.Fatal("expected non-empty SizeTier on initial asteroid")
	}
	if s.Ship.CargoCapacity != 10 {
		t.Fatalf("expected 10t starting cargo capacity, got %d", s.Ship.CargoCapacity)
	}
	if s.Ship.DrillLevel != 1 {
		t.Fatalf("expected starting drill level 1, got %d", s.Ship.DrillLevel)
	}
	if s.Target == nil {
		t.Fatal("expected initial target asteroid, got nil")
	}
	if s.Target.Name != "DR-001" {
		t.Fatalf("expected first asteroid DR-001, got %q", s.Target.Name)
	}
	if s.Target.RemainingMass <= 0 || s.Target.RemainingMass != s.Target.MaxMass {
		t.Fatalf("expected intact asteroid mass > 0, got %d/%d", s.Target.RemainingMass, s.Target.MaxMass)
	}
	if len(s.Log) != 2 {
		t.Fatalf("expected 2 startup log entries, got %d", len(s.Log))
	}
}

func TestShipHelpers(t *testing.T) {
	ship := Ship{
		Cargo: map[OreType]int{
			OreIron:     3,
			OreTitanium: 2,
		},
		CargoCapacity: 10,
		DrillLevel:    4,
	}

	if got := ship.CargoUsed(); got != 5 {
		t.Fatalf("CargoUsed() = %d, want 5", got)
	}
	if got := ship.CargoFree(); got != 5 {
		t.Fatalf("CargoFree() = %d, want 5", got)
	}
	if got := ship.DrillPower(); got != 4 {
		t.Fatalf("DrillPower() = %d, want 4", got)
	}

	wantVal := 3*Ores[OreIron].BaseValue + 2*Ores[OreTitanium].BaseValue
	if got := ship.CargoValue(); got != wantVal {
		t.Fatalf("CargoValue() = %d, want %d", got, wantVal)
	}

	// Guard against negative free cargo if capacity is ever lower than used.
	ship.CargoCapacity = 2
	if got := ship.CargoFree(); got != 0 {
		t.Fatalf("CargoFree() when over capacity = %d, want 0", got)
	}
}

func TestAddLogTrimsOldEntries(t *testing.T) {
	s := NewState(rand.New(rand.NewSource(1)))
	totalToAdd := maxLogEntries + 10
	for i := 0; i < totalToAdd; i++ {
		s.AddLog(fmt.Sprintf("entry-%d", i))
	}

	if len(s.Log) != maxLogEntries {
		t.Fatalf("expected log length capped at %d, got %d", maxLogEntries, len(s.Log))
	}
	wantLast := fmt.Sprintf("entry-%d", totalToAdd-1)
	if s.Log[len(s.Log)-1] != wantLast {
		t.Fatalf("expected last log entry %q, got %q", wantLast, s.Log[len(s.Log)-1])
	}
	wantFirst := fmt.Sprintf("entry-%d", totalToAdd-maxLogEntries)
	if s.Log[0] != wantFirst {
		t.Fatalf("expected oldest retained log entry %q, got %q", wantFirst, s.Log[0])
	}
}

func TestCostFormulas(t *testing.T) {
	if got := DrillUpgradeCost(1); got != 50 {
		t.Fatalf("DrillUpgradeCost(1) = %d, want 50", got)
	}
	if got := DrillUpgradeCost(3); got != 135 {
		t.Fatalf("DrillUpgradeCost(3) = %d, want 135", got)
	}

	if got := CargoUpgradeCost(10); got != 60 {
		t.Fatalf("CargoUpgradeCost(10) = %d, want 60", got)
	}
	if got := CargoUpgradeCost(15); got != 100 {
		t.Fatalf("CargoUpgradeCost(15) = %d, want 100", got)
	}
	if got := CargoUpgradeCost(5); got != 60 {
		t.Fatalf("CargoUpgradeCost(5) = %d, want 60", got)
	}
}
