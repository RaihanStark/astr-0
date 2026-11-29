package game

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
)

// CurrentSaveVersion is incremented whenever save schema changes require migration.
const CurrentSaveVersion = 4

// DefaultSavePath returns the default user-config save file path for ASTR-0.
func DefaultSavePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve config dir: %w", err)
	}
	return filepath.Join(dir, "astr-0", "save.json"), nil
}

// Save writes the current game state as formatted JSON to path.
func (s *State) Save(path string) error {
	s.SaveVersion = CurrentSaveVersion
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create save dir: %w", err)
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal save state: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write save file: %w", err)
	}
	return nil
}

// LoadState reads a saved game state from path.
func LoadState(path string, rng *rand.Rand) (*State, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read save file: %w", err)
	}

	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parse save file: %w", err)
	}

	if rng == nil {
		rng = rand.New(rand.NewSource(rand.Int63()))
	}
	s.rng = rng

	if s.Ship.Cargo == nil {
		s.Ship.Cargo = make(map[OreType]int)
	}
	if s.Target == nil {
		s.Target = s.generateAsteroid()
	}
	s.MiningMode = ModeOff
	s.migrate()
	return &s, nil
}

func (s *State) migrate() {
	if s.SaveVersion < 1 {
		if s.Ship.MaxFuel == 0 {
			s.Ship.MaxFuel = 50
			s.Ship.Fuel = 50
		}
		if s.Ship.MaxHeat == 0 {
			s.Ship.MaxHeat = 100
		}
		if s.Ship.MaxHull == 0 {
			s.Ship.MaxHull = 100
			s.Ship.Hull = 100
		}
		if s.Ship.CargoCapacity == 0 {
			s.Ship.CargoCapacity = 10
		}
		if s.Ship.DrillLevel == 0 {
			s.Ship.DrillLevel = 1
		}
		s.SaveVersion = 1
	}
	if s.SaveVersion < 2 {
		if s.Ship.HeatsinkLevel == 0 {
			s.Ship.HeatsinkLevel = 1
		}
		if s.Target != nil && s.Target.SizeTier == "" {
			s.Target.SizeTier = "Fragment"
		}
		s.SaveVersion = 2
	}
	if s.SaveVersion < 3 {
		if len(s.ContractBoard) == 0 {
			s.ContractBoard = s.generateContractBoard()
		}
		s.SaveVersion = 3
	}
	if s.SaveVersion < 4 {
		if s.Ship.Debt > 0 && s.Ship.DebtDocksLeft <= 0 {
			s.Ship.DebtDocksLeft = LoanGraceDocks
		}
		s.SaveVersion = 4
	}
}

// LoadOrNewState loads a saved state from path if present and valid, or creates a fresh one.
// The boolean return value is true if an existing save was resumed.
func LoadOrNewState(path string, rng *rand.Rand) (*State, bool) {
	if path != "" {
		if s, err := LoadState(path, rng); err == nil {
			s.AddLog("Resumed saved rig state.")
			return s, true
		}
	}
	return NewState(rng), false
}
