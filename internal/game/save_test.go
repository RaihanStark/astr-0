package game

import (
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoadStateRoundTrip(t *testing.T) {
	dir := t.TempDir()
	savePath := filepath.Join(dir, "nested", "save.json")

	orig := NewState(rand.New(rand.NewSource(99)))
	orig.Ship.Credits = 240
	orig.Ship.Fuel = 75
	orig.Ship.Heat = 30
	orig.Ship.Overheated = false
	orig.Ship.Hull = 90
	orig.Ship.Cargo[OreIron] = 3
	orig.Ship.Cargo[OreTitanium] = 2
	orig.Ship.CargoCapacity = 15
	orig.Ship.DrillLevel = 2
	orig.TotalMined = 12
	orig.AsteroidsCleared = 1
	orig.Scan()

	if err := orig.Save(savePath); err != nil {
		t.Fatalf("Save() failed: %v", err)
	}

	loaded, err := LoadState(savePath, rand.New(rand.NewSource(99)))
	if err != nil {
		t.Fatalf("LoadState() failed: %v", err)
	}

	if loaded.Ship.Credits != orig.Ship.Credits ||
		loaded.Ship.Fuel != orig.Ship.Fuel ||
		loaded.Ship.Heat != orig.Ship.Heat ||
		loaded.Ship.Hull != orig.Ship.Hull ||
		loaded.Ship.CargoCapacity != orig.Ship.CargoCapacity ||
		loaded.Ship.DrillLevel != orig.Ship.DrillLevel ||
		loaded.TotalMined != orig.TotalMined ||
		loaded.AsteroidsCleared != orig.AsteroidsCleared ||
		loaded.RockCount != orig.RockCount {
		t.Fatalf("loaded state mismatch: got %+v, want %+v", loaded, orig)
	}
	if loaded.Ship.Cargo[OreIron] != 3 || loaded.Ship.Cargo[OreTitanium] != 2 {
		t.Fatalf("cargo mismatch: got %v", loaded.Ship.Cargo)
	}
	if loaded.Target == nil || loaded.Target.Name != orig.Target.Name {
		t.Fatalf("target mismatch: got %+v, want %+v", loaded.Target, orig.Target)
	}

	// Ensure scanning after load continues rock numbering cleanly.
	loaded.Scan()
	if loaded.Target.Name != "DR-003" {
		t.Fatalf("expected DR-003 after resuming and scanning, got %q", loaded.Target.Name)
	}
}

func TestLoadStateErrorsAndNilSafety(t *testing.T) {
	dir := t.TempDir()

	// Missing file returns error.
	if _, err := LoadState(filepath.Join(dir, "missing.json"), nil); err == nil {
		t.Fatal("expected error loading missing file")
	}

	// Corrupt JSON returns error.
	badPath := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(badPath, []byte("{not valid json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadState(badPath, nil); err == nil {
		t.Fatal("expected error loading invalid JSON")
	}

	// Null cargo and null target in JSON should be initialized safely.
	minimalPath := filepath.Join(dir, "minimal.json")
	if err := os.WriteFile(minimalPath, []byte(`{"SectorName":"The Dust Ring","Ship":{"Cargo":null,"CargoCapacity":10,"DrillLevel":1}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadState(minimalPath, nil)
	if err != nil {
		t.Fatalf("unexpected error loading minimal save: %v", err)
	}
	if loaded.Ship.Cargo == nil || loaded.Target == nil {
		t.Fatalf("expected non-nil Cargo and Target after load, got cargo=%v target=%v", loaded.Ship.Cargo, loaded.Target)
	}
	if loaded.SaveVersion != CurrentSaveVersion || loaded.Ship.MaxFuel != 50 || loaded.Ship.MaxHull != 100 || loaded.Ship.MaxHeat != 100 || loaded.Ship.HeatsinkLevel != 1 || loaded.Target.SizeTier == "" || len(loaded.ContractBoard) != 3 {
		t.Fatalf("expected v0 save to migrate to v%d with v3 defaults, got %+v", CurrentSaveVersion, loaded)
	}
}

func TestLoadOrNewState(t *testing.T) {
	dir := t.TempDir()
	savePath := filepath.Join(dir, "save.json")

	// Missing -> fresh state, resumed=false
	s1, resumed := LoadOrNewState(savePath, rand.New(rand.NewSource(1)))
	if resumed || s1.Ship.Credits != 0 {
		t.Fatalf("expected fresh state when file missing, got resumed=%v credits=%d", resumed, s1.Ship.Credits)
	}

	s1.Ship.Credits = 500
	if err := s1.Save(savePath); err != nil {
		t.Fatal(err)
	}

	// Existing -> loaded state, resumed=true
	s2, resumed := LoadOrNewState(savePath, rand.New(rand.NewSource(1)))
	if !resumed || s2.Ship.Credits != 500 {
		t.Fatalf("expected resumed state with 500 credits, got resumed=%v credits=%d", resumed, s2.Ship.Credits)
	}
}

func TestDefaultSavePath(t *testing.T) {
	p, err := DefaultSavePath()
	if err != nil {
		t.Fatalf("DefaultSavePath() failed: %v", err)
	}
	if filepath.Base(p) != "save.json" {
		t.Fatalf("expected save.json filename, got %q", p)
	}
}
