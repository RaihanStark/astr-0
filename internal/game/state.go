package game

import (
	"fmt"
	"math/rand"
)

const maxLogEntries = 20

// Ship represents the player's mining vessel.
type Ship struct {
	Credits       int
	Debt          int
	DebtDocksLeft int
	Fuel          int
	MaxFuel       int
	Heat          int
	MaxHeat       int
	Overheated    bool
	Hull          int
	MaxHull       int
	Cargo         map[OreType]int
	CargoCapacity int
	DrillLevel    int
	HeatsinkLevel int
}

// CargoUsed returns total tons currently stored in the cargo bay.
func (s *Ship) CargoUsed() int {
	total := 0
	for _, tons := range s.Cargo {
		total += tons
	}
	return total
}

// CargoFree returns remaining free tons in the cargo bay.
func (s *Ship) CargoFree() int {
	free := s.CargoCapacity - s.CargoUsed()
	if free < 0 {
		return 0
	}
	return free
}

// DrillPower returns tons extracted per mine action.
func (s *Ship) DrillPower() int {
	return s.DrillLevel
}

// CoolingRate returns heat dissipated per 500ms tick.
func (s *Ship) CoolingRate() int {
	lvl := s.HeatsinkLevel
	if lvl < 1 {
		lvl = 1
	}
	return PassiveCoolPerTick + (lvl-1)*3
}

// CargoValue returns the total credit value of all ores currently in cargo.
func (s *Ship) CargoValue() int {
	total := 0
	for ore, tons := range s.Cargo {
		total += tons * Ores[ore].BaseValue
	}
	return total
}

// MiningMode represents the active state of the mining laser.
type MiningMode string

const (
	ModeOff        MiningMode = "off"
	ModeStandard   MiningMode = "standard"
	ModeOvercharge MiningMode = "overcharge"
)

// ContractKind identifies the objective type of a corporate mining contract.
type ContractKind string

const (
	ContractMineIron     ContractKind = "mine_iron"
	ContractMineTitanium ContractKind = "mine_titanium"
	ContractClearRocks   ContractKind = "clear_rocks"
)

// Contract represents an active mining mission with a bonus payout.
type Contract struct {
	Title         string
	Kind          ContractKind
	Target        int
	Progress      int
	RewardCredits int
}

// Asteroid represents the currently targeted mining body.
type Asteroid struct {
	Name           string
	Class          string
	SizeTier       string
	MaxMass        int
	RemainingMass  int
	TitaniumChance float64
	RichVeinTicks  int
}

// State holds the complete game state for ASTR-0.
type State struct {
	SaveVersion      int
	SectorName       string
	Docked           bool
	Ship             Ship
	Target           *Asteroid
	MiningMode       MiningMode
	ActiveContract   *Contract
	ContractBoard    []*Contract
	Log              []string
	TotalMined       int
	AsteroidsCleared int
	RockCount        int
	ContractCount    int
	rng              *rand.Rand
}

// NewState creates a fresh V0.1 game state. If rng is nil, a default source is used.
func NewState(rng *rand.Rand) *State {
	if rng == nil {
		rng = rand.New(rand.NewSource(rand.Int63()))
	}

	s := &State{
		SaveVersion: CurrentSaveVersion,
		SectorName:  "The Dust Ring",
		MiningMode:  ModeOff,
		Ship: Ship{
			Credits:       0,
			Fuel:          50,
			MaxFuel:       50,
			Heat:          0,
			MaxHeat:       100,
			Overheated:    false,
			Hull:          100,
			MaxHull:       100,
			Cargo:         make(map[OreType]int),
			CargoCapacity: 10,
			DrillLevel:    1,
			HeatsinkLevel: 1,
		},
		rng: rng,
	}

	s.Target = s.generateAsteroid()
	s.ContractBoard = s.generateContractBoard()
	s.AddLog("Rig ASTR-0 online in The Dust Ring.")
	s.AddLog(fmt.Sprintf("Locked onto %s (%s).", s.Target.Name, s.Target.Class))
	return s
}

// AddLog appends an event message and trims old entries.
func (s *State) AddLog(msg string) {
	s.Log = append(s.Log, msg)
	if len(s.Log) > maxLogEntries {
		s.Log = s.Log[len(s.Log)-maxLogEntries:]
	}
}

func (s *State) generateAsteroid() *Asteroid {
	s.RockCount++
	tmpl := AsteroidTemplates[s.rng.Intn(len(AsteroidTemplates))]
	size := s.pickSizeTier()

	baseMass := tmpl.MinMass + s.rng.Intn(tmpl.MaxMass-tmpl.MinMass+1)
	mass := int(float64(baseMass) * size.MassMult)
	if mass < 1 {
		mass = 1
	}

	tiChance := tmpl.TitaniumChance + size.TitaniumBonus
	if tiChance > 0.90 {
		tiChance = 0.90
	}

	return &Asteroid{
		Name:           fmt.Sprintf("DR-%03d", s.RockCount),
		Class:          tmpl.Class,
		SizeTier:       size.Name,
		MaxMass:        mass,
		RemainingMass:  mass,
		TitaniumChance: tiChance,
	}
}

func (s *State) pickSizeTier() AsteroidSizeTier {
	totalWeight := 0
	for _, tier := range AsteroidSizeTiers {
		totalWeight += tier.Weight
	}
	roll := s.rng.Intn(totalWeight)
	acc := 0
	for _, tier := range AsteroidSizeTiers {
		acc += tier.Weight
		if roll < acc {
			return tier
		}
	}
	return AsteroidSizeTiers[0]
}

func (s *State) generateContractBoard() []*Contract {
	return []*Contract{
		s.generateContractByKind(ContractMineIron),
		s.generateContractByKind(ContractMineTitanium),
		s.generateContractByKind(ContractClearRocks),
	}
}

func (s *State) generateContractByKind(kind ContractKind) *Contract {
	s.ContractCount++
	scale := 1 + s.Ship.DrillLevel/2
	switch kind {
	case ContractMineIron:
		target := (10 + s.rng.Intn(11)) * scale
		return &Contract{
			Title:         fmt.Sprintf("Contract #%02d: Extract %dt Iron", s.ContractCount, target),
			Kind:          ContractMineIron,
			Target:        target,
			RewardCredits: target * 5,
		}
	case ContractMineTitanium:
		target := (4 + s.rng.Intn(6)) * scale
		return &Contract{
			Title:         fmt.Sprintf("Contract #%02d: Extract %dt Titanium", s.ContractCount, target),
			Kind:          ContractMineTitanium,
			Target:        target,
			RewardCredits: target * 12,
		}
	default:
		target := 2 + s.rng.Intn(3)
		return &Contract{
			Title:         fmt.Sprintf("Contract #%02d: Clear %d Asteroids", s.ContractCount, target),
			Kind:          ContractClearRocks,
			Target:        target,
			RewardCredits: target * 45 * scale,
		}
	}
}
