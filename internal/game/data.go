package game

import "math"

// OreType identifies a minable resource.
type OreType string

const (
	OreIron     OreType = "Iron"
	OreTitanium OreType = "Titanium"
)

// OreInfo defines static properties for an ore type.
type OreInfo struct {
	Name      OreType
	BaseValue int
}

// Ores holds all available ore definitions.
var Ores = map[OreType]OreInfo{
	OreIron:     {Name: OreIron, BaseValue: 10},
	OreTitanium: {Name: OreTitanium, BaseValue: 35},
}

// AsteroidTemplate defines generation parameters for an asteroid class.
type AsteroidTemplate struct {
	Class          string
	MinMass        int
	MaxMass        int
	TitaniumChance float64
}

// AsteroidTemplates lists the asteroid classes found in The Dust Ring.
var AsteroidTemplates = []AsteroidTemplate{
	{Class: "C-Type (Carbonaceous)", MinMass: 6, MaxMass: 12, TitaniumChance: 0.15},
	{Class: "S-Type (Silicate)", MinMass: 8, MaxMass: 15, TitaniumChance: 0.25},
	{Class: "M-Type (Metallic)", MinMass: 10, MaxMass: 18, TitaniumChance: 0.45},
}

// AsteroidSizeTier defines a size multiplier and rarity weight for scanned bodies.
type AsteroidSizeTier struct {
	Name          string
	Weight        int
	MassMult      float64
	TitaniumBonus float64
}

// AsteroidSizeTiers lists the size tiers rolled during scanning.
var AsteroidSizeTiers = []AsteroidSizeTier{
	{Name: "Fragment", Weight: 45, MassMult: 1.0, TitaniumBonus: 0.00},
	{Name: "Asteroid", Weight: 40, MassMult: 2.5, TitaniumBonus: 0.05},
	{Name: "Planetoid Core", Weight: 15, MassMult: 5.0, TitaniumBonus: 0.10},
}

const (
	// ScanFuelCost is the fuel consumed each time the scanner searches for a new rock.
	ScanFuelCost = 10
	// DockFuelCost is the fuel consumed when flying back to dock at the orbital station.
	DockFuelCost = 15
	// FuelPricePerUnit is the credit cost per unit of fuel at the orbital station.
	FuelPricePerUnit = 1
	// EmergencyTowFee is the maximum credit fee for towing & refueling from low/zero fuel.
	EmergencyTowFee = 50
	// EmergencyFuelGrant is the fuel granted by an emergency tow (barely enough to undock and mine).
	EmergencyFuelGrant = 15
	// EmergencyHullGrant is the hull patched by an emergency hull recovery.
	EmergencyHullGrant = 25
	// EmergencyCargoImpoundRate is the fraction of cargo confiscated during an emergency tow.
	EmergencyCargoImpoundRate = 0.30

	// MaxLoanDebt is the maximum debt allowed for voluntary bank loans.
	MaxLoanDebt = 500
	// LoanOriginationRate is the 20% fee added when taking a loan or emergency bailout.
	LoanOriginationRate = 0.20
	// DockInterestRate is the 10% interest compounded on unpaid debt each time you dock.
	DockInterestRate = 0.10
	// LoanGraceDocks is the number of docks allowed before overdue debt triggers repo seizure.
	LoanGraceDocks = 5

	// MineHeatCost is the base drill heat generated per standard mining pulse.
	MineHeatCost = 10
	// OverchargeHeatCost is the base drill heat generated per overcharge mining second.
	OverchargeHeatCost = 35
	// StandardFuelPerSec is fuel burned per second in standard mining mode.
	StandardFuelPerSec = 2
	// OverchargeFuelPerSec is fuel burned per second in overcharge mining mode.
	OverchargeFuelPerSec = 4
	// PassiveCoolPerTick is the heat dissipated on each 500ms cooling tick.
	PassiveCoolPerTick = 10
	// ScanCoolAmount is passive heat dissipated while traveling to a scanned rock.
	ScanCoolAmount = 10
	// OverheatHullDamage is hull damage taken when the drill overheats.
	OverheatHullDamage = 25
	// HullRepairPricePerUnit is the credit cost per unit of hull repaired at station.
	HullRepairPricePerUnit = 2
)

func expCost(base, tier int, mult float64) int {
	if tier < 0 {
		tier = 0
	}
	raw := float64(base) * math.Pow(mult, float64(tier))
	return int(math.Round(raw/5.0)) * 5
}

// DrillUpgradeCost returns the credit cost to upgrade from the given level.
func DrillUpgradeCost(currentLevel int) int {
	return expCost(50, currentLevel-1, 1.65)
}

// CargoUpgradeCost returns the credit cost to expand cargo capacity by +5t.
func CargoUpgradeCost(currentCapacity int) int {
	return expCost(90, (currentCapacity-10)/5, 1.75)
}

// HeatsinkUpgradeCost returns the credit cost to upgrade the heatsink from the given level.
func HeatsinkUpgradeCost(currentLevel int) int {
	return expCost(75, currentLevel-1, 1.65)
}

// FuelTankUpgradeCost returns the credit cost to expand fuel capacity by +25.
func FuelTankUpgradeCost(currentMaxFuel int) int {
	return expCost(80, (currentMaxFuel-50)/25, 1.65)
}
